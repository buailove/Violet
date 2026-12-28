from pathlib import Path
s=Path('../index.html').read_text()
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
 const timer=setTimeout(()=>{jobs.delete(id);fail(Error('请求超时，请检查热点连接'))},path==='/stage'?180000:25000);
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
assert 'rememberNext=$' in s and 'id="quickLogin"' in s
s=re.sub(r',signal:AbortSignal.timeout\([^)]*\)','',s)
assert 'await fetch(' not in s and "file31').files" not in s
Path("assets/panel.html").write_text(s)
