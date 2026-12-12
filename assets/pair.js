document.querySelectorAll('button[data-copy]').forEach(button=>button.addEventListener('click',async()=>{
 const input=document.getElementById(button.dataset.copy);let ok=false;
 try{if(navigator.clipboard&&window.isSecureContext){await navigator.clipboard.writeText(input.value);ok=true;}}catch{}
 if(!ok){input.focus();input.select();input.setSelectionRange(0,input.value.length);try{ok=document.execCommand('copy');}catch{}}
 button.textContent=ok?'Copied':'Select & copy';setTimeout(()=>button.textContent='Copy',1800);
}));
