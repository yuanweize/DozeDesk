document.querySelectorAll('button[data-copy]').forEach(button=>button.addEventListener('click',async()=>{
 const input=document.getElementById(button.dataset.copy);let ok=false;
 try{if(navigator.clipboard&&window.isSecureContext){await navigator.clipboard.writeText(input.value);ok=true;}}catch{}
 if(!ok){input.focus();input.select();input.setSelectionRange(0,input.value.length);try{ok=document.execCommand('copy');}catch{}}
 button.textContent=ok?t('Copied'):t('Select and copy the URL manually');setTimeout(()=>button.textContent=t('Copy'),1800);
}));

// iOS Home Screen photo selection expects a raster image. Render the canonical
// SVG locally on demand; no second branded asset or server-side conversion.
document.getElementById('save-home-icon')?.addEventListener('click', async (event) => {
 const button=event.currentTarget;
 try {
  const img=document.querySelector('header img');
  await img.decode();
  const canvas=document.createElement('canvas');canvas.width=512;canvas.height=512;
  const ctx=canvas.getContext('2d');if(!ctx)throw new Error('Canvas unavailable');
  ctx.drawImage(img,0,0,512,512);
  const blob=await new Promise(resolve=>canvas.toBlob(resolve,'image/png'));
  if(!blob)throw new Error('Image export unavailable');
  const url=URL.createObjectURL(blob);
  const a=document.createElement('a');a.href=url;a.download='DozeDesk-icon.png';a.click();
  setTimeout(()=>URL.revokeObjectURL(url),30000);
 } catch { button.textContent=t('Save vector artwork'); }
});

I18n.init();
