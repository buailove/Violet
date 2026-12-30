from pathlib import Path
from playwright.sync_api import sync_playwright
import zipfile,os
html=zipfile.ZipFile('dist/VioletManager-6.3.apk').read('assets/panel.html').decode()
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path=os.getenv('CHROMIUM'))
 for w,t in [(360,'light'),(412,'dark'),(768,'oled')]:
  p=b.new_page(viewport=dict(width=w,height=820),is_mobile=True,has_touch=True)
  p.set_default_timeout(2000)
  errors=[]
  p.on('pageerror',lambda e:errors.append(str(e)))
  p.route('**/*',lambda r:r.fulfill(content_type='text/html',body=html) if r.request.url=='https://violet.invalid/' else r.abort())
  p.add_init_script('window.setInterval=()=>0')
  p.goto('https://violet.invalid/')
  print(errors,flush=True)
  p.evaluate("""(t)=>{setTheme31(t);key='example';wire={postMessage:s=>window.msg=JSON.parse(s)};poll31=()=>{};window.demo={ts:Date.now(),ip:'10.0.0.1',up:'rmnet_data1',tx:3245513,rx:50002,clients:[{ip:'10.0.0.2'}],monitor:true,auto:true,level:72,temp:303,lo:30,hi:80,total:900000,used:410000,today:{Down:432000000,Up:56000000},samples:Array.from({length:22},(_,i)=>({T:Date.now()-(21-i)*3000,D:1200000*i+500000*Math.sin(i*1.5),U:200000*i+60000*Math.cos(i)}))};draw(demo);linkSample(244);selectTab(0)}""",t)
  p.wait_for_timeout(300)
  p.screenshot(path='../home62'+t+'.png')
  p.tap('#fast62 button:first-child')
  assert p.evaluate('msg.path')=='/quick62'
  p.tap('#edit62');p.wait_for_timeout(240);p.screenshot(path='../layout62'+t+'.png')
  p.tap('#rows62 .item62:first-child button:last-child')
  p.tap('#rows62 .item62:nth-child(2) input')
  p.tap('#apply62')
  assert not p.is_visible('#routebox')
  assert p.evaluate("JSON.parse(localStorage.layout62).order[0]")=='metrics'
  p.tap('#fast62 button:last-of-type')
  assert not p.is_visible('#group74_1')
  p.tap('#return62')
  assert p.evaluate('tab')==0
  p.evaluate("()=>{selectTab(5);window.scrollTo(0,0)}")
  for n in [1,2,3,4,6,7,8]:
   p.evaluate("n=>document.getElementById('group74_'+n).click()",n)
   assert p.is_visible('#return62') and not p.is_visible('#screen59')
   assert p.evaluate("()=>back62()&&tab===5")
  p.evaluate("()=>{selectTab(0);key='session';$('link28').dataset.via='remote';window.calls=[];callPanel=async(path,opt)=>{calls.push(JSON.parse(opt.body).action);return new Response('{}',{status:calls.length===2?200:503})}}")
  p.evaluate("async()=>{await request('status');try{await request('reboot')}catch{}}")
  assert p.evaluate("calls")==['status','status','reboot']
  assert p.evaluate("document.documentElement.scrollWidth<=innerWidth")
  assert not errors,errors
  print(w,t,"OK",flush=True);p.close()
 b.close()
