"use strict";
const $=id=>document.getElementById(id);
let state=null,online=false,busy=false,poll=null,noticeTimer=null,refreshing=null,revision=0;
const dialog=$('settings');
const actionButtons=()=>document.querySelectorAll('#controls button[data-action],#controls button[data-minutes]');
const dragging=new Set();
const presetKeys=['normal','movie','nightmovie'];
const presetNames={normal:'Normal',movie:'Movie',nightmovie:'Night movie'};
const defaults={normal:{brightness:100,volume_mode:'keep',volume:100},movie:{brightness:45,volume_mode:'keep',volume:50},nightmovie:{brightness:20,volume_mode:'cap',volume:25}};
let preferencesDirty=false;
const clone=x=>JSON.parse(JSON.stringify(x));
for(const key of presetKeys){
 const row=document.createElement('div');row.className='preset-edit-row';
 row.innerHTML='<span class="preset-name">'+presetNames[key]+'</span><label class="sr-only" for="preset-'+key+'-brightness">'+presetNames[key]+' brightness percent</label><div class="percent-field"><input type="number" inputmode="numeric" id="preset-'+key+'-brightness" min="15" max="100" step="1" required><span>%</span></div><label class="sr-only" for="preset-'+key+'-mode">'+presetNames[key]+' volume policy</label><select id="preset-'+key+'-mode"><option value="keep">Keep</option><option value="cap">Limit</option><option value="set">Set</option></select><label class="sr-only" for="preset-'+key+'-volume">'+presetNames[key]+' volume percent</label><div class="percent-field"><input type="number" inputmode="numeric" id="preset-'+key+'-volume" min="0" max="100" step="1" required><span>%</span></div>';
 $('preset-editor').append(row);
}
function storedPrefs(){return state?.preferences||{brightness_method:'auto',...clone(defaults)}}
function loadDraft(p=storedPrefs()){
 $('brightness-method').value=p.brightness_method;
 for(const k of presetKeys){
  $('preset-'+k+'-brightness').value=p[k].brightness;
  $('preset-'+k+'-mode').value=p[k].volume_mode;
  $('preset-'+k+'-volume').value=p[k].volume;
 }
 preferencesDirty=false;updatePreferenceControls();
}
function draft(){
 const p={brightness_method:$('brightness-method').value};
 for(const k of presetKeys)p[k]={brightness:$('preset-'+k+'-brightness').valueAsNumber,volume_mode:$('preset-'+k+'-mode').value,volume:$('preset-'+k+'-volume').valueAsNumber};
 return p;
}
function updatePreferenceControls(){
 const caps=state?.brightness_capabilities||{};
 const selector=$('brightness-method');
 for(const opt of selector.options){
  if(opt.value==='auto'){opt.textContent=t('Auto');continue}
  const available=typeof caps[opt.value]==='number';
  opt.disabled=!available&&opt.value!==selector.value;
  opt.textContent=t(opt.value==='hardware'?'Hardware':'Software')+(available?'':' ('+t('Unavailable')+')');
 }
 const current=t(state?.brightness_mode==='hardware'?'Hardware':state?.brightness_mode==='software'?'Software':'Unavailable');
 $('method-note').textContent=t('Active')+': '+current+' · DDC: '+t(typeof caps.hardware==='number'?'Available':'Unavailable')+' · '+t('Software')+': '+t(typeof caps.software==='number'?'Available':'Unavailable')+(caps.software_active?' '+t('DozeDesk dimming is active.'):'');
 $('monitor-note').hidden=!caps.monitor_control&&!caps.conflict&&!caps.software_session;
 $('monitor-note').textContent=t(caps.conflict?'Another app changed the image. Next adjustment uses it as the baseline.':'Adjustments are not reapplied automatically.');
 if(caps.monitor_control&&!caps.conflict)$('monitor-note').textContent=t('MonitorControl detected.')+' '+$('monitor-note').textContent;
 if(caps.software_session)$('monitor-note').textContent+=' '+t('A passive worker prevents macOS from resetting other adjustments.');
 $('release-brightness').hidden=!caps.software_active;
 const blocked=busy||!online||!state;
 selector.disabled=blocked;
 for(const k of presetKeys){
  $('preset-'+k+'-brightness').disabled=blocked;
  $('preset-'+k+'-mode').disabled=blocked;
  $('preset-'+k+'-volume').disabled=blocked||$('preset-'+k+'-mode').value==='keep';
 }
 $('release-brightness').disabled=blocked;
 $('reset-presets').disabled=blocked;
 $('save-preferences').disabled=blocked||!preferencesDirty;
}
function showPresetSummaries(){
 const p=storedPrefs();
 for(const k of presetKeys){
  const v=p[k];$('summary-'+k).textContent=v.brightness+'%'+(v.volume_mode==='keep'?'':v.volume_mode==='cap'?' · ≤'+v.volume+'% '+t('Volume'):' · '+v.volume+'% '+t('Volume'));
 }
}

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
function setOnline(value){online=value;$('connection-dot').classList.toggle('online',value);$('connection').textContent=value?(state.mode==='tailscale'?'Tailscale':t('Local Wi-Fi')):t('Disconnected');syncControls()}
function syncControls(){
 const blocked=busy||!online||!state;
 const timerBlocked=blocked||!!state?.timer&&!state.timer.owned;
 $('timer-minutes').disabled=timerBlocked;$('set-timer').disabled=timerBlocked;
 $('controls').setAttribute('aria-busy',String(busy));
 actionButtons().forEach(x=>{x.disabled=blocked||(x.hasAttribute('data-minutes')&&!!state?.timer&&!state.timer.owned)||(x.classList.contains('view-mode')&&typeof state?.brightness!=='number')||(x.dataset.action?.startsWith('media.')&&!state?.media)});
 $('volume').disabled=blocked||!state?.audio||!state.volume_writable;
 $('mute').disabled=blocked||!state?.audio;
 $('brightness').disabled=blocked||typeof state?.brightness!=='number';
 $('dim').disabled=$('brightness').disabled;
 $('cancel-timer').disabled=blocked||!state?.timer||!state.timer.owned;
 $('pair').disabled=busy;
 updatePreferenceControls();
}
function render(s){
 state=s;$('loading').hidden=true;$('pairing').hidden=true;$('controls').hidden=false;$('options').disabled=false;
 $('host').textContent=s.host||t('Computer');setOnline(true);
 const audio=s.audio;
 $('muted-status').hidden=!audio?.muted;
 if(audio){if(!dragging.has('volume')){$('volume').value=audio.volume;$('volume-value').textContent=audio.volume+'%'}$('mute').textContent=t(audio.muted?'Unmute':'Mute');$('mute').setAttribute('aria-pressed',String(audio.muted));$('audio-note').hidden=s.volume_writable;if(!s.volume_writable)$('audio-note').textContent=t('Absolute volume not supported.')}
 else{$('volume-value').textContent='—';$('audio-note').hidden=false;$('audio-note').textContent=t('Volume unavailable on this output.')}
 const hasBrightness=typeof s.brightness==='number';
 $('brightness-card').classList.toggle('unavailable',!hasBrightness);$('scene-note').textContent=t(hasBrightness?'Tap to apply · customize in Settings':'Wake the display or choose another available method.');
 $('brightness').min=s.brightness_mode==='software'?'15':'5';
 $('brightness-note').hidden=false;
 $('brightness-note').textContent=t(hasBrightness?(s.brightness_mode==='software'?(s.brightness_capabilities?.conflict?'Software · external image is the new baseline':'Software dimming · 100% = current baseline'):'Hardware backlight · DDC/CI'):'Display asleep or unsupported');
 if(hasBrightness){if(!dragging.has('brightness')){$('brightness').value=s.brightness;$('brightness-value').textContent=s.brightness+'%'}}else $('brightness-value').textContent=t('Unavailable');
 $('media').hidden=!s.media;
 const player=s.player;
 const extra=$('player-extra');extra.hidden=player?.kind!=='mpv';
 for(const b of extra.querySelectorAll('button')){
  const a=b.dataset.action;b.hidden=a.startsWith('media.seek')?!player?.seekable:a==='media.audio'?!(player?.audio_tracks>1):!(player?.subtitle_tracks>0);
 }
 const playerState=$('player-state');
 playerState.hidden=player?.kind!=='mpv';
 if(player?.kind==='mpv'){
  const time=n=>typeof n==='number'?Math.floor(n/60)+':'+String(Math.floor(n%60)).padStart(2,'0'):'—';
  playerState.textContent='IINA / mpv · '+t(player.paused?'Paused':'Playing')+' · '+time(player.position)+' / '+time(player.duration);
 }
 $('permissions').textContent=t(s.advanced?'Display, audio, timer and supported media.':'Display, audio and sleep timer.');
 $('shortcut-note').textContent=t(s.shortcut_preconfigured?'The signed file already contains your panel URL.':'Generic shortcut: enter the panel URL once.');
 const share=$('icloud-shortcut');
 const validShare=typeof s.icloud_share_url==='string'&&/^https:\/\/www\.icloud\.com\/shortcuts\/[a-fA-F0-9]{32}$/.test(s.icloud_share_url);
 share.hidden=!validShare;if(validShare)share.href=s.icloud_share_url;else share.removeAttribute('href');
 $('app-version').textContent=s.version||'—';
 showPresetSummaries();if(dialog.open&&!preferencesDirty)loadDraft();updateCountdown();syncControls();
}
function updateCountdown(){
 if(!state||!state.timer){$('timer-state').textContent=t('Off');return}
 const left=Math.max(0,state.timer.due-Math.floor(Date.now()/1000));
 $('timer-state').textContent=(state.timer.owned?'':t('Other device')+' · ')+Math.floor(left/60)+':'+String(left%60).padStart(2,'0');
}
async function refresh(){
 if(busy||document.hidden)return;
 if(refreshing)return refreshing;
 const r=revision;
 refreshing=(async()=>{
  try{const s=await request('state');if(r===revision&&!busy)render(s)}
  catch(e){if(r!==revision||busy)return;if(e.status===401){showPair();return}
   if(state){setOnline(false)}else{$('loading').hidden=false;$('loading').textContent=t('Computer unavailable. Reconnecting…');$('pairing').hidden=true}
   notice(localizedError(e,'Computer did not respond'))
  }
 })();
 try{await refreshing}finally{refreshing=null}
}
async function perform(action,extra={}){
 if(busy||!state||!online)return;
 if(action.startsWith('media.')&&state.player?.kind)extra={...extra,player:state.player.kind};
 if(action==='display.brightness'||['scene.normal','scene.movie','scene.nightmovie'].includes(action))extra={...extra,method:state.brightness_mode};
 busy=true;revision++;syncControls();
 try{
  await request('action',{action,...extra});
 if(action==='display.release'&&dialog.open)$('preferences-status').textContent=t('DozeDesk dimming released');
  notice(t(action==='display.off'||action==='scene.goodnight'?'Display sleep requested':action.startsWith('scene.')?'Viewing mode applied · screen stays on':'Done'));
 }catch(e){if(e.status===401){showPair()}if(action==='display.release'&&dialog.open)$('preferences-status').textContent=localizedError(e,'Request failed');notice(e.result?.brightness?t('Brightness')+': '+t(({applied:'Done',failed:'Request failed',unavailable:'Unavailable','method changed':'Brightness method changed; refresh and try again'})[e.result.brightness]||'Request failed')+' · '+t('Volume')+': '+t(({unchanged:'Keep',limited:'Limit',set:'Set',failed:'Request failed',unavailable:'Unavailable'})[e.result.audio]||'Request failed'):localizedError(e,'Request failed'))}
 finally{busy=false;syncControls();if(refreshing)await refreshing;await refresh()}
}
async function pair(code){
 if(!/^[a-f0-9]{64}$/.test(code)){notice(t('Invalid pairing code'));return}
 if(busy)return;busy=true;revision++;syncControls();
 try{await request('pair',{code,name:'Phone'});$('paircode').value='';$('pairing').hidden=true}
 catch(e){showPair();notice(localizedError(e,'Pairing failed'))}
 finally{busy=false;syncControls();if(refreshing)await refreshing;await refresh()}
}
$('pair').onclick=()=>pair($('paircode').value.trim());
$('paircode').addEventListener('keydown',e=>{if(e.key==='Enter')pair($('paircode').value.trim())});
$('options').disabled=true;
$('options').onclick=()=>{if(!state)return;if(dialog.open){closeSettings();return}loadDraft();$('preferences-status').textContent=t('Settings saved on this device.');dialog.showModal();$('options').setAttribute('aria-expanded','true');$('close-settings').focus()};
$('close-settings').onclick=closeSettings;
dialog.addEventListener('close',()=>{preferencesDirty=false;$('options').setAttribute('aria-expanded','false');if(!$('options').disabled)$('options').focus()});
dialog.addEventListener('click',e=>{if(e.target===dialog){const b=dialog.getBoundingClientRect();if(e.clientX<b.left||e.clientX>b.right||e.clientY<b.top||e.clientY>b.bottom)closeSettings()}});
$('preferences-form').addEventListener('input',()=>{preferencesDirty=true;$('preferences-status').textContent=t('Unsaved changes');updatePreferenceControls()});
$('preferences-form').addEventListener('change',()=>{preferencesDirty=true;$('preferences-status').textContent=t('Unsaved changes');updatePreferenceControls()});
$('reset-presets').onclick=()=>{loadDraft({brightness_method:$('brightness-method').value,...clone(defaults)});preferencesDirty=true;$('preferences-status').textContent=t('Defaults ready to save');updatePreferenceControls()};
$('release-brightness').onclick=()=>perform('display.release');
$('preferences-form').onsubmit=async e=>{
 e.preventDefault();if(busy||!online||!state||!preferencesDirty)return;
 const p=draft();
 if(!presetKeys.every(k=>Number.isInteger(p[k].brightness)&&p[k].brightness>=15&&p[k].brightness<=100&&Number.isInteger(p[k].volume)&&p[k].volume>=0&&p[k].volume<=100)){$('preferences-status').textContent=t('Check brightness (15–100) and volume (0–100).');return}
 busy=true;revision++;syncControls();
 try{const r=await request('preferences',p);state.preferences=r.preferences;preferencesDirty=false;$('preferences-status').textContent=t('Saved · tap a preset to apply');showPresetSummaries()}
 catch(e){if(e.status===401)showPair();$('preferences-status').textContent=localizedError(e,'Could not save')}
 finally{busy=false;syncControls();if(refreshing)await refreshing;await refresh()}
};
$('refresh').onclick=refresh;
$('panel-url').value=location.origin+'/remote/';
$('copy-url').onclick=async()=>{try{if(navigator.clipboard&&window.isSecureContext)await navigator.clipboard.writeText($('panel-url').value);else{$('panel-url').select();if(!document.execCommand('copy'))throw Error()}$('copy-status').textContent=t('Copied')}catch{$('copy-status').textContent=t('Select and copy the URL manually')}};
document.querySelectorAll('[data-action]').forEach(b=>b.onclick=()=>perform(b.dataset.action));
document.querySelectorAll('[data-minutes]').forEach(b=>b.onclick=()=>perform('timer.set',{value:Number(b.dataset.minutes)}));
$('cancel-timer').onclick=()=>perform('timer.cancel');
$('custom-timer').onsubmit=e=>{e.preventDefault();const n=$('timer-minutes').valueAsNumber;if(Number.isInteger(n)&&n>=1&&n<=180)perform('timer.set',{value:n});else notice(t('Timer must be 1–180 minutes'))};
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
// Remove the invitation before any asynchronous asset request.
if(code)history.replaceState(null,'',location.pathname);
let started=false;
I18n.init(()=>{
 for(const k of presetKeys)for(const [field,label] of [['brightness','Brightness'],['mode','Volume'],['volume','Level']]){
  document.querySelector('label[for="preset-'+k+'-'+field+'"]').textContent=t(presetNames[k])+' · '+t(label);
 }
 if(started&&state){const wasOnline=online;render(state);if(!wasOnline)setOnline(false)}
}).then(()=>{
 started=true;
 if(code)pair(code);else refresh();
 if(!document.hidden)poll=setInterval(refresh,15000);
});
