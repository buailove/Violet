package cn.violet.manager2;

import android.app.AlertDialog;
import android.content.Intent;
import android.net.Uri;
import android.text.InputType;
import android.widget.*;
import android.app.Dialog;
import android.view.*;
import android.graphics.drawable.*;
import android.content.res.ColorStateList;
import android.text.*;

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
 static void show(Main m){show(m,"auto");}
 static void show(Main m,String mode){new Sheet(m,mode);}
 static final class Sheet{
  final Main m;
  final int ink,dim,blue,paper,soft,red;
  final Dialog dialog;
  final LinearLayout content;
  final EditText field;
  final Switch remember;
  final TextView action;
  GradientDrawable bg(int color,int radius){
   GradientDrawable d=new GradientDrawable();d.setColor(color);d.setCornerRadius(m.d(radius));return d;
  }
  LinearLayout row(LinearLayout parent,int margin){
   LinearLayout v=new LinearLayout(m);v.setGravity(Gravity.CENTER_VERTICAL);
   LinearLayout.LayoutParams p=new LinearLayout.LayoutParams(-1,-2);p.topMargin=m.d(margin);parent.addView(v,p);return v;
  }
  TextView label(LinearLayout parent,String title,int size,int color,int gap,boolean stretch){
   TextView v=new TextView(m);v.setText(title);v.setTextSize(size);v.setTextColor(color);v.setLineSpacing(m.d(2),1);
   LinearLayout.LayoutParams p=new LinearLayout.LayoutParams(stretch?0:-1,-2,stretch?1:0);p.topMargin=m.d(gap);parent.addView(v,p);return v;
  }
  void tap(TextView v,int color,View.OnClickListener click){
   v.setGravity(Gravity.CENTER);v.setMinHeight(m.d(46));v.setPadding(m.d(8),m.d(8),m.d(8),m.d(8));
   v.setBackground(new RippleDrawable(ColorStateList.valueOf(0x333587ff),bg(color,15),bg(-1,15)));
   v.setFocusable(true);v.setOnClickListener(click);
  }
  void submit(){
   String raw=field.getText().toString().trim(),id=normalize(raw);
   if(!raw.isEmpty()&&id.isEmpty()){field.setError("请填写 6 至 16 位数字 ID");field.requestFocus();return;}
   if(remember.isChecked()&&!id.isEmpty())m.pref.edit().putString(KEY,id).apply();
   else if(!remember.isChecked())m.pref.edit().remove(KEY).apply();
   dialog.dismiss();open(m,id);
  }
  Sheet(Main main,String mode){
   m=main;
   boolean night="dark".equals(mode)||"oled".equals(mode)||(!"light".equals(mode)&&(m.getResources().getConfiguration().uiMode&48)==32);
   ink=night?0xffedf4ff:0xff14253c;dim=night?0xffb0bfd4:0xff50657d;
   blue=night?0xff9ec4ff:0xff245cca;paper=night?0xff131e2e:0xffffffff;
   soft=night?0xff202f45:0xfff0f4fa;red=night?0xffffaaa0:0xffb03737;
   dialog=new Dialog(m,android.R.style.Theme_Material_Light_Dialog_NoActionBar);
   Window win=dialog.getWindow();win.setBackgroundDrawable(new ColorDrawable(0));win.setDimAmount(.40f);
   win.setSoftInputMode(WindowManager.LayoutParams.SOFT_INPUT_ADJUST_RESIZE|WindowManager.LayoutParams.SOFT_INPUT_STATE_HIDDEN);
   ScrollView sc=new ScrollView(m);sc.setBackground(bg(paper,26));sc.setClipToOutline(true);sc.setFillViewport(false);
   content=new LinearLayout(m);content.setOrientation(LinearLayout.VERTICAL);content.setPadding(m.d(20),m.d(18),m.d(20),m.d(14));content.setFocusableInTouchMode(true);sc.addView(content);
   LinearLayout top=row(content,0);
   TextView title=label(top,"远程控制红米",21,ink,0,true);title.setTypeface(android.graphics.Typeface.DEFAULT_BOLD);
   TextView close=label(top,"×",24,dim,0,false);close.setLayoutParams(new LinearLayout.LayoutParams(m.d(46),m.d(46)));close.setContentDescription("关闭");tap(close,paper,v->dialog.dismiss());
   label(content,"RustDesk  ·  设备 ID",14,dim,14,false);
   field=new EditText(m);field.setSingleLine();field.setInputType(InputType.TYPE_CLASS_NUMBER);field.setSaveEnabled(false);
   field.setTextSize(21);field.setTextColor(ink);field.setHintTextColor(dim);field.setHint("输入红米设备 ID");field.setBackground(bg(soft,14));
   field.setPadding(m.d(15),m.d(13),m.d(15),m.d(13));field.setText(m.pref.getString(KEY,""));field.setSelection(field.length());
   LinearLayout.LayoutParams fp=new LinearLayout.LayoutParams(-1,-2);fp.topMargin=m.d(7);content.addView(field,fp);
   remember=new Switch(m);remember.setText("在本机记住 ID");remember.setTextColor(ink);remember.setTextSize(14);remember.setChecked(m.pref.contains(KEY));remember.setMinHeight(m.d(54));
   remember.setThumbTintList(ColorStateList.valueOf(-1));
   remember.setTrackTintList(new ColorStateList(new int[][]{{android.R.attr.state_checked},{}},new int[]{0xff2864d9,0xff95a3b7}));content.addView(remember,new LinearLayout.LayoutParams(-1,-2));
   action=label(content,"",17,-1,3,false);action.setTypeface(android.graphics.Typeface.DEFAULT_BOLD);tap(action,0xff245cca,v->submit());action.setMinHeight(m.d(52));
   TextWatcher watch=new TextWatcher(){public void beforeTextChanged(CharSequence s,int a,int b,int c){}public void onTextChanged(CharSequence s,int a,int b,int c){}public void afterTextChanged(Editable s){action.setText(s.length()==0?"打开 RustDesk":"连接红米");}};
   field.addTextChangedListener(watch);watch.afterTextChanged(field.getText());
   field.setImeOptions(android.view.inputmethod.EditorInfo.IME_ACTION_GO);
   field.setOnEditorActionListener((v,id,k)->{if(id!=android.view.inputmethod.EditorInfo.IME_ACTION_GO)return false;submit();return true;});
   TextView hint=label(content,"远控密码只在 RustDesk 中输入",12,dim,9,false);hint.setGravity(Gravity.CENTER);
   TextView toggle=label(content,"首次设置与连接帮助  ＋",14,blue,7,false);
   LinearLayout help=row(content,0);help.setOrientation(LinearLayout.VERTICAL);help.setPadding(m.d(13),m.d(4),m.d(13),m.d(10));help.setBackground(bg(soft,14));help.setVisibility(View.GONE);
   label(help,"1   两台手机安装 RustDesk。在红米上设置独立强密码，允许密码验证。",14,ink,8,false);
   label(help,"2   在红米开启输入辅助服务和屏幕共享，确认录屏授权。",14,ink,10,false);
   label(help,"3   在这里填写红米 ID，连接后再输入密码。离开前换个网络试连。",14,ink,10,false);
   label(help,"花屏时试选 VP8。锁屏或重启后，可能需在红米重新授权。停止共享即可关闭远控。",13,dim,12,false);
   TextView clear=label(help,"清除本机保存的 ID",14,red,8,false);clear.setVisibility(m.pref.contains(KEY)?View.VISIBLE:View.GONE);
   tap(clear,paper,v->new AlertDialog.Builder(m).setTitle("清除已保存的 ID？").setMessage("只清除 Violet 中的记录，保留 RustDesk 设置。").setNegativeButton("取消",null).setPositiveButton("清除",(d,w)->{m.pref.edit().remove(KEY).apply();field.setText("");remember.setChecked(false);clear.setVisibility(View.GONE);m.tell("已清除本机记录");}).show());
   tap(toggle,paper,v->{boolean expand=help.getVisibility()!=View.VISIBLE;help.setVisibility(expand?View.VISIBLE:View.GONE);toggle.setText(expand?"收起连接帮助  －":"首次设置与连接帮助  ＋");if(expand)sc.post(()->sc.smoothScrollTo(0,toggle.getTop()));});
   dialog.setContentView(sc);dialog.setCanceledOnTouchOutside(true);content.requestFocus();dialog.show();
   int width=m.getWindowManager().getCurrentWindowMetrics().getBounds().width();
   win.setLayout(Math.min(m.d(440),width-m.d(28)),WindowManager.LayoutParams.WRAP_CONTENT);
  }
 }
}
