package cn.violet.manager2;
import android.app.*;
import android.hardware.biometrics.BiometricPrompt;
import android.security.keystore.KeyGenParameterSpec;
import android.security.keystore.KeyProperties;
import javax.crypto.Cipher;
import android.os.*;
import android.net.*;
import android.view.*;
import android.widget.*;
import android.content.*;
import android.graphics.drawable.*;
import android.webkit.*;
import org.json.*;
import java.io.*;
import java.net.*;
import java.util.*;
import java.util.concurrent.*;
import javax.net.ssl.*;
import java.nio.charset.StandardCharsets;
public class Main extends Activity{
 ConnectivityManager cm;SharedPreferences pref;
 LinearLayout screen;EditText ip,entry;TextView status,go;WebView web;WebMessagePort port;
 volatile int gen;long away;Network network;String host,expected;String stageId,stageAuth;
 final ExecutorService pool=Executors.newFixedThreadPool(3);
 static final String BASE="https://violet.invalid/";
 int purple=0xff285fd2,ink=0xff1a2140,slate=0xff55617b;
 int d(int n){return Math.round(n*getResources().getDisplayMetrics().density);}
 void bg(View v,int c,int r){GradientDrawable g=new GradientDrawable();g.setColor(c);g.setCornerRadius(d(r));v.setBackground(g);}
 void add(View v,int gap){LinearLayout.LayoutParams p=new LinearLayout.LayoutParams(-1,-2);p.bottomMargin=d(gap);screen.addView(v,p);}
 TextView text(String s,int size,int color,int gap){TextView t=new TextView(this);t.setText(s);t.setTextSize(size);t.setTextColor(color);t.setLineSpacing(d(3),1);add(t,gap);return t;}
 TextView button(String s,View.OnClickListener l){TextView t=text(s,16,-1,12);bg(t,purple,16);t.setGravity(17);t.setPadding(0,d(14),0,d(14));t.setOnClickListener(l);return t;}
 EditText input(String hint){EditText v=new EditText(this);v.setHint(hint);v.setTextColor(ink);v.setHintTextColor(slate);v.setTextSize(17);v.setSingleLine();v.setInputType(0x91);v.setPadding(d(15),d(14),d(15),d(14));bg(v,paper,14);add(v,15);return v;}
 boolean defaultRoute,dark,launching;
 int paper,canvas;
 void palette(){
  dark=(getResources().getConfiguration().uiMode&48)==32;
  ink=dark?0xffeaf2ff:0xff16263b;slate=dark?0xffadc0d7:0xff506482;
  paper=dark?0xff152132:0xffffffff;canvas=dark?0xff09111d:0xfff1f4f8;
 }
 TextView choice(String label,View.OnClickListener cb){
  TextView t=button(label,cb);bg(t,paper,14);t.setTextColor(ink);t.setTextSize(15);return t;
 }
 void disclosure(String label,int from){
  int end=screen.getChildCount();
  for(int i=from;i<end;i++)screen.getChildAt(i).setVisibility(View.GONE);
  TextView t=choice(label+"   ＋",null);
  screen.removeView(t);screen.addView(t,from);
  t.setOnClickListener(v->{
   boolean show=screen.getChildAt(from+1).getVisibility()!=View.VISIBLE;
   for(int i=from+1;i<=end;i++)screen.getChildAt(i).setVisibility(show?View.VISIBLE:View.GONE);
   t.setText(label+(show?"   －":"   ＋"));
  });
 }
 void option(String name,String title,boolean initial){
  Switch t=new Switch(this);t.setText(title);t.setTextColor(ink);t.setTextSize(15);t.setPadding(d(12),d(14),d(12),d(14));bg(t,paper,14);
  t.setChecked(pref.getBoolean(name,initial));add(t,10);
  t.setOnCheckedChangeListener((v,on)->{
   if(on&&name.equals("strong43")&&getSystemService(android.hardware.biometrics.BiometricManager.class).canAuthenticate(android.hardware.biometrics.BiometricManager.Authenticators.BIOMETRIC_STRONG)!=0){
    t.setChecked(false);tell("请先在系统中设置指纹或其他强生物识别");return;
   }
   pref.edit().putBoolean(name,on).apply();
  });
 }
 void showOptions(){
  launching=false;
  for(int i=0;i<screen.getChildCount();i++){
   View child=screen.getChildAt(i);
   if("cancel43".equals(child.getTag()))child.setVisibility(View.GONE);
   if("options43".equals(child.getTag()))child.setVisibility(View.VISIBLE);
  }
 }
 void startup(){
  launching=true;
  for(int i=0;i<screen.getChildCount();i++){
   View child=screen.getChildAt(i);
   if(i>1&&child!=status&&child.getVisibility()==View.VISIBLE){child.setTag("options43");child.setVisibility(View.GONE);}
  }
  choice("取消自动连接",v->home("已取消自动连接",false)).setTag("cancel43");
 }

