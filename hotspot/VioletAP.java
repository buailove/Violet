import android.content.Context;
import android.net.wifi.*;
import android.os.*;
import android.util.Base64;
import org.json.*;
import java.io.*;
import java.lang.reflect.*;
import java.util.concurrent.Executor;
import java.util.Arrays;

// Short-lived app_process helper. The parent passes JSON only over private pipes.
public final class VioletAP {
 static Object wifi,tether;
 static Class<?> ap,builder,tm;
 static Object invoke(Object x,String name,Class<?> arg,Object v)throws Exception{
  return x.getClass().getMethod(name,arg).invoke(x,v);
 }
 static Object get(Object x,String name)throws Exception{return x.getClass().getMethod(name).invoke(x);}
 static Object current()throws Exception{return get(wifi,"getSoftApConfiguration");}
 static int state()throws Exception{return (Integer)get(wifi,"getWifiApState");}
 static boolean enabled()throws Exception{return state()==13;}
 static int mode(Object a)throws Exception{return (Integer)get(a,"getSecurityType");}
 static int[] bands(Object a)throws Exception{return (int[])get(a,"getBands");}
 static String name(Object a)throws Exception{
  Object id=get(a,"getWifiSsid");
  CharSequence text=(CharSequence)get(id,"getUtf8Text");
  if(text==null)throw new IllegalArgumentException();
  return text.toString();
 }
 static String password(Object a)throws Exception{return (String)get(a,"getPassphrase");}
 static JSONObject info(Object a)throws Exception{
  int[] b=bands(a);
  JSONObject o=new JSONObject().put("ssid",name(a)).put("security",mode(a))
   .put("hidden",get(a,"isHiddenSsid")).put("band",b.length==1?b[0]:0).put("running",enabled());
  try{o.put("five",get(wifi,"is5GHzBandSupported"));}catch(Exception ignored){}
  try{o.put("sae",get(wifi,"isWpa3SaeSupported"));}catch(Exception ignored){}
  return o;
 }
 static String pack(Object a){
  Parcel p=Parcel.obtain();
  try{((Parcelable)a).writeToParcel(p,0);return Base64.encodeToString(p.marshall(),Base64.NO_WRAP);}
  finally{p.recycle();}
 }
 static Object unpack(String data)throws Exception{
  Parcel p=Parcel.obtain();
  try{
   byte[] raw=Base64.decode(data,Base64.NO_WRAP);p.unmarshall(raw,0,raw.length);p.setDataPosition(0);
   return ((Parcelable.Creator<?>)ap.getField("CREATOR").get(null)).createFromParcel(p);
  }finally{p.recycle();}
 }
 static boolean same(Object a,Object b)throws Exception{
  return name(a).equals(name(b))&&mode(a)==mode(b)&&java.util.Objects.equals(password(a),password(b))
   &&Arrays.equals(bands(a),bands(b))&&get(a,"isHiddenSsid").equals(get(b,"isHiddenSsid"));
 }
 static void write(Object a)throws Exception{
  if(!(Boolean)invoke(wifi,"setSoftApConfiguration",ap,a))throw new IllegalStateException();
  Thread.sleep(500);
  if(!same(a,current()))throw new IllegalStateException();
 }
 static void restart()throws Exception{
  if(enabled()){
   invoke(tether,"stopTethering",int.class,0);
   for(int i=0;i<40;i++){Thread.sleep(200);if(state()==11)break;}
   if(state()!=11)throw new IllegalStateException();
  }
  Class<?> cb=Class.forName("android.net.TetheringManager$StartTetheringCallback");
  Object callback=Proxy.newProxyInstance(VioletAP.class.getClassLoader(),new Class<?>[]{cb},
   (proxy,method,args)->{if(method.getName().equals("hashCode"))return System.identityHashCode(proxy);
    if(method.getName().equals("equals"))return proxy==args[0];return null;});
  Object req=get(Class.forName("android.net.TetheringManager$TetheringRequest$Builder").getConstructor(int.class).newInstance(0),"build");
  tm.getMethod("startTethering",req.getClass(),Executor.class,cb).invoke(tether,req,(Executor)Runnable::run,callback);
  for(int i=0;i<65;i++){Thread.sleep(200);if(enabled())return;}
  throw new IllegalStateException();
 }
 // Join only an existing encrypted Android profile. Never build a new network.
 static JSONObject homeJoin(JSONObject q)throws Exception{
  WifiManager manager=(WifiManager)wifi;
  JSONObject out=new JSONObject();
  if(!manager.isWifiEnabled())return out.put("error","请先在红米打开 Wi-Fi");
  int id=q.getInt("networkId");
  String wanted=q.getString("ssid");
  WifiInfo now=manager.getConnectionInfo();
  if(now!=null&&id==now.getNetworkId())return out.put("join","connected");
  int signal=-128;
  for(ScanResult row:manager.getScanResults()){
   long age=SystemClock.elapsedRealtime()-row.timestamp/1000;
   if(age<0||age>90000||!wanted.equals(row.SSID))continue;
   if(row.capabilities==null||!(row.capabilities.contains("PSK")||row.capabilities.contains("SAE")))continue;
   signal=Math.max(signal,row.level);
  }
  if(signal==-128)return out.put("join","absent");
  if(signal<q.optInt("threshold",-75))return out.put("join","weak");
  // Recheck name and profile immediately before dispatch in case a saved ID changed.
  for(WifiConfiguration c:manager.getConfiguredNetworks()){
   if(c.networkId!=id||!("\""+wanted+"\"").equals(c.SSID))continue;
   if(!c.allowedKeyManagement.get(WifiConfiguration.KeyMgmt.WPA_PSK)
      &&!c.allowedKeyManagement.get(WifiConfiguration.KeyMgmt.SAE))continue;
   Class<?> listener=Class.forName("android.net.wifi.WifiManager$ActionListener");
   WifiManager.class.getMethod("connect",int.class,listener).invoke(manager,id,null);
   return out.put("join","requested");
  }
  return out.put("error","系统未提供匹配的加密配置，请在红米确认已保存并允许自动连接");
 }
 static JSONObject run(JSONObject q)throws Exception{
  Looper.prepareMainLooper();
  Class<?> at=Class.forName("android.app.ActivityThread");
  Context ctx=(Context)get(at.getMethod("systemMain").invoke(null),"getSystemContext");
  wifi=ctx.getSystemService("wifi");tether=ctx.getSystemService("tethering");
  ap=Class.forName("android.net.wifi.SoftApConfiguration");
  builder=Class.forName(ap.getName()+"$Builder");tm=Class.forName("android.net.TetheringManager");
  String action=q.getString("action");
  if(action.equals("weakLeave")){
   WifiManager w=(WifiManager)wifi;
   WifiInfo n=w.getConnectionInfo();
   if(n!=null&&n.getNetworkId()==q.getInt("networkId")&&("\""+q.getString("ssid")+"\"").equals(n.getSSID())&&n.getRssi()>=-110&&n.getRssi()<q.getInt("threshold")-5&&w.disconnect())return new JSONObject().put("join","left");
   return new JSONObject().put("join","unchanged");
  }
  if(action.equals("homeJoin"))return homeJoin(q);
  if(action.equals("restore")){
   Object old=unpack(q.getString("backup"));write(old);restart();return info(current());
  }
  Object a=current();
  JSONObject result=info(a);
  if(action.equals("read"))return result;
  if(action.equals("share"))return result.put("password",password(a));
  if(!enabled())return new JSONObject().put("error","请先在红米上开启热点");
  if(action.equals("apply")){
   if(!same(a,unpack(q.getString("backup"))))return new JSONObject().put("unchanged",true);
   Object target=unpack(q.getString("target"));
   try{write(target);}catch(Exception failure){
    if(enabled()&&same(a,current()))return new JSONObject().put("unchanged",true);
    throw failure;
   }
   restart();
   if(!same(target,current()))throw new IllegalStateException();
   return info(current());
  }
  if(!action.equals("prepare"))throw new IllegalArgumentException();
  Object b=builder.getConstructor(ap).newInstance(a);
  invoke(b,"setSsid",String.class,q.getString("ssid"));
  invoke(b,"setHiddenSsid",boolean.class,q.getBoolean("hidden"));
  int sec=q.getInt("security"),band=q.getInt("band");
  if(band!=0)invoke(b,"setBand",int.class,band);
  String pass=q.getString("password");
  if(pass.isEmpty())pass=password(a);
  if(pass==null||pass.length()<8||pass.length()>63||pass.matches("[*]+"))return new JSONObject().put("error","请重新输入 8–63 位密码");
  b.getClass().getMethod("setPassphrase",String.class,int.class).invoke(b,pass,sec);
  Object next=get(b,"build");
  if(same(a,next))return new JSONObject().put("error","设置没有变化");
  if(!(Boolean)invoke(wifi,"validateSoftApConfiguration",ap,next))return new JSONObject().put("error","系统不支持此组合，请保留原频段或更换加密方式");
  tm.getMethod("stopTethering",int.class);
  tm.getMethod("startTethering",Class.forName("android.net.TetheringManager$TetheringRequest"),Executor.class,Class.forName("android.net.TetheringManager$StartTetheringCallback"));
  String old=pack(a),target=pack(next);
  if(!same(a,unpack(old))||!same(next,unpack(target)))throw new IllegalStateException();
  return new JSONObject().put("backup",old).put("target",target);
 }
 public static void main(String[] args){
  try{
   String line=new BufferedReader(new InputStreamReader(System.in,"UTF-8")).readLine();
   System.out.println(run(new JSONObject(line)));
  }catch(Throwable e){
   while(e instanceof InvocationTargetException&&e.getCause()!=null)e=e.getCause();
   String msg=e instanceof SecurityException?"系统拒绝热点管理权限":e instanceof IllegalArgumentException?"请检查热点配置，必要时重新输入密码":"系统热点接口不可用";
   System.out.println("{\"error\":\""+msg+" · "+e.getClass().getSimpleName()+"\"}");
  }
  System.out.flush();System.exit(0);
 }
}
