package cn.violet.manager2;

import android.app.*;
import android.content.*;
import android.content.pm.PackageManager;
import android.os.*;
import android.security.keystore.*;
import android.view.*;
import android.webkit.*;
import java.io.*;
import java.net.*;
import java.nio.charset.StandardCharsets;
import java.security.KeyStore;
import java.util.Base64;
import java.util.Calendar;
import java.util.concurrent.*;
import javax.crypto.*;
import javax.crypto.spec.GCMParameterSpec;
import javax.net.ssl.HttpsURLConnection;
import org.json.*;

public final class Desk70 extends Activity {
 static final String LOCAL="127.0.0.1", ALIAS="violet.desk70", BLOB="deskAuth70", IV="deskIv70";
 static ComponentName alias(Context c){return new ComponentName(c,c.getPackageName()+".RouterHome");}
 static KeyStore keys()throws Exception{
  KeyStore k=KeyStore.getInstance("AndroidKeyStore");k.load(null);return k;
 }
 static void clear(SharedPreferences p){
  p.edit().remove("cast71").remove(BLOB).remove(IV).apply();
  try{keys().deleteEntry(ALIAS);}catch(Exception ignored){}
 }
 static byte[] aad(String pin){return (LOCAL+"|8444|"+pin).getBytes(StandardCharsets.UTF_8);}
 static void save(SharedPreferences p,String pin,String auth)throws Exception{
  clear(p);
  KeyGenerator gen=KeyGenerator.getInstance("AES","AndroidKeyStore");
  gen.init(new KeyGenParameterSpec.Builder(ALIAS,KeyProperties.PURPOSE_ENCRYPT|KeyProperties.PURPOSE_DECRYPT)
   .setKeySize(256).setBlockModes("GCM").setEncryptionPaddings("NoPadding").setUnlockedDeviceRequired(true).build());
  Cipher c=Cipher.getInstance("AES/GCM/NoPadding");c.init(Cipher.ENCRYPT_MODE,gen.generateKey());c.updateAAD(aad(pin));
  String data=Base64.getEncoder().encodeToString(c.doFinal(auth.getBytes(StandardCharsets.UTF_8)));
  p.edit().putString(IV,Base64.getEncoder().encodeToString(c.getIV())).putString(BLOB,data).apply();
 }
 static void settings(Activity a){
  try{a.startActivity(new Intent(android.provider.Settings.ACTION_HOME_SETTINGS));}
  catch(Exception e){a.startActivity(new Intent(android.provider.Settings.ACTION_SETTINGS));}
 }
 static void setup(Main m,String auth){
  if(!LOCAL.equals(m.host)||!m.expected.equals(m.pref.getString("pin",""))){m.tell("请在红米上通过本机连接登录");return;}
  int g=m.gen;
  new AlertDialog.Builder(m).setTitle("红米专属桌面")
   .setMessage("仅在此设备启用。使用系统密钥库加密保存一份本机管理凭据，解锁后自动连接本机服务，并可确认分享热点二维码。管理面板仍需正常登录。插电常亮，拔电跟随系统。\n\n先试用，随后可在桌面右上角选择默认主屏幕。退出登录会清除桌面凭据。")
   .setNegativeButton("取消",null).setNeutralButton("清除桌面授权",(d,n)->{clear(m.pref);m.tell("桌面授权已清除");})
   .setPositiveButton("启用并试用",(d,n)->{
    if(m.gen!=g||!LOCAL.equals(m.host))return;
    try{
     save(m.pref,m.expected,auth);
     m.getPackageManager().setComponentEnabledSetting(alias(m),PackageManager.COMPONENT_ENABLED_STATE_ENABLED,PackageManager.DONT_KILL_APP);
     m.startActivity(new Intent(m,Desk70.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK));
    }catch(Exception e){clear(m.pref);m.tell("启用失败，请检查系统锁屏与密钥库");}
   }).show();
 }
 SharedPreferences prefs;
 WebView page;
 final Handler ui=new Handler(Looper.getMainLooper());
 final ExecutorService workers=Executors.newSingleThreadExecutor();
 boolean resumed,ready,plug,keep=true;
 final BroadcastReceiver changes=new BroadcastReceiver(){
  public void onReceive(Context c,Intent i){
   if(!resumed||!ready)return;
   if(Intent.ACTION_USER_PRESENT.equals(i.getAction())){epoch++;ui.removeCallbacks(tick);poll();}
   else power();
  }
 };
 volatile int epoch;
 long lastUpdate;
 JSONObject extra;
 boolean unlocked(){return !getSystemService(KeyguardManager.class).isDeviceLocked();}
 boolean active(int id){return epoch==id&&resumed&&ready&&unlocked();}
 void js(String script){if(page!=null&&ready)page.evaluateJavascript(script,null);}
 void power(){
  Intent b=registerReceiver(null,new IntentFilter(Intent.ACTION_BATTERY_CHANGED));
  plug=b!=null&&b.getIntExtra(BatteryManager.EXTRA_PLUGGED,0)!=0;
  int h=Calendar.getInstance().get(Calendar.HOUR_OF_DAY);
  boolean night=h>=23||h<7;
  boolean on=plug&&keep&&unlocked()&&resumed&&prefs.contains(BLOB);
  page.setKeepScreenOn(on);
  WindowManager.LayoutParams a=getWindow().getAttributes();
  float brightness=night&&on?.06f:WindowManager.LayoutParams.BRIGHTNESS_OVERRIDE_NONE;
  if(a.screenBrightness!=brightness){a.screenBrightness=brightness;getWindow().setAttributes(a);}
  js("power("+plug+","+on+","+night+")");
 }
 String auth(String pin)throws Exception{
  if(!unlocked()||!LOCAL.equals(prefs.getString("host",""))||!pin.matches("[a-f0-9]{64}"))throw new SecurityException();
  try{
   Cipher c=Cipher.getInstance("AES/GCM/NoPadding");
   c.init(Cipher.DECRYPT_MODE,keys().getKey(ALIAS,null),new GCMParameterSpec(128,Base64.getDecoder().decode(prefs.getString(IV,""))));
   c.updateAAD(aad(pin));
   return new String(c.doFinal(Base64.getDecoder().decode(prefs.getString(BLOB,""))),StandardCharsets.UTF_8);
  }catch(Exception e){throw new SecurityException();}
 }
 JSONObject read(String path,int id)throws Exception{
  String pin=prefs.getString("pin","");
  String token=auth(pin);
  if(id!=epoch)throw new IOException();
  HttpsURLConnection c=(HttpsURLConnection)new URL("https://127.0.0.1:8444/"+path).openConnection(java.net.Proxy.NO_PROXY);
  try{
   c.setSSLSocketFactory(new Pin(LOCAL,pin).factory());c.setInstanceFollowRedirects(false);
   c.setConnectTimeout(3500);c.setReadTimeout(6000);c.setUseCaches(false);
   c.setRequestProperty("Authorization",token);c.setRequestProperty("Content-Type","application/json");
   c.setDoOutput(true);c.setRequestMethod("POST");
   String body=path.equals("hotspot")?"{\"action\":\"share\"}":"{\"action\":\"status\"}";
   try(OutputStream out=c.getOutputStream()){out.write(body.getBytes(StandardCharsets.UTF_8));}
   int code=c.getResponseCode();
   if(code==401||code==403)throw new SecurityException();
   if(code!=200)throw new IOException();
   try(InputStream in=c.getInputStream()){
    ByteArrayOutputStream buf=new ByteArrayOutputStream();byte[] b=new byte[8192];int k;
    while((k=in.read(b))!=-1){if(buf.size()+k>4194304)throw new IOException();buf.write(b,0,k);}
    return new JSONObject(buf.toString("UTF-8"));
   }
  }finally{c.disconnect();}
 }
 JSONObject summary(int id)throws Exception{
  JSONObject r=read("status",id),x=new JSONObject();
  if(r.has("radio")&&r.optJSONObject("radio")!=null)x.put("signal",r.getJSONObject("radio").opt("rsrp"));
  JSONObject e=r.optJSONObject("extra60"),month=r.optJSONObject("month");
  if(e!=null&&e.optJSONObject("Traffic")!=null&&e.getJSONObject("Traffic").optJSONObject("Total")!=null)
    month=e.getJSONObject("Traffic").getJSONObject("Total");
  if(r.optBoolean("valid",true)&&month!=null&&month.has("Rx")&&month.has("Tx")){
   x.put("used",(month.getDouble("Rx")+month.getDouble("Tx"))/1e9);
   x.put("limit",prefs.getFloat("planGB",0));
  }
  return x;
 }
 final Runnable tick=()->poll();
 void poll(){
  if(!resumed||!ready)return;
  power();int id=epoch;
  if(!unlocked()||!prefs.contains(BLOB)){js("offline('请通过管理面板重新授权')");ui.postDelayed(tick,15000);return;}
  workers.execute(()->{
   try{
    JSONObject a=read("api",id),s=new JSONObject();
    for(String f:new String[]{"ts","rx","tx","level","temp","ip","up"})s.put(f,a.opt(f));
    if(!a.has("ts"))throw new IOException();
    if(a.optJSONArray("clients")!=null)s.put("count",a.getJSONArray("clients").length());
    if(extra==null||SystemClock.elapsedRealtime()-lastUpdate>=30000){
     try{extra=summary(id);}catch(IOException e){extra=new JSONObject();}
     lastUpdate=SystemClock.elapsedRealtime();
    }
    s.put("more",extra);
    ui.post(()->{if(active(id)&&prefs.contains(BLOB)){js("sample("+s+")");ui.postDelayed(tick,plug?3000:10000);}
     else if(resumed&&id==epoch)ui.postDelayed(tick,5000);});
   }catch(Exception e){
    boolean invalid=e instanceof SecurityException||e instanceof javax.net.ssl.SSLException;
    ui.post(()->{if(active(id)){
     js(invalid?"offline('请核对本机绑定与登录授权')":"offline('等待本机服务 · 自动重试')");
     if(!invalid)ui.postDelayed(tick,15000);else page.setKeepScreenOn(false);
    }});
   }
  });
 }
 boolean allowCast(){return prefs.contains(BLOB)&&prefs.getBoolean("cast71",false);}
 void updatePrivacy(){
  if(allowCast())getWindow().clearFlags(WindowManager.LayoutParams.FLAG_SECURE);
  else getWindow().addFlags(WindowManager.LayoutParams.FLAG_SECURE);
  js("casting("+allowCast()+")");
 }
 void castOption(){
  if(allowCast()){
   prefs.edit().remove("cast71").apply();updatePrivacy();return;
  }
  if(!prefs.contains(BLOB)){android.widget.Toast.makeText(this,"请先在管理面板启用专属桌面",0).show();return;}
  new AlertDialog.Builder(this).setTitle("允许远控显示仪表盘？")
   .setMessage("已授权的录屏、投屏和远控工具将能看到专属桌面上的流量、信号和电量等数据。联网二维码仍在独立防录屏窗口显示。此选项会保留，不会自动开启录屏或解锁手机。")
   .setNegativeButton("取消",null).setPositiveButton("允许显示",(d,n)->{
    if(!active(epoch)||!prefs.contains(BLOB))return;
    prefs.edit().putBoolean("cast71",true).apply();updatePrivacy();
   }).show();
 }
 Dialog qrDialog;
 void closeQR(){if(qrDialog!=null)qrDialog.dismiss();}
 void privateQR(JSONObject data,int id){
  closeQR();
  Dialog dlg=new Dialog(this,android.R.style.Theme_Material_NoActionBar_Fullscreen);
  dlg.getWindow().addFlags(WindowManager.LayoutParams.FLAG_SECURE);
  WebView code=new WebView(this);
  code.setBackgroundColor(0xff071827);
  WebSettings w=code.getSettings();w.setAllowFileAccess(false);w.setAllowContentAccess(false);w.setBlockNetworkLoads(true);w.setJavaScriptEnabled(true);
  code.setWebViewClient(new WebViewClient(){
   public boolean shouldOverrideUrlLoading(WebView v,WebResourceRequest r){return true;}
   public void onPageFinished(WebView v,String url){
    if(active(id)&&qrDialog==dlg&&dlg.isShowing()&&prefs.contains(BLOB)&&"https://qr.invalid/".equals(url))
     v.evaluateJavascript("render("+data+")",null);
   }
  });
  code.setOnTouchListener((v,e)->{if(e.getActionMasked()==MotionEvent.ACTION_UP)dlg.dismiss();return true;});
  dlg.setContentView(code);
  Runnable expire=dlg::dismiss;
  dlg.setOnDismissListener(x->{ui.removeCallbacks(expire);if(qrDialog==dlg)qrDialog=null;code.stopLoading();
   if(code.getParent() instanceof ViewGroup)((ViewGroup)code.getParent()).removeView(code);code.destroy();});
  qrDialog=dlg;dlg.show();ui.postDelayed(expire,30000);
  try(InputStream in=getAssets().open("qr71.html")){
   ByteArrayOutputStream buf=new ByteArrayOutputStream();byte[] b=new byte[4096];int k;
   while((k=in.read(b))!=-1)buf.write(b,0,k);
   code.loadDataWithBaseURL("https://qr.invalid/",buf.toString("UTF-8"),"text/html","UTF-8",null);
  }catch(Exception e){dlg.dismiss();}
 }
 void share(){
  int id=epoch;
  new AlertDialog.Builder(this).setTitle("分享热点二维码？").setMessage("附近的人可扫码连接，30 秒后隐藏。")
   .setNegativeButton("取消",null).setPositiveButton("显示",(d,n)->{
    if(!active(id))return;
    workers.execute(()->{
     try{
      JSONObject a=read("hotspot",id),q=new JSONObject();
      for(String f:new String[]{"ssid","password","security","hidden"})q.put(f,a.opt(f));
      ui.post(()->{if(active(id)&&prefs.contains(BLOB))privateQR(q,id);});
     }catch(Exception e){ui.post(()->{if(active(id))android.widget.Toast.makeText(this,"二维码读取失败",0).show();});}
    });
   }).show();
 }
 void menu(){
  new AlertDialog.Builder(this).setTitle("路由器桌面").setItems(new String[]{
   "进入管理面板","设置或切换默认桌面",keep?"关闭插电常亮":"开启插电常亮","系统设置","退出试用 / 恢复原桌面",allowCast()?"关闭远控显示仪表盘":"允许远控显示仪表盘"},(d,n)->{
    if(n==5)castOption();
    if(n==0)manage();
    if(n==1)settings(this);
    if(n==2){keep=!keep;prefs.edit().putBoolean("keep70",keep).apply();power();}
    if(n==3)startActivity(new Intent(android.provider.Settings.ACTION_SETTINGS));
    if(n==4){
     Intent i=new Intent(Intent.ACTION_MAIN).addCategory(Intent.CATEGORY_HOME);
     ComponentName home=i.resolveActivity(getPackageManager());
     if(getSystemService(android.app.role.RoleManager.class).isRoleHeld(android.app.role.RoleManager.ROLE_HOME)||(home!=null&&getPackageName().equals(home.getPackageName())))settings(this);
     else finish();
    }
   }).show();
 }
 void manage(){startActivity(new Intent(this,Main.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK|Intent.FLAG_ACTIVITY_CLEAR_TOP));}
 public class Controls {
  @JavascriptInterface public void tap(String action){
   ui.post(()->{if(!active(epoch))return;
    if("menu".equals(action))menu();
    if("admin".equals(action))manage();
    if("qr".equals(action))share();
   });
  }
 }
 public void onCreate(Bundle state){
  super.onCreate(state);prefs=getSharedPreferences("violet",0);keep=prefs.getBoolean("keep70",true);
  getWindow().addFlags(WindowManager.LayoutParams.FLAG_SECURE);
  page=new WebView(this);page.setBackgroundColor(0xff071827);setContentView(page);
  page.setOnApplyWindowInsetsListener((v,i)->{android.graphics.Insets a=i.getInsets(WindowInsets.Type.displayCutout());v.setPadding(a.left,a.top,a.right,a.bottom);return i;});
  WindowInsetsController bars=getWindow().getInsetsController();
  if(bars!=null){bars.setSystemBarsBehavior(WindowInsetsController.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE);bars.hide(WindowInsets.Type.systemBars());}
  WebSettings w=page.getSettings();w.setAllowFileAccess(false);w.setAllowContentAccess(false);w.setBlockNetworkLoads(true);w.setJavaScriptEnabled(true);
  page.addJavascriptInterface(new Controls(),"Router");
  page.setWebViewClient(new WebViewClient(){
   public boolean shouldOverrideUrlLoading(WebView v,WebResourceRequest r){return true;}
   public void onPageFinished(WebView v,String url){if(!ready){ready=true;updatePrivacy();poll();}}
  });
  try(InputStream in=getAssets().open("desk70.html")){
   ByteArrayOutputStream buf=new ByteArrayOutputStream();byte[] b=new byte[4096];int k;
   while((k=in.read(b))!=-1)buf.write(b,0,k);
   page.loadDataWithBaseURL("https://desk.invalid/",buf.toString("UTF-8"),"text/html","UTF-8",null);
  }catch(Exception e){settings(this);finish();}
 }
 public void onBackPressed(){menu();}
 protected void onResume(){
  super.onResume();resumed=true;page.onResume();updatePrivacy();
  IntentFilter f=new IntentFilter(Intent.ACTION_POWER_CONNECTED);
  f.addAction(Intent.ACTION_POWER_DISCONNECTED);f.addAction(Intent.ACTION_USER_PRESENT);
  if(Build.VERSION.SDK_INT>=33)registerReceiver(changes,f,Context.RECEIVER_NOT_EXPORTED);else registerReceiver(changes,f);
  poll();
 }
 protected void onPause(){closeQR();unregisterReceiver(changes);resumed=false;epoch++;ui.removeCallbacks(tick);page.setKeepScreenOn(false);js("offline('等待连接')");page.onPause();super.onPause();}
 protected void onDestroy(){epoch++;workers.shutdownNow();page.destroy();super.onDestroy();}
}
