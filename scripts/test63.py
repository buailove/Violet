from pathlib import Path
from playwright.sync_api import sync_playwright
import zipfile,os
html=Path("manager/assets/panel.html").read_text()
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path=os.getenv('CHROMIUM'))
 for w,t in [(360,'light'),(412,'dark'),(320,'oled')]:
  p=b.new_page(viewport=dict(width=w,height=820),is_mobile=True,has_touch=True)
  p.set_default_timeout(2300)
  errors=[]
  p.on('pageerror',lambda e:errors.append(str(e)))
  p.route('**/*',lambda r:r.fulfill(content_type='text/html',body=html) if r.request.url=='https://violet.invalid/' else r.abort())
  p.goto('https://violet.invalid/')
  print(errors,flush=True)
  p.evaluate("""t=>{setTheme31(t);key='mock';$('login').hidden=true;$('home').hidden=false;planData={version:'7.9'};window.sample63={ssid:'Violet',password:'demo-only-TEST',security:2,band:3,running:true,width:0,channel:0,limit:0,isolation:true};window.req63=0;native31=async()=>{req63++;return sample63};selectTab(1);render48(sample63);lock48(false)}""",t)
  p.wait_for_timeout(420)
  p.screenshot(path='../ap-'+t+'.png')
  assert not p.is_visible('#width70')
  p.tap('#show48');p.wait_for_timeout(260)
  p.screenshot(path='../ask-'+t+'.png')
  assert p.evaluate('req63')==0 and p.is_visible('#yes63')
  p.tap('#no63');assert p.evaluate('req63')==0
  p.tap('#show48');p.tap('#yes63');p.wait_for_selector('#secret48')
  assert p.evaluate("$('secret48').textContent===sample63.password")
  p.evaluate('()=>conceal63()')
  assert p.evaluate("!guard63.open&&!$('secret48').textContent")
  p.tap('#qr48');p.tap('#yes63');p.wait_for_selector('#code48')
  assert p.evaluate("$('code48').width===390")
  p.tap('#hide48')
  assert p.evaluate("$('code48').width===0")
  p.evaluate("()=>{native31=()=>new Promise(r=>window.delayed=r)}")
  p.tap('#show48');p.tap('#yes63');p.tap('#no63')
  p.evaluate("()=>delayed(sample63)")
  assert p.evaluate("!guard63.open&&!$('secret48').textContent")
  p.tap('#adv70 summary');assert p.is_visible('#width70')
  assert p.evaluate('document.documentElement.scrollWidth<=innerWidth')
  assert not errors,errors
  print(w,t,'passed',flush=True);p.close()
 b.close()
