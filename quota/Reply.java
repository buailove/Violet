package cn.violet.quota;
import android.content.*;
import android.telephony.*;
import android.provider.Telephony;
public class Reply extends BroadcastReceiver {
 public void onReceive(Context c,Intent i){
  if(!Telephony.Sms.Intents.SMS_RECEIVED_ACTION.equals(i.getAction()))return;
  Core q=new Core(c);long now=System.currentTimeMillis();
  if(q.state()!=1||now<q.time("last"))return;
  Object sub=i.getExtras().get("subscription");
  int id=sub instanceof Number?((Number)sub).intValue():i.getIntExtra(SubscriptionManager.EXTRA_SUBSCRIPTION_INDEX,-1);
  if(id<0&&q.sims().size()==1)id=q.sims().get(0).getSubscriptionId();
  if(id<0||id!=q.p.getInt("id",-1))return;
  StringBuilder b=new StringBuilder();
  for(SmsMessage m:Telephony.Sms.Intents.getMessagesFromIntent(i)){
   if(m==null||!("10099".equals(m.getOriginatingAddress())||"+8610099".equals(m.getOriginatingAddress())))return;
   b.append(m.getMessageBody());
  }
  if(b.indexOf("验证码")>=0)return;
  String v=Parse.quota(b.toString());
  if(v.isEmpty()){if(b.indexOf("流量")>=0)q.fail(3);return;}
  q.p.edit().putString("value",v).putLong("at",now).putInt("state",2).putInt("miss",0).commit();q.sync();
 }
}
