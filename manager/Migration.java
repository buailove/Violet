package cn.violet.manager2;

import android.app.AlertDialog;
import android.os.Build;
import java.io.*;
import java.security.MessageDigest;
import java.util.concurrent.atomic.AtomicBoolean;

final class Migration {
 private static final AtomicBoolean busy=new AtomicBoolean();
 static void add(Main m){
  if(!"violet".equals(Build.DEVICE)||!"17".equals(Build.VERSION.RELEASE))return;
  m.choice("本机服务迁移与回退",v->new AlertDialog.Builder(m)
   .setTitle("红米本机服务")
   .setItems(new String[]{"迁移 7.1–7.4 到 7.5","恢复迁移前的服务"},(dialog,n)->confirm(m,n==1))
   .setNegativeButton("取消",null).show());
 }
 private static void confirm(Main m,boolean restore){
  new AlertDialog.Builder(m).setTitle(restore?"恢复迁移前的服务？":"启用新版更新通道？")
  .setMessage((restore?"仅支持从 7.5 退回本机备份。":"先备份原服务程序，保留原配置、密码和证书。")+
    "需要本机 Root 权限。管理连接将短暂中断，请结束访客或热点试用，勿同时更新，保持本页打开。")
  .setNegativeButton("取消",null).setPositiveButton(restore?"恢复":"备份并迁移",(d,n)->{
    if(!busy.compareAndSet(false,true)){m.tell("已有操作进行中");return;}
    m.status.setText("请确认本机 Root 授权，等待服务核验…");
    m.pool.execute(()->{
     String note;
     try{note=run(m,restore);}catch(Exception e){note="未能确认执行结果，请检查 Root 授权和服务端版本";}
     finally{busy.set(false);}
     final String msg=note;
     m.runOnUiThread(()->{if(!m.isFinishing()&&!m.isDestroyed()){m.status.setText(msg);m.tell(msg);}});
    });
  }).show();
 }
 private static String run(Main m,boolean restore)throws Exception{
  byte[] buf=new byte[32768];
  MessageDigest hash=MessageDigest.getInstance("SHA-256");
  try(InputStream in=m.getAssets().open("migration75.sh")){
   int n;while((n=in.read(buf))!=-1)hash.update(buf,0,n);
  }
  String command="set -eu; umask 077; cd /data/adb/violet3; "+
   "t=$(mktemp -d .migrate.XXXXXX); trap 'rm -f \"$t/setup\"; rmdir \"$t\"' EXIT; "+
   "cat > \"$t/setup\"; sha256sum \"$t/setup\" | grep -q '^"+Pin.hex(hash.digest())+" ' || exit 1; "+
   "sh \"$PWD/$t/setup\""+(restore?" restore":"");
  Process p=new ProcessBuilder("su","-c",command).redirectErrorStream(true).start();
  try(OutputStream out=p.getOutputStream();InputStream in=m.getAssets().open("migration75.sh")){
   int n;while((n=in.read(buf))!=-1)out.write(buf,0,n);
  }
  String last="";
  try(BufferedReader input=new BufferedReader(new InputStreamReader(p.getInputStream()))){
   String s;while((s=input.readLine())!=null)last=s.trim();
  }
  if(p.waitFor()==0&&last.equals("MIGRATED"))return restore?"已恢复原服务，请重新连接":"已验证服务端 7.5，可在管理手机连接";
  switch(last){
   case "CURRENT":return "已经是该版本，无需重复迁移";
   case "VERSION":return "只支持官方仓库中的 7.1–7.4 服务端，未替换";
   case "BUSY":return "热点试用、更新或迁移未结束，请检查后再试";
   case "NO_BACKUP":return "备份或当前版本与迁移记录不符，未替换";
   case "CHECK_RESULT":return "新服务未通过检查，请核对当前版本及回退状态";
   case "CHECK_SERVICE":return "旧管理服务未响应，未替换";
   default:return "未确认迁移成功，请核对本机 Root 授权和原服务状态";
  }
 }
}
