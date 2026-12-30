"""Exercise the real picker in the web page and the generated Android panel."""
import os
from pathlib import Path
from playwright.sync_api import sync_playwright

root = Path(__file__).resolve().parents[1]
with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.getenv("CHROMIUM"))
    for path in ["ota/index.html", "manager/assets/panel.html"]:
        page = browser.new_page(viewport={"width": 340, "height": 700}, has_touch=True, is_mobile=True)
        page.set_default_timeout(2500)
        errors = []
        page.on("pageerror", lambda e: errors.append(str(e)))
        page.route("**/*", lambda r: r.fulfill(content_type="text/html", body=(root / path).read_text())
                   if r.request.url == "https://violet.invalid/" else r.abort())
        page.goto("https://violet.invalid/")
        page.evaluate("""async()=>{
          $('login').hidden=true;$('home').hidden=false;selectTab(4);
          planData={version:'7.4'};key='mock';
          native31=async()=>({wifi:true,current:'sample',networks:
            ['sample','<b>test</b>','long'.repeat(8),'guest'].flatMap(name=>
              ['wpa2-psk','wpa3-sae'].map(security=>({name,security})))});
          await smart49('list');
          window.changes=0;$('net49').onchange=()=>window.changes++
        }""")
        page.evaluate("()=>setTheme31('dark')")
        page.tap('#net49')
        page.wait_for_selector('#picker75[open]')
        assert page.locator('#choices75 button').count() == 8
        assert page.evaluate("()=>$('picker75').scrollWidth<=$('picker75').clientWidth")
        assert page.locator('#choices75 b').count() == 0
        page.fill('#picker75 input','guest')
        assert page.locator('#choices75 button').count() == 2
        page.locator('#choices75 button').nth(1).tap()
        assert page.evaluate("()=>[$('net49').selectedIndex,changes]") == [7,1]
        page.click('#net49')
        page.fill('#picker75 input','missing')
        assert page.is_visible('#choices75 p')
        page.keyboard.press('Escape')
        page.wait_for_selector('#picker75:not([open])',state='attached')
        assert page.evaluate("()=>[$('net49').selectedIndex,changes]") == [7,1]
        page.evaluate("()=>$('editor').showModal()")
        page.click('#priority60')
        page.locator('#choices75 button').nth(2).click()
        assert page.input_value('#rate') == '20'
        assert not errors, errors
        print(path, 'passed')
        page.close()
    browser.close()
