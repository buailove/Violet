from pathlib import Path
s=Path('../ota/index.html').read_text()
s=s.replace('<head>',"""<head><meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'none'; form-action 'none'; frame-src 'none'; base-uri 'none'">""")
s=s.replace('请先核对证书指纹。使用 Violet 2.1 管理员密码登录，3.0 查看码仅用于旧版。','<span class="good">✓ 红米证书已验证</span><br>使用 Violet 2.1 管理员密码。密码仅用于本次连接。')
s=s.replace('autocomplete="current-password"','autocomplete="off"')
s=s.replace('<input id="file31" type=file accept=".sh">','').replace('上传并计算 SHA-256','选择升级脚本并校验').replace('<a id="old31">打开原版管理页 ↗</a>','<button id="old31">断开并返回连接页</button>')
s=s.replace("$('old31').href='https://'+location.hostname+':8443/';","$('old31').onclick=()=>disconnect();")
s=s.replace("$('logout').onclick=logout;","$('logout').onclick=()=>disconnect();")
a=s.index("let f=$('file31')");b=s.index("$('upload31').disabled=true",a);s=s[:a]+"let f='';"+s[b:]
s=s.replace("await fetch(","await callPanel(")
s=s.replace('<script>',"""<script>
let wire,count31=0;const jobs=new Map();
window.addEventListener('message',e=>{
 if(e.data!=='start'||wire||!e.ports[0])return;
 wire=e.ports[0];wire.onmessage=ev=>{
 const m=JSON.parse(ev.data),job=jobs.get(m.id);if(!job)return;jobs.delete(m.id);clearTimeout(job.timer);
 job.done(new Response(m.body||'{}',{status:m.status,headers:{'Content-Type':'application/json'}}));
 };
 document.getElementById('form').querySelector('button').disabled=false;
});
document.getElementById('form').querySelector('button').disabled=true;
function disconnect(){logout();wire.postMessage(JSON.stringify({id:'0',path:'/exit'}))}
function callPanel(path,opt){return new Promise((done,fail)=>{
 if(!wire)return fail(Error('连接尚未就绪'));
 const id=String(++count31);
 const timer=setTimeout(()=>{jobs.delete(id);fail(Error('请求超时，请检查热点连接'))},path==='/pick76'?43200000:path==='/stage'?180000:(path==="/adguard"||path==="/subscriptions"||path==="/ota"||path==="/homewifi"||path==="/hotspot")?65000:25000);
 jobs.set(id,{done,timer});wire.postMessage(JSON.stringify({id,path,auth:opt.headers.Authorization,body:opt.body||''}))
})}
""")
s=s.replace("if(r.status===401)","if(r.status===429)throw Error('尝试次数过多，请一分钟后再试');if(r.status===401)")
import re
s=s.replace('密码仅用于本次连接。','').replace('<button class="primary">登录</button>', '''<label style="display:flex;align-items:center;gap:10px;margin:16px 0 6px"><input type="checkbox" id="remember" style="width:20px;height:20px;margin:0;padding:0;accent-color:var(--blue)">记住登录</label><div class="light">在本机加密保存，下次用指纹或锁屏密码验证</div><button class="primary">登录</button>''').replace('</form><p id="error"', '</form><button id="quickLogin" hidden>重试快捷登录</button><p id="error"')
s=s.replace('let wire,count31=0;', 'let wire,count31=0,rememberNext=false;')
s=s.replace('const m=JSON.parse(ev.data),job=jobs.get(m.id);',"""const m=JSON.parse(ev.data);
 if(m.event==='available'||m.event==='forgot'){$('quickLogin').hidden=m.event==='forgot';return}
 if(m.event==='unlocked'){if(!busy&&$('home').hidden){key='🔒';refresh()}return}
 const job=jobs.get(m.id);""")
s=s.replace("querySelector('button').disabled=false;", """querySelector('button').disabled=false;
 $('quickLogin').onclick=()=>{if(!busy)wire.postMessage(JSON.stringify({id:'0',path:'/quick'}))};
 $('quickLogin').onclick();""")
s=s.replace("key=$('pw').value.trim();", "if(busy)return;rememberNext=$('remember').checked;key=$('pw').value.trim();")
s=s.replace('jobs.set(id,{done,timer});wire.postMessage(JSON.stringify({id,path,auth:',"""const remember=rememberNext&&path==='/api';rememberNext=false;
 jobs.set(id,{done,timer});wire.postMessage(JSON.stringify({id,path,remember,auth:""")
