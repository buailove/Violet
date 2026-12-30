from playwright.sync_api import sync_playwright
import os,zipfile
from pathlib import Path
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path=os.getenv('CHROMIUM','/tmp/chromium'))
 for w,h in [(360,780),(780,360),(320,640),(640,320),(412,900)]:
  p=b.new_page(viewport=dict(width=w,height=h),is_mobile=True,has_touch=True)
  errors=[]
  p.on('pageerror',lambda e:errors.append(str(e)))
  p.set_default_timeout(2000)
  p.set_content(zipfile.ZipFile('dist/VioletManager-7.1.apk').read('assets/desk70.html').decode())
  p.evaluate("""()=>{window.taps=[];window.Router={tap:k=>taps.push(k)};
  power(true,true,false);const s={ts:3000,tx:0,rx:0,level:'73',temp:324,count:2,ip:'local',up:'wlan0',more:{signal:-86,used:13.7,limit:100}};sample(s);sample({...s,ts:6000,tx:9000000,rx:1111111})}""")
  print(w,errors,p.evaluate('[document.body.scrollWidth,document.body.scrollHeight]'),flush=True)
  assert p.evaluate('document.body.scrollWidth<=innerWidth && document.body.scrollHeight<=innerHeight')
  p.screenshot(path='../desk-test-%s.png'%w)
  assert p.inner_text('#down')=='24.00' and p.inner_text('#balance')=='86.30 GB'
  p.locator('#clock').dblclick()
  assert p.evaluate('taps.includes("qr")')
  assert p.locator('canvas').count()==0
  assert not p.is_visible('#cast')
  p.evaluate("casting(true)")
  assert p.is_visible('#cast')
  p.evaluate("casting(false)")
  assert not p.is_visible('#cast')
  p.locator('#clock').click(delay=770)
  assert p.evaluate("taps.includes('admin')")
  p.evaluate("power(false,false,true);offline('重连')")
  assert p.inner_text('#down')=='—' and p.is_disabled('#share')
  assert not errors,errors
  p.close()
  p=b.new_page(viewport=dict(width=w,height=h),is_mobile=True,has_touch=True)
  p.on('pageerror',lambda e:errors.append(str(e)))
  p.set_content(zipfile.ZipFile('dist/VioletManager-7.1.apk').read('assets/qr71.html').decode())
  p.evaluate("render({security:1,password:'test-demo-only',ssid:'Violet'})")
  assert p.is_visible('#code') and p.inner_text('#name')=='Violet'
  assert p.evaluate("document.getElementById('code').width===390")
  p.evaluate("render({security:0,password:'',ssid:'Violet'})")
  assert not p.is_visible('#code')
  assert not errors,errors
  p.close()
