"""Smoke test the web navigation using Playwright and a local Chromium."""
import os
from pathlib import Path

from playwright.sync_api import sync_playwright

page_html = (Path(__file__).resolve().parents[1] / "ota/index.html").read_text()
with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.getenv("CHROMIUM"))
    page = browser.new_page(viewport={"width": 360, "height": 760})
    errors = []
    page.on("pageerror", lambda err: errors.append(str(err)))
    page.route("**/*", lambda route: route.fulfill(content_type="text/html", body=page_html)
               if route.request.url == "https://violet.invalid/" else route.abort())
    page.goto("https://violet.invalid/")
    page.evaluate("()=>{$('login').hidden=true;$('home').hidden=false;selectTab(0)}")
    assert page.locator("nav button").all_text_contents() == ["首页", "更多"]
    for index, target in enumerate(["ap48", "clients74", "smart49", "clashBox"]):
        page.click("nav button:first-child")
        page.locator("#tools74 button").nth(index).click()
        assert page.is_visible("#" + target)
    page.click("nav button:last-child")
    for group in (6, 1, 4, 2, 3, 7):
        page.click(f"#group74_{group}")
        assert page.is_visible(f"#panel74_{group}")
        assert page.locator("#more74>div:visible").count() == 1
    for width in (320, 360, 390, 768, 1024):
        page.set_viewport_size({"width": width, "height": 780})
        for view in range(8):
            page.evaluate("n=>selectTab(n)", view)
            assert page.evaluate("()=>document.documentElement.scrollWidth<=innerWidth"), (width, view)
    assert not errors, errors
    browser.close()
