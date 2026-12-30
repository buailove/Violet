def adapt(s):
    def change(a,b):
        nonlocal s
        assert s.count(a)==1,a
        s=s.replace(a,b)
    change('<div class="hubgrid70"><label>卡 1', '''<div id="single51" hidden>
<small>切卡已锁定。可设置本机移动套餐提醒，按红米全部移动流量估算，不区分换卡前后的用量。</small>
<button type="button" id="plan51">设置移动套餐提醒</button></div>
<div id="dual51"><div class="hubgrid70"><label>卡 1''')
    change('不保证自动停用超额套餐。</small>', '不保证自动停用超额套餐。</small></div>')
    change('<div id="power70"></div>', '<div id="power70"></div><small>容量与循环次数来自系统电量计，仅供参考。</small>')
    change('保存控制中心设置</button>', '保存控制中心设置</button><small id="verify51" role="status"></small>')
    change("function clear70(){","function clear70(){txt('verify51','');")
    change('function view70(v){',r"""function same51(a,b){
 return !!b&&a.Mode===b.Mode&&a.Primary===b.Primary&&flags70.every(k=>!!a[k]===!!b[k])&&[0,1].every(i=>a.Quota[i]===b.Quota?.[i])
}
function usb51(raw){
 const parts=(raw||'').split('·').map(s=>s.trim()).filter(Boolean);
 const state=parts.shift();
 const name={DISCONNECTED:'未连接 USB 数据线',CONNECTED:'USB 已连接',CONFIGURED:'USB 已配置'}[state]||state||'USB 状态未知';
 return [name,...parts.filter(s=>!(state==='DISCONNECTED'&&/^(rndis|usb|ncm)\d+ 链路未知$/.test(s)))].join(' · ')
}
function status51(v){
 if(v.Cards?.length)return v.Message;
 const raw=v.MobileError||'';
 const m=raw.match(/SIM ([12]) · 已识别/);
 return m&&raw.includes('未插卡')?'仅识别到 SIM '+m[1]+' · 卡槽只读，完整订阅不可用':v.Message
}
$('plan51').onclick=()=>{
 if($('plan4').dataset.view==='0')selectTab(0);
 if($('planForm').hidden)$('edit4').click();
 $('plan4').scrollIntoView({block:'center'})
};
$('controls70').addEventListener('input',()=>txt('verify51','设置有改动，尚未保存'));
function view70(v){
 const dual=v.Cards?.length===2;
 $('dual51').hidden=!dual;$('single51').hidden=dual;
 txt('verify51','已读取服务端配置');
""")
    change("txt('power70',v.Power);txt('usb70',v.USB);","""txt('power70',(v.Power||'').replace(/^Good/,'电池状态正常').replace('满充容量约为设计值','系统估算满充容量约为设计值'));txt('usb70',usb51(v.USB));""")
    change("if(action==='status70')view70(v);","""if(action==='status70'){view70(v);v.Message=status51(v)}
 if(action==='plan70'){
  txt('verify51','保存请求已返回，正在回读…');
  const check=await native31('enhance',JSON.stringify({action:'status70'}));
  if(id!==request70)return;
  if(!same51(args.plan,check.Plan))throw Error('保存后未能核对设置，请重新读取状态');
  view70(check);v.Message='保存成功 · 已回读核对';txt('verify51',v.Message)
 }""")
    change("if(id===request70)txt('feedback70',e.message||'请求未确认，请重新读取')","""if(id===request70){const msg=e.message||'请求未确认，请重新读取';txt('feedback70',msg);if(action==='plan70')txt('verify51',msg)}""")
    change("if(plan.Restart&&!plan.Heal)", """if($('dual51').hidden&&(plan.Auto||plan.Return||plan.Quota.some(n=>n>0))){
  if(!confirm('当前无法使用双卡策略。是否停用自动切卡、主卡回切并清除原双卡额度？取消可保留原配置。'))return;
  plan.Auto=false;plan.Return=false;plan.Quota=[0,0]
 }
 if(plan.Restart&&!plan.Heal)""")
    return s