s=s.replace('<section data-view="3" class="wide"><h2>充电保护', '''<section data-view="3" class="wide"><h2>本机登录 <small>客户端 1.2</small></h2>
<div class="row"><label for="lockAfter">后台自动锁定</label><select id="lockAfter" disabled><option value="2">2 分钟</option><option value="5">5 分钟</option><option value="15">15 分钟</option></select></div>
<small>在所选时间内切回应用可继续操作。共用手机建议保留 2 分钟。</small></section>
<section data-view="3" class="wide"><h2>充电保护''')
s=s.replace("if(m.event==='unlocked')", """if(m.event==='timeout'){
 const el=$('lockAfter');el.value=String(m.minutes);el.disabled=false;
 el.onchange=()=>wire.postMessage(JSON.stringify({id:'0',path:'/timeout',minutes:Number(el.value)}));return}
 if(m.event==='unlocked')""")
s=s.replace('连接中断，当前显示上次数据。正在重连…','''<strong id="offlineTitle">连接中断</strong><p id="offlineNote"></p><button id="retryNow">立即重试</button> <button id="backWifi">返回连接页</button>''')
s=s.replace("if(r.status===429)throw Error('尝试次数过多，请一分钟后再试');","if(r.status===429){logout();throw Error('尝试次数过多，请一分钟后再试')}")
a=s.index('async function refresh()');b=s.index('\n',a)
s=s[:a]+"""let failures=0,nextTry=0;
$('retryNow').onclick=()=>refresh();
$('backWifi').onclick=disconnect;
async function refresh(){
 if(!key||busy)return;
 busy=true;
 const login=$('home').hidden,btn=$('form').querySelector('button');
 $('retryNow').disabled=true;
 if(login){btn.disabled=true;btn.textContent='正在验证…';txt('error','')}
 try{
  const started=performance.now();const data=await request('status');
  if(!key)return;
  if(failures)fetched31=0;
  draw(data);linkSample(performance.now()-started);$('lost').hidden=true;txt('error','');
  if(failures)toast(isPrivate28()?'Tailscale 远程连接已恢复':'热点连接已恢复');
  failures=0;nextTry=0;
 }catch(e){
  if(login||!key){key='';failures=0;nextTry=0;txt('error',e.message);return}
  const delay=[3,6,12,24,30][Math.min(4,failures++)];
  nextTry=Date.now()+delay*1000;
  $('lost').hidden=false;linkDown(e.message);
  txt('offlineTitle',(isPrivate28()?'远程连接':'热点连接')+'中断 · 显示上次数据');
  txt('offlineNote',e.message+'。上次更新 '+$('sample').textContent+'，约 '+delay+' 秒后重试。');
 }finally{
  busy=false;$('retryNow').disabled=false;
  if(login){btn.disabled=false;btn.textContent='登录'}
 }
}"""+s[b:]
s=s.replace("setInterval(()=>{if(!document.hidden)refresh()},3200)", "setInterval(()=>{if(!document.hidden&&Date.now()>=nextTry)refresh()},3200)")
assert 'rememberNext=$' in s and 'id="quickLogin"' in s
s=re.sub(r',signal:AbortSignal.timeout\([^)]*\)','',s)
assert 'await fetch(' not in s and "file31').files" not in s
s=s.replace('客户端 1.2','客户端 2.0')
s=s.replace('</style>',"""#meterBox h2{gap:6px;flex-wrap:wrap}#meterBox h2 button{padding:9px 11px;font-size:13px;border-radius:15px}
#meterBox .stats13{display:grid;grid-template-columns:auto 1fr 1fr;text-align:right;gap:9px 14px;margin:14px 0;padding:13px 0;border-block:1px solid var(--line);font-size:14px}
.stats13 span:nth-child(3n+1){text-align:left;color:var(--dim)}
.stats13 span:nth-child(3n+2){color:var(--blue)}.stats13 span:nth-child(3n){color:var(--mint)}
#meterBox.stale canvas{opacity:.34}#meterBox.stale #peak{color:var(--bad)}
#meterBox .nums{margin-bottom:13px}#meterBox .nums b{font-size:clamp(24px,6.5vw,36px)}
</style>""")
s=s.replace('实时网速 <small>最近 60 秒</small>', '''<span id="meterTitle">实时网速</span><span><button id="period13" aria-label="切换统计时长">60 秒</button> <button id="unit13" aria-label="切换速度单位">Mbps</button></span>''')
s=s.replace(' <small>Mbps</small>', '')
s=s.replace('<canvas id="chart"></canvas>', '''<canvas id="chart" aria-label="下载与上传速度曲线"></canvas>
<div class="stats13"><span id="scope13">速度</span><span>↓ 下载</span><span>↑ 上传</span>
<span>平均</span><span id="avgd">—</span><span id="avgu">—</span>
<span>峰值</span><span id="maxd">—</span><span id="maxu">—</span></div>''')
a=s.index('function graph(){')
b=s.index("txt('peak',points.length",a)
c=s.index('function volume(',b)
canvas=s[s.index("const c=$('chart')",a):b].replace('points','visible13').replace('/60000','/span13')
s=s[:a]+"""let span13=localStorage.period13==='300000'?300000:60000;
let bytes13=localStorage.unit13==='MB/s';
$('period13').onclick=()=>{span13=span13===60000?300000:60000;localStorage.period13=span13;graph()};
$('unit13').onclick=()=>{bytes13=!bytes13;localStorage.unit13=bytes13?'MB/s':'Mbps';graph()};
function rate13(v){let n=bytes13?v/8:v;return n>0&&n<0.01?'<0.01':n.toFixed(2)}
function graph(){
const stale=!$('lost').hidden;
const visible13=last?points.filter(p=>last.ts-p.t<span13):[];
const weights=visible13.map(p=>Math.min(p.dt,span13-(last.ts-p.t)));
const total=weights.reduce((a,b)=>a+b,0);
const unit=bytes13?'MB/s':'Mbps';
txt('period13',span13===60000?'60 秒':'5 分钟');txt('unit13',unit);txt('scope13',unit);
$('meterBox').classList.toggle('stale',stale);
txt('meterTitle',stale?'上次网速':'实时网速');
for(const k of ['d','u']){
 const current=visible13[visible13.length-1];
 txt(k==='d'?'down':'up',current&&!stale?rate13(current[k]):'—');
 txt('avg'+k,total?rate13(visible13.reduce((a,p,i)=>a+p[k]*weights[i],0)/total):'—');
 txt('max'+k,total?rate13(Math.max(...visible13.map(p=>p[k]))):'—');
}
txt('peak',stale?'已断开 · '+$('sample').textContent:total?'已统计 '+Math.round(total/1000)+' 秒':'等待采样');
"""+canvas+"}\n"+s[c:]
s=s.replace('points.push({t:s.ts,d,u});points=points.filter(p=>s.ts-p.t<=60000)', 'points.push({t:s.ts,d,u,dt:s.ts-last.ts});points=points.filter(p=>s.ts-p.t<300000)')
s=s.replace("if(failures)fetched31=0;", "if(failures){fetched31=0;last=null;points=[]}")
s=s.replace("$('lost').hidden=false;\n  txt('offlineTitle'", "$('lost').hidden=false;graph();\n  txt('offlineTitle'")
assert 'dt:s.ts-last.ts' in s and 'visible13' in s
s=s.replace("Violet 7.9","Violet 2.0")
s=s.replace('Violet 2.0','Violet 2.8').replace('客户端 2.0','客户端 2.8')
s=s.replace('<button id="upload31">','<button id="builtin40" class="primary">暂存内置 4.1 升级包</button><br><button id="upload31">')
a=s.index("$('upload31').onclick=")
b=s.index('\n',a)
s=s[:a]+"""async function stage40(builtin){
 const result=t=>txt('result31',t);
 $('upload31').disabled=$('builtin40').disabled=true;
 result(builtin?'正在上传至红米，请保持热点连接…':'请选择完整的 .sh 文件');
 try{
 const v=await callPanel('/stage',{headers:{Authorization:'Bearer '+key},body:builtin?'builtin40':''});
 const messages={400:'红米拒收，检查脚本内容是否完整',401:'登录已失效，请重新连接',409:'已有上传任务，请稍后再试',412:'内置升级包校验失败，请重新安装客户端',415:'文件头不正确，请选原始 .sh 文件或使用内置包',422:'无法读取文件或超过 12 MiB，请使用内置包',424:'无法启动文件选择器，请使用内置包',499:'已取消选择文件',500:'红米写入失败，请检查存储空间',503:'连接中断，请检查热点后重试'};
 if(!v.ok)throw Error(messages[v.status]||'上传失败，状态码 '+v.status);
 const a=await v.json();
 if(!a.sha||builtin&&a.sha!=='360cb185123266ea314f3c051725426708e4f9dd04d04506764788a111c31d70')throw Error('红米返回的校验值不匹配，请勿执行');
 result((builtin?'4.1 已暂存，校验通过，尚未执行。':'已暂存，请核对校验值，尚未执行。')+' SHA-256 '+a.sha);
 }catch(e){result(e.message)}finally{$('upload31').disabled=$('builtin40').disabled=false}
}
$('builtin40').onclick=()=>stage40(true);
$('upload31').onclick=()=>stage40(false);
"""+s[b:]

