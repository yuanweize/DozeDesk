#!/usr/bin/env python3
"""Measure the actual installed launchd job. No display sleep or audio changes."""
import hashlib, http.cookiejar, json, os, pathlib, re, statistics, subprocess, time, urllib.request
from datetime import datetime
ROOT=pathlib.Path.home()/"Library/Application Support/DozeDesk"
BIN=pathlib.Path.home()/".local/bin/dozedesk"
TARGET=f"gui/{os.getuid()}/eu.hktse.dozedesk"
config=json.loads((ROOT/"config.json").read_text())
ep=next(e for e in config["endpoints"] if e["mode"]!="pair-only")
origin=f"http://{ep['ip']}:{config['port']}"
assert not (ROOT/"timer.pending").exists(),"Cancel existing timer before benchmark"
def job():
 s=subprocess.check_output(["launchctl","print",TARGET],text=True)
 m=re.search(r"^\s*pid = (\d+)",s,re.M)
 return {"state":re.search(r"^\s*state = (.+)",s,re.M).group(1),"pid":int(m.group(1)) if m else None}
def idle():
 start=time.monotonic()
 while time.monotonic()-start<40:
  if job()["pid"] is None:return round(time.monotonic()-start,3)
  time.sleep(.25)
 raise RuntimeError("worker did not exit; another client may be active")
def request(path,body=None,legacy=False):
 headers={"Authorization":"Bearer "+config["token"]} if legacy else {}
 if body is not None:headers.update({"Content-Type":"application/json","Origin":origin,"X-DozeDesk":"1"})
 req=urllib.request.Request(origin+path,data=None if body is None else json.dumps(body).encode(),headers=headers)
 start=time.perf_counter()
 with client.open(req,timeout=12) as r: data=json.load(r)
 assert data["ok"]
 return data,round((time.perf_counter()-start)*1000,3)
def memory():
 p=job()["pid"];assert p
 ps=subprocess.check_output(["ps","-p",str(p),"-o","rss=,%cpu=,time="],text=True).split()
 vm=subprocess.check_output(["vmmap","-summary",str(p)],text=True,stderr=subprocess.DEVNULL)
 fields={}
 for line in vm.splitlines():
  if line.startswith("Physical footprint"):
   k,v=line.split(":",1);fields[k]=v.strip()
 return {"rss_kib":int(ps[0]),"cpu_percent_snapshot":float(ps[1]),"cpu_time":ps[2],**fields}
cookies=http.cookiejar.CookieJar()
client=urllib.request.build_opener(urllib.request.ProxyHandler({}),urllib.request.HTTPCookieProcessor(cookies))
out={"date":datetime.now().astimezone().isoformat(),"hardware":"Apple M4 Mac mini","os":subprocess.check_output(["sw_vers","-productVersion"],text=True).strip(),"version":subprocess.check_output([BIN,"version"],text=True).strip(),"binary_bytes":BIN.stat().st_size,"method":"actual installed service; no display/audio mutations; private values omitted","cycles":[]}
assert re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+",out["version"])
device=None
try:
 out["initial_idle_wait_seconds"]=idle()
 out["idle_workers"]=0
 for i in range(2):
  _,cold=request("/status",legacy=True)
  warm=[request("/status",legacy=True)[1] for _ in range(12)]
  rec={"cold_ms":cold,"warm_ms":warm,"warm_median_ms":round(statistics.median(warm),3),"active_memory":memory()}
  rec["idle_exit_wait_seconds"]=idle()
  out["cycles"].append(rec)
  print("Cycle",i+1,rec,flush=True)
 invitation=subprocess.check_output([BIN,"remote","pair"],text=True)
 code=re.search(r"/remote/#([a-f0-9]{64})",invitation).group(1)
 request("/remote/api/pair",{"code":code,"name":"Resource benchmark"})
 token=next(c.value for c in cookies if c.name=="dozedesk_device")
 device=hashlib.sha256(token.encode()).hexdigest()
 states=[request("/remote/api/state")[1] for _ in range(5)]
 out["remote_state_ms"]=states
 out["remote_state_median_ms"]=round(statistics.median(states),3)
 out["remote_memory"]=memory()
 # Safe schedule-and-cancel only; no scene fires.
 request("/remote/api/action",{"action":"timer.set","value":15})
 time.sleep(2)
 out["pending_timer_memory"]=memory()
 request("/remote/api/action",{"action":"timer.cancel"})
 assert not (ROOT/"timer.pending").exists()
 subprocess.check_call([BIN,"remote","revoke",device],stdout=subprocess.DEVNULL);device=None
 out["final_idle_wait_seconds"]=idle();out["final_idle_workers"]=0
 out["passed"]=True
 target=pathlib.Path(__file__).resolve().parents[1]/("docs/evidence/dozedesk-v"+out["version"]+"-resources.json")
 target.write_text(json.dumps(out,indent=2)+"\n")
 print(json.dumps(out,indent=2),flush=True)
finally:
 if device:
  try:
   t=json.loads((ROOT/"timer.pending").read_text())
   if t["owner"]==device:request("/remote/api/action",{"action":"timer.cancel"})
  except Exception:pass
  subprocess.run([BIN,"remote","revoke",device],stdout=subprocess.DEVNULL)
