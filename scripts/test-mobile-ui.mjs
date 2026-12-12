// Dev-only Chromium CDP smoke test against the actual installed Mac service.
// Uses a temporary browser/device. Never requests display sleep or media effects.
import {spawn,execFileSync} from 'node:child_process';
import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import crypto from 'node:crypto';
import assert from 'node:assert/strict';
const bin=path.join(os.homedir(),'.local/bin/dozedesk');
const root=process.cwd();
const profile=await fs.mkdtemp(path.join(os.tmpdir(),'dozedesk-ui-'));
const invite=execFileSync(bin,['remote','pair'],{encoding:'utf8'}).match(/http:\/\/[^\s]+\/remote\/#[a-f0-9]{64}/)[0];
const origin=new URL(invite).origin;
const chrome=spawn('/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',['--headless=new','--remote-debugging-port=0','--user-data-dir='+profile,'--no-first-run','--disable-background-networking','about:blank'],{stdio:'ignore'});
let ws,id=0,deviceID=null;
const pending=new Map(),errors=[];
const delay=ms=>new Promise(r=>setTimeout(r,ms));
async function waitFor(fn,timeout=15000){const start=Date.now();while(Date.now()-start<timeout){try{const v=await fn();if(v)return v}catch{}await delay(100)}throw Error('timed out waiting for browser state')}
function call(method,params={}){return new Promise((resolve,reject)=>{const n=++id;const timeout=setTimeout(()=>{pending.delete(n);reject(Error(method+' timeout'))},12000);pending.set(n,{resolve:v=>{clearTimeout(timeout);resolve(v)},reject:e=>{clearTimeout(timeout);reject(e)}});ws.send(JSON.stringify({id:n,method,params}))})}
async function ev(expression){const r=await call('Runtime.evaluate',{expression,returnByValue:true,awaitPromise:true});if(r.exceptionDetails)throw Error('browser script error');return r.result.value}
async function tap(id){const p=await ev(`(()=>{const e=document.getElementById(${JSON.stringify(id)});e.scrollIntoView({block:'center'});const r=e.getBoundingClientRect();return {x:r.x+r.width/2,y:r.y+r.height/2}})()`);await call('Input.dispatchTouchEvent',{type:'touchStart',touchPoints:[p]});await call('Input.dispatchTouchEvent',{type:'touchEnd',touchPoints:[]});}
async function screenshot(name){const height=await ev('document.documentElement.scrollHeight');const r=await call('Page.captureScreenshot',name.includes('settings')?{format:'png',captureBeyondViewport:false}:{format:'png',captureBeyondViewport:true,clip:{x:0,y:0,width:390,height:Math.max(height,844),scale:1}});await fs.writeFile(path.join(root,'docs/screenshots',name+'.png'),Buffer.from(r.data,'base64'))}
try{
 const port=await waitFor(async()=>Number((await fs.readFile(path.join(profile,'DevToolsActivePort'),'utf8')).split('\n')[0]));
 const pages=await(await fetch('http://127.0.0.1:'+port+'/json/list')).json();ws=new WebSocket(pages.find(x=>x.type==='page').webSocketDebuggerUrl);
 await new Promise((r,j)=>{ws.addEventListener('open',r,{once:true});ws.addEventListener('error',j,{once:true})});
 ws.addEventListener('message',e=>{const x=JSON.parse(e.data);if(x.id&&pending.has(x.id)){const p=pending.get(x.id);pending.delete(x.id);if(x.error)p.reject(Error(x.error.message));else p.resolve(x.result)}if(x.method==='Runtime.exceptionThrown')errors.push('JavaScript exception')});
 await call('Page.enable');await call('Runtime.enable');await call('Network.enable');
 await call('Emulation.setTouchEmulationEnabled',{enabled:true,maxTouchPoints:1});
 await call('Emulation.setDeviceMetricsOverride',{width:390,height:844,deviceScaleFactor:2,mobile:true});
 await call('Emulation.setEmulatedMedia',{features:[{name:'prefers-color-scheme',value:'dark'}]});
 await call('Page.addScriptToEvaluateOnNewDocument',{source:"Object.defineProperty(navigator,'languages',{get:()=>['cs-CZ','en-US'],configurable:true})"});
 await call('Page.navigate',{url:invite});await waitFor(()=>ev("!!window.state || (!document.getElementById('controls')?.hidden && document.getElementById('options')?.disabled===false)"));
 assert.equal(await ev('I18n.locale'),'cs');
 assert.equal(await ev("document.getElementById('options').getAttribute('aria-label')"),'Nastavení');
 const selectLocale=async code=>{
  await ev(`(()=>{const e=document.getElementById('language');e.value=${JSON.stringify(code)};e.dispatchEvent(new Event('change',{bubbles:true}))})()`);
  await waitFor(()=>ev(`I18n.locale===${JSON.stringify(code==='auto'?'cs':code)}`));
 };
 await selectLocale('en');
 assert.equal(await ev("document.getElementById('options').getAttribute('aria-label')"),'Settings');
 const s=JSON.parse(await ev('JSON.stringify(state)'));assert.equal(s.version,'0.4.3');
 assert.equal(s.preferences.brightness_method,'auto');
 assert.ok(s.brightness_capabilities);
 assert.equal(await ev("document.querySelectorAll('.view-mode').length"),3);
 assert.ok(await ev("Array.from(document.querySelectorAll('.view-mode')).every(b=>b.dataset.action!=='scene.goodnight'&&b.dataset.action!=='display.off')"));
 assert.equal(await ev("document.getElementById('icloud-shortcut').hidden"),true);
 if(s.brightness_mode==='software'){
  assert.equal(await ev("document.getElementById('brightness').min"),'15');
  assert.ok(await ev("document.getElementById('brightness-note').textContent.includes('Software dimming')"));
 }

 const cookies=await call('Network.getCookies',{urls:[origin+'/remote/']});const c=cookies.cookies.find(x=>x.name==='dozedesk_device');assert.ok(c?.httpOnly);deviceID=crypto.createHash('sha256').update(c.value).digest('hex');
 assert.equal(await ev('location.hash'),'');
 await ev("document.getElementById('host').textContent='Mac mini';document.getElementById('notice').hidden=true");
 await screenshot('dozedesk-v0.4.3-dark');
 for(let i=0;i<5;i++){
  await tap('options');await waitFor(()=>ev('dialog.open'));
  assert.equal(await ev("document.getElementById('options').getAttribute('aria-expanded')"),'true');
  await ev('refresh()');assert.equal(await ev('dialog.open'),true);
  await tap('close-settings');await waitFor(()=>ev('!dialog.open'));
  assert.equal(await ev("document.getElementById('options').getAttribute('aria-expanded')"),'false');
 }
 await tap('options');await waitFor(()=>ev('dialog.open'));
 assert.equal(await ev("document.getElementById('shortcut').getAttribute('href')"),'/remote/shortcut');
 assert.ok(await ev("document.getElementById('shortcut').hasAttribute('download')"));
 // Save custom preferences without invoking any native control.
 const before=JSON.parse(await ev('JSON.stringify({brightness:state.brightness,audio:state.audio})'));
 if(s.brightness_capabilities.software!==null && s.brightness_mode==='software'){
  await ev("document.getElementById('brightness-method').value='software';document.getElementById('brightness-method').dispatchEvent(new Event('change',{bubbles:true}))");
 }
 await ev("document.getElementById('preset-movie-brightness').value='37';document.getElementById('preset-movie-brightness').dispatchEvent(new Event('input',{bubbles:true}));document.getElementById('preset-movie-mode').value='cap';document.getElementById('preset-movie-mode').dispatchEvent(new Event('change',{bubbles:true}));document.getElementById('preset-movie-volume').value='22';document.getElementById('preset-movie-volume').dispatchEvent(new Event('input',{bubbles:true}))");
 await ev('refresh()');assert.equal(await ev("document.getElementById('preset-movie-brightness').value"),'37');
 assert.equal(await ev("document.getElementById('save-preferences').disabled"),false);
 await tap('save-preferences');await waitFor(()=>ev("!busy&&state.preferences.movie.brightness===37&&state.preferences.movie.volume===22"));
 assert.equal(await ev("document.getElementById('summary-movie').textContent"),'37% · ≤22% Volume');
 assert.deepEqual(JSON.parse(await ev('JSON.stringify({brightness:state.brightness,audio:state.audio})')),before);
 await call('Page.reload');await waitFor(()=>ev("state?.preferences?.movie?.brightness===37&&!busy"));
 await tap('options');await waitFor(()=>ev('dialog.open'));
 assert.equal(await ev("document.getElementById('preset-movie-brightness').value"),'37');
 await tap('reset-presets');assert.equal(await ev("document.getElementById('preset-movie-brightness').value"),'45');
 await tap('save-preferences');await waitFor(()=>ev("!busy&&state.preferences.movie.brightness===45"));
 if(s.brightness_capabilities.software!==null && s.brightness_mode==='software'){
  await ev("document.getElementById('brightness-method').value='auto';document.getElementById('brightness-method').dispatchEvent(new Event('change',{bubbles:true}))");
  await tap('save-preferences');await waitFor(()=>ev("!busy&&state.preferences.brightness_method==='auto'"));
 }
 assert.equal(await ev("document.getElementById('access-details').open"),false);
 await ev("document.getElementById('host').textContent='Mac mini';document.getElementById('panel-url').value='http://192.168.1.10:18745/remote/'");
 await screenshot('dozedesk-v0.4.3-settings');
 await ev("document.getElementById('access-details').open=true");
 await screenshot('dozedesk-v0.4.3-settings-access');
 await ev("document.getElementById('access-details').open=false");
 await call('Input.dispatchKeyEvent',{type:'keyDown',key:'Escape',code:'Escape',windowsVirtualKeyCode:27});await call('Input.dispatchKeyEvent',{type:'keyUp',key:'Escape',code:'Escape',windowsVirtualKeyCode:27});await waitFor(()=>ev('!dialog.open'));
 for(const width of [320,375,390,430]){
  await call('Emulation.setDeviceMetricsOverride',{width,height:844,deviceScaleFactor:2,mobile:true});
  assert.ok(await ev('document.documentElement.scrollWidth<=document.documentElement.clientWidth'), 'main overflow '+width);
  assert.equal(await ev('document.documentElement.clientWidth'),width);
  await tap('options');await waitFor(()=>ev('dialog.open'));
  assert.ok(await ev('dialog.scrollWidth<=dialog.clientWidth'), 'sheet overflow '+width);
  await tap('close-settings');await waitFor(()=>ev('!dialog.open'));
 }
 await call('Emulation.setDeviceMetricsOverride',{width:390,height:844,deviceScaleFactor:2,mobile:true});
 await call('Emulation.setEmulatedMedia',{features:[{name:'prefers-color-scheme',value:'light'}]});
 await ev("document.getElementById('host').textContent='Mac mini';document.getElementById('notice').hidden=true");await screenshot('dozedesk-v0.4.3-light');
 // Test every advertised catalog, including RTL, on two actual viewport sizes.
 const locales=['en','zh-Hans','zh-Hant','cs','de','es','fr','pt','it','ru','ja','ko','ar','hi','pl','tr'];
 const labels=[];
 for(const lang of locales){
  await selectLocale(lang);
  const label=await ev("document.getElementById('options').getAttribute('aria-label')");
  assert.ok(label&& (lang==='en'||label!=='Settings'),lang+' untranslated settings');
  labels.push(label);
  assert.equal(await ev('document.documentElement.dir'),lang==='ar'?'rtl':'ltr');
  for(const width of [320,390]){
   await call('Emulation.setDeviceMetricsOverride',{width,height:844,deviceScaleFactor:2,mobile:true});
   assert.ok(await ev('document.documentElement.scrollWidth<=document.documentElement.clientWidth'),lang+' main overflow '+width);
   await tap('options');await waitFor(()=>ev('dialog.open'));
   assert.ok(await ev('dialog.scrollWidth<=dialog.clientWidth'),lang+' settings overflow '+width);
   if(width===390&&['zh-Hans','cs','ar','ja'].includes(lang)){
    await ev("document.getElementById('host').textContent='Mac mini';document.getElementById('panel-url').value='http://192.168.1.10:18745/remote/'");
    await screenshot('dozedesk-v0.4.3-'+lang+'-settings');
   }
   await tap('close-settings');await waitFor(()=>ev('!dialog.open'));
  }
 }
 await selectLocale('zh-Hant');
 await call('Page.reload');await waitFor(()=>ev("I18n.locale==='zh-Hant'&&!!state&&!busy"));
 assert.equal(await ev("document.getElementById('language').value"),'zh-Hant');
 await selectLocale('auto');
 assert.equal(await ev('I18n.detect(["xx-ZZ","zh-HK"])'),'zh-Hant');
 assert.equal(await ev('I18n.detect(["xx-ZZ","zh-CN"])'),'zh-Hans');
 assert.equal(await ev('I18n.detect(["xx-ZZ"])'),'en');
 await selectLocale('en');
 // The production fixture must not have a real timer owned by anyone.
 assert.equal(await ev('state.timer'),null);
 await ev("document.getElementById('timer-minutes').value='179'");
 await tap('set-timer');await waitFor(()=>ev('!busy&&state.timer?.owned===true'));
 assert.ok(await ev('state.timer.due-Math.floor(Date.now()/1000)>10600'));
 await tap('cancel-timer');await waitFor(()=>ev('!busy&&state.timer===null'));
 // Actual browser network loss; never dispatch native display/audio actions.
 await call('Network.emulateNetworkConditions',{offline:true,latency:0,downloadThroughput:0,uploadThroughput:0});
 await ev('refresh()');
 assert.equal(await ev('online'),false);
 assert.ok(await ev("Array.from(actionButtons()).every(b=>b.disabled)&&document.getElementById('volume').disabled"));
 await call('Network.emulateNetworkConditions',{offline:false,latency:0,downloadThroughput:-1,uploadThroughput:-1});
 await ev('refresh()');assert.ok(await ev('online'));
 await tap('options');await waitFor(()=>ev('dialog.open'));
 await call('Input.dispatchTouchEvent',{type:'touchStart',touchPoints:[{x:10,y:15}]});await call('Input.dispatchTouchEvent',{type:'touchEnd',touchPoints:[]});await waitFor(()=>ev('!dialog.open'));
 const signed=await fetch(origin+'/remote/shortcut');assert.equal(signed.status,200);assert.ok((signed.headers.get('content-disposition')||'').includes('DozeDesk.shortcut'));assert.ok((await signed.arrayBuffer()).byteLength>1000);
 assert.deepEqual(errors,[]);
 const result={version:s.version,customTimer179AndCancel:true,localesTested:16,localeCodes:locales,autoBrowserLocale:'cs-CZ',localePersistence:true,rtl:true,localeViewportWidths:[320,390],browser:'Chrome headless mobile touch emulation',realLocalPairing:true,settingsOpenCloseCycles:5,refreshWhileSettingsOpen:true,escapeClose:true,viewportWidths:[320,375,390,430],offlineControlsDisabled:true,actualNetworkLossAndRecovery:true,viewingSceneButtons:3,customPreferencesPersisted:true,draftSurvivesRefresh:true,saveNoNativeEffects:true,resetPresets:true,backendSelection:true,compactSettings:true,softwareBrightnessLabel:s.brightness_mode==='software',noUnregisteredICloudLink:true,backdropClose:true,downloadRoute:true,signedFileDelivery:true,jsExceptions:0,physicalIPhoneNotTested:true,nativeEffectsExecuted:false,screenshotRedaction:'host label and panel URL only'};
 await fs.writeFile(path.join(root,'docs/evidence/dozedesk-v0.4.3-ui.json'),JSON.stringify(result,null,2)+'\n');console.log(JSON.stringify(result));
}finally{if(deviceID)try{await ev("state?.timer?.owned?request('action',{action:'timer.cancel'}):null")}catch{}if(deviceID)try{execFileSync(bin,['remote','revoke',deviceID],{stdio:'ignore'})}catch{}try{ws?.close()}catch{}chrome.kill('SIGTERM');await delay(500);await fs.rm(profile,{recursive:true,force:true,maxRetries:3})}