 boolean vpnOn(){
  Network active=cm.getActiveNetwork();
  NetworkCapabilities caps=active==null?null:cm.getNetworkCapabilities(active);
  return caps!=null&&caps.hasTransport(NetworkCapabilities.TRANSPORT_VPN);
 }
 Network wifi(){
  for(Network n:cm.getAllNetworks()){NetworkCapabilities c=cm.getNetworkCapabilities(n);if(c!=null&&c.hasTransport(NetworkCapabilities.TRANSPORT_WIFI)&&!c.hasTransport(NetworkCapabilities.TRANSPORT_VPN))return n;}return null;
 }
 String gateway(Network n){if(n==null)return "";LinkProperties p=cm.getLinkProperties(n);if(p==null)return "";
 for(RouteInfo r:p.getRoutes())if(r.isDefaultRoute()&&r.getGateway() instanceof Inet4Address)return r.getGateway().getHostAddress();return "";}
 boolean self66(String s){return "127.0.0.1".equals(s);}
 boolean local(String s){if(self66(s))return true;
 try{return s.matches("[0-9]{1,3}([.][0-9]{1,3}){3}")&&InetAddress.getByName(s).isSiteLocalAddress()&&s.equals(InetAddress.getByName(s).getHostAddress());}catch(Exception e){return false;}}
 public void onConfigurationChanged(android.content.res.Configuration c){super.onConfigurationChanged(c);if(web==null&&entry==null&&go!=null&&go.isEnabled()&&dark!=((c.uiMode&48)==32))home(status.getText().toString(),false);}
 final Handler netHandler62=new Handler(Looper.getMainLooper());
 final Runnable changed62=()->{if(web!=null&&away==0)signalLogin("network62");};
 final ConnectivityManager.NetworkCallback changes62=new ConnectivityManager.NetworkCallback(){
  void notifyChange(){netHandler62.removeCallbacks(changed62);netHandler62.postDelayed(changed62,950);}
  public void onAvailable(Network n){notifyChange();}
  public void onLost(Network n){notifyChange();}
  public void onLinkPropertiesChanged(Network n,LinkProperties p){notifyChange();}
 };
 public void onCreate(Bundle b){super.onCreate(b);cm=getSystemService(ConnectivityManager.class);pref=getSharedPreferences("violet",0);try{cm.registerDefaultNetworkCallback(changes62);}catch(RuntimeException ignored){}home("",true);}
 void attach(View v){FrameLayout root=new FrameLayout(this);root.setBackgroundColor(canvas);
 root.setOnApplyWindowInsetsListener((q,i)->{android.graphics.Insets a=i.getInsets(WindowInsets.Type.systemBars()|WindowInsets.Type.displayCutout()|WindowInsets.Type.ime());q.setPadding(a.left,a.top,a.right,a.bottom);return WindowInsets.CONSUMED;});root.addView(v,new FrameLayout.LayoutParams(-1,-1));setContentView(root);getWindow().getDecorView().setSystemUiVisibility(dark?0:8208);root.requestApplyInsets();}
 static final String ALIAS="cn.violet.manager2.login.1";
 CancellationSignal prompt;
 String unlocked;
 void tell(String msg){Toast.makeText(this,msg,Toast.LENGTH_LONG).show();}
 java.security.KeyStore store() throws Exception{
  java.security.KeyStore ks=java.security.KeyStore.getInstance("AndroidKeyStore");ks.load(null);return ks;
 }
 void forgetLogin(){forgetLogin(tail(host));}
 void forgetLogin(boolean remote){
  if(!remote)Desk70.clear(pref);
  Monitor.Watch w=Monitor.current;if(w!=null&&remote==!w.peer.isEmpty())Monitor.stop(this);
  if(remote==tail(host))unlocked=null;
  String prefix=remote?"remote.":"";
  String alias=remote?ALIAS+".remote":ALIAS;
  pref.edit().remove(prefix+"encrypted").remove(prefix+"iv").apply();
  try{store().deleteEntry(alias);}catch(Exception ignored){}
 }
 int timeoutMinutes(){return pref.getInt("lockMinutes",2);}
 void sendTimeout(){
  if(port!=null)port.postMessage(new WebMessage("{\"event\":\"timeout\",\"minutes\":"+timeoutMinutes()+"}"));
 }
 void signalLogin(String state){
  if(port!=null)try{port.postMessage(new WebMessage("{\"event\":\""+state+"\"}"));}catch(Exception ignored){}
 }
 void verifyLogin(int g,String save){
  final boolean remote=tail(host);
  final String prefix=remote?"remote.":"",alias=remote?ALIAS+".remote":ALIAS;
  final String aad=host+"|"+expected+(remote?"|"+pref.getString("remotePeer",""):"");
  boolean saving=save!=null;
  if(g!=gen||prompt!=null||expected.isEmpty()||(!saving&&!pref.contains(prefix+"encrypted")))return;
  if(!saving)signalLogin("available");
  final CancellationSignal token=new CancellationSignal();
  try{
   java.security.KeyStore ks=store();
   javax.crypto.SecretKey k;
   if(saving){
    javax.crypto.KeyGenerator kg=javax.crypto.KeyGenerator.getInstance("AES","AndroidKeyStore");
    kg.init(new KeyGenParameterSpec.Builder(alias,KeyProperties.PURPOSE_ENCRYPT|KeyProperties.PURPOSE_DECRYPT)
     .setKeySize(256).setBlockModes("GCM").setEncryptionPaddings("NoPadding")
     .setUserAuthenticationRequired(true).setUserAuthenticationParameters(0,KeyProperties.AUTH_BIOMETRIC_STRONG|KeyProperties.AUTH_DEVICE_CREDENTIAL).build());
    forgetLogin();k=kg.generateKey();
   }else k=(javax.crypto.SecretKey)ks.getKey(alias,null);
   Cipher c=Cipher.getInstance("AES/GCM/NoPadding");
   if(saving)c.init(Cipher.ENCRYPT_MODE,k);
   else c.init(Cipher.DECRYPT_MODE,k,new javax.crypto.spec.GCMParameterSpec(128,Base64.getDecoder().decode(pref.getString(prefix+"iv",""))));
   boolean strict=pref.getBoolean("strong43",false);
   BiometricPrompt.Builder builder=new BiometricPrompt.Builder(this).setTitle(saving?"记住 Violet 登录":"解锁 Violet 管理")
    .setSubtitle((remote?"Tailscale  ·  ":"红米热点  ·  ")+host)
    .setAllowedAuthenticators(android.hardware.biometrics.BiometricManager.Authenticators.BIOMETRIC_STRONG|(strict?0:android.hardware.biometrics.BiometricManager.Authenticators.DEVICE_CREDENTIAL));
   if(strict)builder.setNegativeButton("取消",getMainExecutor(),(dialog,which)->{
    if(g==gen&&prompt==token){prompt=null;if(!saving)signalLogin("manual43");}
   });
   BiometricPrompt bp=builder.build();
   prompt=token;
   bp.authenticate(new BiometricPrompt.CryptoObject(c),token,getMainExecutor(),new BiometricPrompt.AuthenticationCallback(){
    public void onAuthenticationError(int error,CharSequence msg){
     if(g!=gen||prompt!=token)return;prompt=null;
     if(!saving)signalLogin("manual43");tell(saving?"未保存密码，本次登录仍然有效":"可输入管理密码登录，或重试快捷登录");
    }
    public void onAuthenticationSucceeded(BiometricPrompt.AuthenticationResult r){
     if(g!=gen||prompt!=token)return;prompt=null;
     try{
      Cipher op=r.getCryptoObject().getCipher();
      op.updateAAD(aad.getBytes(StandardCharsets.UTF_8));
      if(saving){
       String blob=Base64.getEncoder().encodeToString(op.doFinal(save.getBytes(StandardCharsets.UTF_8)));
       pref.edit().putString(prefix+"encrypted",blob).putString(prefix+"iv",Base64.getEncoder().encodeToString(op.getIV())).apply();
       tell("已记住登录，下次可用系统验证解锁");
      }else{
       unlocked=new String(op.doFinal(Base64.getDecoder().decode(pref.getString(prefix+"encrypted",""))),StandardCharsets.UTF_8);
       signalLogin("unlocked");
      }
     }catch(Exception ex){forgetLogin();signalLogin("forgot");tell(saving?"保存失败，本次登录仍有效":"请重新输入管理密码");}
    }
   });
  }catch(Exception ex){prompt=null;if(!saving)signalLogin("manual43");tell(saving?"未保存密码，请检查系统锁屏设置":"快捷登录不可用，请输入管理密码");}
 }
 Drive drive;
 void closePanel(){if(web!=null)web.setKeepScreenOn(false);gen++;drive=null;unlocked=null;if(prompt!=null){CancellationSignal old=prompt;prompt=null;old.cancel();}stageAuth=null;stageId=null;if(port!=null){port.close();port=null;}if(web!=null){WebView v=web;web=null;v.stopLoading();((ViewGroup)v.getParent()).removeView(v);v.destroy();}}
 void home(String note,boolean auto){
 closePanel();palette();launching=false;entry=null;away=0;ScrollView sc=new ScrollView(this);screen=new LinearLayout(this);screen.setOrientation(1);screen.setPadding(d(23),d(30),d(23),d(24));sc.addView(screen);attach(sc);
 TextView brand=text("Violet    7.1",23,-1,0);
 brand.setTypeface(android.graphics.Typeface.DEFAULT_BOLD);
 brand.setPadding(d(20),d(21),d(20),d(8));
 GradientDrawable head=new GradientDrawable(GradientDrawable.Orientation.LEFT_RIGHT,new int[]{0xff142847,0xff135675});
 float r=d(21);head.setCornerRadii(new float[]{r,r,r,r,0,0,0,0});brand.setBackground(head);
 TextView sub=text("Redmi Note 7 Pro    ·    "+(pref.contains("pin")?(pref.contains("remotePin")?"热点已绑定 · 私网已保存":"热点已绑定 · 私网未授权"):"等待首次配对"),14,0xffcaf2ea,22);
 sub.setPadding(d(20),0,d(20),d(21));
 GradientDrawable bottom=new GradientDrawable(GradientDrawable.Orientation.LEFT_RIGHT,new int[]{0xff142847,0xff135675});
 bottom.setCornerRadii(new float[]{0,0,0,0,r,r,r,r});sub.setBackground(bottom);
 String saved=pref.getString("host","");
 boolean bound=local(saved)&&pref.contains("pin");
 status=text(note,15,slate,12);
 if(bound){
  button("智能连接",v->smartConnect(true));
  text("优先连接红米热点，未匹配时尝试已授权的 Tailscale 私网。",14,slate,18);
  choice(pref.contains("remotePin")?"通过 Tailscale 连接":"设置 Tailscale 远程管理",v->{
   if(pref.contains("remotePin")){connectRemote();return;}
   String mine=vpnIP();
   new AlertDialog.Builder(this).setTitle("本机没有保存私网授权")
   .setMessage((tail(mine)?"本机 VPN 地址  "+mine:"未检测到可用的 Tailscale IPv4，请先开启 Tailscale。")+"\n\n两台手机开启同一 Tailscale 私网。主力手机连接红米热点，登录后到「更多 → 系统与电源 → 远程管理」点「检测私网」。若红米已授权本机，检测后会保存私网证书。否则请核对本机地址，再开启或更新授权。\n\n不在热点范围内时，请使用之前已授权的设备。")
   .setNegativeButton("关闭",null).setPositiveButton("连接热点", (d,k)->connect()).show();
  });
 }
 int security=0,manual=screen.getChildCount();
 text("热点地址  ·  HTTPS 8444",14,slate,8);
 ip=input("输入热点 IPv4 地址");String gw=gateway(wifi());
 ip.setInputType(android.text.InputType.TYPE_CLASS_PHONE);ip.setText(bound?saved:local(gw)?gw:"");
 if(!bound)button("在红米本机连接",v->{ip.setText("127.0.0.1");connect();});
 go=button(bound?"验证并连接":"连接并配对",v->connect());
 if(bound){
  disclosure("手动连接热点",manual);
  security=screen.getChildCount();
  option("start43","打开应用时智能连接",true);
  option("strong43","快捷登录仅用强生物识别",false);
  text("勾选记住登录后，可用指纹等系统验证进入。仅用强生物识别时不提供锁屏密码备用，仍可手动输入管理密码。",14,slate,15);
  text("热点  ·  "+saved,15,ink,5);
  if(pref.contains("remotePin"))text("私网  ·  "+pref.getString("remoteHost",""),15,ink,5);
  text("热点证书 SHA-256",13,slate,4);
  TextView fp=text(group(pref.getString("pin","")),12,slate,15);fp.setTypeface(android.graphics.Typeface.MONOSPACE);fp.setTextIsSelectable(true);
  if(pref.contains("remote.encrypted"))choice("清除远程登录密码",v->clear43(true));
  if(pref.contains("encrypted"))choice("清除热点登录密码",v->clear43(false));
 TextView forget=text("解除绑定",15,dark?0xffff9999:0xffae3545,20);forget.setPadding(0,d(7),0,d(7));forget.setOnClickListener(v->new AlertDialog.Builder(this).setTitle("解除本机绑定？").setMessage("请先确认能从红米读取正确指纹。下次连接需要重新核对。").setPositiveButton("解除",(a,w)->{forgetLogin(true);forgetLogin(false);Monitor.stop(this);Tile.clear(this);pref.edit().clear().apply();home("已解除绑定",false);}).setNegativeButton("取消",null).show());}
 if(bound)disclosure("登录与安全",security);
 else text("首次连接请先加入红米热点，再核对设备证书指纹。",14,slate,10);
 choice("远程控制红米  ·  RustDesk",v->Remote59.show(this));
 Local79.add(this);
 Migration.add(this);
 if(auto&&bound&&pref.getBoolean("start43",true)){
  startup();smartConnect(true);if(go.isEnabled())showOptions();
 }
 }
 void clear43(boolean remote){
  new AlertDialog.Builder(this).setTitle(remote?"清除远程密码？":"清除热点密码？").setMessage("下次需重新输入管理密码，设备绑定会保留。").setPositiveButton("清除",(a,w)->{forgetLogin(remote);home("已清除保存的密码",false);}).setNegativeButton("取消",null).show();
 }
 boolean remoteReady(){
  String mine=vpnIP();
  return tail(mine)&&mine.equals(pref.getString("remotePeer",""))&&tail(pref.getString("remoteHost",""))&&pref.getString("remotePin","").matches("[0-9a-f]{64}");
 }
 void smartConnect(boolean manual){
  if(!go.isEnabled())return;
  Network n=wifi();String saved=pref.getString("host",""),pin=pref.getString("pin","");
  if((self66(saved)||n!=null&&local(saved)&&saved.equals(gateway(n)))&&pin.matches("[0-9a-f]{64}")){
   host=saved;network=n;expected=pin;ip.setText(saved);checkServer(saved,n,pin,false,true);return;
  }
  if(remoteReady()){connectRemote();return;}
  if(manual)status.setText(pref.contains("remotePin")?"未匹配红米热点。请开启已授权的 Tailscale，或手动连接热点。":"本机未保存私网授权。请点下方「设置 Tailscale 远程管理」。");
 }
 String group(String h){return h.replaceAll("(.{8})(?!$)","$1 ").trim();}
 boolean tail(String s){
  try{if(s==null||!s.matches("100[.][0-9]{1,3}[.][0-9]{1,3}[.][0-9]{1,3}"))return false;
   InetAddress ip=InetAddress.getByName(s);int b=ip.getAddress()[1]&255;
   return ip instanceof Inet4Address&&b>=64&&b<=127&&s.equals(ip.getHostAddress());
  }catch(Exception e){return false;}
 }
 String vpnIP(){
  Network active=cm.getActiveNetwork();
  if(active==null)return "";
  NetworkCapabilities caps=cm.getNetworkCapabilities(active);
  LinkProperties props=cm.getLinkProperties(active);
  if(caps==null||!caps.hasTransport(NetworkCapabilities.TRANSPORT_VPN)||props==null)return "";
  for(LinkAddress a:props.getLinkAddresses()){
   String value=a.getAddress().getHostAddress();if(tail(value))return value;
  }
  return "";
 }
 void connectRemote(){
  if(!go.isEnabled())return;
  String s=pref.getString("remoteHost",""),pin=pref.getString("remotePin",""),peer=vpnIP();
  if(!tail(s)||!pin.matches("[0-9a-f]{64}")){status.setText("请先连接热点，在系统页授权远程管理。");return;}
  if(!tail(peer)){status.setText("未检测到 Tailscale 地址。请检查连接状态，并确认 Violet 管理没有被排除在 VPN 外。");return;}
  if(!peer.equals(pref.getString("remotePeer",""))){status.setText("当前地址 "+peer+" 与授权地址 "+pref.getString("remotePeer","")+" 不同。请通过热点重新授权。");return;}
  host=s;expected=pin;network=null;checkServer(s,null,pin,true);
 }
 void connect(){
 String s=ip.getText().toString().trim();Network n=wifi();
 if(!self66(s)&&n==null&&!(vpnOn()&&s.equals(pref.getString("host",""))&&pref.contains("pin"))){status.setText("请连接红米热点。使用移动数据时请点下方「远程连接」。");return;}
 if(!local(s)){status.setText("请填写局域网 IPv4 地址，不要带端口。");return;}
 String bound=pref.getString("host","");if(!bound.isEmpty()&&!s.equals(bound)){status.setText("地址与绑定记录不同，请先核对 Wi-Fi 和热点地址。若网关确已改变，解除绑定后重新验证。");return;}
 host=s;network=n;expected=pref.getString("pin","");checkServer(s,n,expected,false);
 }
 void checkServer(String s,Network n,String known,boolean remote){checkServer(s,n,known,remote,false);}
 void checkServer(String s,Network n,String known,boolean remote,boolean smart){
 int id=++gen;
 status.setText(remote?"正在验证 Tailscale 私网证书…":"正在验证红米热点证书…");go.setEnabled(false);ip.setEnabled(false);
 pool.execute(()->{
 Pin pin=new Pin(s,known);String result=remote?"私网连接失败，请确认两端 Tailscale 在线、允许入站且红米地址未变。":"无法连接。检查红米热点地址、8444 服务和手机本地网络权限。";
 boolean transportFailure=false;
 boolean preferDefault=self66(s)||remote||(!known.isEmpty()&&vpnOn());
 boolean selected=preferDefault;
 int attempts=!self66(s)&&!remote&&preferDefault&&n!=null?2:1;
 for(int i=0;i<attempts;i++){
  selected=preferDefault&&i==0;
  transportFailure=false;
  try(Socket raw=selected?new Socket(java.net.Proxy.NO_PROXY):n.getSocketFactory().createSocket()){
   raw.connect(new InetSocketAddress(s,8444),i==0&&attempts==2?3500:7000);raw.setSoTimeout(7000);
   try(SSLSocket sock=(SSLSocket)pin.factory().createSocket(raw,s,8444,true)){sock.startHandshake();if(!known.isEmpty()&&known.equals(pin.seen))result="ok";}
   break;
  }catch(Exception e){
   if(!pin.seen.isEmpty()||e instanceof SSLException){result="证书验证失败，请核对手机时间及红米地址。";break;}
   transportFailure=e instanceof IOException;
   if(!remote&&vpnOn())result="热点连接失败。请确认已连红米热点，暂停主力手机的 VPN 后重试。";
   if(remote&&e instanceof SocketTimeoutException)result="私网连接超时。请在红米确认 Tailscale 允许入站，并在热点内检测私网授权。";
  }
 }
 final boolean viaDefault=selected,tryRemote=smart&&!remote&&transportFailure&&pin.seen.isEmpty();
 String r=result;
 runOnUiThread(()->{if(gen!=id||isDestroyed())return;go.setEnabled(true);ip.setEnabled(true);
 if("ok".equals(r)){defaultRoute=viaDefault;openPanel();return;}
 if(tryRemote&&remoteReady()){connectRemote();return;}
 if(launching)showOptions();
 if(!remote&&!pin.seen.isEmpty()&&known.isEmpty()){pair(s,pin.seen);return;}
 status.setText(!pin.seen.isEmpty()&&!known.equals(pin.seen)?"已阻止连接：证书指纹发生变化。请在红米上独立核对，暂勿输入密码。":r);});
 });}
 void bind67(String s,String h){
  pref.edit().putString("pin",h).putString("host",s).apply();
  if(self66(s)){home("已绑定本机，正在重新验证…",false);connect();}
  else home("已绑定，请连接红米热点。",true);
 }
 void pair(String s,String seen){
 screen.removeAllViews();text("首次绑定",27,ink,6);text(s+"  ·  8444",15,purple,20);
 if(self66(s)){
  text("只在这台红米上使用。授权 Root 后只读核对本机公钥证书、已保存指纹和当前连接，不读取私钥。",15,ink,12);
  TextView note=text("",14,slate,8);
  final int epoch=gen;
  final LinearLayout owner=screen;
  button("本机自动核对（Root）",v->{
   v.setEnabled(false);note.setText("请确认 Root 授权，正在核对…");
   pool.execute(()->{
    String result;
    try{result=LocalPin67.verify(seen);}catch(Exception e){result="无法核对证书，请检查 Root 授权、证书有效期和本机时间。";}
    final String message=result;
    runOnUiThread(()->{
     if(gen!=epoch||owner!=screen||isFinishing()||isDestroyed()||!v.isAttachedToWindow())return;
     v.setEnabled(true);
     if(!message.isEmpty()){note.setText(message);return;}
     note.setText("本机证书与当前连接一致。");
     new AlertDialog.Builder(this).setTitle("绑定本机 Violet？").setMessage("三项核对通过。绑定后重新验证连接，仍需使用管理员密码登录。")
      .setNegativeButton("取消",null).setPositiveButton("绑定并连接",(d,n)->{
       if(gen==epoch&&owner==screen&&v.isAttachedToWindow())bind67(s,seen);
      }).show();
    });
   });
  });
  text("也可手动核对",16,ink,10);
 }
 text("在已授权的 Bugjaeger 终端运行以下只读命令，获取红米保存的证书指纹。",15,ink,12);
 String cmd="su -c 'cat /data/adb/violet_web/cert-"+s+".txt'";
 TextView cp=text(cmd,14,slate,12);cp.setTextIsSelectable(true);
 button("复制查询命令",v->{getSystemService(ClipboardManager.class).setPrimaryClip(ClipData.newPlainText("Violet",cmd));Toast.makeText(this,"已复制命令",0).show();});
 text("只粘贴红米返回的 64 位十六进制指纹。不会要求你输入管理密码或私钥。",14,slate,12);
 entry=input("粘贴 SHA-256 指纹");entry.setSingleLine(false);entry.setTypeface(android.graphics.Typeface.MONOSPACE);entry.setMinLines(2);entry.setMaxLines(4);
 TextView result=text("",14,0xffa52f39,10);
 button("核对并绑定",v->{String h=entry.getText().toString().toLowerCase(Locale.ROOT).replaceAll("[\\s:]","");if(!h.matches("[0-9a-f]{64}")){result.setText("请只粘贴完整指纹，不含命令和提示符。");return;}if(!seen.equals(h)){result.setText("指纹与热点证书不一致，已拒绝绑定。");return;}
 bind67(s,h);});
 text("返回连接页",16,purple,20).setOnClickListener(v->home("",false));}
 String read(InputStream in,int limit)throws IOException{if(in==null)return "";try(InputStream f=in){return new String(bytes(f,limit),StandardCharsets.UTF_8);}}
 byte[] bytes(InputStream in,int limit)throws IOException{ByteArrayOutputStream o=new ByteArrayOutputStream();byte[] b=new byte[16384];int n;while((n=in.read(b))!=-1){if(o.size()+n>limit)throw new IOException();o.write(b,0,n);}return o.toByteArray();}
 @SuppressWarnings("SetJavaScriptEnabled")
 void openPanel(){
 launching=false;
 String page;
 try{page=read(getAssets().open("panel.html"),300000);}catch(Exception e){home("页面载入失败",false);return;}
 if(pref.contains(tail(host)?"remote.encrypted":"encrypted"))page=page.replace("<body>","<body class=waiting43>");
 if(self66(host))page=page.replace("id=\"deskStart70\" hidden","id=\"deskStart70\"");
 if(tail(host))page=page.replace("红米证书已验证","远程连接 · 证书已验证").replace("记住登录","记住远程登录").replace("本地热点","Tailscale 私网").replace("data-via=\"local\"","data-via=\"remote\"");
 int g=++gen;
 web=new WebView(this);web.setBackgroundColor(canvas);attach(web);WebSettings w=web.getSettings();
 w.setAllowFileAccess(false);w.setAllowContentAccess(false);w.setBlockNetworkLoads(true);w.setDomStorageEnabled(true);w.setJavaScriptEnabled(true);w.setSaveFormData(false);w.setSavePassword(false);w.setMixedContentMode(WebSettings.MIXED_CONTENT_NEVER_ALLOW);w.setCacheMode(WebSettings.LOAD_NO_CACHE);
 web.setImportantForAutofill(View.IMPORTANT_FOR_AUTOFILL_NO_EXCLUDE_DESCENDANTS);
 web.setWebChromeClient(new WebChromeClient(){
 public boolean onJsConfirm(WebView v,String url,String msg,JsResult r){
 new AlertDialog.Builder(Main.this).setMessage(msg).setPositiveButton("确定",(d,a)->r.confirm()).setNegativeButton("取消",(d,a)->r.cancel()).setOnCancelListener(d->r.cancel()).show();return true;}});
 web.setWebViewClient(new WebViewClient(){
 public boolean shouldOverrideUrlLoading(WebView v,WebResourceRequest req){return true;}
 public WebResourceResponse shouldInterceptRequest(WebView v,WebResourceRequest req){return new WebResourceResponse("text/plain","UTF-8",new ByteArrayInputStream(new byte[0]));}
 public void onPageFinished(WebView v,String url){if(g!=gen||port!=null||(!BASE.equals(url)&&!BASE.equals(v.getUrl())))return;
 WebMessagePort[] pair=v.createWebMessageChannel();port=pair[0];port.setWebMessageCallback(new WebMessagePort.WebMessageCallback(){
 public void onMessage(WebMessagePort p,WebMessage m){if(gen!=g)return;try{
 JSONObject o=new JSONObject(m.getData());String id=o.getString("id"),path=o.getString("path"),raw=o.optString("auth");
 if(!id.matches("[0-9]{1,12}"))return;
 if(path.equals("/smart")){home("正在重新选择连接…",false);smartConnect(true);return;}
 if(path.equals("/back43")){home("",false);return;}
 if(path.equals("/display66")){if(web!=null)web.setKeepScreenOn(o.optBoolean("awake",false));return;}
 if(path.equals("/exit")){if(self66(host))Desk70.clear(pref);Monitor.stop(Main.this);Tile.clear(Main.this);home("已退出本次管理",false);return;}
 if(path.equals("/timeout")){
 int minutes=o.optInt("minutes",0);
 if(minutes==2||minutes==5||minutes==15)pref.edit().putInt("lockMinutes",minutes).apply();
 sendTimeout();return;}
 if(path.equals("/quick")){sendTimeout();if(!pref.contains(tail(host)?"remote.encrypted":"encrypted"))signalLogin("forgot");else verifyLogin(g,null);return;}
 String auth="Bearer 🔒".equals(raw)?unlocked:raw;
 if(auth==null||!auth.matches("Bearer [ -~]{1,256}")){reply(g,id,401,"{}");return;}
 if(path.equals("/desk70")){Desk70.setup(Main.this,auth);return;}
 if(path.equals("/pick76")){
  if(drive!=null){reply(g,id,409,"{}");return;}
  JSONObject spec=new JSONObject(o.optString("body","{}"));
  drive=new Drive(Main.this,id,auth,spec);drive.pick(spec.optString("name","Violet"));return;
 }
 if(path.equals("/quick62")){
  String saved=Remote59.normalize(pref.getString(Remote59.KEY,""));
  if(saved.isEmpty())Remote59.show(Main.this,o.optString("mode","auto"));else Remote59.open(Main.this,saved);
  return;
 }
 if(path.equals("/screen59")){Remote59.show(Main.this,o.optString("mode","auto"));return;}
 if(path.equals("/client29")){Upgrade.check(Main.this);return;}
 if(path.equals("/watch29")){watch(o.optString("cmd"),auth);return;}
 if(path.equals("/plan29")){
  double gb=o.optDouble("gb",0);int line=o.optInt("line",80);
  if(gb>=0&&gb<=100000&&line>=1&&line<=100){
   pref.edit().putFloat("planGB",(float)gb).putInt("threshold",line).apply();
   Tile.balance(Main.this,gb,o.optDouble("used",-1));
  }
  return;
 }
 if(path.equals("/stage")){
 if(stageId!=null){reply(g,id,409,"{}");return;}
 if("builtin40".equals(o.optString("body"))){post(g,id,path,auth,"builtin40",null,false);return;}
 stageId=id;stageAuth=auth;
 try{startActivityForResult(new Intent(Intent.ACTION_OPEN_DOCUMENT).setType("*/*").addCategory(Intent.CATEGORY_OPENABLE),31);}catch(Exception e){stageId=null;stageAuth=null;reply(g,id,424,"{}");}return;}
 if(!path.matches("/drive/(list|on|off|remove)")&&!path.equals("/enhance")&&!path.equals("/homewifi")&&!path.equals("/hotspot")&&!path.equals("/remote")&&!path.equals("/adguard")&&!path.equals("/subscriptions")&&!path.equals("/ota")&&!path.equals("/api")&&!path.equals("/status")&&!path.equals("/mobile")){reply(g,id,404,"{}");return;}
 String body=o.optString("body","");
 boolean remember=o.optBoolean("remember")&&path.equals("/api")&&raw.equals(auth)&&"status".equals(new JSONObject(body).optString("action"));
 post(g,id,path,auth,body,null,remember);
 }catch(Exception ignored){}}
 });v.postWebMessage(new WebMessage("start",new WebMessagePort[]{pair[1]}),Uri.parse(BASE));}
 });web.loadDataWithBaseURL(BASE,page,"text/html","UTF-8",BASE);}
 void reply(int g,String id,int code,String body){if(gen!=g||port==null)return;try{port.postMessage(new WebMessage(new JSONObject().put("id",id).put("status",code).put("body",body).toString()));}catch(Exception ignored){}}
 void post(int g,String id,String path,String auth,String body,Uri file,boolean remember){
 Network previous=network;String s=host,h=expected;final boolean systemRoute=defaultRoute;
 pool.execute(()->{
 HttpsURLConnection c=null;
 try{
 byte[] data;
 boolean staging=path.equals("/stage");
 if(staging){
  try(InputStream in=file==null?getAssets().open("Violet41.sh"):getContentResolver().openInputStream(file)){
   if(in==null)throw new IOException();
   data=bytes(in,12582912);
  }catch(Exception e){runOnUiThread(()->reply(g,id,422,"{}"));return;}
  if(file==null&&!Pin.hex(java.security.MessageDigest.getInstance("SHA-256").digest(data)).equals("360cb185123266ea314f3c051725426708e4f9dd04d04506764788a111c31d70")){
   runOnUiThread(()->reply(g,id,412,"{}"));return;
  }
  if(!new String(data,0,Math.min(data.length,64),StandardCharsets.UTF_8).startsWith("#!/system/bin/sh\n# Violet upgrade ")){
   runOnUiThread(()->reply(g,id,415,"{}"));return;
  }
 }else data=body.getBytes(StandardCharsets.UTF_8);
 if(h.isEmpty()||g!=gen)return;
 Network n=previous;
 boolean remote=tail(s);
 boolean useDefault=self66(s)||remote||(systemRoute&&vpnOn());
 if(remote){
  if(!tail(vpnIP())){
   runOnUiThread(()->reply(g,id,503,"{\"err\":\"未检测到 Tailscale 私网，请开启 VPN 并允许 Violet 使用\"}"));return;
  }
  if(!s.equals(pref.getString("remoteHost",""))||!h.equals(pref.getString("remotePin",""))||!remoteReady()){
   runOnUiThread(()->reply(g,id,503,"{\"err\":\"Tailscale 已断开或私网地址不匹配，请恢复已授权的 VPN 连接\"}"));return;
  }
 }else if(useDefault){
  if(!s.equals(pref.getString("host",""))||!h.equals(pref.getString("pin","")))throw new IOException();
 }else{
 NetworkCapabilities caps=n==null?null:cm.getNetworkCapabilities(n);
 if(caps==null||!caps.hasTransport(NetworkCapabilities.TRANSPORT_WIFI)||caps.hasTransport(NetworkCapabilities.TRANSPORT_VPN)){
  Network replacement=wifi();
  if(replacement==null||!s.equals(gateway(replacement)))throw new IOException();
  n=replacement;
 }
 }
 URL target=new URL("https://"+s+":8444"+path);
 c=(HttpsURLConnection)(useDefault?target.openConnection(java.net.Proxy.NO_PROXY):n.openConnection(target,java.net.Proxy.NO_PROXY));
 c.setSSLSocketFactory(new Pin(s,h).factory());c.setInstanceFollowRedirects(false);c.setConnectTimeout(remote?10000:7000);c.setReadTimeout(staging||path.equals("/adguard")||path.equals("/subscriptions")||path.equals("/homewifi")||path.equals("/hotspot")||path.equals("/ota")?60000:remote?19000:15000);c.setRequestMethod("POST");c.setUseCaches(false);
 c.setRequestProperty("Authorization",auth);c.setRequestProperty("Content-Type",staging?"application/octet-stream":"application/json");
 c.setFixedLengthStreamingMode(data.length);c.setDoOutput(true);
 try(OutputStream out=c.getOutputStream()){out.write(data);}
 int code=c.getResponseCode();String payload=read(code>=400?c.getErrorStream():c.getInputStream(),4194304);
 final Network verified=n;
 runOnUiThread(()->{
  if(gen!=g)return;
  network=verified;
  if(code==200&&path.equals("/api"))try{
   JSONObject sample=new JSONObject(payload);
   if(sample.has("ts")&&sample.has("tx"))Tile.sample(this,sample);
  }catch(Exception ignored){}
  if(code==401&&Monitor.current!=null)Monitor.stop(this);
  if(code==401&&auth.equals(unlocked)){forgetLogin();signalLogin("forgot");}
  if(!remote&&code==200&&path.equals("/remote")){
   try{
    JSONObject v=new JSONObject(payload);
    String addr=v.optString("host"),fp=v.optString("pin"),peer=v.optString("peer"),mine=vpnIP();
    if(!v.has("error")&&!v.optBoolean("remote",true)){
     boolean matched=v.optBoolean("ready")&&tail(addr)&&tail(peer)&&peer.equals(mine)&&fp.matches("[0-9a-f]{64}");
     v.put("matched79",matched);
     if(matched){
      if(!addr.equals(pref.getString("remoteHost",""))||!peer.equals(pref.getString("remotePeer",""))||!fp.equals(pref.getString("remotePin","")))forgetLogin(true);
      pref.edit().putString("remoteHost",addr).putString("remotePin",fp).putString("remotePeer",peer).apply();
     }else if(!v.optBoolean("enabled",true)){
      forgetLogin(true);pref.edit().remove("remoteHost").remove("remotePin").remove("remotePeer").apply();
     }
     v.put("clientIP",mine);v.put("app",true);
    }
    reply(g,id,code,v.toString());return;
   }catch(Exception ignored){reply(g,id,502,"{}");return;}
  }
  reply(g,id,code,payload);
  if(remember&&code==200)verifyLogin(g,auth);
 });
 }catch(SSLException e){runOnUiThread(()->{if(gen==g)home("证书验证失败，连接已关闭。请在红米上核对指纹。",false);});}
 catch(SocketTimeoutException e){runOnUiThread(()->reply(g,id,504,"{\"err\":\"连接或读取超时，请检查网络延迟和红米在线状态\"}"));}
 catch(ConnectException e){runOnUiThread(()->reply(g,id,503,"{\"err\":\"管理端口 8444 连接失败，请检查红米服务和当前网络\"}"));}
 catch(NoRouteToHostException e){runOnUiThread(()->reply(g,id,503,"{\"err\":\"没有到红米的可用路由，请检查热点或 Tailscale\"}"));}
 catch(Exception e){runOnUiThread(()->reply(g,id,503,tail(s)?"{\"err\":\"红米私网暂时不可达，请检查两端 Tailscale 与红米网络\"}":"{\"err\":\"热点连接中断，请检查 Wi-Fi 或使用智能连接\"}"));}
 finally{if(c!=null)c.disconnect();}
 });}
 void reportWatch(){
  Monitor.Watch w=Monitor.current;
  signalLogin(w==null?"watchOff":w.peer.isEmpty()?"watchLocal":"watchRemote");
 }
 void watch(String cmd,String auth){
  if("stop".equals(cmd)){Monitor.stop(this);reportWatch();return;}
  if(!"start".equals(cmd)||Monitor.current!=null){reportWatch();return;}
  if(Build.VERSION.SDK_INT>=33&&checkSelfPermission("android.permission.POST_NOTIFICATIONS")!=0){
   requestPermissions(new String[]{"android.permission.POST_NOTIFICATIONS"},29);return;
  }
  if(!getSystemService(NotificationManager.class).areNotificationsEnabled()){tell("请先在系统设置中允许 Violet 通知");return;}
  int g=gen;
  new AlertDialog.Builder(this).setTitle("开启后台监测？")
   .setMessage("每分钟通过当前连接读取红米状态，使用流量和电量。监测期间在内存保留管理凭据，面板锁定后继续运行。可在通知中停止，退出登录或进程结束后停止。")
   .setNegativeButton("取消",null).setPositiveButton("开启",(d,i)->{
    if(g!=gen||isFinishing()||Monitor.current!=null)return;
    if(tail(host)&&!remoteReady()){tell("请先恢复私网连接");return;}
    try{
     Monitor.current=new Monitor.Watch(this,auth);
     startForegroundService(new Intent(this,Monitor.class));reportWatch();
    }catch(Exception e){Monitor.current=null;tell("无法开启，请检查后台运行限制");}
   }).show();
 }
 public void onRequestPermissionsResult(int req,String[] p,int[] result){
  super.onRequestPermissionsResult(req,p,result);
  if(req==29)tell(result.length>0&&result[0]==0?"通知已允许，请再次点开启监测":"未开启通知，后台监测已取消");
 }
 protected void onActivityResult(int req,int res,Intent i){super.onActivityResult(req,res,i);if(req==Drive.PICK&&drive!=null){drive.result(res,i);return;}if(req==31&&stageId!=null){
 String id=stageId,a=stageAuth;stageId=stageAuth=null;
 Uri u=i==null?null:i.getData();
 if(res==RESULT_OK&&u!=null&&"content".equals(u.getScheme()))post(gen,id,"/stage",a,"",u,false);else reply(gen,id,499,"{}");}}
 public void onBackPressed(){if(launching&&web==null){home("已取消自动连接",false);return;}if(web!=null){
   WebView active=web;
   active.evaluateJavascript("(()=>{if(window.back62)return window.back62();return false})()",result->{
    if(active==web&&!"true".equals(result)){entry=null;home("",false);}
   });
   return;
  }
  if(entry!=null&&entry.getParent()!=null){entry=null;home("",false);}else super.onBackPressed();}
 protected void onPause(){if(web!=null)web.evaluateJavascript("window.conceal63?.()",null);super.onPause();}
 protected void onStop(){if(web!=null){away=SystemClock.elapsedRealtime();web.onPause();}super.onStop();}
 protected void onStart(){super.onStart();if(web!=null){if(away>0&&SystemClock.elapsedRealtime()-away>=60000L*timeoutMinutes()){home("已超时退出",true);}else {away=0;web.onResume();}}}
 protected void onDestroy(){try{cm.unregisterNetworkCallback(changes62);}catch(RuntimeException ignored){}netHandler62.removeCallbacks(changed62);closePanel();pool.shutdownNow();super.onDestroy();}
}
