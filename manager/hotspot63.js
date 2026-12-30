const icons63={
 read:'M20 4v6h-6M4 20v-6h6M4 10a8 8 0 0 1 14-4l2 4M20 14a8 8 0 0 1-14 4l-2-4',
 share:'M2 12Q12-3 22 12Q12 27 2 12ZM15 12a3 3 0 1 1-6 0 3 3 0 1 1 6 0',
 qr:'M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h2v2h-2zM20 14v3h-2v4h-4M21 20v1',
 lock:'M7 10V7a5 5 0 0 1 10 0v3M6 10h12a2 2 0 0 1 2 2v7a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-7a2 2 0 0 1 2-2M12 14v3'
};
function mark63(name){return '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" stroke-linecap="round"><path d="'+icons63[name]+'"/></svg>'}
for(const [id,name] of [['read48','read'],['show48','share'],['qr48','qr']]){
 const b=$(id),label=document.createElement('span');label.textContent=b.textContent;label.id=id+'label';b.innerHTML=mark63(name);b.append(label)
}
const guard63=document.createElement('dialog');guard63.id='guard63';guard63.setAttribute('aria-labelledby','heading63');guard63.setAttribute('aria-describedby','note63');
guard63.innerHTML='<div class="intro63"><div class="mark63" id="mark63"></div><div><h2 id="heading63"></h2><span id="network63"></span></div></div><p id="note63"></p><div class="buttons63" id="buttons63"><button id="no63" autofocus>取消</button><button id="yes63" class="primary"></button></div>';
document.body.append(guard63);guard63.append($('share48'));
$('hide48').className='primary';$('share48').querySelector('small').id='count63';$('hide48').insertAdjacentHTML('beforebegin','<div class="track63"><div id="remaining63"></div></div>');
let op63='',epoch63=0,clock63;
function clean63(){
 epoch63++;op63='';clearTimeout(timeout48);clearInterval(clock63);
 $('share48').hidden=true;$('code48').width=0;$('code48').height=0;txt('secret48','');
}
function ask63(op){
 if(busy48||guard63.open||!key||!loaded48)return;
 clean63();op63=op;const qr=op==='qr';
 $('mark63').innerHTML=mark63(qr?'qr':'lock');
 txt('heading63',qr?'分享热点二维码':'查看热点密码');txt('network63',$('ssid48').textContent);
 $('note63').hidden=$('buttons63').hidden=$('yes63').disabled=false;
 txt('note63',qr?'二维码包含热点密码，请只让信任的人扫码。30 秒后自动隐藏。':'密码将在本机显示 30 秒。请注意周围环境，离开页面后会立即隐藏。');
 txt('yes63',qr?'生成二维码':'显示密码');guard63.showModal()
}
function reveal63(qr){
 $('note63').hidden=$('buttons63').hidden=true;$('share48').hidden=false;
 $('secret48').hidden=qr;txt('heading63',qr?'扫码连接热点':'当前热点密码');
 const end=Date.now()+30000;
 function tick(){
  const ms=Math.max(0,end-Date.now());
  if(!ms){hide48();return}
  txt('count63',Math.ceil(ms/1000)+' 秒后自动隐藏');$('remaining63').style.transform='scaleX('+(ms/30000)+')'
 }
 tick();clock63=setInterval(tick,250);timeout48=setTimeout(hide48,30000);$('hide48').focus()
}
$('show48').onclick=()=>ask63('share');$('qr48').onclick=()=>ask63('qr');
$('no63').onclick=hide48;
$('yes63').onclick=()=>{
 if(!op63||busy48||!guard63.open)return;
 $('yes63').disabled=true;txt('yes63','读取中…');api48(op63)
};
guard63.oncancel=e=>{e.preventDefault();hide48()};
guard63.onclose=()=>{if(!guard63.open)clean63()};
guard63.onclick=e=>{if(e.target!==guard63)return;const r=guard63.getBoundingClientRect();if(e.clientX<r.left||e.clientX>r.right||e.clientY<r.top||e.clientY>r.bottom)hide48()};
window.conceal63=()=>{hide48();$('pass48').type='password';txt('see48','显示')};
for(const id of ['adv70','guestPanel72']){
 const d=$(id);d.addEventListener('invalid',()=>{d.open=true},true);
 d.addEventListener('input',()=>{const changed=[...d.querySelectorAll('input,select')].some(x=>Number(x.value)!==0);d.querySelector('summary small').textContent=changed?'已修改':d.dataset.hint})
}
