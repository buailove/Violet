package cn.violet.quota;
import android.content.*;
public class Sent extends BroadcastReceiver {
 public void onReceive(Context c,Intent i){
  Core q=new Core(c);
  if(i.getLongExtra("last",-1)==q.time("last")&&q.state()==1&&getResultCode()!=-1)q.fail(4);
 }
}
