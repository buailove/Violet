package cn.violet.manager2;
import android.app.*;
import android.content.*;
import android.net.*;
import android.os.*;
import org.json.*;
import java.io.*;
import java.net.*;
import javax.net.ssl.*;
import java.util.concurrent.*;

public class Monitor extends Service {
 static final class Watch {
  final String ip,pin,auth,peer;
  final boolean system;
  String lastDevice;
  int failures;
  boolean hot;
  Watch(Main m,String a){
   ip=m.host; pin=m.expected; auth=a;
   peer=m.tail(ip)?m.pref.getString("remotePeer",""):"";
   system=m.defaultRoute;
  }
 }
 static volatile Watch current;
 static void stop(Context c){
  current=null;c.stopService(new Intent(c,Monitor.class));
 }
 final ScheduledExecutorService work=Executors.newSingleThreadScheduledExecutor();
 NotificationManager nm;
 SharedPreferences prefs;
 public IBinder onBind(Intent i){return null;}
 Notification.Builder note(String channel,String title,String message){
  return new Notification.Builder(this,channel).setSmallIcon(R.drawable.notify)
   .setContentTitle(title).setContentText(message).setContentIntent(Tile.open(this))
   .setVisibility(Notification.VISIBILITY_PRIVATE);
 }
 void alert(int id,String title,String msg){
  nm.notify(id,note("alerts",title,msg).setAutoCancel(true).build());
 }
 public void onCreate(){
  super.onCreate();
  nm=getSystemService(NotificationManager.class);prefs=getSharedPreferences("violet",0);
  nm.createNotificationChannel(new NotificationChannel("watch","红米监测",NotificationManager.IMPORTANCE_LOW));
  nm.createNotificationChannel(new NotificationChannel("alerts","连接、温度与套餐提醒",NotificationManager.IMPORTANCE_DEFAULT));
 }
 public int onStartCommand(Intent i,int flags,int start){
  if(i==null||"stop".equals(i.getAction())||current==null){current=null;stopSelf();return START_NOT_STICKY;}
  PendingIntent end=PendingIntent.getService(this,2,new Intent(this,Monitor.class).setAction("stop"),PendingIntent.FLAG_IMMUTABLE);
  startForeground(29,note("watch","Violet · 正在监测红米",current.peer.isEmpty()?"热点连接 · 每分钟检查":"远程连接 · 每分钟检查")
   .setOngoing(true).addAction(new Notification.Action.Builder((android.graphics.drawable.Icon)null,"打开面板",Tile.open(this)).build()).addAction(new Notification.Action.Builder((android.graphics.drawable.Icon)null,"停止监测",end).build()).build());
  if(task==null)task=work.scheduleWithFixedDelay(()->{
   Watch w=current;if(w!=null)try{poll(w);}catch(Exception ignored){}
  },0,60,TimeUnit.SECONDS);
  return START_NOT_STICKY;
 }
 ScheduledFuture<?> task;
 public void onDestroy(){work.shutdownNow();super.onDestroy();}
 Network route(Watch w)throws Exception{
  ConnectivityManager cm=getSystemService(ConnectivityManager.class);
  Network active=cm.getActiveNetwork();
  NetworkCapabilities caps=active==null?null:cm.getNetworkCapabilities(active);
  boolean vpn=caps!=null&&caps.hasTransport(NetworkCapabilities.TRANSPORT_VPN);
  if(!w.peer.isEmpty()){
   LinkProperties lp=vpn?cm.getLinkProperties(active):null;
   if(lp!=null&&w.peer.equals(prefs.getString("remotePeer","")))
    for(LinkAddress a:lp.getLinkAddresses())if(w.peer.equals(a.getAddress().getHostAddress()))return null;
   throw new IOException();
  }
  if(vpn&&w.system)return null;
  for(Network n:cm.getAllNetworks()){
   NetworkCapabilities cap=cm.getNetworkCapabilities(n);
   LinkProperties lp=cm.getLinkProperties(n);
   if(cap==null||lp==null||!cap.hasTransport(NetworkCapabilities.TRANSPORT_WIFI)||cap.hasTransport(NetworkCapabilities.TRANSPORT_VPN))continue;
   for(RouteInfo r:lp.getRoutes())if(r.isDefaultRoute()&&r.getGateway()!=null&&w.ip.equals(r.getGateway().getHostAddress()))return n;
  }
  throw new IOException();
 }
 JSONObject fetch(Watch w,String path)throws Exception{
  if(current!=w||!w.pin.equals(prefs.getString(w.peer.isEmpty()?"pin":"remotePin","")))throw new SecurityException();
  Network n=route(w);URL u=new URL("https://"+w.ip+":8444/"+path);
  HttpsURLConnection c=(HttpsURLConnection)(n==null?u.openConnection(java.net.Proxy.NO_PROXY):n.openConnection(u,java.net.Proxy.NO_PROXY));
  try{
   c.setSSLSocketFactory(new Pin(w.ip,w.pin).factory());c.setInstanceFollowRedirects(false);
   c.setConnectTimeout(7000);c.setReadTimeout(13000);c.setUseCaches(false);
   c.setRequestProperty("Authorization",w.auth);c.setRequestProperty("Content-Type","application/json");
   c.setDoOutput(true);c.setRequestMethod("POST");
   try(OutputStream out=c.getOutputStream()){out.write("{\"action\":\"status\"}".getBytes("UTF-8"));}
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
 void poll(Watch w){
  try{
   JSONObject a=fetch(w,"api");
   if(current!=w||!a.has("ts"))throw new IOException();
   Tile.sample(this,a);
   if(w.failures>=2)alert(30,"红米连接已恢复","已重新收到热点数据");
   w.failures=0;
   int t=a.optInt("temp"),limit=a.optJSONObject("opts")==null?40:a.optJSONObject("opts").optInt("Alert",40);
   if(t>0&&t>=limit*10&&!w.hot){w.hot=true;alert(31,"红米电池温度提醒",t/10.0+"°C · 已达到设置的 "+limit+"°C");}
   if(t>0&&t<=(limit-2)*10)w.hot=false;
   double gb=prefs.getFloat("planGB",0);gb=Math.round(gb*100)/100.0;

   JSONObject s;
   try{s=fetch(w,"status");}catch(IOException e){if(e instanceof SSLHandshakeException)throw e;return;}
   String date=s.optString("date");
   if(current!=w||!s.optBoolean("valid")||date.length()!=10)return;
   JSONObject extra=s.optJSONObject("extra60");
   String event=extra==null?"":extra.optString("Event70","");
   if(w.lastDevice!=null&&event.contains("新出现设备")&&!event.equals(w.lastDevice))alert(34,"热点发现未标记为可信的设备","可能是重新连接或随机地址变化。打开控制中心核对运行记录。");
   if(extra!=null&&extra.has("Event70"))w.lastDevice=event;
   if(gb<=0)return;
   JSONObject traffic=extra==null?null:extra.optJSONObject("Traffic");
   JSONObject m=traffic==null?s.getJSONObject("month"):traffic.getJSONObject("Total");
   double used=(m.getDouble("Rx")+m.getDouble("Tx"))/1e9;
   int threshold=prefs.getInt("threshold",80);
   int stage=used>=gb?2:used*100>=threshold*gb?1:0;
   Tile.balance(this,gb,used);
   String cycle=(traffic==null?date.substring(0,7):traffic.getString("Start"))+"/"+gb+"/"+threshold;
   if(stage>(cycle.equals(prefs.getString("cycle",""))?prefs.getInt("stage",0):0)){
    alert(32,stage==2?"本期套餐额度已用完":"本期流量已达 "+threshold+"%",String.format(java.util.Locale.US,"估算已用 %.2f / %.2f GB，请核对运营商账单",used,gb));
    prefs.edit().putString("cycle",cycle).putInt("stage",stage).apply();
   }
  }catch(SecurityException|SSLHandshakeException e){
   if(current==w){stop(this);alert(33,"监测已停止","请重新核对证书和登录授权");}
  }catch(Exception e){
   if(current==w&&++w.failures==2)alert(30,"暂时无法连接红米",w.peer.isEmpty()?"请检查热点连接":"请检查两端 Tailscale 和网络");
  }
 }
}
