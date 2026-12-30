package cn.violet.quota;
import java.util.regex.*;
import java.util.Locale;
class Parse {
 static final Pattern value=Pattern.compile("(?:剩余|余量|还剩|可用|剩下|尚余|剩)(?:的|为|约|共|有|流量|通用|国内|全国|高速|[:： ]){0,10}([0-9]{1,7}(?:[.][0-9]{1,6})?) *(GB?|MB?|KB?)(?![A-Z0-9])",Pattern.CASE_INSENSITIVE);
 static String quota(String s){
  if(s==null||s.length()>4096||!s.contains("流量")||s.contains("验证码"))return "";
  String found="";
  for(String part:s.split("[；;。！!\\n]")){
   if(!part.contains("流量")||part.matches(".*(定向|专属|夜间|闲时|境外|漫游|省内|赠送|低于|不足|小于|达到|提醒阈值).*"))continue;
   Matcher m=value.matcher(part);
   while(m.find()){
    if(!found.isEmpty()||part.substring(m.end()).matches("^ *(?:以下|以上|以内|[0-9]).*"))return "";
    String u=m.group(2).toUpperCase(Locale.ROOT);
    found=m.group(1)+" "+u.charAt(0)+"B";
   }
  }
  return found;
 }
 static boolean due(int now,int hour,long elapsed,boolean sameDay){
  return now>=hour && now<hour+3 && elapsed>=72000000L && !sameDay;
 }
}
