package cn.violet.manager2;
import android.app.AlertDialog;
import android.content.*;
import android.content.pm.*;
import android.database.*;
import android.net.Uri;
import android.os.ParcelFileDescriptor;
import android.provider.*;
import java.io.*;
import java.net.URL;
import java.security.MessageDigest;
import java.util.Arrays;
import javax.net.ssl.HttpsURLConnection;
import org.json.JSONObject;

// Only the verified client package is exposed, with a temporary URI grant.
public class Upgrade extends ContentProvider {
 static final Uri URI=Uri.parse("content://cn.violet.manager2.update/client.apk");
 static final String ROOT="https://raw.githubusercontent.com/buailove/Violet/main/";
 static final String TYPE="application/vnd.android.package-archive";
 static File apk(Context c){return new File(c.getCacheDir(),"client.apk");}
 public boolean onCreate(){return true;}
 public String getType(Uri u){return URI.equals(u)?TYPE:null;}
 public Cursor query(Uri u,String[] p,String w,String[] a,String sort){
  if(!URI.equals(u))return null;
  MatrixCursor r=new MatrixCursor(new String[]{OpenableColumns.DISPLAY_NAME,OpenableColumns.SIZE});
  r.addRow(new Object[]{"VioletManager.apk",apk(getContext()).length()});return r;
 }
 public ParcelFileDescriptor openFile(Uri u,String mode)throws FileNotFoundException{
  if(!URI.equals(u)||!"r".equals(mode))throw new FileNotFoundException();
  return ParcelFileDescriptor.open(apk(getContext()),ParcelFileDescriptor.MODE_READ_ONLY);
 }
 public Uri insert(Uri u,ContentValues v){throw new UnsupportedOperationException();}
 public int delete(Uri u,String s,String[] a){throw new UnsupportedOperationException();}
 public int update(Uri u,ContentValues v,String s,String[] a){throw new UnsupportedOperationException();}
 static byte[] load(Main m,String path,int limit)throws Exception{
  HttpsURLConnection c=(HttpsURLConnection)new URL(ROOT+path).openConnection();
  try{
   c.setConnectTimeout(12000);c.setReadTimeout(30000);c.setUseCaches(false);c.setInstanceFollowRedirects(false);
   if(c.getResponseCode()!=200)throw new IOException();
   try(InputStream in=c.getInputStream()){return m.bytes(in,limit);}
  }finally{c.disconnect();}
 }
 static boolean active(Main m,int g){return !m.isFinishing()&&!m.isDestroyed()&&m.gen==g&&m.hasWindowFocus();}
 static void check(Main m){
  int g=m.gen;
  m.tell("正在检查 GitHub 客户端版本…");
  m.pool.execute(()->{
   try{
    JSONObject j=new JSONObject(new String(load(m,"releases/client-v2.json",8192),"UTF-8"));
    long code=j.getLong("code");String v=j.getString("version"),hash=j.getString("sha256");
    if(!v.matches("[0-9]+([.][0-9]+){1,2}")||!hash.matches("[0-9a-f]{64}"))throw new IOException();
    long now=m.getPackageManager().getPackageInfo(m.getPackageName(),0).getLongVersionCode();
    m.runOnUiThread(()->{
     if(!active(m,g))return;
     if(code<=now){m.tell(code==now?"已是当前发布版本 "+v:"本机版本高于发布版本");return;}
     new AlertDialog.Builder(m).setTitle("更新 Violet 管理至 "+v)
      .setMessage("从 GitHub 下载 APK，校验文件和应用签名后交给系统确认安装。")
      .setNegativeButton("取消",null).setPositiveButton("下载并校验",(d,b)->download(m,g,v,code,hash)).show();
    });
   }catch(Exception e){m.runOnUiThread(()->m.tell("检查失败，请确认可以访问 GitHub 后重试"));}
  });
 }
 static synchronized void verify(Main m,String v,long code,String hash)throws Exception{
  byte[] bytes=load(m,"dist/VioletManager-"+v+".apk",20971520);
  if(!hash.equals(Pin.hex(MessageDigest.getInstance("SHA-256").digest(bytes))))throw new SecurityException();
  File tmp=File.createTempFile("violet",".apk",m.getCacheDir());
  try{
   try(FileOutputStream out=new FileOutputStream(tmp)){out.write(bytes);}
   PackageManager pm=m.getPackageManager();
   PackageInfo old=pm.getPackageInfo(m.getPackageName(),PackageManager.GET_SIGNING_CERTIFICATES);
   PackageInfo next=pm.getPackageArchiveInfo(tmp.getAbsolutePath(),PackageManager.GET_SIGNING_CERTIFICATES);
   if(next==null||!old.packageName.equals(next.packageName)||!v.equals(next.versionName)||next.getLongVersionCode()!=code
     ||code<=old.getLongVersionCode()||next.signingInfo==null||old.signingInfo==null
     ||!Arrays.equals(old.signingInfo.getApkContentsSigners(),next.signingInfo.getApkContentsSigners()))throw new SecurityException();
   if(!tmp.renameTo(apk(m)))throw new IOException();
  }finally{tmp.delete();}
 }
 static void download(Main m,int g,String v,long code,String hash){
  m.tell("正在下载并校验，请保持应用在前台");
  m.pool.execute(()->{
   try{
    verify(m,v,code,hash);
    m.runOnUiThread(()->{
     if(!active(m,g))return;
     try{
      if(!m.getPackageManager().canRequestPackageInstalls()){
       new AlertDialog.Builder(m).setTitle("需要允许安装应用").setMessage("允许此来源后返回，再点一次检查客户端更新。")
        .setNegativeButton("取消",null).setPositiveButton("前往设置",(d,i)->{
         try{m.startActivity(new Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,Uri.parse("package:"+m.getPackageName())));}
         catch(Exception e){m.tell("请在系统设置中允许此应用安装更新");}
        }).show();return;
      }
      m.startActivity(new Intent(Intent.ACTION_VIEW).setDataAndType(URI,TYPE).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION));
     }catch(Exception e){m.tell("无法启动系统安装器");}
    });
   }catch(Exception e){m.runOnUiThread(()->m.tell("下载或安装包校验失败，已停止更新"));}
  });
 }
}
