from pathlib import Path
def layout63(s):
 def sub(a,b):
  nonlocal s
  assert a in s,a
  s=s.replace(a,b,1)
 sub('</style>',Path('hotspot63.css').read_text()+'</style>')
 sub('WI-FI HOTSPOT','个人热点')
 for i,title,hint in [('adv70','高级设置','信道、带宽与上限'),('guestPanel72','访客与隔离','临时热点与设备隔离')]:
  a=s.index('<div id="'+i+'" hidden>')
  b=s.index('<div id="guestPanel72"' if i=='adv70' else '<label class="row">隐藏热点名称',a)
  raw=s[a:b]
  s=s[:a]+raw.replace('<div id="'+i+'" hidden>',f'<details id="{i}" hidden data-hint="{hint}"><summary>{title}<small>{hint}</small></summary>').rstrip().removesuffix('</div>')+'</details>\n'+s[b:]
 sub('8–63 位可打印 ASCII 字符','8–63 位字母、数字或符号')
 sub('保存后所有设备会断开。请先记好新名称与密码，重新连接并在 3 分钟内确认，否则红米将尝试恢复原设置。','保存会断开所有设备。请记好新名称与密码，重连后 3 分钟内确认，否则将尝试恢复原设置。')
 s=s.replace("txt('read48',","txt('read48label',")
 sub("clearTimeout(timeout48);$('share48').hidden=true;$('code48').width=0;txt('secret48','')","clean63();if(guard63.open)guard63.close()")
 sub("loaded48=true;txt('ssid48',v.ssid);","""loaded48=true;txt('ssid48',v.ssid);
 for(const d of [$('adv70'),$('guestPanel72')]){d.open=false;d.querySelector('summary small').textContent=d.dataset.hint}""")
 sub("const id=stamp48;lock48(true);if(action!=='state'){hide48();","""const id=stamp48,sensitive=action==='qr'||action==='share',epoch=epoch63;
 if(sensitive&&(!guard63.open||op63!==action||document.hidden))return;
 lock48(true);if(action!=='state'&&!sensitive){hide48();""")
 sub("if(id!==stamp48)return;\n  if(v.error)","if(id!==stamp48||sensitive&&(epoch!==epoch63||!guard63.open||document.hidden))return;\n  if(v.error)")
 sub("if(document.hidden||![1,4].includes(tab))return;","if(!sensitive||document.hidden||tab!==1||!guard63.open||epoch!==epoch63)return;")
 sub("txt('secret48',action==='qr'?v.ssid:v.password);$('share48').hidden=false;timeout48=setTimeout(hide48,30000)","txt('secret48',action==='qr'?'':v.password);reveal63(action==='qr')")
 sub("if(id===stamp48&&action!=='state'){","""if(sensitive){
   if(guard63.open&&epoch===epoch63){txt('note63',e.message||'暂时无法读取');txt('yes63','重试');$('yes63').disabled=false}
   return
  }
  if(id===stamp48&&action!=='state'){""")
 a=s.index("$('show48').onclick=");b=s.index("$('hide48').onclick=",a)
 s=s[:a]+Path('hotspot63.js').read_text()+'\n'+s[b:]
 sub("const d=document.querySelector('dialog[open]');if(d){d.close();return true}","if(guard63.open){hide48();return true}const d=document.querySelector('dialog[open]');if(d){d.close();return true}")
 return s