s=s.replace('</style>','''#link28{display:flex;align-items:center;justify-content:space-between;gap:10px;padding:13px 14px;border-radius:16px;background:var(--paper);margin:12px 0;flex-wrap:wrap;font-size:14px}
#link28 span{display:flex;align-items:center;gap:5px;font-variant-numeric:tabular-nums}
#link28 b{font-size:14px}#link28 small{font-size:12px}#link28 i{width:8px;height:8px;background:#119875;border-radius:50%}
#link28.down i{background:#ed8640}#link28.down b{color:var(--bad)}
#lost button{margin:5px 3px 0 0;font-size:13px;padding:10px}
@media(max-width:390px){#link28{padding:11px;gap:6px}#link28 b{font-size:13px}#link28 small{font-size:11px}}
</style>''',1)
s=s.replace('<div id="lost"', '''<div id="link28" data-via="local">
<span><i></i><b id="kind28">本地热点</b></span>
<span title="管理请求往返时间"><small>延迟</small><b id="ms28">—</b></span>
<span><small>在线</small><b id="up28">—</b></span></div>
<div id="lost"''',1)
s=s.replace('<button id="backWifi">','<button id="smart28">智能连接</button><button id="backWifi">')
s=s.replace("let failures=0,nextTry=0;", """let linkSince28=null,linkLast28=null;
function isPrivate28(){return $('link28').dataset.via==='remote'}
function clock28(){
 if(linkSince28===null)return;
 const n=Math.floor(Math.max(0,performance.now()-linkSince28)/1000);
 txt('up28',[Math.floor(n/3600),Math.floor(n/60)%60,n%60].map(v=>String(v).padStart(2,'0')).join(':'));
}
function linkSample(ms){
 const now=performance.now();
 if(linkSince28===null||now-linkLast28>30000)linkSince28=now;
 linkLast28=now;$('link28').classList.remove('down');txt('kind28',isPrivate28()?'远程在线':'热点在线');
 txt('ms28',Math.max(1,Math.round(ms))+' ms');clock28()
}
function linkDown(reason){
 linkSince28=linkLast28=null;$('link28').classList.add('down');
 txt('kind28',isPrivate28()?'远程离线':'热点离线');txt('ms28','—');txt('up28','—');
 if(failures===1)toast(reason||'连接中断，正在重试')
}
setInterval(()=>{if(!document.hidden)clock28()},1000);
$('smart28').onclick=()=>{if(confirm('结束本次登录，重新选择已绑定的网络？')){logout();wire.postMessage(JSON.stringify({id:'0',path:'/smart'}))}};
let failures=0,nextTry=0;""")
s=s.replace('function logout(){','function logout(){linkSince28=linkLast28=null;failures=0;nextTry=0;')
s=s.replace('在本机加密保存，下次用指纹或锁屏密码验证','按连接方式分别加密保存，下次用指纹或锁屏密码验证')
assert 'linkSample(performance.now()-started)' in s and 'data-via="local"' in s and 'id="smart28"' in s
s=s.replace("客户端 2.8","客户端 4.0").replace("Violet 2.8","Violet 4.0")
s=s.replace('<small id="summary4" role="status"></small>', '''<small id="summary4" role="status"></small>
<div id="forecast29" hidden style="margin-top:12px;padding:14px;border-radius:14px;background:var(--bg)"><b id="estimate29"></b><br><small id="budget29"></small><br><small>按本期已过时间推算，漏采或中途启用会影响结果。请以运营商账单为准。</small></div>''')
s=s.replace('<section data-view="3" class="wide"><h2>本机登录', '''<section data-view="3" class="wide"><h2>后台监测 <small id="state29">未开启</small></h2>
<p>约每分钟检查当前连接。连续两次失败、恢复连接、电池高温或套餐达到提醒线与额度时通知。切换连接方式后请重新开启。</p>
<button class="primary" id="watch29">开启监测</button>
<p>桌面长按空白处，添加「Violet 热点」小组件。前台或监测时更新，网速为采样期间平均值。桌面会显示用量、电量与温度。</p></section>
<section data-view="3" class="wide"><h2>客户端更新 <small>Violet 4.0</small></h2><button id="client29">检查客户端更新</button><p>点击后访问 GitHub。下载前会征求确认，校验通过后由系统安装。</p></section>
<section data-view="3" class="wide"><h2>本机登录''')
s=s.replace("if(m.event==='timeout'){","""if(['watchLocal','watchRemote','watchOff'].includes(m.event)){
 const active=m.event!=='watchOff';
 txt('state29',active?(m.event==='watchLocal'?'热点监测中':'远程监测中'):'未开启');
 txt('watch29',active?'停止监测':'开启监测');$('watch29').dataset.active=active?'1':'0';return}
 if(m.event==='timeout'){""")
