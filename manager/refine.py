from pathlib import Path

def refine(s):
    s=s.replace('Violet 4.0','Violet 6.6').replace('客户端 4.0','客户端 6.6').replace('</style>',Path('refine.css').read_text()+'</style>',1)
    s=s.replace('</span>Violet 6.6 <small>','</span>Violet <em>6.6</em><small>',1)
    s=s.replace('<h1 id="title">','<div class="heading41"><h1 id="title">').replace('id="sample"></span></div>','id="sample"></span></div></div>',1)
    s=s.replace('>延迟</small><b id="ms28"', '>管理延迟</small><b id="ms28"')
    icons={'0':'M3 4h7v7H3zM14 4h7v4h-7zM3 15h7v5H3zM14 12h7v8h-7z','4':'M2 8Q12 -1 22 8M5.7 12q6.6-6 13 0M9 16q3-3 6 0M12 20h.01','1':'M11 17H4a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h13a2 2 0 0 1 2 2v1M8 17v3M5 20h6M15 10h7v11h-7zM18 18h1','2':'M2 7l10-5 10 5-10 5zM2 12l10 5 10-5M2 17l10 5 10-5','3':'M3 7h4m4 0h10M3 17h10m4 0h4M11 7a2 2 0 1 1-4 0 2 2 0 1 1 4 0M17 17a2 2 0 1 1-4 0 2 2 0 1 1 4 0'}
    for n,path in icons.items():
        k=f'data-tab="{n}">'
        s=s.replace(k,k+f'<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="{path}"/></svg>',1)
    a=s.index('<svg',s.index('id="routebox"'));b=s.index('</svg>',a)+6
    wave='<svg viewBox="0 0 240 210" aria-hidden="true" preserveAspectRatio="none" fill="none"><defs><linearGradient id="wave41"><stop stop-color="#66dcff" stop-opacity="0"/><stop offset="1" stop-color="#82f2ed" stop-opacity=".63"/></linearGradient></defs>'
    for i in range(27):
        wave+=f'<path stroke="url(#wave41)" stroke-width=".8" d="M0 {146+i*2} C105 {150-i*3} 108 {-28+i*7} 171 {29+i*3} S226 {52+i*3} 260 {-23+i*5}"/>'
    s=s[:a]+wave+'</svg>'+s[b:]
    s=s.replace(' }poll31();overview(s);',""" }
 txt('caption',s.ip||'热点未开启');
 poll31();overview(s);""")
    s=s.replace("+' · 依据红米默认网络'","+' · 按默认网络推断'").replace("+' · 按默认网络推断'","")
    s=s.replace('<b id="estimate29"></b><br><small id="budget29"></small><br><small>', '<details><summary><b id="estimate29"></b></summary><small id="budget29"></small><br><small>').replace('请以运营商账单为准。</small></div>','请以运营商账单为准。</small></details></div>',1)
    s=s.replace("txt('online60',","$('online60').dataset.ok=c.Probe&&!e.Hot&&q.Online?'yes':'no';txt('online60',")
    s=s.replace('先在红米上连接一次家庭 Wi-Fi，保留自动连接。开启后会打开默认卡移动数据作为备用，可能产生流量费用。无需填写 Wi-Fi 密码。','先在红米保存家庭 Wi-Fi。开启后将启用备用移动数据，可能产生流量费用。')
    s=s.replace('只读检查红米的网络和转发规则，不切换线路。','仅读取线路信息，不改变连接。')
    a=s.index('<section class="wide" id="q60"');b=s.index('</section>',a)+10
    block=s[a:b];s=s[:a]+s[b:]
    s=s.replace('<section id="login">','<div id="verify43" role="status">正在验证身份…</div><section id="login">')
    s=s.replace('Violet 6.6 · 网络管理','登录管理面板').replace('<br>使用 Violet 2.1 管理员密码。','').replace('按连接方式分别加密保存，下次用指纹或锁屏密码验证','热点和远程密码分别加密保存，下次通过系统验证登录。')
    s=s.replace('重试快捷登录','使用指纹或系统验证').replace('<p id="error" class="warn"></p></section>','<p id="error" class="warn"></p><button id="back43" type="button">返回连接页</button></section>',1)
    s=s.replace("if(m.event==='available'||m.event==='forgot')", """if(m.event==='manual43'||m.event==='forgot')document.body.classList.remove('waiting43');
 if(m.event==='manual43'){ $('quickLogin').hidden=false;return }
 if(m.event==='available'||m.event==='forgot')""")
    s=s.replace("$('quickLogin').onclick=()=>","$('back43').onclick=()=>wire.postMessage(JSON.stringify({id:'0',path:'/back43'}));$('quickLogin').onclick=()=>")
    s=s.replace("key='🔒';refresh()", "key='🔒';refresh().finally(()=>document.body.classList.remove('waiting43'))")
    return s.replace('window.scrollTo(0,0)', 'window.scrollTo(0,0);document.body.scrollTop=0').replace('<section id="smart49"',block+'\n<section id="smart49"',1)
