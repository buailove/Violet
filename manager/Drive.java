package cn.violet.manager2;
import android.app.Activity;
import android.content.*;
import android.database.Cursor;
import android.net.*;
import android.provider.OpenableColumns;
import java.io.*;
import java.net.URL;
import java.security.MessageDigest;
import java.util.*;
import javax.net.ssl.HttpsURLConnection;
import org.json.JSONObject;

// Only open system-picker documents. No shared-storage permission is required.
final class Drive {
 final Main m;
 final String id,auth,host,pin,fileId;
 final boolean get,photo;
 final int gen;
 static final int PICK=76;
 static final int BLOCK=4<<20;
 Drive(Main m,String id,String auth,JSONObject spec){
  this.m=m;this.id=id;this.auth=auth;gen=m.gen;host=m.host;pin=m.expected;
  get=spec.optBoolean("get");photo=spec.optBoolean("photo");fileId=spec.optString("id");
 }
 void pick(String name){
  if(!m.local(host)||m.tail(host)||!host.equals(m.gateway(m.wifi()))){finish("请连接红米热点，使用本地地址登录");return;}
  Intent i=new Intent(get?Intent.ACTION_CREATE_DOCUMENT:Intent.ACTION_OPEN_DOCUMENT);
  i.addCategory(Intent.CATEGORY_OPENABLE);
  if(get){
   if(!fileId.matches("[fp][0-9a-f]{64}")){finish("文件标识无效");return;}
   i.setType("application/octet-stream").putExtra(Intent.EXTRA_TITLE,name.replace('/','_'));
  }else i.setType(photo?"image/*":"*/*").putExtra(Intent.EXTRA_ALLOW_MULTIPLE,true);
  try{m.startActivityForResult(i,PICK);}catch(Exception e){finish("无法打开系统文件选择器");}
 }
 void finish(String message){
  m.runOnUiThread(()->{
   if(m.drive!=this)return;
   m.drive=null;
   m.reply(gen,id,200,"{\"message\":"+JSONObject.quote(message)+"}");
  });
 }
 void result(int code,Intent i){
  if(code!=Activity.RESULT_OK||i==null){finish("已取消");return;}
  ArrayList<Uri> files=new ArrayList<>();
  if(!get&&i.getClipData()!=null){
   ClipData clip=i.getClipData();
   if(clip.getItemCount()>50){finish("每次最多选择 50 个文件");return;}
   for(int n=0;n<clip.getItemCount();n++)files.add(clip.getItemAt(n).getUri());
  }else files.add(i.getData());
  m.pool.execute(()->{
   int saved=0,skipped=0;
   String reason="";
   for(Uri u:files){
    try{
     if(gen!=m.gen)return;
     if(u==null||!"content".equals(u.getScheme())||"cn.violet.manager2.update".equals(u.getAuthority()))throw new IOException();
     if(get){download(u);finish("已下载并校验文件");return;}
     JSONObject res=upload(u);
     if(res.has("file")){if(res.optBoolean("duplicate"))skipped++;else saved++;}
     else{reason=res.optString("error","上传未完成");break;}
    }catch(Exception ex){reason=get?"下载未完成，请检查目标文件和连接":"请检查热点连接、文件权限及大小";break;}
   }
   finish(get?reason:"新增 "+saved+" 个，重复 "+skipped+" 个，未完成 "+(files.size()-saved-skipped)+" 个。"+reason);
  });
 }
 HttpsURLConnection connect(String path)throws Exception{
  Network n=m.wifi();
  if(gen!=m.gen||!host.equals(m.gateway(n))||pin.isEmpty()||!pin.equals(m.pref.getString("pin","")))throw new IOException();
  HttpsURLConnection c=(HttpsURLConnection)n.openConnection(new URL("https://"+host+":8444/drive/"+path),java.net.Proxy.NO_PROXY);
  c.setSSLSocketFactory(new Pin(host,pin).factory());c.setInstanceFollowRedirects(false);c.setUseCaches(false);
  c.setRequestMethod("POST");c.setConnectTimeout(7000);c.setReadTimeout(60000);
  c.setRequestProperty("Authorization",auth);c.setRequestProperty("Content-Type","application/octet-stream");
  return c;
 }
 void copy(InputStream in,OutputStream out,long expected,MessageDigest digest)throws Exception{
  byte[] buf=new byte[65536];int n;long total=0;
  while((n=in.read(buf))!=-1){
   total+=n;if(gen!=m.gen||total>expected)throw new IOException();
   if(digest!=null)digest.update(buf,0,n);
   out.write(buf,0,n);progress(total,expected);
  }
  if(total!=expected)throw new IOException();
 }
 JSONObject upload(Uri u)throws Exception{
  ContentResolver cr=m.getContentResolver();
  String name;long size;
  try(Cursor c=cr.query(u,new String[]{OpenableColumns.DISPLAY_NAME,OpenableColumns.SIZE},null,null,null)){
   if(c==null||!c.moveToFirst()||c.isNull(1))throw new IOException();
   name=c.getString(0);size=c.getLong(1);
  }
  if(size<0||name==null)throw new IOException();
  if(size>BLOCK)return blocks(u,"chunk?photo="+(photo?"1":"0")+"&name="+Uri.encode(name),size);
  HttpsURLConnection c=connect("put?photo="+(photo?"1":"0")+"&name="+Uri.encode(name));
  try{
   c.setDoOutput(true);c.setFixedLengthStreamingMode(size);
   try(InputStream in=cr.openInputStream(u);OutputStream out=c.getOutputStream()){copy(in,out,size,null);}
   return new JSONObject(m.read(c.getInputStream(),8192));
  }finally{c.disconnect();}
 }
 void progress(long done,long total){
  int pct=(int)(100.0*done/Math.max(1,total));
  if(pct==previous)return;
  previous=pct;
  m.runOnUiThread(()->{if(m.drive==this&&m.web!=null&&m.gen==gen)m.web.evaluateJavascript("progress77("+done+","+total+")",null);});
 }
 int previous=-1;
 JSONObject blocks(Uri u,String path,long size)throws Exception{
  final String key=UUID.randomUUID().toString().replace("-","");
  MessageDigest hash=MessageDigest.getInstance("SHA-256");
  byte[] block=new byte[BLOCK];long offset=0;
  try(InputStream in=m.getContentResolver().openInputStream(u)){
   while(offset<size){
    int len=(int)Math.min(BLOCK,size-offset),used=0;
    while(used<len){int n=in.read(block,used,len-used);if(n<=0)throw new IOException();used+=n;}
    if(offset+len==size&&in.read()!=-1)throw new IOException();
    hash.update(block,0,len);
    String next=path+"&key="+key+"&total="+size+"&offset="+offset;
    JSONObject ack=null;
    for(int attempt=0;attempt<5;attempt++){
     if(attempt>0)Thread.sleep(1000L<<(attempt-1));
     if(gen!=m.gen)throw new IOException();
     HttpsURLConnection c=null;
     try{
      c=connect(next);c.setDoOutput(true);c.setFixedLengthStreamingMode(len);
      try(OutputStream out=c.getOutputStream()){out.write(block,0,len);}
      if(c.getResponseCode()==404)return new JSONObject().put("error","请先升级红米服务端至 7.7");
      ack=new JSONObject(m.read(c.getInputStream(),8192));break;
     }catch(IOException e){if(attempt==4)throw e;}
     finally{if(c!=null)c.disconnect();}
    }
    if(ack==null)throw new IOException();
    if(ack.has("error"))return ack;
    offset+=len;
    if(ack.getLong("next")!=offset)throw new IOException();
    progress(offset,size);
    if(offset==size){
     String actual=ack.getJSONObject("file").getString("ID");
     if(!actual.equals((photo?"p":"f")+Pin.hex(hash.digest())))throw new IOException();
     return ack;
    }
   }
  }
  throw new IOException();
 }
 void download(Uri u)throws Exception{
  HttpsURLConnection c=connect("get?id="+fileId);
  try{
   if(c.getResponseCode()!=200||!"application/octet-stream".equals(c.getContentType()))throw new IOException();
   long n=c.getContentLengthLong();if(n<0)throw new IOException();
   MessageDigest hash=MessageDigest.getInstance("SHA-256");
   try(InputStream in=c.getInputStream();OutputStream out=m.getContentResolver().openOutputStream(u,"wt")){copy(in,out,n,hash);}
   if(!Pin.hex(hash.digest()).equals(fileId.substring(1)))throw new IOException();
  }finally{c.disconnect();}
 }
}
