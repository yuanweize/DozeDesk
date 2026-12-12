#!/usr/bin/env python3
"""Opt-in real Mac acceptance test of a separate CoreGraphics writer.
Changes an awake display slightly, restores the baseline, never requests
display sleep or audio changes. This models a second gamma-based app; it
does not automate MonitorControl's GUI. Run only on an unused display.
"""
import hashlib,http.cookiejar,json,os,pathlib,re,subprocess,tempfile,time,urllib.request
root=pathlib.Path.home()/"Library/Application Support/DozeDesk"
bin=pathlib.Path.home()/".local/bin/dozedesk"
assert not (root/"timer.pending").exists(), "Timer pending"
source=r'''
import CoreGraphics
import Foundation
let id=CGMainDisplayID()
let n=Int(CGDisplayGammaTableCapacity(id))
guard CGDisplayIsAsleep(id)==0 && CGDisplayIsActive(id) != 0 && n>1 && n<=4096 else { exit(2) }
typealias Table=([Float],[Float],[Float],UInt32)
func read()->Table {
 var r=[Float](repeating:0,count:n),g=r,b=r;var k:UInt32=0
 guard CGGetDisplayTransferByTable(id,UInt32(n),&r,&g,&b,&k)==.success,k>1 else{exit(3)}
 return(r,g,b,k)
}
let original=read()
guard original.0[Int(original.3)-1]>0.6,original.1[Int(original.3)-1]>0.6,original.2[Int(original.3)-1]>0.6 else {exit(4)}
func report(){
 let t=read()
 let ratios=[t.0[Int(t.3)-1]/original.0[Int(original.3)-1],t.1[Int(t.3)-1]/original.1[Int(original.3)-1],t.2[Int(t.3)-1]/original.2[Int(original.3)-1]]
 print(ratios.map{String(format:"%.5f",$0)}.joined(separator:" "));fflush(stdout)
}
while let line=readLine(){
 if line=="read"{report();continue}
 guard let f=Float(line),f>=0.8,f<=1.0,CGMainDisplayID()==id else{exit(5)}
 let e=CGSetDisplayTransferByTable(id,original.3,original.0.map{$0*f},original.1.map{$0*f},original.2.map{$0*f})
 guard e == .success else{exit(6)}
 report()
}
'''
# Swift requires whitespace around equality operator.
source=source.replace(")==.success",") == .success")
with tempfile.TemporaryDirectory(prefix="dozedesk-external-test-") as tmp:
 p=pathlib.Path(tmp);(p/"probe.swift").write_text(source)
 subprocess.run(["swiftc",str(p/"probe.swift"),"-o",str(p/"probe")],check=True)
 invite=subprocess.check_output([bin,"remote","pair"],text=True)
 url=re.search(r"http://[^\s]+/remote/#[a-f0-9]{64}",invite).group(0)
 origin,code=url.split("/remote/#");jar=http.cookiejar.CookieJar()
 client=urllib.request.build_opener(urllib.request.ProxyHandler({}),urllib.request.HTTPCookieProcessor(jar))
 def req(path,body=None):
  headers={} if body is None else {"Content-Type":"application/json","Origin":origin,"X-DozeDesk":"1"}
  r=urllib.request.Request(origin+"/remote/api/"+path,data=None if body is None else json.dumps(body).encode(),headers=headers)
  with client.open(r,timeout=15) as result:d=json.load(result)
  assert d["ok"],d;return d
 req("pair",{"code":code,"name":"External dimming test"})
 device=hashlib.sha256(next(c.value for c in jar if c.name=="dozedesk_device").encode()).hexdigest()
 helper=None;changed=False
 def action(v):
  time.sleep(.15);return req("action",{"action":"display.brightness","value":v,"method":"software"})
 def command(line):
  helper.stdin.write(line+"\n");helper.stdin.flush()
  text=helper.stdout.readline().strip()
  assert text,"external probe failed"
  return list(map(float,text.split()))
 def matches(vals,expected):
  return len(vals)==3 and all(abs(v-expected)<.008 for v in vals)
 try:
  s=req("state");assert s["version"]=="0.4.3" and s["brightness_mode"]=="software" and s["brightness"]==100
  assert not s["brightness_capabilities"]["software_active"],"Existing software dim"
  helper=subprocess.Popen([str(p/"probe")],stdin=subprocess.PIPE,stdout=subprocess.PIPE,text=True,bufsize=1)
  assert matches(command("read"),1)
  action(90);changed=True;assert matches(command("read"),.9)
  assert matches(command("0.85"),.85)
  # Read-only queries observe the changed table; no old target replay.
  for _ in range(3):
   st=req("state");assert not st["brightness_capabilities"]["software_active"]
   assert st["brightness_capabilities"]["conflict"]
   assert matches(command("read"),.85)
  print("PASS: external writer 85%; repeated state reads leave it unchanged",flush=True)
  time.sleep(22)
  after_idle=command("read")
  job=f"gui/{os.getuid()}/eu.hktse.dozedesk"
  info=subprocess.check_output(["launchctl","print",job],text=True)
  exited=bool(re.search(r"^\s*state = not running$",info,re.M))
  assert not exited,"gamma owner must remain passive to prevent macOS reset"
  assert matches(after_idle,.85),f"external gamma changed after idle: {after_idle}"
  print("PASS: external dim unchanged after idle window; worker exited:",exited,flush=True)
  st=req("state");assert st["brightness"]==100 and not st["brightness_capabilities"]["software_active"]
  action(90);relative=command("read");assert matches(relative,.85*.9),relative
  assert req("state")["brightness"]==90
  assert req("state")["brightness_capabilities"]["software_session"]
  action(100);assert matches(command("read"),.85)
  assert matches(command("1"),1);changed=False
  result={"version":"0.4.3","external_writer":"separate Swift CoreGraphics process, not MonitorControl GUI","monitor_control_detected":s["brightness_capabilities"]["monitor_control"],"initial_dozedesk_ratio":.9,"external_ratio":.85,"no_reassert_on_three_reads":True,"external_ratio_after_idle":after_idle,"passive_worker_retained_after_external_change":not exited,"new_explicit_dimming_ratio":relative,"release_restored_external_baseline":True,"original_restored":True,"native_audio_or_sleep_effects":False}
  print(json.dumps(result),flush=True);pathlib.Path("docs/evidence/dozedesk-v0.4.3-external-dimming.json").write_text(json.dumps(result,indent=2)+"\n")
 finally:
  if helper:
   try:
    if changed:
     # Only restore values from this known test; do not overwrite an unexpected
     # adjustment made by the user or a different display tool.
     live=command("read")
     if any(matches(live,x) for x in [.9,.85,.85*.9,1.0]):
      try:
       current=req("state")
       if current["brightness_capabilities"]["software_active"]:action(100)
      finally:command("1")
     else:print("Unknown live table; no forced restoration",flush=True)
   finally:
    helper.stdin.close();helper.wait(timeout=5)
  subprocess.run([bin,"remote","revoke",device],check=True,stdout=subprocess.DEVNULL)
