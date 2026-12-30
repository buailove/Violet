package cn.violet.manager2;
import javax.net.ssl.*;
import java.security.*;
import java.security.cert.*;
import java.util.*;
final class Pin implements X509TrustManager {
 final String expected,ip;
 volatile String seen="";
 Pin(String host,String known){ip=host;expected=known;}
 static String hex(byte[] b){StringBuilder s=new StringBuilder();for(byte v:b)s.append(String.format(Locale.US,"%02x",v&255));return s.toString();}
 static String digest(X509Certificate c)throws CertificateException{
  try{return hex(MessageDigest.getInstance("SHA-256").digest(c.getEncoded()));}
  catch(NoSuchAlgorithmException e){throw new CertificateException(e);}
 }
 public void checkServerTrusted(X509Certificate[] chain,String auth)throws CertificateException{
  if(chain==null||chain.length==0)throw new CertificateException("empty");
  X509Certificate cert=chain[0];cert.checkValidity();
  boolean found=false;Collection<List<?>> names=cert.getSubjectAlternativeNames();
  if(names!=null)for(List<?> entry:names)if(Integer.valueOf(7).equals(entry.get(0))&&ip.equals(entry.get(1)))found=true;
  if(!found)throw new CertificateException("IP mismatch");
  seen=digest(cert);
  if(!expected.equals(seen))throw new CertificateException("fingerprint");
 }
 public void checkClientTrusted(X509Certificate[] c,String a)throws CertificateException{throw new CertificateException();}
 public X509Certificate[] getAcceptedIssuers(){return new X509Certificate[0];}
 SSLSocketFactory factory()throws Exception{
  SSLContext c=SSLContext.getInstance("TLS");c.init(null,new TrustManager[]{this},null);return c.getSocketFactory();
 }
}