s=s.replace('function showPlan(){',"""function send29(path,args={}){
 if(wire&&key)wire.postMessage(JSON.stringify({id:'0',path,auth:'Bearer '+key,...args}))
}
$('client29').onclick=()=>send29('/client29');
$('watch29').onclick=()=>send29('/watch29',{cmd:$('watch29').dataset.active==='1'?'stop':'start'});
function forecast29(config){
 $('forecast29').hidden=true;
 const m=planData?.extra60?.Traffic?.Total||planData?.month;
 if(!m||planData.valid===false||!(config?.gb>0))return;
 const used=(m.Rx+m.Tx)/1e9;
 const now=new Date(Date.now()+8*3600000);
 const start=planData?.extra60?.Traffic?.Start;
 const first=start?new Date(start+'T00:00:00Z'):new Date(Date.UTC(now.getUTCFullYear(),now.getUTCMonth(),1));
 const day=Math.max(1,Math.floor((now-first)/86400000)+1);
 const days=(Date.UTC(first.getUTCFullYear(),first.getUTCMonth()+1,first.getUTCDate())-first)/86400000;
 const elapsed=day-1+(now.getUTCHours()+now.getUTCMinutes()/60)/24;
 const estimate=used*days/Math.max(elapsed,1);
 const balance=config.gb-used;
 $('forecast29').hidden=false;
 txt('estimate29',elapsed<1?'满一天后显示月底预测':'期末预计 '+estimate.toFixed(2)+' GB'+(estimate>config.gb?' · 可能超出 '+(estimate-config.gb).toFixed(2)+' GB':''));
 $('estimate29').className=elapsed>=1&&estimate>config.gb?'warn':'';
 txt('budget29',balance<=0?'本期额度已用完':'含今天还剩 '+(days-day+1)+' 天 · 日均可用 '+(balance/(days-day+1)).toFixed(2)+' GB')
}
function showPlan(){""")
s=s.replace(' const enabled=config&&config.gb>0, month=', ''' forecast29(config);
 send29('/plan29',{gb:config?.gb||0,line:config?.threshold||80,used:planData?.valid===false?-1:((planData?.extra60?.Traffic?.Total||planData?.month)?.Rx+(planData?.extra60?.Traffic?.Total||planData?.month)?.Tx)/1e9});
 const enabled=config&&config.gb>0, month=''')
