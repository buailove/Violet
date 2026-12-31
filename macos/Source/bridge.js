(()=>{
 const seed=location.hash.slice(1);
 if(/^[a-f0-9]{64}$/.test(seed)){sessionStorage.violet=seed;history.replaceState(null,'',location.pathname+location.search)}
 const token=sessionStorage.violet,device=sessionStorage.device||'',send=window.fetch.bind(window)
 window.fetch=(path,options={})=>{
  const url=new URL(path,location.href)
  if(url.origin!==location.origin)throw Error('仅可访问本机服务')
  const headers=new Headers(options.headers);headers.set('X-Violet',token||'');headers.set('X-Device',device)
  return send(url,{...options,method:'POST',headers,redirect:'error',credentials:'omit'})
 }
 const ping=()=>fetch('/ping').catch(()=>{if(!document.hidden&&document.body&&!document.getElementById('expiredMac')){
 const box=document.createElement('dialog');box.id='expiredMac';box.textContent='本机管理服务已退出，请关闭这个页面并重新打开 Violet Pad.app。';document.body.append(box);box.showModal()
 }})
 document.addEventListener('visibilitychange',()=>{if(!document.hidden)ping()})
 setInterval(()=>{if(!document.hidden)ping()},45000)
 window.stopViolet=async()=>{try{await fetch('/quit')}finally{sessionStorage.clear();document.body.textContent='Violet 已退出，可以关闭此窗口。'}}
 if(location.pathname==='/panel'&&(!device||!token))location.replace('/')
})()
function violetConfirm(message){
 return new Promise(resolve=>{
 const d=document.createElement('dialog')
 d.style.cssText='width:min(420px,88vw);background:var(--paper);color:var(--ink);border:1px solid var(--line);padding:24px;border-radius:23px;box-shadow:0 24px 70px #00133735;line-height:1.7'
 d.innerHTML='<h2>确认操作</h2><p style="overflow-wrap:anywhere"></p><div style="display:flex;gap:12px"><button autofocus style="flex:1">取消</button><button class="primary" style="flex:1">确认</button></div>'
 d.querySelector('p').textContent=message
 const [cancel,ok]=d.querySelectorAll('button')
 cancel.onclick=()=>d.close();ok.onclick=()=>d.close('yes')
 d.onclose=()=>{d.remove();resolve(d.returnValue==='yes')}
 document.body.append(d);d.showModal()
 })
}
