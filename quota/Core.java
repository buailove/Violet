package cn.violet.quota;
import android.app.*;
import android.app.job.*;
import android.content.*;
import android.telephony.*;
import android.util.AtomicFile;
import java.io.*;
import java.util.*;
import java.time.*;
class Core {
 final Context c; final SharedPreferences p;
 static final ZoneId zone=ZoneId.of("Asia/Shanghai");
 static final String[] perms={"android.permission.READ_PHONE_STATE","android.permission.SEND_SMS","android.permission.RECEIVE_SMS"};
 static final String[] labels={"尚未查询","等待广电回复","已收到余量","未识别余量，请核对原短信","发送失败，请检查短信权限和 SIM","未收到有效回复","已暂停，请检查 SIM 或权限","定时任务启动失败"};
 Core(Context x){c=x;p=x.getSharedPreferences("query",0);}
 String get(String k){return p.getString(k,"");}
 long time(String k){return p.getLong(k,0);}
 boolean on(){return p.getBoolean("on",false);}
 int state(){int n=p.getInt("state",0);return n==1&&System.currentTimeMillis()-time("last")>600000?5:n;}
 List<SubscriptionInfo> sims(){
  try{List<SubscriptionInfo> a=c.getSystemService(SubscriptionManager.class).getActiveSubscriptionInfoList();if(a!=null)return a;}catch(Exception ignored){}
  return Collections.emptyList();
 }
 void sync(){
  AtomicFile a=new AtomicFile(new File(c.getFilesDir(),"quota78"));FileOutputStream o=null;
  try{o=a.startWrite();o.write((time("at")+"|"+get("value")+"|"+state()+"|"+time("last")+"|"+(on()?p.getInt("hour",9):-1)+"|"+p.getInt("slot",0)).getBytes("UTF-8"));a.finishWrite(o);}
  catch(Exception e){if(o!=null)a.failWrite(o);}
 }
 void stop(){p.edit().putBoolean("on",false).commit();c.getSystemService(JobScheduler.class).cancel(78);sync();}
 void start(int hour){
  JobInfo job=new JobInfo.Builder(78,new ComponentName(c,Daily.class)).setPeriodic(1800000L).setPersisted(true).build();
  try{if(c.getSystemService(JobScheduler.class).schedule(job)==JobScheduler.RESULT_SUCCESS){
   p.edit().putBoolean("on",true).putInt("hour",hour).commit();sync();return;}}catch(Exception ignored){}
  p.edit().putInt("state",7).commit();stop();
 }
 void fail(int status){
  int n=p.getInt("miss",0);
  p.edit().putInt("state",status).commit();if(n>=3||status==6)stop();else sync();
 }
 void send(boolean daily){
  long now=System.currentTimeMillis();ZonedDateTime t=ZonedDateTime.now(zone);
  String day=t.toLocalDate().toString();
  if(daily&&(!on()||!Parse.due(t.getHour(),p.getInt("hour",9),now-time("last"),day.equals(get("day")))))return;
  if(now-time("last")<600000)return;
  if(daily&&p.getInt("miss",0)>=3){fail(state());return;}
  int id=p.getInt("id",-1);boolean ok=false;
  for(SubscriptionInfo s:sims())if(s.getSubscriptionId()==id&&s.getSimSlotIndex()+1==p.getInt("slot",0))ok=true;
  for(String perm:perms)if(c.checkSelfPermission(perm)!=0)ok=false;
  if(!ok||!get("cmd").matches("[a-zA-Z0-9#*]{1,20}")){fail(6);return;}
  if(!p.edit().putLong("last",now).putString("day",day).putInt("state",1).putInt("miss",p.getInt("miss",0)+1).commit())return;
  sync();
  try{
   PendingIntent pi=PendingIntent.getBroadcast(c,78,new Intent(c,Sent.class).putExtra("last",now),PendingIntent.FLAG_IMMUTABLE|PendingIntent.FLAG_UPDATE_CURRENT);
   SmsManager.getSmsManagerForSubscriptionId(id).sendTextMessage("10099",null,get("cmd"),pi,null);
  }catch(Exception e){fail(4);}
 }
}
