"use strict";
// Browser-only localization. Load exactly one embedded catalog; no remote
// translation, server language state, or extra runtime dependency.
const I18n=(()=>{
 const languages={'en':'English','zh-Hans':'简体中文','zh-Hant':'繁體中文','cs':'Čeština','de':'Deutsch','es':'Español','fr':'Français','pt':'Português','it':'Italiano','ru':'Русский','ja':'日本語','ko':'한국어','ar':'العربية','hi':'हिन्दी','pl':'Polski','tr':'Türkçe'};
 const storageKey='dozedesk.language.v1';
 let dictionary=Object.create(null),locale='en',generation=0,original=[],attrs=[];
 const supported=x=>Object.hasOwn(languages,x);
 function match(tag){
  const n=String(tag||'').toLowerCase().replaceAll('_','-');
  if(n==='zh'||n.startsWith('zh-'))return /(^|-)hant(-|$)|-(tw|hk|mo)(-|$)/.test(n)?'zh-Hant':'zh-Hans';
  const base=n.split('-')[0];return supported(base)?base:null;
 }
 function detect(tags=navigator.languages||[navigator.language]){
  for(const x of tags){const l=match(x);if(l)return l}
  return 'en';
 }
 function preference(){try{const x=localStorage.getItem(storageKey);return supported(x)?x:'auto'}catch{return 'auto'}}
 function text(key,params={}){return (Object.hasOwn(dictionary,key)?dictionary[key]:key).replace(/\{(\w+)\}/g,(m,k)=>Object.hasOwn(params,k)?String(params[k]):m)}
 function capture(){
  // Only initial static DOM text and accessibility labels, never device names,
  // URLs, server data or credentials. Preserve markup, focus and listeners.
  const walker=document.createTreeWalker(document.body,NodeFilter.SHOW_TEXT);
  while(walker.nextNode()){
   const node=walker.currentNode, raw=node.nodeValue, key=raw.trim();
   if(key&&!node.parentElement.closest('script,style,code,select#language'))original.push([node,key,raw]);
  }
  for(const el of document.querySelectorAll('[aria-label],[placeholder]')){
   for(const name of ['aria-label','placeholder'])if(el.hasAttribute(name))attrs.push([el,name,el.getAttribute(name)]);
  }
 }
 function apply(){
  document.documentElement.lang=locale;document.documentElement.dir=locale==='ar'?'rtl':'ltr';
  for(const [node,key,raw] of original)if(node.isConnected)node.nodeValue=raw.replace(key,text(key));
  for(const [el,name,key] of attrs)if(el.isConnected)el.setAttribute(name,text(key));
  const select=document.getElementById('language');
  select.options[0].textContent=text('Auto')+' · '+languages[detect()];
  select.setAttribute('aria-label',text('Language'));
  document.title='DozeDesk · '+text(document.body.dataset.page==='pair'?'Private pairing':'Your bedside remote');
  for(const b of document.querySelectorAll('[data-minutes]'))b.textContent=text('{n} min',{n:b.dataset.minutes});
 }
 async function load(choice,callback){
  const wanted=choice==='auto'?detect():choice;
  const n=++generation;let next=Object.create(null),resolved=wanted;
  if(wanted!=='en'){
   try{
    const controller=new AbortController();const timeout=setTimeout(()=>controller.abort(),3000);
    let r;try{r=await fetch('/locales/'+wanted+'.json',{cache:'force-cache',credentials:'omit',signal:controller.signal});if(!r.ok)throw Error('catalog unavailable');next=await r.json()}finally{clearTimeout(timeout)}

   }catch{resolved='en'}
  }
  if(n!==generation)return;
  dictionary=next;locale=resolved;apply();callback?.();
 }
 async function init(callback){
  const select=document.getElementById('language');
  for(const [code,name] of Object.entries(languages)){
   const option=document.createElement('option');option.value=code;option.textContent=name;option.lang=code;select.append(option)
  }
  select.value=preference();capture();
  select.addEventListener('change',()=>{
   try{localStorage.setItem(storageKey,select.value)}catch{}
   load(select.value,callback);
  });
  await load(select.value,callback);
 }
 return {init,text,detect,match,get locale(){return locale},has:key=>Object.hasOwn(dictionary,key)};
})();
const t=(key,params)=>I18n.text(key,params);
function localizedError(e,fallback){
 if(e?.status===429)return t('Please retry');
 if(e?.message&&I18n.has(e.message))return t(e.message);
 if(e?.status===409)return t('Unavailable');
 if(e?.name==='AbortError')return t('Computer did not respond');
 if(e?.message&&I18n.has(e.message))return t(e.message);
 if(I18n.locale==='en'&&e?.message)return e.message;
 return t(fallback);
}
