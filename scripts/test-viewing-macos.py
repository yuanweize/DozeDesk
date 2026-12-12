#!/usr/bin/env python3
"""Real installed Mac API brightness/viewing-scene test; restores brightness.
Does not execute display-off/Good Night. Optional low-volume Night Movie test restores audio.
Run on an awake, unused display. Abort if DozeDesk already owns a dimming table.
"""
import hashlib,http.cookiejar,json,pathlib,re,subprocess,time,urllib.request,os
root=pathlib.Path.home()/"Library/Application Support/DozeDesk"
bin=pathlib.Path.home()/".local/bin/dozedesk"

assert not (root/"timer.pending").exists(), "Existing timer: cancel before test"
invite=subprocess.check_output([bin,"remote","pair"],text=True)
url=re.search(r"http://[^\s]+/remote/#[a-f0-9]{64}",invite).group(0)
origin,code=url.split("/remote/#")
jar=http.cookiejar.CookieJar()
client=urllib.request.build_opener(urllib.request.ProxyHandler({}),urllib.request.HTTPCookieProcessor(jar))
def req(path,body=None):
 headers={} if body is None else {"Content-Type":"application/json","Origin":origin,"X-DozeDesk":"1"}
 r=urllib.request.Request(origin+"/remote/api/"+path,data=None if body is None else json.dumps(body).encode(),headers=headers)
 with client.open(r,timeout=15) as result:d=json.load(result)
 assert d["ok"],d
 return d
req("pair",{"code":code,"name":"Viewing test"})
token=next(c.value for c in jar if c.name=="dozedesk_device")
device=hashlib.sha256(token.encode()).hexdigest()
original=None
original_audio=None
try:
 s=req("state");original=s["brightness"];kind=s["brightness_mode"]
 print("Original brightness",original,kind,flush=True)
 assert isinstance(original,int) and kind in ("software","hardware")
 initial_audio=s["audio"];original_audio=initial_audio
 assert kind!="software" or original==100
 if kind=="software" and (root/"gamma-state").exists():
  req("action",{"action":"display.brightness","value":100})
 def action(name,**kw):
  time.sleep(.15);return req("action",{"action":name,**kw})
 def state(expected):
  s=req("state");assert s["brightness"]==expected,s["brightness"];assert s["audio"]==initial_audio
  return s["brightness"]
 first=85 if original!=85 else 80
 action("display.brightness",value=first);first_read=state(first)
 # After 22 seconds with no requests, a software-dimmed worker must
 # remain alive. Hardware DDC, if used, does not require the lease.
 job=f"gui/{os.getuid()}/eu.hktse.dozedesk"
 time.sleep(22)
 info=subprocess.check_output(["launchctl","print",job],text=True)
 if kind=="software":
  assert re.search(r"^\s*state = running$",info,re.M),"dimming owner exited"
 assert state(first)==first,"brightness did not persist while phone disconnected"
 print("PASS: brightness retained after 22 seconds without requests",flush=True)
 movie=action("scene.movie");assert movie["brightness"]=="applied";movie_read=state(45)
 night_result="not run: active unmuted output"
 if initial_audio and (initial_audio["muted"] or initial_audio["volume"]<=25):
  night=action("scene.nightmovie")
  ns=req("state")
  assert ns["brightness"]==20 and ns["audio"]["muted"]==initial_audio["muted"]
  assert ns["audio"]["volume"]==min(initial_audio["volume"],25)
  if ns["audio"]["volume"]!=initial_audio["volume"]:
   action("audio.volume",value=initial_audio["volume"])
  assert req("state")["audio"]==initial_audio
  night_result="passed: 20% and volume cap; original audio restored"
  print(night_result,flush=True)
 action("display.brightness",value=original);restored=state(original)
 assert not (root/"gamma-state").exists() if kind=="software" else True
 # v0.4.1 keeps a gamma writer passive for the service session.
 if kind=="software" and "brightness_capabilities" in s:
  assert req("state")["brightness_capabilities"]["software_session"]
  exited=False
  print("PASS: software session retained without reapplying brightness",flush=True)
 else:
  exited=False
  for _ in range(27):
   time.sleep(1)
   info=subprocess.check_output(["launchctl","print",job],text=True)
   if re.search(r"^\s*state = not running$",info,re.M):
    exited=True;break
  assert exited,"another client may be polling; idle transition not verified"
  print("PASS: worker exited after restoring brightness",flush=True)
 result={"version":s["version"],"mode":kind,"original":original,"direct_set_readback":first_read,"movie_readback":movie_read,"restored":restored,"audio_unchanged":True,"display_sleep_requested":False,"actual_installed_service":True,"brightness_retained_without_phone":True,"idle_exit_after_restore":exited,"night_movie_native":night_result}
 print(json.dumps(result),flush=True)
 (pathlib.Path.cwd()/("docs/evidence/dozedesk-v"+s["version"]+"-brightness.json")).write_text(json.dumps(result,indent=2)+"\n")
finally:
 if original_audio is not None:
  try:
   now=req("state")["audio"]
   if now and now["volume"]!=original_audio["volume"]:
    time.sleep(.15);req("action",{"action":"audio.volume","value":original_audio["volume"]})
   if now and now["muted"]!=original_audio["muted"]:
    time.sleep(.15);req("action",{"action":"audio.mute","enabled":original_audio["muted"]})
  except Exception as e:print("AUDIO RESTORE NEEDS ATTENTION:",type(e).__name__,flush=True)
 if original is not None:
  try:
   if req("state")["brightness"]!=original:
    time.sleep(.15);req("action",{"action":"display.brightness","value":original})
  except Exception as e:print("RESTORE NEEDS ATTENTION:",type(e).__name__,flush=True)
 subprocess.run([bin,"remote","revoke",device],stdout=subprocess.DEVNULL,check=True)
