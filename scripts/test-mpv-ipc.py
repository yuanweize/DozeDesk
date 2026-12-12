#!/usr/bin/env python3
"""Developer-only actual mpv JSON IPC acceptance; no GUI or system audio."""
import os,pathlib,subprocess,tempfile,time,shutil
for command in ['mpv','ffmpeg','go']:
 assert shutil.which(command),command+' is required for this optional test'
with tempfile.TemporaryDirectory(prefix='dozedesk-mpv-',dir='/tmp') as tmp:
 p=pathlib.Path(tmp)
 srt=p/'test.srt';srt.write_text('1\n00:00:00,000 --> 00:00:29,000\nSynthetic IPC test\n')
 video=p/'test.mkv'
 subprocess.run(['ffmpeg','-hide_banner','-loglevel','error','-f','lavfi','-i','color=c=black:s=160x90:r=10:d=30','-f','lavfi','-i','sine=frequency=440:duration=30','-f','lavfi','-i','sine=frequency=880:duration=30','-i',str(srt),'-map','0:v','-map','1:a','-map','2:a','-map','3:s','-c:v','mpeg4','-c:a','aac','-c:s','srt','-t','30',str(video)],check=True)
 log=p/'mpv.log'
 with log.open('wb') as f:
  proc=subprocess.Popen(['mpv','--no-config','--vo=null','--ao=null','--idle=yes','--pause=yes','--load-scripts=no','--sub-auto=no','--input-ipc-server='+str(p/'mpv.sock'),str(video)],stdin=subprocess.DEVNULL,stdout=f,stderr=f)
  try:
   for _ in range(50):
    if (p/'mpv.sock').exists():break
    if proc.poll() is not None:raise RuntimeError('mpv exited before opening socket')
    time.sleep(.1)
   subprocess.run(['go','test','./internal/dozedesk','-run','^TestMPVNativeIPC$','-count=1','-v'],env={**os.environ,'DOZEDESK_MPV_TEST_DIR':tmp},check=True,timeout=45)
  except Exception:
   print(log.read_text(errors='replace')[-6000:]);raise
  finally:
   if proc.poll() is None:proc.terminate()
   try:proc.wait(timeout=5)
   except subprocess.TimeoutExpired:proc.kill();proc.wait()
