"""Test the signed APK panel without connecting to a phone."""
import os,zipfile
from pathlib import Path
from playwright.sync_api import sync_playwright
base=Path(__file__).resolve().parents[1]
with zipfile.ZipFile(base/'dist/VioletManager-5.9.apk') as z:
    html=z.read("assets/panel.html").decode()
with sync_playwright() as p:
    browser=p.chromium.launch(executable_path=os.getenv('CHROMIUM'))
    for width,theme in [(340,'light'),(412,'dark')]:
        page=browser.new_page(viewport={'width':width,'height':740},is_mobile=True,has_touch=True,color_scheme=theme)
        errors=[]
        page.on('pageerror',lambda e:errors.append(str(e)))
        page.route('**/*',lambda r:r.fulfill(content_type='text/html',body=html) if r.request.url=='https://violet.invalid/' else r.abort())
        page.goto('https://violet.invalid/')
        page.evaluate("""()=>{ $('login').hidden=true;$('home').hidden=false;key='mock';wire={postMessage:s=>window.sent59=JSON.parse(s)};selectTab(5)}""")
        page.tap('#screen59',timeout=3000)
        assert page.evaluate('sent59.path')=='/screen59'
        assert page.evaluate("document.documentElement.scrollWidth<=innerWidth")
        assert not errors,errors
        print(width,theme,'OK')
        page.close()
    browser.close()
