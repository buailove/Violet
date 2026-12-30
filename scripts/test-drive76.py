from pathlib import Path
import os
from playwright.sync_api import sync_playwright

root=Path(__file__).resolve().parents[1]
with sync_playwright() as pw:
    browser=pw.chromium.launch(executable_path=os.getenv('CHROMIUM'))
    for path in ['ota/index.html','manager/assets/panel.html']:
        p=browser.new_page(viewport={'width':350,'height':755},has_touch=True,is_mobile=True)
        p.set_default_timeout(3000)
        errors=[]
        p.on('pageerror',lambda e:errors.append(str(e)))
        p.route('**/*',lambda r:r.fulfill(content_type='text/html',body=(root/path).read_text()) if r.request.url=='https://violet.invalid/' else r.abort())
        p.goto('https://violet.invalid/')
        p.evaluate("""()=>{
          $('login').hidden=true;$('home').hidden=false;selectTab(5);
          key='mock';let on=false;
          let files=[{ID:'x',Name:'示例照片.jpg',Size:820000,Photo:true,Time:Date.now()},{ID:'y',Name:'<b>平面方案</b>.pdf',Size:1450000,Photo:false,Time:Date.now()}];
          const api=async(path,opt)=>{
            if(path.startsWith('/drive/chunk?')){
              const pos=Number(new URL(path,location.href).searchParams.get('offset'));
              window.attempts.push(pos);
              if(window.attempts.length===2)throw new TypeError('sample interruption');
              return new Response(JSON.stringify({next:pos+opt.body.size,file:{}}))
            }
            if(path==='/drive/on')on=true;
            if(path==='/drive/off')on=false;
            if(path==='/drive/remove')files=files.filter(f=>f.ID!==JSON.parse(opt.body).id);
            if(path==='/pick76')return new Response(JSON.stringify({message:'系统选择器'}));
            if(path.startsWith('/drive/put?'))return new Response(JSON.stringify({file:{}}));
            return new Response(JSON.stringify({on,files:on?files:[],free:4290000000,used:2270000}))
          };
          if(typeof callPanel==='function')callPanel=api;else window.fetch=api
        }""")
        p.click('#group74_8')
        p.once('dialog',lambda d:d.accept())
        p.click('#switch76')
        p.wait_for_selector('#files76 article')
        assert p.locator('#files76 article').count()==2 and not p.locator('#files76 b').count()
        if path.startswith('manager'):
            p.click('#photos76')
            assert '系统选择器' in p.inner_text('#status76')
        else:
            with p.expect_file_chooser() as choice:
                p.click('#send76')
            choice.value.set_files({'name':'sample.txt','mimeType':'text/plain','buffer':b'abc'})
            p.wait_for_function("()=>document.querySelector('#status76').textContent.includes('新增 1')")
            offsets=p.evaluate("""async()=>{
              window.attempts=[];
              const f=new File([new Uint8Array(8388627)],'test.bin');
              await upload77(f,false,driveSession76);
              return window.attempts;
            }""")
            assert offsets==[0,4194304,4194304,8388608],offsets
        p.click('#tabs76 button:last-child')
        assert p.locator('#files76 article').count()==1
        p.once('dialog',lambda d:d.accept())
        p.click('#files76 .danger')
        assert not p.locator('#files76 article').count()
        p.click('#tabs76 button:first-child')
        assert p.locator('#files76 article').count()==1
        for w in [320,360,768]:
            p.set_viewport_size({'width':w,'height':740})
            assert p.evaluate('()=>Math.max(document.body.scrollWidth,document.documentElement.scrollWidth)<=innerWidth')
        p.click('#switch76')
        assert not p.is_visible('#actions76')
        assert not errors,errors
        print(path,'passed')
        p.close()
    browser.close()
