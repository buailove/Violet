package cn.violet.quota;
import android.app.*;
import android.os.*;
import android.view.*;
import android.widget.*;
import android.telephony.*;
import android.graphics.drawable.*;
import android.graphics.*;
import java.util.*;
import java.time.*;
import java.time.format.*;
public class Main extends Activity {
 Core q;LinearLayout box; TextView balance,status; EditText code; Spinner sim,hour; List<SubscriptionInfo> cards;
 int dp(int v){return Math.round(v*getResources().getDisplayMetrics().density);}
 <T extends View>T add(T v){LinearLayout.LayoutParams l=new LinearLayout.LayoutParams(-1,-2);l.topMargin=dp(10);box.addView(v,l);return v;}
 TextView text(String s,int size){TextView v=add(new TextView(this));v.setText(s);v.setTextSize(size);v.setTextColor(0xff28344a);v.setLineSpacing(dp(3),1);return v;}
 void button(String title,boolean primary,Runnable action){Button b=add(new Button(this));b.setText(title);b.setAllCaps(false);b.setTextColor(primary?Color.WHITE:0xff304aa2);GradientDrawable d=new GradientDrawable();d.setCornerRadius(dp(18));d.setColor(primary?0xff3659ca:0xffe4ebfa);b.setBackground(d);b.setOnClickListener(v->action.run());}
 void toast(String s){Toast.makeText(this,s,Toast.LENGTH_LONG).show();}
 void confirm(String s,Runnable f){new AlertDialog.Builder(this).setTitle("确认查询设置").setMessage(s+"。可能产生短信费用，请确认指令仅用于查余量。").setNegativeButton("取消",null).setPositiveButton("确认",(d,w)->{f.run();refresh();}).show();}
 void choose(boolean auto){
  for(String perm:Core.perms)if(checkSelfPermission(perm)!=0){requestPermissions(Core.perms,1);return;}
  int i=sim.getSelectedItemPosition();if(i<0||i>=cards.size()){toast("没有可用的 SIM 卡");return;}
  SubscriptionInfo a=cards.get(i);int id=a.getSubscriptionId(),slot=a.getSimSlotIndex()+1,h=hour.getSelectedItemPosition();
  String cmd=code.getText().toString().trim();if(!cmd.matches("[a-zA-Z0-9#*]{1,20}")){toast("请填写已向广电核实的查询指令");return;}
  boolean same=id==q.p.getInt("id",-1)&&slot==q.p.getInt("slot",0)&&cmd.equals(q.get("cmd"));
  String desc="用 SIM "+slot+" 向 10099 发送「"+cmd+"」";
  if(auto){
   if(!same||q.time("at")==0||q.state()!=2){toast("先用这张卡和指令成功查询一次");return;}
   confirm("每天北京时间 "+h+" 点起，"+desc,()->q.start(h));
  }else{
   if(System.currentTimeMillis()-q.time("last")<600000){toast("两次查询至少间隔 10 分钟");return;}
   confirm("立即"+desc+(same?"":"，更换设置会暂停原计划并清除旧余量"),()->{
    if(!same){q.stop();q.p.edit().clear().putInt("id",id).putInt("slot",slot).putString("cmd",cmd).commit();}
    q.send(false);
   });
  }
 }
 public void onCreate(Bundle b){
  super.onCreate(b);q=new Core(this);ScrollView scroll=new ScrollView(this);scroll.setBackgroundColor(0xfff5f7fc);scroll.setFitsSystemWindows(true);
  box=new LinearLayout(this);box.setOrientation(1);box.setPadding(dp(22),dp(24),dp(22),dp(45));scroll.addView(box);setContentView(scroll);
  text("VIOLET    /    中国广电",14).setTextColor(0xff3659ca);
  balance=text("",32);balance.setTypeface(Typeface.DEFAULT_BOLD);status=text("",15);
  text("查询卡及指令",19);
  sim=add(new Spinner(this));sim.setMinimumHeight(dp(48));
  code=add(new EditText(this));code.setSingleLine();code.setHint("填写广电确认的查流量指令");code.setText(q.get("cmd"));
  text("固定发送至 10099。请先向广电核实当地短信查询方式。需要电话和短信权限，仅在查询后 10 分钟内匹配该卡的 10099 回复，不保存短信原文。",14);
  button("授权并识别 SIM 卡",false,()->requestPermissions(Core.perms,1));
  button("发送一次查询短信",true,()->choose(false));
  text("每日查询时间",19);hour=add(new Spinner(this));hour.setMinimumHeight(dp(48));List<String> hours=new ArrayList<>();
  for(int j=0;j<=21;j++)hours.add(String.format(Locale.ROOT,"%02d:00   北京时间",j));
  hour.setAdapter(new ArrayAdapter<String>(this,android.R.layout.simple_spinner_dropdown_item,hours));hour.setSelection(q.p.getInt("hour",9));
  text("首次查询成功后可开启。系统可能延迟，超过 3 小时跳过当天。连续 3 次无结果暂停。修改卡或指令后需重新试查。",14);
  button("开启或更新每日查询",true,()->choose(true));button("关闭定时查询",false,()->{q.stop();refresh();});
  text("离线预览 · 不发短信",19);EditText sample=add(new EditText(this));sample.setHint("可粘贴已脱敏的余量短信");sample.setSaveEnabled(false);
  button("检查能否识别",false,()->{String v=Parse.quota(sample.getText().toString());toast(v.isEmpty()?"未识别出唯一的余量":v);});
 }
 void load(){
  cards=q.sims();List<String> labels=new ArrayList<>();int pos=0;
  for(SubscriptionInfo a:cards){if(a.getSubscriptionId()==q.p.getInt("id",-1))pos=labels.size();labels.add("SIM "+(a.getSimSlotIndex()+1)+"    "+a.getCarrierName());}
  if(labels.isEmpty())labels.add("请授权并确认已插卡");
  sim.setAdapter(new ArrayAdapter<String>(this,android.R.layout.simple_spinner_dropdown_item,labels));sim.setSelection(pos);
 }
 public void onRequestPermissionsResult(int r,String[] p,int[] g){super.onRequestPermissionsResult(r,p,g);load();for(String perm:Core.perms)if(checkSelfPermission(perm)!=0){toast("权限不足，请检查系统是否允许此应用收发短信");break;}}
 void refresh(){
  long t=q.time("at");balance.setText(t==0?"等待首次查询":q.get("value"));
  String date=t==0?"":("SIM "+q.p.getInt("slot",0)+" · 上次余量 "+Instant.ofEpochMilli(t).atZone(Core.zone).format(DateTimeFormatter.ofPattern("MM-dd HH:mm"))+"\n");
  status.setText(date+Core.labels[q.state()]+"\n"+(q.on()?"每天 "+q.p.getInt("hour",9)+" 点起 · SIM "+q.p.getInt("slot",0)+" · "+q.get("cmd"):"定时查询已关闭"));
 }
 Runnable tick=new Runnable(){public void run(){refresh();status.postDelayed(this,3000);}};
 protected void onResume(){super.onResume();load();tick.run();}
 protected void onPause(){status.removeCallbacks(tick);super.onPause();}
}
