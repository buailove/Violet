package cn.violet.manager2;
import java.io.*;
import java.security.cert.CertificateFactory;
import java.security.cert.X509Certificate;
import java.util.concurrent.TimeUnit;

final class LocalPin67 {
 static final String HOST="127.0.0.1";
 static String check(String seen,String saved,InputStream pem)throws Exception{
  X509Certificate cert=(X509Certificate)CertificateFactory.getInstance("X.509").generateCertificate(pem);
  String disk=Pin.digest(cert);
  if(!disk.equalsIgnoreCase(saved.trim()))return "红米上的指纹文件与证书文件不一致，未绑定。请保留两个文件。";
  if(!disk.equals(seen))return "本机文件一致，但 8444 实际返回了另一张证书。请返回连接页重新连接，仍不一致请停止绑定。";
  new Pin(HOST,disk).checkServerTrusted(new X509Certificate[]{cert},"UNKNOWN");
  return "";
 }
 static String verify(String seen)throws Exception{
  Process proc=new ProcessBuilder("su","-c","cd /data/adb/violet_web || exit 1; cat cert-127.0.0.1.txt && echo && cat cert-127.0.0.1.pem").redirectErrorStream(true).start();
  try{
   proc.getOutputStream().close();
   if(!proc.waitFor(40,TimeUnit.SECONDS))return "读取超时，请核对 Root 授权。";
   if(proc.exitValue()!=0)return "读取失败，请核对 Root 授权和本机证书文件。";
   try(BufferedInputStream in=new BufferedInputStream(proc.getInputStream())){
    StringBuilder hex=new StringBuilder();
    int c;
    while((c=in.read())!=-1&&c!=10&&hex.length()<128)hex.append((char)c);
    String saved=hex.toString().trim();
    if(!saved.matches("[a-fA-F0-9]{64}"))return "指纹文件格式异常或 Root 命令返回了额外信息，未绑定。";
    return check(seen,saved,in);
   }
  }finally{proc.destroy();}
 }
}
