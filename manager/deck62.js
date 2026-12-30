const deck62=document.createElement('div');deck62.id='deck62';deck62.dataset.view='0';
$('routebox').before(deck62);
const bar62=document.createElement('div');bar62.id='bar62';
bar62.innerHTML='<button id="return62" aria-label="返回">‹ 返回</button><strong id="name62"></strong><button id="edit62">编辑首页</button>';
$('link28').before(bar62);
const fast62=document.createElement('div');fast62.id='fast62';
icons74.push('M9 3h6a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H9a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2M12 17h.01M18 4l3-2M19 8h3','M12 3v8M6 5a9 9 0 1 0 12 0','M3 10a10 10 0 0 1 18 0M21 5v5h-5M21 14a10 10 0 0 1-18 0M3 19v-5h5','M4 19h16M12 16V3M7 8l5-5 5 5');
const names62={route:'上网方式与信号',metrics:'流量、设备与电量',fast:'快捷操作',speed:'实时网速',tools:'网络工具',daily:'热点自动恢复',plan:'套餐余量',device:'设备状态'};
const items62={route:$('routebox'),metrics:$('quick'),fast:fast62,speed:speed60,tools:$('tools74'),daily:$('daily74'),plan:$('plan4'),device:device60};
const defaults62=()=>({order:Object.keys(items62),off:['plan','device']});
function valid62(c){return Array.isArray(c?.off)&&Array.isArray(c.order)&&c.order.length===8&&new Set(c.order).size===8&&c.order.every(k=>Object.hasOwn(items62,k))&&c.order.some(k=>!c.off.includes(k))}
let layout62=defaults62();
try{const saved=JSON.parse(localStorage.layout62);if(valid62(saved))layout62=saved}catch{}
const pop62=document.createElement('dialog');pop62.id='layout62';
pop62.innerHTML='<div class="top62"><b>编辑首页</b><button id="close62" aria-label="取消">×</button></div><small>用箭头排序，取消勾选即可隐藏。</small><div id="rows62"></div><div class="actions62"><button id="reset62">恢复默认</button><button class="primary" id="apply62">保存布局</button></div>';
document.body.append(pop62);
let draft62;
function render62(){
 $('rows62').replaceChildren();
 draft62.order.forEach((k,i)=>{
 const row=document.createElement('div'),name=names62[k];row.className='item62';
 row.innerHTML='<label><input type="checkbox">'+name+'</label><button aria-label="上移'+name+'">↑</button><button aria-label="下移'+name+'">↓</button>';
 const check=row.querySelector('input');check.checked=!draft62.off.includes(k);
 check.onchange=()=>{draft62.off=draft62.off.filter(v=>v!==k);if(!check.checked)draft62.off.push(k);$('apply62').disabled=!valid62(draft62)};
 row.querySelectorAll('button').forEach((b,n)=>{
  const j=i+(n?1:-1);b.disabled=j<0||j>=draft62.order.length;
  b.onclick=()=>{[draft62.order[i],draft62.order[j]]=[draft62.order[j],k];render62();$('rows62').children[j].scrollIntoView({block:'nearest'})}
 });$('rows62').append(row)
 });$('apply62').disabled=!valid62(draft62)
}
$('edit62').onclick=()=>{draft62=JSON.parse(JSON.stringify(layout62));render62();pop62.showModal()};
$('reset62').onclick=()=>{draft62=defaults62();render62()};
$('close62').onclick=()=>pop62.close();
$('apply62').onclick=()=>{if(!valid62(draft62))return;layout62=draft62;save62();pop62.close();toast('首页已保存')};
function save62(){
 localStorage.layout62=JSON.stringify(layout62);
 const first=layout62.order.find(k=>!layout62.off.includes(k)&&['route','speed','plan','device'].includes(k))||'route';
 $('order60').value=first;localStorage.order60=first;
 for(const k of layout62.order){
  const el=items62[k],hide=layout62.off.includes(k);
  if(hide&&['plan','device'].includes(k)){
   delete el.dataset.view;el.hidden=false;
   if(k==='plan')panels74[6].append(el);else panels74[3].prepend(el);
  }else{
   el.dataset.view='0';deck62.append(el);el.classList.toggle('omit62',hide);el.hidden=tab!==0
  }
 }
 requestAnimationFrame(graph)
}
function order60(v){
 if(!Object.hasOwn(items62,v))return;
 layout62.order=[v,...layout62.order.filter(k=>k!==v)];layout62.off=layout62.off.filter(k=>k!==v);save62()
}
let from62=5,scroll62=0;
function nav62(i){
 const sub=i!==0&&i!==5;
 $('home').classList.toggle('sub62',sub);
 $('home').classList.toggle('root62',i===0);
 $('return62').hidden=!sub;$('edit62').hidden=i!==0;
 txt('name62',sub?groups74.find(x=>x[0]===i)?.[2]||'更多':i===0?'首页':'更多');
 $('return62').onclick=()=>back62();
}
window.back62=function(){
 const d=document.querySelector('dialog[open]');if(d){d.close();return true}
 if($('home').hidden||tab===0)return false;
 const dest=tab===5?0:from62,top=tab===5?0:scroll62;
 selectTab(dest);requestAnimationFrame(()=>window.scrollTo(0,top));return true
};
function feedback62(){
 txt('result62',$('msg79').textContent);$('result62').hidden=false
}
const ops62=[['远程控制',8,()=>send29('/quick62',{mode:document.documentElement.dataset.mode||'auto'})],['唤醒屏幕',9,()=>shortcut62('wake79')],['恢复热点',10,()=>shortcut62('recover79')],['控制中心',3,()=>open74(6)]];
for(const [n,svg,fn] of ops62){const b=document.createElement('button');b.innerHTML=icon74(svg)+'<span>'+n+'</span>';b.onclick=fn;fast62.append(b)}
const info62=document.createElement('small');info62.id='result62';info62.hidden=true;info62.setAttribute('role','status');fast62.append(info62);
function shortcut62(action){
 if(!$('lost').hidden)return toast('已断线，请先恢复管理连接');
 if($('tools79').hidden)return toast(planData?'需红米服务端 7.9 或以上':'正在读取服务端版本，请稍候');
 if($('check79').disabled)return toast('正在提交，请稍候');
 act79(action)
}
new MutationObserver(feedback62).observe($('msg79'),{childList:true,subtree:true,characterData:true});
let networkTimer62;
function network62(){
 clearTimeout(networkTimer62);
 networkTimer62=setTimeout(()=>{
  if(document.hidden||!key||$('home').hidden)return;
  if(busy){network62();return}
  fetched31=0;nextTry=0;refresh()
 },800)
}
