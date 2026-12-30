package cn.violet.manager2;
import android.app.*;
import android.appwidget.*;
import android.content.*;
import android.widget.RemoteViews;
import org.json.*;
import java.util.*;
public class Tile extends AppWidgetProvider {
 static RemoteViews latest;
 static long last,tx,rx,draw;
 static String ip="",remaining="";
 static synchronized void balance(Context c,double gb,double used){
  String s=gb>0&&used>=0?String.format(Locale.US,"套餐剩余约 %.2f GB",Math.max(0,gb-used)):"";
  if(s.equals(remaining))return;
  remaining=s;
  if(latest!=null){latest.setTextViewText(R.id.balance,remaining);publish(c);}
 }
 static PendingIntent open(Context c){
  return PendingIntent.getActivity(c,0,new Intent(c,Main.class).addFlags(Intent.FLAG_ACTIVITY_CLEAR_TOP|Intent.FLAG_ACTIVITY_SINGLE_TOP),PendingIntent.FLAG_IMMUTABLE);
 }
 public void onUpdate(Context c,AppWidgetManager m,int[] ids){publish(c);}
 static synchronized void publish(Context c){
  AppWidgetManager m=AppWidgetManager.getInstance(c);
  if(m==null)return;
  RemoteViews v=latest==null?new RemoteViews(c.getPackageName(),R.layout.tile):latest;
  v.setOnClickPendingIntent(R.id.card,open(c));
  m.updateAppWidget(new ComponentName(c,Tile.class),v);
 }
 static synchronized void clear(Context c){
  remaining="";latest=null;last=draw=0;publish(c);
 }
 static synchronized void sample(Context c,JSONObject o){
  long t=o.optLong("ts"),x=o.optLong("tx",-1),y=o.optLong("rx",-1);
  if(t<=last&&last-t<60000)return;
  String addr=o.optString("ip"),speed="等待网速采样";
  if(last>0&&t>last&&t-last<240000&&addr.length()>0&&addr.equals(ip)&&tx>=0&&rx>=0&&x>=tx&&y>=rx){
   double k=.008/(t-last);
   speed=String.format(Locale.US,"↓ %.2f   ↑ %.2f Mbps",(x-tx)*k,(y-rx)*k);
  }
  last=t;tx=x;rx=y;ip=addr;
  if(t>=draw&&t-draw<12000&&draw>0)return;
  draw=t;
  JSONObject d=o.optJSONObject("today");
  String daily=d==null?"—":String.format(Locale.US,"%.2f GiB",(d.optDouble("Down",0)+d.optDouble("Up",0))/1073741824);
  RemoteViews v=new RemoteViews(c.getPackageName(),R.layout.tile);
  v.setTextViewText(R.id.title,"Violet   ·   "+android.text.format.DateFormat.format("MM/dd HH:mm",System.currentTimeMillis())+"  采样");
  v.setTextViewText(R.id.speed,speed);
  v.setTextViewText(R.id.detail,"今日 "+daily+"   电量 "+(o.optInt("level",-1)<0?"—":o.optInt("level")+"%")+"   "+(o.optInt("temp")==0?"—":o.optInt("temp")/10.0+"°C"));
  v.setTextViewText(R.id.balance,remaining);latest=v;publish(c);
 }
}
