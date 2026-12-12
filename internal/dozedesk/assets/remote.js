"use strict";
const $=id=>document.getElementById(id);
let state=null,online=false,busy=false,poll=null,noticeTimer=null,refreshing=null,revision=0;
const dialog=$('settings');
const actionButtons=()=>document.querySelectorAll('#controls button[data-action],#controls button[data-minutes]');
const dragging=new Set();
function notice(text){$('notice').textContent=text;$('notice').hidden=false;clearTimeout(noticeTimer);noticeTimer=setTimeout(()=>$('notice').hidden=true,5000)}
async function request(path,data){
 const controller=new AbortController(),timeout=setTimeout(()=>controller.abort(),10000);
 try{
  const options={cache:'no-store',credentials:'same-origin',signal:controller.signal};
  if(data!==undefined)Object.assign(options,{method:'POST',headers:{'Content-Type':'application/json','X-DozeDesk':'1'},body:JSON.stringify(data)});
  const r=await fetch('/remote/api/'+path,options);
  let json;try{json=await r.json()}catch{throw new Error('Invalid response from computer')}
  if(!r.ok||!json.ok){const e=new Error(json.error||'Some actions could not be completed');e.status=r.status;e.result=json;throw e}
  return json;
 }finally{clearTimeout(timeout)}
}
function closeSettings(){if(dialog.open)dialog.close();$('options').setAttribute('aria-expanded','false')}
function showPair(){revision++;state=null;online=false;closeSettings();$('loading').hidden=true;$('controls').hidden=true;$('pairing').hidden=false;$('options').disabled=true}
function setOnline(value){online=value;$('connection-dot').classList.toggle('online',value);$('connection').textContent=value?(state.mode==='tailscale'?'Tailscale':'Local Wi-Fi'):'Disconnected';syncControls()}
function syncControls(){
 const blocked=busy||!online||!state;
 $('controls').setAttribute('aria-busy',String(busy));
 actionButtons().forEach(x=>{x.disabled=blocked||(x.hasAttribute('data-minutes')&&!!state?.timer&&!state.timer.owned)||(x.classList.contains('view-mode')&&typeof state?.brightness!=='number')});
 $('volume').disabled=blocked||!state?.audio||!state.volume_writable;
 $('mute').disabled=blocked||!state?.audio;
 $('brightness').disabled=blocked||typeof state?.brightness!=='number';
 $('dim').disabled=$('brightness').disabled;
 $('cancel-timer').disabled=blocked||!state?.timer||!state.timer.owned;
 $('pair').disabled=busy;
}
function render(s){
 state=s;$('loading').hidden=true;$('pairing').hidden=true;$('controls').hidden=false;$('options').disabled=false;
 $('host').textContent=s.host||'Computer';setOnline(true);
 const audio=s.audio;
 $('muted-status').hidden=!audio?.muted;
 if(audio){if(!dragging.has('volume')){$('volume').value=audio.volume;$('volume-value').textContent=audio.volume+'%'}$('mute').textContent=audio.muted?'Unmute':'Mute';$('mute').setAttribute('aria-pressed',String(audio.muted));$('audio-note').hidden=s.volume_writable;if(!s.volume_writable)$('audio-note').textContent='Absolute volume not supported.'}
 else{$('volume-value').textContent='—';$('audio-note').hidden=false;$('audio-note').textContent='Volume unavailable on this output.'}
 const hasBrightness=typeof s.brightness==='number';
 $('brightness-card').classList.toggle('unavailable',!hasBrightness);$('scene-note').textContent=hasBrightness?'Night movie caps volume at 25%; playback and mute stay unchanged.':'Viewing modes need an available display. Wake it or check the connection.';
 $('brightness').min=s.brightness_mode==='software'?'15':'5';
 $('brightness-note').hidden=false;
 $('brightness-note').textContent=hasBrightness?(s.brightness_mode==='software'?'Software dimming · 100% restores original image':'Hardware backlight · DDC/CI'):'Display asleep or unsupported';
 if(hasBrightness){if(!dragging.has('brightness')){$('brightness').value=s.brightness;$('brightness-value').textContent=s.brightness+'%'}}else $('brightness-value').textContent='Unavailable';
 $('media').hidden=!s.media;
 $('permissions').textContent=s.advanced?'Display, audio, timer and supported media.':'Display, audio and sleep timer. Advanced media disabled.';
 $('shortcut-note').textContent=s.shortcut_preconfigured?'The signed file already contains your panel URL.':'The generic signed file may ask for the panel URL once; copy it below.';
 const share=$('icloud-shortcut');
 const validShare=typeof s.icloud_share_url==='string'&&/^https:\/\/www\.icloud\.com\/shortcuts\/[a-fA-F0-9]{32}$/.test(s.icloud_share_url);
 share.hidden=!validShare;if(validShare)share.href=s.icloud_share_url;else share.removeAttribute('href');
 $('app-version').textContent=s.version||'—';
 updateCountdown();syncControls();
}
function updateCountdown(){
 if(!state||!state.timer){$('timer-state').textContent='Off';return}
 const left=Math.max(0,state.timer.due-Math.floor(Date.now()/1000));
 $('timer-state').textContent=(state.timer.owned?'':'Other device · ')+Math.floor(left/60)+':'+String(left%60).padStart(2,'0');
}
async function refresh(){
 if(busy||document.hidden)return;
 if(refreshing)return refreshing;
 const r=revision;
 refreshing=(async()=>{
  try{const s=await request('state');if(r===revision&&!busy)render(s)}
  catch(e){if(r!==revision||busy)return;if(e.status===401){showPair();return}
   if(state){setOnline(false)}else{$('loading').hidden=false;$('loading').textContent='Computer unavailable. Reconnecting…';$('pairing').hidden=true}
   notice(e.name==='AbortError'?'Computer did not respond':e.message||'Computer not reachable')
  }
 })();
 try{await refreshing}finally{refreshing=null}
}
async function perform(action,extra={}){
 if(busy||!state||!online)return;
 busy=true;revision++;syncControls();
 try{
  await request('action',{action,...extra});
  notice(action==='display.off'?'Display sleep requested':action==='scene.goodnight'?'Good night · display sleep requested':action.startsWith('scene.')?'Viewing mode applied · screen stays on':'Done');
 }catch(e){if(e.status===401){showPair()}notice(e.result?.brightness ? 'Brightness: '+e.result.brightness+' · Audio: '+e.result.audio : e.message||'Request failed')}
 finally{busy=false;syncControls();if(refreshing)await refreshing;await refresh()}
}
async function pair(code){
 if(!/^[a-f0-9]{64}$/.test(code)){notice('Invalid pairing code');return}
 if(busy)return;busy=true;revision++;syncControls();
 try{await request('pair',{code,name:'Phone'});$('paircode').value='';$('pairing').hidden=true}
 catch(e){showPair();notice(e.message||'Pairing failed')}
 finally{busy=false;syncControls();if(refreshing)await refreshing;await refresh()}
}
$('pair').onclick=()=>pair($('paircode').value.trim());
$('paircode').addEventListener('keydown',e=>{if(e.key==='Enter')pair($('paircode').value.trim())});
$('options').disabled=true;
$('options').onclick=()=>{if(!state)return;if(dialog.open){closeSettings();return}dialog.showModal();$('options').setAttribute('aria-expanded','true');$('close-settings').focus()};
$('close-settings').onclick=closeSettings;
dialog.addEventListener('close',()=>{$('options').setAttribute('aria-expanded','false');if(!$('options').disabled)$('options').focus()});
dialog.addEventListener('click',e=>{if(e.target===dialog){const b=dialog.getBoundingClientRect();if(e.clientX<b.left||e.clientX>b.right||e.clientY<b.top||e.clientY>b.bottom)closeSettings()}});
$('refresh').onclick=refresh;
$('panel-url').value=location.origin+'/remote/';
$('copy-url').onclick=async()=>{try{if(navigator.clipboard&&window.isSecureContext)await navigator.clipboard.writeText($('panel-url').value);else{$('panel-url').select();if(!document.execCommand('copy'))throw Error()}$('copy-status').textContent='URL copied'}catch{$('copy-status').textContent='Select and copy the URL manually'}};
document.querySelectorAll('[data-action]').forEach(b=>b.onclick=()=>perform(b.dataset.action));
document.querySelectorAll('[data-minutes]').forEach(b=>b.onclick=()=>perform('timer.set',{value:Number(b.dataset.minutes)}));
$('cancel-timer').onclick=()=>perform('timer.cancel');
$('mute').onclick=()=>{if(state?.audio)perform('audio.mute',{enabled:!state.audio.muted})};
$('dim').onclick=()=>perform('display.brightness',{value:15});
for(const [id,action] of [['volume','audio.volume'],['brightness','display.brightness']]){
 const el=$(id);el.onpointerdown=()=>dragging.add(id);el.onpointercancel=()=>{dragging.delete(id);if(state&&online)render(state)};el.onpointerup=()=>dragging.delete(id);
 el.oninput=()=>{dragging.add(id);$(id+'-value').textContent=el.value+'%'};
 el.onchange=()=>{const value=Number(el.value);dragging.delete(id);perform(action,{value})};
 el.onblur=()=>dragging.delete(id);
}
function schedule(){clearInterval(poll);if(!document.hidden){poll=setInterval(refresh,15000);refresh()}}
document.addEventListener('visibilitychange',schedule);
window.addEventListener('pageshow',()=>{if(!document.hidden)refresh()});
setInterval(()=>{if(!document.hidden)updateCountdown()},1000);
const code=location.hash.slice(1);
if(code){history.replaceState(null,'',location.pathname);pair(code)}else refresh();
if(!document.hidden)poll=setInterval(refresh,15000);
