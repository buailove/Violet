package cn.violet.manager2;

import android.app.AlertDialog;
import android.content.Intent;
import android.net.Uri;
import android.text.InputType;
import android.widget.*;

final class Remote59 {
 static final String PKG="com.carriez.flutter_hbb", KEY="rustdesk.id59";
 static final String DOWNLOAD="https://github.com/rustdesk/rustdesk/releases/latest";
 static String normalize(String raw){
  String id=raw.replace(" ","").trim();
  return id.matches("[0-9]{6,16}")?id:"";
 }
 static void open(Main m,String id){
  if(!id.isEmpty()){
   try{
    Intent i=new Intent(Intent.ACTION_VIEW,Uri.parse("rustdesk://connection/new/"+id)).setPackage(PKG);
    m.startActivity(i);return;
   }catch(RuntimeException ignored){}
  }
  try{
   Intent i=m.getPackageManager().getLaunchIntentForPackage(PKG);
   if(i!=null){
    m.startActivity(i);
    if(!id.isEmpty())m.tell("请在 RustDesk 中手动输入红米 ID");
    return;
   }
  }catch(RuntimeException ignored){}
  new AlertDialog.Builder(m).setTitle("未能打开 RustDesk")
   .setMessage("请在两部手机安装官方 Android 版。红米 Note 7 Pro 通常选 aarch64。安装后回到此处连接。")
   .setNegativeButton("关闭",null).setPositiveButton("官方发布页",(dialog,which)->{
    try{m.startActivity(new Intent(Intent.ACTION_VIEW,Uri.parse(DOWNLOAD)));}
    catch(RuntimeException e){m.tell("请用浏览器打开 github.com/rustdesk/rustdesk/releases");}
   }).show();
 }
 static void show(Main m){
  ScrollView scroll=new ScrollView(m);
  LinearLayout box=new LinearLayout(m);box.setOrientation(LinearLayout.VERTICAL);
  box.setPadding(m.d(22),m.d(12),m.d(22),m.d(4));scroll.addView(box);
  TextView intro=new TextView(m);intro.setTextSize(15);intro.setLineSpacing(m.d(3),1);
  intro.setText("远控由 RustDesk 单独连接，无需先登录 Violet。两部手机都要安装 RustDesk。");box.addView(intro);
  EditText field=new EditText(m);field.setSingleLine();field.setInputType(InputType.TYPE_CLASS_NUMBER);
  field.setHint("红米的 RustDesk 数字 ID");field.setText(m.pref.getString(KEY,""));field.setSelection(field.length());field.setSaveEnabled(false);box.addView(field);
  CheckBox save=new CheckBox(m);save.setText("仅在本机记住 ID");save.setChecked(m.pref.contains(KEY));box.addView(save);
  TextView help=new TextView(m);help.setTextSize(14);help.setLineSpacing(m.d(4),1);
  help.setText("在红米上准备\n1. 在 RustDesk 安全设置中设置独立强密码，选择允许密码验证。\n2. 打开屏幕共享，启用 RustDesk 输入辅助服务，启动服务并确认系统录屏提示。\n3. 记下红米 ID。离开前请在另一网络试连。\n\n在主力手机上连接\n填写上方 ID，点「连接」，只在 RustDesk 中输入远控密码。留空可直接打开应用。\n\n重启、锁屏或系统停止共享后，可能需要在红米上重新授权。停止红米端共享即可关闭远控。");
  box.addView(help);
  Button clear=new Button(m);clear.setText("清除本机记录的 ID");clear.setEnabled(m.pref.contains(KEY));box.addView(clear);
  clear.setOnClickListener(v->{m.pref.edit().remove(KEY).apply();field.setText("");save.setChecked(false);clear.setEnabled(false);m.tell("已清除 Violet 保存的 ID");});
  AlertDialog d=new AlertDialog.Builder(m).setTitle("远程控制红米").setView(scroll)
   .setNegativeButton("取消",null).setPositiveButton("连接",null).create();
  d.setOnShowListener(x->d.getButton(AlertDialog.BUTTON_POSITIVE).setOnClickListener(v->{
   String raw=field.getText().toString().trim(),id=normalize(raw);
   if(!raw.isEmpty()&&id.isEmpty()){field.setError("请填写 6 至 16 位数字 ID");return;}
   if(save.isChecked()&&!id.isEmpty())m.pref.edit().putString(KEY,id).apply();
   else m.pref.edit().remove(KEY).apply();
   d.dismiss();open(m,id);
  }));
  d.show();
 }
}
