ObjC.import('Cocoa')
ObjC.import('WebKit')
var violetApp = $.NSApplication.sharedApplication
violetApp.setActivationPolicy(0)
var bar = $.NSMenu.alloc.initWithTitle('Violet Pad')
function menu(name, rows){
 var group=$.NSMenuItem.alloc.init
 var sub=$.NSMenu.alloc.initWithTitle(name)
 for(var i=0;i<rows.length;i++){
  var r=rows[i]
  if(!r){sub.addItem($.NSMenuItem.separatorItem);continue}
  sub.addItemWithTitleActionKeyEquivalent(r[0],r[1],r[2])
 }
 group.submenu=sub
 bar.addItem(group)
}
menu('Violet Pad',[['隐藏 Violet Pad','hide:','h'],null,['退出 Violet Pad','terminate:','q']])
menu('编辑',[['撤销','undo:','z'],null,['剪切','cut:','x'],['拷贝','copy:','c'],['粘贴','paste:','v'],['全选','selectAll:','a']])
menu('窗口',[['最小化','performMiniaturize:','m'],['缩放','performZoom:',''],['关闭窗口','performClose:','w']])
violetApp.mainMenu=bar
ObjC.registerSubclass({name:'VioletLifecycle',superclass:'NSObject',methods:{
 'applicationShouldTerminateAfterLastWindowClosed:':{types:['bool',['id']],implementation:function(sender){return true}}
}})
var lifecycle=$.VioletLifecycle.alloc.init
violetApp.delegate=lifecycle
var visible=$.NSScreen.mainScreen.visibleFrame
var rect=$.NSMakeRect(0,0,Math.min(1180,visible.size.width-40),Math.min(820,visible.size.height-60))
var win=$.NSWindow.alloc.initWithContentRectStyleMaskBackingDefer(rect,15,2,false)
win.title='Violet Pad  ·  红米管理'
win.releasedWhenClosed=false
win.minSize=$.NSMakeSize(500,480)
var cfg=$.WKWebViewConfiguration.alloc.init
cfg.websiteDataStore=$.WKWebsiteDataStore.nonPersistentDataStore
var web=$.WKWebView.alloc.initWithFrameConfiguration(rect,cfg)
web.autoresizingMask=18
win.contentView=web
win.center
win.makeKeyAndOrderFront(null)
violetApp.activateIgnoringOtherApps(true)
try{violetApp.applicationIconImage=$.NSImage.alloc.initWithContentsOfFile(VIOLET_ICON)}catch(e){}
web.loadRequest($.NSURLRequest.requestWithURL($.NSURL.URLWithString(VIOLET_URL)))
violetApp.run
