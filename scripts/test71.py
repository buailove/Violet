from pathlib import Path
from playwright.sync_api import sync_playwright
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path=__import__('os').environ.get('CHROMIUM','/tmp/chromium'))
 for w,h in [(360,800),(320,640),(780,360)]:
  p=b.new_page(viewport=dict(width=w,height=h),is_mobile=True,has_touch=True)
  p.set_default_timeout(2200)
  errors=[]
  p.on('pageerror',lambda e:errors.append(str(e)))
  p.on('dialog',lambda d:d.accept())
  p.route('**/*',lambda r:r.fulfill(content_type='text/html',body=__import__('zipfile').ZipFile('dist/VioletManager-7.1.apk').read('assets/panel.html').decode()))
  p.goto('https://violet.invalid/')
  print(errors,flush=True)
  p.evaluate("""()=>{nextTry=Infinity;key='mock';$('login').hidden=true;$('home').hidden=false;selectTab(0);
  points=[{d:21.68,u:3.45,t:12000,dt:4000}];last={ts:12000,clients:[{}],temp:321,level:'86',charge:true};linkLast28=performance.now();
  planData={version:'7.9',received50:Date.now(),radio:{rsrp:-83},home49:{enabled:true,profile:{name:'test'}}};
  localStorage.plan4='{"gb":100}';txt('route31','移动网络');txt('down','21.68');txt('up','3.45');txt('cycle4','本期剩余估算');txt('balance4','56.24 GB');
  window.mock={Primary:2,Mode:0,Auto:true,Return:true,Quota:[0,0],USB:true,Heal:true};
  native31=async(path,raw)=>{if(path==='hotspot')return {ssid:'Violet',password:'sample-test',security:1};if(path!=='enhance')return {};let o=JSON.parse(raw);if(o.plan)mock=o.plan;return {Plan:mock,USB:'DISCONNECTED',Cards:[]}};
  }""")
  p.click('#pick66');p.screenshot(path=f'../sheet{w}.png')
  for i,m in enumerate([3,3,1,2,1,2]):
   if i:p.click('#pick66')
   p.locator('#list66 button').nth(i).click();p.click('#apply66')
   assert not p.is_visible('#scene66'),(errors,p.inner_text('#note66'))
   assert p.evaluate('mock.Mode')==m and p.evaluate('mock.USB&&mock.Heal&&mock.Primary===2')
  p.evaluate('linkSample(12)');p.tap('#display66');assert p.inner_text('#value660')=='21.68 Mbps';p.screenshot(path=f'../clock{w}.png')
  p.evaluate('bytes13=true');p.wait_for_timeout(1100);assert p.inner_text('#value660')=='2.71 MB/s'
  assert p.evaluate("$('clock66').scrollWidth<=$('clock66').clientWidth")
  p.locator('#center66').dblclick();assert p.is_visible('#qr66')
  p.evaluate('conceal63()');assert p.evaluate("$('qr66').width===0&&!$('clock66').open")
  p.tap('#display66');p.evaluate("linkLast28=null");p.wait_for_timeout(1200)
  assert p.inner_text('#value660')=='—'
  assert not errors,errors
  p.close()
