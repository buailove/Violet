
// Home shortcuts. Keep the two actions independent of the draggable cards.
(()=>{
const bar=document.createElement('div');
bar.id='sceneBar66';bar.dataset.view='0';
bar.innerHTML='<button id="pick66">'+icon74(3)+'<span id="name66">智能场景</span>⌄</button><button id="display66">'+icon74(1)+'热点状态屏</button>';
deck62.before(bar);
const dialog=(id,html)=>{
 const d=document.createElement('dialog');d.id=id;d.innerHTML=html;document.body.append(d);return d
};
const sheet=dialog('scene66',`
<div class="head66"><strong>智能场景</strong><button id="exit66" aria-label="关闭场景">×</button></div>
<div id="list66"></div><p id="detail66"></p><div id="options66"></div>
<button id="deskStart70" hidden>红米专属桌面 · 设置与试用</button><small role="status" id="note66"></small>
<button id="apply66" class="primary">应用场景</button>`);
const scenes=[
 ['居家','家庭网络',3,'启用已保存的家庭 Wi-Fi 回连和智能采样。允许默认卡数据备用，离开家后可能产生费用。'],
 ['外出','移动备用',3,'开启默认卡移动数据和智能采样。保留家庭回连，实际线路由安卓选择。'],
 ['游戏','稳定连接',1,'常规采样，关闭自动切卡与回切。可前往代理页测试节点延迟，不会中断其他应用的下载。'],
 ['睡眠','降低频率',2,'约每分钟采样一次。可另设热点定时开关，避免立即断开已连接设备。'],
 ['插电','充电保护',1,'常规采样，沿用红米充电阈值。需要已验证的充电开关，高温保护保持原设置。'],
 ['旅行','流量提醒',2,'降低采样频率，启用新设备记录。使用本管理端已设置的套餐提醒，不会限制其他应用联网。']
];
let selected=0,working=false,session=0,undo=null;
scenes.forEach(([title,sub],i)=>{
 const b=document.createElement('button');b.innerHTML=icon74([0,1,3,4,5,2][i])+'<b>'+title+'</b><small>'+sub+'</small>';
 b.onclick=()=>choose(i);$('list66').append(b)
});
function choose(i){
 selected=i;
 [...$('list66').children].forEach((b,n)=>b.setAttribute('aria-pressed',i===n));
 txt('detail66',scenes[i][3]);txt('note66','切换场景只修改列出的项目，其他设置保留。');
 const opts=$('options66');opts.replaceChildren();
 const extra=(name,fn)=>{const b=document.createElement('button');b.textContent=name;b.onclick=()=>{sheet.close();fn()};opts.append(b)};
 if(undo)extra('撤销上次监测和双卡设置',async()=>{
  if(working||!undo||!confirm('恢复上次操作前的监测、双卡和设备记录设置？移动数据、家庭回连和充电开关保持不变。'))return;
  const {before,plan}=undo;working=true;
  try{
   const current=(await op('enhance',{action:'status70'})).Plan;
   if(!same51(plan,current)||plan.Boot78!==current.Boot78||JSON.stringify(plan.IDs)!==JSON.stringify(current.IDs))throw Error('设置已变化，请在控制中心核对');
   await op('enhance',{action:'plan70',plan:before});
   const result=await op('enhance',{action:'status70'});
   if(!same51(before,result.Plan))throw Error('请在控制中心检查恢复结果');
   if(!$('verify51').textContent.includes('尚未保存'))view70(result);
   undo=null;txt('name66','智能场景');toast('已恢复上次监测和双卡设置')
  }catch(e){toast(e.message)}finally{working=false}
 });
 if(!i)extra('选择家庭 Wi-Fi',()=>open74(4,'smart49'));
 if(i===2)extra('前往节点测速',()=>open74(2,'clashBox'));
 if(i===3)extra('设置定时开关',()=>open74(1,'rules72'));
 if(i===5)extra('调整套餐提醒',()=>{if($('plan4').dataset.view!=='0')open74(6,'plan4');$('plan51').click()});
}
$('pick66').onclick=()=>{if(working)return toast('正在更新设置');choose(selected);sheet.showModal()};
$('deskStart70').onclick=()=>{sheet.close();send29('/desk70')};
$('exit66').onclick=()=>sheet.close();
async function op(path,body){
 const v=await native31(path,typeof body==='string'?body:JSON.stringify(body));
 if(v.error)throw Error(v.error);return v
}
$('apply66').onclick=async()=>{
 if(working)return;
 const i=selected,token=session,done=[];
 if($('verify51').textContent.includes('尚未保存'))return txt('note66','控制中心有未保存的修改，请先保存或重新读取设置');
 const check=()=>{if(token!==session||!key)throw Error('会话已结束')};
 if(!(Number(planData?.version)>=7.9))return txt('note66','等待服务端 7.9 或更高版本的状态数据');
 if(!i&&!planData.home49?.enabled)return txt('note66','请先选择并启用家庭 Wi-Fi');
 if(i===5&&!(JSON.parse(localStorage.getItem('plan4')||'null')?.gb>0))return txt('note66','请先设置移动套餐和提醒线');
 if(i===4&&!last?.charge&&!last?.monitor)return txt('note66','请先开启红米监控');
 if(!confirm('应用「'+scenes[i][0]+'」？'+scenes[i][3]+(i===4&&!last?.charge?' 确认已经在红米验证过充电开关并允许启用？':'')))return;
 working=true;sheet.querySelectorAll('button').forEach(b=>b.disabled=true);
 txt('note66','正在读取红米设置…');
 try{
  const before=(await op('enhance',{action:'status70'})).Plan;check();
  if(!before)throw Error('未读取到监测设置');
  const plan={...before,Mode:scenes[i][2]};
  if(i===2)plan.Auto=plan.Return=false;
  if(i===5)plan.Notify=true;
  if(!same51(plan,before)){
   await op('enhance',{action:'plan70',plan});check();
   done.push('监测设置已提交');
   const result=await op('enhance',{action:'status70'});check();
   if(!same51(plan,result.Plan))throw Error('回读不一致，请核对控制中心');
   undo={before,plan:result.Plan};
   if(!$('verify51').textContent.includes('尚未保存'))view70(result)
  }else undo=null
  if(!i){
   const profile=planData.home49.profile;
   await op('homewifi',{action:'enable',profile,allowData:true});check();done.push('已启用家庭回连')
  }
  if(i===1){await op('mobile','enable');check();done.push('已请求移动数据，请核对上游')}
  if(i===4&&!last.charge){await request('charge');check();done.push('已请求充电保护，请核对开关')}
  fetched31=0;txt('name66',scenes[i][0]+' · 场景');
  txt('note66',done.join(' · ')||'监测设置已核对');sheet.close();toast(scenes[i][0]+' · '+$('note66').textContent)
 }catch(e){if(token===session){txt('name66','智能场景');txt('note66',[...done,e.message].join(' · '))}}
 finally{working=false;sheet.querySelectorAll('button').forEach(b=>b.disabled=false)}
};
const screen=dialog('clock66',`
<div class="head66"><span>VIOLET　/　<span id="route66"></span></span><button id="close66">退出</button></div>
<div id="center66"><time id="time66"></time><span id="date66"></span></div>
<div id="stats66"></div>
<div id="share66" hidden><canvas id="qr66"></canvas><strong id="ssid66"></strong><small>轻触收起 · 30 秒后隐藏</small></div>
<div id="foot66"><button id="sleep66">常亮 5 分钟</button><button id="show66">双击时钟分享 Wi-Fi</button></div>`);
const fields=['↓ 下载','↑ 上传','移动信号','近期设备','电量 · 温度','本期移动流量'];
fields.forEach((name,i)=>{const d=document.createElement('div');d.innerHTML='<small>'+name+'</small><b id="value66'+i+'"></b>';$('stats66').append(d)});
let timer,expiry,hide,nonce=0,tapped=0;
function render(){
 const now=new Date();
 txt('time66',now.toTimeString().slice(0,5));
 txt('date66',now.toLocaleDateString('zh-CN',{month:'long',day:'numeric',weekday:'long'}));
 const ok=last&&linkLast28!=null&&performance.now()-linkLast28<20000&&!$('link28').classList.contains('down');
 txt('route66',ok?$('route31').textContent:'等待连接');
 const point=points[points.length-1];
 const rate=id=>point&&last&&last.ts-point.t<15000&&Number.isFinite(point[id])?rate13(point[id])+(bytes13?' MB/s':' Mbps'):'—';
 const radio=planData?.radio?.rsrp;
 const fresh=Date.now()-planData?.received50<75000;
 const values=[rate('d'),rate('u'),fresh&&radio<0?radio+' dBm':'—',(last?.clients?.length??0)+' 台',
 [last?.level!==''&&last?.level!=null?last.level+'%':'—',last?.temp?(last.temp/10).toFixed(1)+'°':'—'].join(' · '),
 fresh?$('balance4').textContent:'—'];
 $('value665').previousElementSibling.textContent=$('cycle4').textContent||fields[5];
 values.forEach((v,i)=>txt('value66'+i,ok&&v?v:'—'));
 if(!ok&&!$('share66').hidden)conceal();
}
function conceal(){
 ++nonce;clearTimeout(hide);$('qr66').width=0;txt('ssid66','');$('share66').hidden=true;
 $('stats66').hidden=false;txt('show66','双击时钟分享 Wi-Fi')
}
async function share(){
 if(!$('share66').hidden)return conceal();
 if(!screen.open||document.hidden||!key||!confirm('二维码包含热点密码，确认向附近的人展示 30 秒？'))return;
 const n=++nonce;txt('show66','正在读取…');
 try{
  const v=await op('hotspot',{action:'share'});
  if(n!==nonce||!screen.open||document.hidden)return;
  if(!v.password||!v.ssid||![1,2,3].includes(v.security))throw Error('无法分享该热点');
  wifiQr48($('qr66'),v);txt('ssid66',v.ssid);$('stats66').hidden=true;$('share66').hidden=false;
  txt('show66','收起二维码');hide=setTimeout(conceal,30000)
 }catch(e){if(n===nonce)txt('show66',e.message||'读取失败')}
}
$('center66').onclick=()=>{const now=Date.now();if(now-tapped<420){tapped=0;share()}else tapped=now};
$('share66').onclick=conceal;$('show66').onclick=share;
const durations=[5,15,30,0];let duration=0;
function awake(){
 clearTimeout(expiry);
 const mins=durations[duration];send29('/display66',{awake:!!mins});
 txt('sleep66',mins?'常亮 '+mins+' 分钟':'跟随系统息屏');
 if(mins)expiry=setTimeout(()=>{duration=3;awake();screen.close()},mins*60000)
}
$('sleep66').onclick=()=>{duration=(duration+1)%durations.length;awake()};
$('display66').onclick=()=>{screen.showModal();render();awake();timer=setInterval(render,1000)};
$('close66').onclick=()=>screen.close();
function stop(){clearInterval(timer);clearTimeout(expiry);conceal();send29('/display66',{awake:false})}
screen.onclose=()=>{if(!screen.open)stop()};
const old=window.conceal63;
window.conceal63=()=>{old?.();if(screen.open){stop();screen.close()}};
document.addEventListener('visibilitychange',()=>{if(document.hidden&&screen.open)window.conceal63()});
window.reset66=()=>{session++;selected=0;undo=null;txt('name66','智能场景');if(screen.open){stop();screen.close()}if(sheet.open)sheet.close()};
})();
