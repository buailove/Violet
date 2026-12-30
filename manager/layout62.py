from pathlib import Path
def layout(s):
    def swap(a,b):
        nonlocal s
        assert a in s,a
        s=s.replace(a,b,1)
    a=s.index("function order60(v){")
    b=s.index("selectTab(0);",a)
    s=s[:a]+Path("deck62.js").read_text()+s[b:]
    swap("</style>",Path('deck62.css').read_text()+"</style>")
    swap("order60(localStorage.order60||'route')","if(!localStorage.layout62&&localStorage.order60)order60(localStorage.order60);else save62();")
    swap("order:localStorage.order60,plan:","layout62,order:localStorage.order60,plan:")
    swap("order60(b.order||'route');","if(valid62(b.layout62)){layout62=b.layout62;save62()}else order60(b.order||'route');")
    swap("tab=i;txt('title'", """if(i!==0&&i!==5&&(tab===0||tab===5)){from62=tab;scroll62=window.scrollY}
 nav62(i);tab=i;txt('title'""")
    swap("else if(i!==0&&i!==5)$('group74_'+i).scrollIntoView({block:'start'});","else if(i!==0&&i!==5)window.scrollTo(0,0);")
    swap("if(m.event==='manual43'||","if(m.event==='network62'){network62();return} if(m.event==='manual43'||")
    swap("window.ononline=refresh","window.ononline=network62")
    swap("请求超时，请检查热点连接","响应超时，请检查当前网络")
    swap("?65000:25000","?72000:34000")
    swap("const session=key;const r=await callPanel('/api',","const session=key;const once62=()=>callPanel('/api',")
    swap("if(session!==key)throw Error('会话已更新');if(r.status===429)", """let r=await once62();
 if(session===key&&key&&action==='status'&&isPrivate28()&&[503,504].includes(r.status)){
  const login62=$('home').hidden;
  if(login62)txt('error','私网暂时未响应，正在重试一次…');
  await new Promise(resolve=>setTimeout(resolve,1250));
  if(session!==key||!key||document.hidden)throw Error('连接中断，请重新登录');
  if(login62)rememberNext=$('remember').checked;
  r=await once62()
 }
 if(session!==key)throw Error('会话已更新');
 if(r.status===403)throw Error('访问被拒绝，请核对本机私网授权');
 if(r.status===429)""")
    swap("if(!r.ok)throw Error(r.status===409?", """if(r.status===503||r.status===504)throw Error((await r.json().catch(()=>({}))).err||'红米暂时不可达');if(!r.ok)throw Error(r.status===409?""")
    swap("function logout(){","function logout(){if($('layout62')?.open)$('layout62').close();")
    swap("if(action==='wake79'||reboot||ap)setTimeout", "if(action==='wake79'||reboot||ap)setTimeout")
    return s
