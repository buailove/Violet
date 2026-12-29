// Run node test-sampling.js after generating assets/panel.html.
const assert=require('node:assert/strict'),fs=require('node:fs');
const html=fs.readFileSync(__dirname+'/assets/panel.html','utf8');
const code=html.slice(html.indexOf('function sample47('),html.indexOf('async function livePeers61('));
const {sample47,rates61}=Function('bytes61','rate61',code+';return {sample47,rates61}')(n=>n+' B',n=>n+' B/s');
const snap=(at,Down,Up=0)=>({ok:true,at,ap:'wlan2',counting:{Enabled:true},peers:[{MAC:'a',Source:'独立 IPv4',HasBytes:true,Down,Up,Seconds:0}]});
const a=snap(1000,0),b=snap(5000,0),c=snap(9000,800,40);
assert.match(sample47(null,a),/等待/);
assert.match(sample47(a,b),/未观察/);
assert.match(rates61(a,b).a,/未观察/);
assert.match(sample47(b,c),/↓ 800 B ↑ 40 B/);
assert.match(rates61(b,c).a,/200 B.s.*10 B.s/);
assert.match(sample47(c,snap(13000,0)),/重新采样/);
assert.match(sample47(b,{...c,ap:'wlan1'}),/等待/);
assert.match(sample47(b,{...c,peers:[]}),/未读到/);
assert.match(sample47(b,{...c,ok:false}),/失败/);
assert.equal(sample47(b,{...c,counting:{Enabled:false}}),'');
assert.match(sample47(a,snap(18000,100)),/等待/);
console.log('Sampling tests passed');
const compare=Function('bytes61',html.slice(html.indexOf('let history48='),html.indexOf('function sample47('))+';return compare48')(n=>n+' B');
function tick(t,n=0){return compare(snap(t,n),{ip:'x',ts:t-1000,rx:0,tx:t*100})}
let result;
for(let i=1;i<=6;i++)result=tick(i*4000);
assert.match(result,/1600000 B.*16 秒.*0 B.*20 秒.*未计到/);
assert.match(tick(28000,256),/256 B.*增长/);
assert.match(tick(32000,0),/正在对照/);
assert.equal(compare(null,null),'');
for(let i=1;i<=30;i++)result=tick(i*4000);
assert.match(result,/64 秒.*68 秒/);
assert.match(tick(150000),/正在对照/);
console.log('Window tests passed')