s=s.replace("draw(data);linkSample","draw(data);send29('/watch29',{cmd:'state'});linkSample")
assert 'id="watch29"' in s and 'id="forecast29"' in s
from refine import refine
s=refine(s)
from single51 import adapt
s=adapt(s)
anchor="const mainAP74=$('auto').closest('section');"
assert s.count(anchor)==1
s=s.replace(anchor,"""
{
 const remote=document.createElement('button');
 remote.type='button';remote.id='screen59';
 remote.innerHTML='<svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"><rect x="5" y="2" width="14" height="20" rx="3"/><path d="M10 19h4M9 10h6m-3-3 3 3-3 3"/></svg><span>远程控制红米<small>RustDesk · 远程桌面</small></span><i aria-hidden="true"></i>';
 remote.onclick=()=>send29('/screen59',{mode:document.documentElement.dataset.mode||'auto'});
 const menu=$('more74');
 menu.prepend(remote);
 for(const [node,caption] of [[remote,'常用工具'],[$('group74_1'),'网络管理'],[$('group74_3'),'系统维护']]){
  const label=document.createElement('div');label.className='section61';label.textContent=caption;menu.insertBefore(label,node);
 }
}
"""+anchor)
s=s.replace("v.ready?(v.app?","v.ready&&v.app&&!v.matched79?(v.clientIP?'红米授权地址与本机不匹配。确认本机 Tailscale 地址为 '+v.clientIP+' 后，填入并更新授权。':'请在主力手机开启 Tailscale 后重新检测。'):v.ready?(v.app?")
s=s.replace('已绑定。退出到连接页，切换到移动数据，点「远程连接」。','已保存本机私网授权。退出到连接页，切换到移动数据，点「通过 Tailscale 连接」。')
s=s.replace('</style>',Path('menu61.css').read_text()+'</style>',1)
for a,b in [('文件传输、照片备份与存储空间','文件传输与照片备份'),('SIM 卡、套餐、断网恢复与 USB','唤醒、热点恢复与 SIM 卡'),('名称与密码、定时、设备管理','热点设置与接入设备'),('智能切换、网络质量与流量记录','网络切换、测速与流量'),('Clash 节点、订阅与广告过滤','节点、订阅与广告过滤'),('充电保护、监测、远程与备份','Tailscale 授权、充电与备份')]:
 s=s.replace(a,b)
