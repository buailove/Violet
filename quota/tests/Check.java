package cn.violet.quota;
class Check {
 static void check(String s,String expected){if(!Parse.quota(s).equals(expected))throw new AssertionError(s);}
 public static void main(String[] a){
 check("【中国广电】国内通用流量共300GB，已用15GB，剩余285.00GB。","285.00 GB");
 check("剩余流量：0M","0 MB");
 check("您的流量余量为 155.70 mb","155.70 MB");
 check("已用流量5GB，话费剩余12元","");
 check("流量剩余1GB500MB","");
 check("流量剩余1GB以下","");
 check("验证码123456，剩余流量20GB","");
 check("定向流量剩余50GB","");
 check("国内流量剩余50GB；定向流量剩余20GB","50 GB");
 check("流量剩余50GB；通用流量剩余20GB","");
 check("剩余通话100分钟，已用流量15GB","");
 if(!Parse.due(9,9,86400000,false)||Parse.due(8,9,86400000,false)||Parse.due(12,9,86400000,false)||Parse.due(10,9,86400000,true)||Parse.due(9,9,3000,false))throw new AssertionError();
 System.out.println("11 parser / 5 scheduling checks passed");
 }
}
