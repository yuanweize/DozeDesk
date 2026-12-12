"use strict";
const $=id=>document.getElementById(id);
let state=null,busy=false,poll=null,noticeTimer=null;
const buttons=()=>Array.from(document.querySelectorAll('#controls button[data-action],#controls button[data-minutes]'));
function notice(text){$('notice').textContent=text;$('notice').hidden=false;clearTimeout(noticeTimer);noticeTimer=setTimeout(()=>$('notice').hidden=true,5000)}
async function request(path,data){
 const options={cache:'no-store',credentials:'same-origin',signal:AbortSignal.timeout(10000)};
 if(data!==undefined)Object.assign(options,{method:'POST',headers:{'Content-Type':'application/json','X-DozeDesk':'1'},body:JSON.stringify(data)});
 const r=await fetch('/remote/api/'+path,options);
 let json;try{json=await r.json()}catch{throw new Error('Invalid response from computer')}
 if(!r.ok||!json.ok){const e=new Error(json.error||'Some actions could not be completed');e.status=r.status;e.result=json;throw e}
 return json;
}
function showPair(){state=null;$('loading').hidden=true;$('controls').hidden=true;$('settings').hidden=true;$('pairing').hidden=false}
function setOnline(online){$('connection-dot').classList.toggle('online',online);$('connection').textContent=online?(state.mode==='tailscale'?'Tailscale':'Local Wi-Fi'):'Disconnected'}
function render(s){
 state=s;$('loading').hidden=true;$('pairing').hidden=true;$('controls').hidden=false;
 $('host').textContent=s.host||'Computer';setOnline(true);
 const audio=s.audio;
 $('volume').disabled=!audio||!s.volume_writable;
 $('mute').disabled=!audio;
 if(audio){if(document.activeElement!==$('volume')){$('volume').value=audio.volume;$('volume-value').textContent=audio.volume+'%'}$('mute').textContent=audio.muted?'Unmute':'Mute';$('audio-note').hidden=s.volume_writable;if(!s.volume_writable)$('audio-note').textContent='Absolute volume not supported.'}
 else{$('volume-value').textContent='—';$('audio-note').hidden=false;$('audio-note').textContent='Volume unavailable on this output.'}
 const hasBrightness=typeof s.brightness==='number';
 $('brightness').disabled=!hasBrightness;$('dim').disabled=!hasBrightness;$('brightness-note').hidden=hasBrightness;
 if(hasBrightness){if(document.activeElement!==$('brightness')){$('brightness').value=s.brightness;$('brightness-value').textContent=s.brightness+'%'}}else $('brightness-value').textContent='—';
 $('media').hidden=!s.media;
 $('permissions').textContent=s.advanced?'Display, audio, timer and supported media.':'Display, audio and sleep timer. Advanced media disabled.';
 $('shortcut-note').textContent=s.shortcut_preconfigured?'Confirm Add Shortcut. The panel URL is already configured. If direct import fails, use the download option.':'Confirm Add Shortcut and enter the panel URL once. If direct import fails, use the download option.';
 $('cancel-timer').disabled=!s.timer||!s.timer.owned;
 document.querySelectorAll('[data-minutes]').forEach(x=>x.disabled=!!s.timer&&!s.timer.owned);
 updateCountdown();
}
function updateCountdown(){
 if(!state||!state.timer){$('timer-state').textContent='Off';return}
 const left=Math.max(0,state.timer.due-Math.floor(Date.now()/1000));
 $('timer-state').textContent=(state.timer.owned?'':'Other device · ')+Math.floor(left/60)+':'+String(left%60).padStart(2,'0');
}
async function refresh(){
 if(busy||document.hidden)return;
 try{render(await request('state'))}
 catch(e){if(e.status===401){showPair();return}if(state){setOnline(false)}else{$('loading').hidden=false;$('loading').textContent='Computer unavailable. Reconnecting…';$('pairing').hidden=true}notice(e.message||'Computer not reachable')}
}
async function perform(action,extra={}){
 if(busy||!state)return;busy=true;
 try{
  await request('action',{action,...extra});
  notice(action==='display.off'?'Display sleep requested':action==='scene.goodnight'?'Good night. Computer stays on.':'Done');
 }catch(e){if(e.status===401){showPair()}notice(e.message||'Request failed')}
 finally{busy=false;await refresh()}
}
async function pair(code){
 if(!/^[a-f0-9]{64}$/.test(code)){notice('Invalid pairing code');return}
 if(busy)return;busy=true;
 try{await request('pair',{code,name:'Phone'});$('paircode').value='';$('pairing').hidden=true}
 catch(e){showPair();notice(e.message||'Pairing failed')}
 finally{busy=false;await refresh()}
}
$('pair').onclick=()=>pair($('paircode').value.trim());
$('options').onclick=()=>{if(!state){notice('Pair your phone first');return}$('settings').hidden=!$('settings').hidden;$('options').setAttribute('aria-expanded',String(!$('settings').hidden));if(!$('settings').hidden)$('settings').scrollIntoView({block:'nearest',behavior:'smooth'})};
$('refresh').onclick=refresh;
$('panel-url').value=location.origin+'/remote/';
$('shortcut').href='shortcuts://import-shortcut/?name=DozeDesk&url='+encodeURIComponent(location.origin+'/remote/shortcut');
$('copy-url').onclick=async()=>{try{if(navigator.clipboard&&window.isSecureContext)await navigator.clipboard.writeText($('panel-url').value);else{$('panel-url').select();if(!document.execCommand('copy'))throw Error()}notice('URL copied')}catch{notice('Select and copy the URL manually')}};
document.querySelectorAll('[data-action]').forEach(b=>b.onclick=()=>perform(b.dataset.action));
document.querySelectorAll('[data-minutes]').forEach(b=>b.onclick=()=>perform('timer.set',{value:Number(b.dataset.minutes)}));
$('cancel-timer').onclick=()=>perform('timer.cancel');
$('mute').onclick=()=>{if(state?.audio)perform('audio.mute',{enabled:!state.audio.muted})};
$('dim').onclick=()=>perform('display.brightness',{value:15});
for(const [id,action] of [['volume','audio.volume'],['brightness','display.brightness']]){
 const el=$(id);el.oninput=()=>$(id+'-value').textContent=el.value+'%';
 el.onchange=()=>{const value=Number(el.value);el.blur();perform(action,{value})};
}
function schedule(){clearInterval(poll);if(!document.hidden){poll=setInterval(refresh,15000);refresh()}}
document.addEventListener('visibilitychange',schedule);
setInterval(()=>{if(!document.hidden)updateCountdown()},1000);
const code=location.hash.slice(1);
if(code){history.replaceState(null,'',location.pathname);pair(code)}else refresh();
poll=setInterval(refresh,15000);