from layout62 import layout
s=layout(s)
from layout63 import layout63
s=layout63(s)
# Match the adaptive launcher glyph in the management header.
import xml.etree.ElementTree as ET
android='{http://schemas.android.com/apk/res/android}'
mark=ET.parse('res/drawable/violet_mark.xml')
glyph='<svg viewBox="18 18 72 72" width="100%" height="100%" fill="none" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">'
for path in mark.findall('path'):
 glyph+='<path d="{}" stroke="{}" stroke-width="{}"/>'.format(*(path.get(android+k) for k in ('pathData','strokeColor','strokeWidth')))
start=s.index('<svg',s.index('<span class="logo">'))
s=s[:start]+glyph+'</svg>'+s[s.index('</svg>',start)+6:]
s=s.replace('</style>','header .brand .logo{background:linear-gradient(163deg,#ffffff52,#ffffff12 43%,transparent 44%),radial-gradient(circle at 83% 100%,#55f8ff70,transparent 46%),linear-gradient(135deg,#9164ff -25%,#414de8 50%,#007eca 125%);box-shadow:inset 0 1px 1px #ffffff66}header .brand .logo svg{width:100%;height:100%}</style>',1)
s=s.replace('</style>',Path('scene66.css').read_text()+'</style>',1)
s=s.replace('function logout(){','function logout(){window.reset66?.();',1)
s=s.replace('</script>',Path('scene66.js').read_text()+'</script>',1)
s=s.replace('id="remember" style','id="remember" checked style').replace('记住登录</label>','记住登录并自动进入首页</label>').replace('热点和远程密码分别加密保存，下次通过系统验证登录。','热点和远程分别加密保存。已解锁手机可直接管理红米，请仅在个人手机开启。').replace('使用指纹或系统验证','重试自动登录').replace('正在验证身份…','正在自动登录…').replace('后台自动锁定','后台会话超时').replace('在所选时间内切回应用可继续操作。共用手机建议保留 2 分钟。','超时后重新连接。已开启自动登录时无需再次输入密码。').replace('Violet 7.1','Violet 7.2').replace('客户端 7.1','客户端 7.2').replace('<em>7.1</em>','<em>7.2</em>')
Path("assets/panel.html").write_text(s)

qr=s[s.index('function wifiQr48('):s.index('let busy48=false')]
Path('assets/desk70.html').write_text(Path('desk70.html').read_text())
Path('assets/qr71.html').write_text(Path('qr71.html').read_text().replace('/*wifiQR*/',qr))
