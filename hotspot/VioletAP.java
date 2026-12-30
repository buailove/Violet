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
 static Boolean isolation72(Object a){
  try{
   builder.getMethod("setClientIsolationEnabled",boolean.class);
   return (Boolean)get(a,"isClientIsolationEnabled");
  }catch(Exception unavailable){return null;}
 }
 static JSONObject info(Object a)throws Exception{
  int[] b=bands(a);
  JSONObject o=new JSONObject().put("ssid",name(a)).put("security",mode(a))
   .put("hidden",get(a,"isHiddenSsid")).put("band",b.length==1?b[0]:0).put("running",enabled());
  Boolean isolation=isolation72(a);
  if(isolation!=null)o.put("isolation",isolation);
  try{o.put("five",get(wifi,"is5GHzBandSupported"));}catch(Exception ignored){}
  try{o.put("sae",get(wifi,"isWpa3SaeSupported"));}catch(Exception ignored){}
  try{o.put("width",width70(a)).put("channel",get(a,"getChannel")).put("limit",get(a,"getMaxNumberOfClients"));}catch(Exception ignored){}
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
 static int width70(Object a){
  try{
   int code=(Integer)get(a,"getMaxChannelBandwidth");
   Class<?> t=Class.forName("android.net.wifi.SoftApInfo");
   for(int n:new int[]{20,40,80,160,320})if(code==t.getField("CHANNEL_WIDTH_"+n+"MHZ").getInt(null))return n;
   return 0;
  }catch(Exception e){return -1;}
 }
 static boolean same(Object a,Object b)throws Exception{
  return java.util.Objects.equals(isolation72(a),isolation72(b))&&width70(a)==width70(b)&&name(a).equals(name(b))&&mode(a)==mode(b)&&java.util.Objects.equals(password(a),password(b))
   &&get(a,"getChannel").equals(get(b,"getChannel"))&&get(a,"getMaxNumberOfClients").equals(get(b,"getMaxNumberOfClients"))&&Arrays.equals(bands(a),bands(b))&&get(a,"isHiddenSsid").equals(get(b,"isHiddenSsid"));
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
 static JSONObject mobile70(Context ctx,JSONObject q)throws Exception{
  JSONObject out=new JSONObject();
  android.telephony.SubscriptionManager sm=ctx.getSystemService(android.telephony.SubscriptionManager.class);
  android.telephony.TelephonyManager tmgr=ctx.getSystemService(android.telephony.TelephonyManager.class);
  if(sm==null)sm=(android.telephony.SubscriptionManager)ctx.getSystemService("telephony_subscription_service");
  if(tmgr==null)tmgr=(android.telephony.TelephonyManager)ctx.getSystemService(Context.TELEPHONY_SERVICE);
  if(sm==null)return out.put("error","订阅服务不可用");
  int current=-1;
  try{current=android.telephony.SubscriptionManager.getDefaultDataSubscriptionId();}catch(RuntimeException ignored){}

  org.json.JSONArray cards=new org.json.JSONArray();
  java.util.List<android.telephony.SubscriptionInfo> active=null;
  try{active=sm.getActiveSubscriptionInfoList();}catch(RuntimeException ignored){}
  if(active==null||active.isEmpty()){
   active=new java.util.ArrayList<>();
   for(int slot=0;slot<2;slot++)try{
    android.telephony.SubscriptionInfo info=sm.getActiveSubscriptionInfoForSimSlotIndex(slot);
    if(info!=null&&info.getSimSlotIndex()==slot)active.add(info);
   }catch(RuntimeException ignored){}
  }
  if(active.isEmpty())return out.put("error","未读到活动订阅");
  for(android.telephony.SubscriptionInfo sub:active){
   if(sub==null)continue;
   int slot=sub.getSimSlotIndex()+1,id=sub.getSubscriptionId();
   if(slot<1||slot>2||id<0)continue;
   android.telephony.TelephonyManager t=null;
   try{if(tmgr!=null)t=tmgr.createForSubscriptionId(id);}catch(RuntimeException ignored){}
   CharSequence carrier=sub.getCarrierName();
   JSONObject c=new JSONObject().put("Slot",slot).put("ID",id).put("Name",carrier==null?"":carrier.toString()).put("Default",current==id);
   if(t==null){cards.put(c);continue;}
   try{android.telephony.ServiceState service=t.getServiceState();
    if(service!=null){
     c.put("Ready",service.getState()==0&&!service.getRoaming()&&!t.isNetworkRoaming());
     int[] widths=service.getCellBandwidths();
     if(widths!=null&&widths.length>0)c.put("Carriers",widths.length);
    }
   }catch(Exception ignored){}
   try{android.telephony.SignalStrength strength=t.getSignalStrength();if(strength!=null)c.put("Level",strength.getLevel());}catch(Exception ignored){}
   try{c.put("Data",t.isDataEnabled());}catch(Exception ignored){}
   try{c.put("Network",t.getDataNetworkType());}catch(Exception ignored){}

   long start=q.optLong("start",0);
   if(start>0&&start<=System.currentTimeMillis())try{
    String subscriber=t.getSubscriberId();
    if(subscriber!=null&&!subscriber.isEmpty()){
     android.app.usage.NetworkStats.Bucket b=ctx.getSystemService(android.app.usage.NetworkStatsManager.class).querySummaryForDevice(0,subscriber,start,System.currentTimeMillis());
     if(b!=null&&b.getRxBytes()>=0&&b.getTxBytes()>=0)c.put("Used",b.getRxBytes()+b.getTxBytes());
    }
   }catch(Exception ignored){}
   cards.put(c);
  }
  if(q.getString("action").equals("switch70")){
   int target=q.getInt("id");boolean ok=false;
   for(int i=0;i<cards.length();i++){
    JSONObject c=cards.getJSONObject(i);
    if(c.getInt("ID")==target&&c.getInt("Slot")==q.getInt("slot")&&c.optBoolean("Ready"))ok=true;
   }
   if(tmgr==null||cards.length()!=2||current<0||!ok||current!=q.getInt("from")||current==target||tmgr.getCallState()!=0)return out.put("error","卡状态已变、漫游、无服务或通话中");
   invoke(sm,"setDefaultDataSubId",int.class,target);
   for(int i=0;i<16;i++){
    Thread.sleep(300);
    if(android.telephony.SubscriptionManager.getDefaultDataSubscriptionId()==target)return out.put("join","changed");
   }
   return out.put("error","切卡未确认，请刷新后核对");
  }
  return out.put("Cards",cards);
 }
 static JSONObject usb70(boolean on)throws Exception{
  JSONObject out=new JSONObject();
  if(!on)invoke(tether,"stopTethering",int.class,1);
  else{
   Class<?> cb=Class.forName("android.net.TetheringManager$StartTetheringCallback");
   Object callback=Proxy.newProxyInstance(VioletAP.class.getClassLoader(),new Class<?>[]{cb},(proxy,m,args)->{
    if(m.getName().equals("hashCode"))return System.identityHashCode(proxy);
    if(m.getName().equals("equals"))return proxy==args[0];return null;});
   Object req=get(Class.forName("android.net.TetheringManager$TetheringRequest$Builder").getConstructor(int.class).newInstance(1),"build");
   tm.getMethod("startTethering",req.getClass(),Executor.class,cb).invoke(tether,req,(Executor)Runnable::run,callback);
  }
  return out.put("join","requested");
 }
 static JSONObject scan70()throws Exception{
  org.json.JSONArray rows=new org.json.JSONArray();
  for(ScanResult r:((WifiManager)wifi).getScanResults()){
   long age=SystemClock.elapsedRealtime()-r.timestamp/1000;
   if(age<0||age>180000||rows.length()>=256)continue;
   rows.put(new JSONObject().put("MHz",r.frequency).put("Dbm",r.level));
  }
  return new JSONObject().put("Air",rows);
 }
 static JSONObject run(JSONObject q)throws Exception{
  Looper.prepareMainLooper();
  Class<?> at=Class.forName("android.app.ActivityThread");
  Context ctx=(Context)get(at.getMethod("systemMain").invoke(null),"getSystemContext");
  String action=q.getString("action");
  if(action.equals("mobile70")||action.equals("switch70")){
   try{return mobile70(ctx,q);}
   catch(SecurityException denied){return new JSONObject().put("error","系统拒绝 SIM 管理权限");}
   catch(Exception failure){return new JSONObject().put("error",action.equals("switch70")?"未能确认切卡结果，请刷新":"SIM 订阅接口暂不可用");}
  }
  wifi=ctx.getSystemService("wifi");tether=ctx.getSystemService("tethering");
  ap=Class.forName("android.net.wifi.SoftApConfiguration");
  builder=Class.forName(ap.getName()+"$Builder");tm=Class.forName("android.net.TetheringManager");

  if(action.equals("idle70")){
   if(ctx.getSystemService(android.telephony.TelephonyManager.class).getCallState()==0&&!ctx.getSystemService(PowerManager.class).isInteractive())return new JSONObject().put("join","idle");
   return new JSONObject();
  }
  if(action.equals("retry70")){
   android.net.ConnectivityManager cm=ctx.getSystemService(android.net.ConnectivityManager.class);
   android.net.Network net=cm.getActiveNetwork();
   if(net==null)return new JSONObject();
   cm.reportNetworkConnectivity(net,false);
   return new JSONObject().put("join","requested");
  }
  if(action.equals("rejoin70")){
   WifiManager w=(WifiManager)wifi;
   if(w.getConnectionInfo().getNetworkId()==q.getInt("networkId")&&w.reassociate())return new JSONObject().put("join","requested");
   return new JSONObject();
  }

  if(action.equals("usb70"))return usb70(q.getBoolean("on"));
  if(action.equals("scan70"))return scan70();
  if(action.equals("wake72")){
   if(state()==11)restart();
   return new JSONObject().put("running",enabled());
  }
  if(action.equals("sleep72")){
   if(!enabled())return new JSONObject().put("error","热点已关闭");
   invoke(tether,"stopTethering",int.class,0);
   for(int i=0;i<40;i++){Thread.sleep(200);if(state()==11)return new JSONObject().put("join","stopped");}
   return new JSONObject().put("error","未确认关闭");
  }
  if(action.equals("weakLeave")){
   WifiManager w=(WifiManager)wifi;
   WifiInfo n=w.getConnectionInfo();
   if(n!=null&&n.getNetworkId()==q.getInt("networkId")&&("\""+q.getString("ssid")+"\"").equals(n.getSSID())&&n.getRssi()>=-110&&n.getRssi()<q.getInt("threshold")-5&&w.disconnect())return new JSONObject().put("join","left");
   return new JSONObject().put("join","unchanged");
  }
  if(action.equals("homeJoin"))return homeJoin(q);
  if(action.equals("restore")){
   Object old=unpack(q.getString("backup"));write(old);restart();
   Object restored=current();
   if(!same(old,restored))throw new IllegalStateException();
   return info(restored);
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
  int iso=q.optInt("isolate",0);
  if(q.optInt("guest",0)>0&&(q.getString("ssid").equals(name(a))||q.getString("password").equals(password(a))))return new JSONObject().put("error","访客热点需使用不同的名称和密码");
  if(iso!=0){
   if(isolation72(a)==null)return new JSONObject().put("error","本系统未提供客户端隔离接口");
   invoke(b,"setClientIsolationEnabled",boolean.class,iso==1);
  }
  int width=q.optInt("width",0);
  if(width!=0){
   Class<?> t=Class.forName("android.net.wifi.SoftApInfo");
   int code=t.getField(width==1?"CHANNEL_WIDTH_AUTO":"CHANNEL_WIDTH_"+width+"MHZ").getInt(null);
   invoke(b,"setMaxChannelBandwidth",int.class,code);
  }
  int ch=q.optInt("channel",0),limit=q.optInt("limit",0);
  if(limit>0)invoke(b,"setMaxNumberOfClients",int.class,limit==99?0:limit);
  if(ch>0)b.getClass().getMethod("setChannel",int.class,int.class).invoke(b,ch,band);
  else if(band!=0)invoke(b,"setBand",int.class,band);
  String pass=q.getString("password");
  if(pass.isEmpty())pass=password(a);
  if(pass==null||pass.length()<8||pass.length()>63||pass.matches("[*]+"))return new JSONObject().put("error","请重新输入 8–63 位密码");
  b.getClass().getMethod("setPassphrase",String.class,int.class).invoke(b,pass,sec);
  Object next=get(b,"build");
  if(iso!=0&&!Boolean.valueOf(iso==1).equals(isolation72(next)))return new JSONObject().put("error","系统未接受隔离设置");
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
