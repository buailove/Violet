#!/usr/bin/ruby
#encoding: UTF-8
require 'base64'
require 'open3'
require 'cgi'
require 'tmpdir'
ADB=File.expand_path('~/android-tools/platform-tools/adb')
D='/data/adb/violet_relay'
BOOT='/data/adb/service.d/violet_relay.sh'
def adb(*args,input:'')
 target=defined?(SERIAL) ? ['-s',SERIAL] : ['-d']
 out,err,status=Open3.capture3(ADB,*target,*args,stdin_data:input,binmode:true)
 out.force_encoding('UTF-8');err.force_encoding('UTF-8')
 raise "ADB 操作失败 #{err} #{out}" unless status.success?
 out.strip
end
def root(script)
 adb('shell','-T','su -c /system/bin/sh',input:"set -e\n"+script+"\n")
end
def agent(action)
 root("sh #{D}/agent #{action}")
end
def install
 root("umask 077; test ! -e #{BOOT} && test ! -e #{D} || { echo '已有同名文件，请先检查';exit 1; };mkdir #{D}; cd #{D}; echo violet-v1 > owner")
 root("cd #{D}; cat > agent <<'ENDSCRIPT'\n"+PHONE+"\nENDSCRIPT\nsh -n agent; echo '"+DEX+"' | base64 -d > relay.dex;chmod 400 relay.dex; chmod 700 agent")
 launch="nohup /system/bin/sh #{D}/agent run </dev/null >/dev/null 2>&1 &"
 root("umask 077;cat > #{D}/boot <<'ENDSCRIPT'\n#!/system/bin/sh\nwhile [ \"$(getprop sys.boot_completed)\" != 1 ]; do sleep 5; done\nsleep 30\n"+launch+"\nENDSCRIPT\nchmod 700 #{D}/boot;mkdir -p /data/adb/service.d; cp -n #{D}/boot #{BOOT};chmod 700 #{BOOT}\n"+launch+"\nsleep 2;kill -0 $(cat #{D}/pid)")
 puts '手机监控进程已启动。热点与充电策略须分别通过测试。'
end
def page(line)
 time,ap,up,addr,pct,temp,status,traffic,clash,agh,charge,auto=line.split('|',-1)
 raise '读取状态失败' unless auto
 status={'Charging'=>'充电中','Discharging'=>'放电中','Not charging'=>'未充电','Full'=>'已充满'}.fetch(status,status)
 cards=[['上游网络',up=='null' ? '暂无' : up],['热点接口',ap=='-' ? '未开启' : ap],['热点网关',addr.empty? ? '—' : addr],['电量与温度',"#{pct}% · #{temp}°C"],['充电状态',status],['接收 / 发送 · MiB',traffic.empty? ? '—' : traffic],['热点自动恢复',auto.empty? ? '未启用' : '已启用'],['充电保护',charge.empty? ? '未启用' : '65% – 80%'],['Clash',clash.empty? ? '未检测到' : '运行中'],['AdGuard Home',agh.empty? ? '未检测到' : '运行中']]
 <<~HTML
 <!doctype html><html lang="zh-CN"><meta charset="utf-8"><meta http-equiv="refresh" content="10"><meta name="viewport" content="width=device-width,initial-scale=1"><title>红米网络管理</title>
 <style>body{background:#edf2ef;color:#122f2b;font:16px -apple-system,sans-serif;margin:7vh auto;width:min(92%,890px)}header{background:#103d37;color:white;border-radius:24px;padding:32px}small{color:#98d8bf;letter-spacing:2px}h1{font-size:32px}main{display:grid;grid-template-columns:repeat(auto-fit,minmax(235px,1fr));gap:12px;margin:16px 0}section{background:white;padding:22px;border-radius:18px;color:#53726a}b{display:block;margin-top:10px;color:#183f39;font-size:23px}a{display:inline-block;padding:12px 16px;background:#bdf4da;color:#103d37;border-radius:12px;text-decoration:none;margin:5px}footer{font-size:14px;line-height:1.8}</style>
 <header><small>VIOLET　 /　 REDMI NOTE 7 PRO</small><h1>网络与电池</h1>
 <a target="_blank" href="http://127.0.0.1:19090/ui/">Clash 分流 ↗</a><a target="_blank" href="http://127.0.0.1:13000/">广告过滤 ↗</a></header>
 <main>#{cards.map{|k,x|"<section>#{k}<b>#{CGI.escapeHTML(x)}</b></section>"}.join}</main>
 <footer>采样时间 #{CGI.escapeHTML(time)} · 统计当前热点接口累计流量，接口重建后可能清零。<br>保持 USB 和终端连接以刷新。切换自动恢复和充电保护请返回终端菜单。</footer></html>
 HTML
end
def dashboard
 [[13000,3000],[19090,9090]].each do |a,b|
   list=adb('forward','--list')
   next if list.lines.any?{|l|l.split==[SERIAL,"tcp:#{a}","tcp:#{b}"]}
   adb('forward','--no-rebind',"tcp:#{a}","tcp:#{b}")
 end
 Dir.mktmpdir do |tmp|
   path=tmp+'/index.html'
   puts '面板刷新中，按 Control+C 返回菜单。'
   first=true
   loop do
     File.write(path+'.new',page(agent('check')))
     File.rename(path+'.new',path)
     system('/usr/bin/open',path) if first
     first=false
     sleep 8
   end
 end
rescue Interrupt
 puts '面板停止刷新'
end
def confirm(msg)
 print msg+" 输入 y 确认 > "
 STDIN.gets.to_s.strip=='y'
end
def remove_tool
 root("cd #{D}; grep -qx violet-v1 owner; if [ -e #{BOOT} ];then cmp boot #{BOOT} || exit 1;rm #{BOOT};fi; if [ -f agent ];then sh agent stop; i=0;while [ -f pid ] && [ $i -lt 50 ];do sleep 1;i=$((i+1));done; if [ -f pid ] && kill -0 $(cat pid) 2>/dev/null;then exit 1;fi;sh agent uncharge;fi;test ! -f paused;rm -f agent relay.dex boot owner last-start.log tested stop pid auto charge agent.next agent.previous upgrade.sh upgrade.log;cd /;rmdir #{D}")
end
def upgrade
 puts '正在核对手机端版本并等待旧监控退出，通常需要 5–40 秒。'
 puts root(<<~SH)
   cd #{D}
   umask 077
   grep -qx violet-v1 owner
   cmp boot #{BOOT}
   [ ! -f paused ] && [ ! -f probe2.lock/pending ] || { echo '有未恢复的暂停标记，请先检查充电';exit 1; }
   cat > agent.next <<'ENDVIOLET'
   #{PHONE.rstrip}
   ENDVIOLET
   sh -n agent.next
   chmod 700 agent.next
   if [ "$(cat agent)" = "$(cat agent.next)" ];then
     rm -f agent.next
   else
     [ ! -f charge ] || { echo '旧策略仍启用，先选 6';exit 1; }
     printf '%s\\n' "$(cat agent)" | sha256sum | grep -q '^5ebeab414bb3becabf1ed8e0515a686c0eb273fa67fae224e5da4d8f74b31189 ' || { echo '手机端版本不匹配，未覆盖';rm -f agent.next;exit 1; }
   fi
   B=/sys/class/power_supply/battery
   S=$B/charging_enabled
   if [ -e charge ];then echo '保护已启用，无需重复操作';exit 0;fi
   [ "$(cat "$S")" = 1 ] && [ "$(cat "$B/health")" = Good ] && [ -w "$S" ] || { echo '充电状态不满足要求';rm -f agent.next;exit 1; }
   if [ -e agent.next ];then
     cat > upgrade.sh <<'ENDUP'
     umask 077
     start_monitor(){
       nohup /system/bin/sh ./agent run </dev/null >/dev/null 2>&1 &
       sleep 2
       [ -s pid ] && kill -0 "$(cat pid)" 2>/dev/null
     }
     touch stop || exit 1
     i=0
     while [ -s pid ] && kill -0 "$(cat pid)" 2>/dev/null && [ "$i" -lt 70 ];do sleep 1;i=$((i+1));done
     rm -f stop
     if [ -s pid ] && kill -0 "$(cat pid)" 2>/dev/null;then echo '旧进程未退出，未升级';exit 1;fi
     if cp agent agent.previous && mv agent.next agent && start_monitor;then
       echo '手机端已升级'
     else
       if [ -s agent.previous ];then mv agent.previous agent;fi
       start_monitor
       echo '升级失败，已尝试恢复旧版本'
       exit 1
     fi
   ENDUP
     nohup /system/bin/sh upgrade.sh </dev/null >upgrade.log 2>&1 &
     job=$!
     wait "$job" || { cat upgrade.log;exit 1; }
     cat upgrade.log
   fi
   test -s pid
   kill -0 "$(cat pid)"
   test "$(cat "$S")" = 1
   test "$(cat "$B/health")" = Good
   touch charge
   echo "已启用 80% 停充、65% 恢复。当前电量 $(cat "$B/capacity")%，状态 $(cat "$B/status")"
   if [ -f auto ];then echo '热点自动恢复保持开启';fi
 SH
end
def main
 abort '请在 Mac 终端运行，未找到 ADB' unless File.executable?(ADB)
 Object.const_set(:SERIAL,adb('get-serialno'))
 abort '需要红米 Note 7 Pro Android 17' unless adb('shell','getprop ro.product.device')=='violet' && adb('shell','getprop ro.build.version.release')=='17'
 abort '请在 Magisk 授权 Shell' unless root('id -u')=='0'
 puts '已连接红米 Note 7 Pro · Android 17 · Root'
 loop do
   puts "\n1 安装并测试热点   2 中文面板   3 测试并启用充电保护\n4 暂停热点恢复     5 恢复自动热点   6 关闭充电保护\n7 重试热点测试     8 升级并启用 80/65 保护     9 卸载本工具     0 退出"
   print '选择 > '
   choice=STDIN.gets
   break unless choice
   begin
     case choice.strip
     when '1','7'
       if choice.strip=='1'
         next unless confirm('将新增手机端开机服务，已有模块保持原样。')
         install
       end
       next unless confirm('请保留 WiFi，手动关闭个人热点，等 10 秒后开始测试。')
       puts agent('trial')
       if confirm('请用另一台设备连接热点，关闭其移动数据。能打开网页并同意启用开机恢复吗？')
         agent('auto');puts '已开启热点自启与恢复。需要手动关闭热点时请先选 4。'
       end
     when '2' then dashboard
     when '8'
       next unless confirm('仅适用于已通过 charging_enabled 停充和恢复测试的本机。保留热点，更新手机端服务并启用 80/65 保护。')
       upgrade
     when '3'
       next unless confirm('仅在 40–79% 正在充电时测试。暂停约 8 秒后恢复。请保持连接，勿中断。')
       puts agent('charge')
     when '4' then agent('manual');puts '已暂停恢复，不会主动关热点。'
     when '5' then agent('auto');puts '已开启自动恢复。'
     when '6' then agent('uncharge');puts '充电控制交还系统。'
     when '9'
       next unless confirm('移除本工具的开机服务和手机端文件，保留原有配置。')
       remove_tool
       puts '卸载完成。USB 映射在拔线后失效。'
     when '0' then break
     end
   rescue StandardError=>e
     warn e.message
     warn '操作未完成，请保留上面的提示。需要关闭充电保护时选 6。'
   end
 end
end
DEX='ZGV4CjAzNQD+GcY64AR1qfsrnkaw5mvsoynqadRm5c5ABgAAcAAAAHhWNBIAAAAAAAAAALgFAAAjAAAAcAAAABAAAAD8AAAACQAAADwBAAAAAAAAAAAAAA8AAACoAQAAAQAAACACAAAABAAAQAIAAD4DAABGAwAASQMAAEwDAABQAwAAWQMAAHcDAACSAwAArQMAAOQDAAAdBAAATgQAAG4EAACDBAAAlwQAAKsEAAC/BAAA4AQAAOMEAADnBAAA6wQAAPEEAAAGBQAADQUAABMFAAAkBQAANgUAAEgFAABOBQAAVAUAAGcFAAB7BQAAjgUAAJ4FAACqBQAAAQAAAAQAAAAFAAAABgAAAAcAAAAIAAAACQAAAAoAAAALAAAADAAAAA0AAAAOAAAADwAAABAAAAARAAAAFQAAAAIAAAACAAAAAAAAAAIAAAADAAAAAAAAAAIAAAAHAAAAAAAAAAMAAAAKAAAASAIAAAIAAAANAAAAAAAAABEAAAAOAAAAAAAAABIAAAAOAAAAUAIAABQAAAAOAAAAWAIAABMAAAAOAAAAZAIAAAEABQAAAAAAAQAIABwAAAABAAYAHQAAAAEABQAeAAAAAgABABkAAAACAAAAIQAAAAQABAAYAAAABAADABoAAAAGAAYAAAAAAAYAAgAWAAAACAAHACAAAAAJAAUAGwAAAAkABQAfAAAACgAFAAAAAAAMAAYAFwAAAAEAAAABAAAACgAAAEACAAD/////AAAAACgDAAAAAAAAAQAAAAUAAAABAAAACwAAAAEAAAAAAAAAAwAAAAcADQAFAAAAAQAAAA8AAAABAAEABAAAAAAAAAAEAAAAcBANAAAADgAGAAEABAAAAAAAAAAtAAAAcQAMAAAAcQAFAAAADABuEAQAAAAMABoBIgBuIAcAEAAMAR8BCABuEAYAAAAMAiIDBgASBHAgCABDAG4QCQADAAwDIgQBAHAQAAAEAG5ACgAxQnEACwAAAA4AAAABAAEABAAAAAAAAAAFAAAAEgBxEA4AAAAOAAAAAgACAAQAAAAAAAAABQAAABIQcRAOAAAADgAAAAAAAgIAgYAE7AQBCYQFAgGMBgEB8AUGPGluaXQ+AAFJAAFMAAJMTAAHTFJlbGF5OwAcTGFuZHJvaWQvYXBwL0FjdGl2aXR5VGhyZWFkOwAZTGFuZHJvaWQvYXBwL0NvbnRleHRJbXBsOwAZTGFuZHJvaWQvY29udGVudC9Db250ZXh0OwA1TGFuZHJvaWQvbmV0L1RldGhlcmluZ01hbmFnZXIkU3RhcnRUZXRoZXJpbmdDYWxsYmFjazsAN0xhbmRyb2lkL25ldC9UZXRoZXJpbmdNYW5hZ2VyJFRldGhlcmluZ1JlcXVlc3QkQnVpbGRlcjsAL0xhbmRyb2lkL25ldC9UZXRoZXJpbmdNYW5hZ2VyJFRldGhlcmluZ1JlcXVlc3Q7AB5MYW5kcm9pZC9uZXQvVGV0aGVyaW5nTWFuYWdlcjsAE0xhbmRyb2lkL29zL0xvb3BlcjsAEkxqYXZhL2xhbmcvT2JqZWN0OwASTGphdmEvbGFuZy9TdHJpbmc7ABJMamF2YS9sYW5nL1N5c3RlbTsAH0xqYXZhL3V0aWwvY29uY3VycmVudC9FeGVjdXRvcjsAAVYAAlZJAAJWTAAEVkxMTAATW0xqYXZhL2xhbmcvU3RyaW5nOwAFYnVpbGQABGV4aXQAD2dldE1haW5FeGVjdXRvcgAQZ2V0U3lzdGVtQ29udGV4dAAQZ2V0U3lzdGVtU2VydmljZQAEbG9vcAAEbWFpbgARb25UZXRoZXJpbmdGYWlsZWQAEm9uVGV0aGVyaW5nU3RhcnRlZAARcHJlcGFyZU1haW5Mb29wZXIADnN0YXJ0VGV0aGVyaW5nAApzeXN0ZW1NYWluAAl0ZXRoZXJpbmcAAAAACwAAAAAAAAABAAAAAAAAAAEAAAAjAAAAcAAAAAIAAAAQAAAA/AAAAAMAAAAJAAAAPAEAAAUAAAAPAAAAqAEAAAYAAAABAAAAIAIAAAEQAAAFAAAAQAIAAAEgAAAEAAAAbAIAAAAgAAABAAAAKAMAAAIgAAAjAAAAPgMAAAAQAAABAAAAuAUAAA=='
PHONE=<<'ANDROID'
#!/system/bin/sh
D=/data/adb/violet_relay
cd "$D" || exit 1
umask 077
B=/sys/class/power_supply/battery
S=$B/charging_enabled
readb(){ cat "$B/$1" 2>/dev/null; }
state(){ dumpsys tethering | awk '/^[ \t]*[a-zA-Z0-9_.-]+ - TetheredState - lastError = 0/ && $1 ~ /^(wlan|ap|swlan)/ {ap=$1} /Current upstream:/ {up=$3;exit} END{print ap?ap:"-",up?up:"null"}'; }
restore(){
 [ -f paused ] || return 0
 if echo 1 > "$S" && [ "$(cat "$S")" = 1 ]; then rm -f paused; else echo "请检查充电开关，恢复失败";return 1;fi
}
pause_charge(){
 [ "$(cat "$S")" = 1 ] && [ "$(readb status)" = Charging ] || return 1
 watchpid=$$; touch paused || return 1
 (
   trap - EXIT
   while [ -f paused ] && kill -0 "$watchpid" 2>/dev/null;do sleep 30;done
   if [ -f paused ] && ! kill -0 "$watchpid" 2>/dev/null;then restore;fi
 ) </dev/null >/dev/null 2>&1 &
 echo 0 > "$S" && [ "$(cat "$S")" = 0 ] || { restore;return 1; }
}
probe(){
 p=$(readb capacity)
 case "$p" in ''|*[!0-9]*) return 1;; esac
 [ "$p" -ge 40 ] && [ "$p" -lt 80 ] && [ "$(readb status)" = Charging ] || { echo "需在 40–79% 且正在充电时测试，当前未修改";return 1;}
 [ ! -f charge ] || return 0
 trap 'restore' EXIT
 trap 'exit 1' HUP TERM INT
 pause_charge || return 1
 sleep 8
 result=$(readb status)
 echo "暂停后 $result"
 restore || return 1
 sleep 10
 echo "恢复后 $(readb status)"
 case "$result" in Discharging|'Not charging') ;; *) return 1;;esac
 [ "$(readb status)" = Charging ] && touch charge && echo '已启用 80% 暂停、65% 恢复'
}
battery(){
 [ -f charge ] || return
 [ "$(readb health)" = Good ] || { restore;return; }
 p=$(readb capacity)
 case "$p" in ''|*[!0-9]*) restore;return;;esac
 if [ -f paused ];then
   if [ "$p" -le 65 ] || [ "$(cat "$S")" != 0 ];then restore;fi
 elif [ "$p" -ge 80 ] && [ "$p" -le 100 ] && [ "$(readb status)" = Charging ];then
   if pause_charge;then
     sleep 8
     case "$(readb status)" in Discharging|'Not charging') ;; *) restore;rm -f charge;;esac
   else
     restore;rm -f charge
   fi
 fi
}
startap(){
 CLASSPATH="$D/relay.dex" timeout 25 /system/bin/app_process /system/bin Relay >last-start.log 2>&1
 sleep 5
 set -- $(state)
 [ "$1" != - ] || { head -6 last-start.log;return 1;}
 echo "共享接口 $1，上游 $2"
}
report(){
 set -- $(state)
 ap=$1;up=$2
 addr=$(ip -4 -o addr show dev "$ap" 2>/dev/null | awk 'NR==1{split($4,a,"/");print a[1]}')
 stat=$(awk -v a="$ap:" '$1==a{printf "%.1f / %.1f",$2/1048576,$10/1048576}' /proc/net/dev)
 temp=$(readb temp | awk '{printf "%.1f",$1/10}')
 echo "$(date '+%H:%M:%S')|$ap|$up|$addr|$(readb capacity)|$temp|$(readb status)|$stat|$(pidof clash | cut -c1-8)|$(pidof AdGuardHome | cut -c1-8)|$(test -f charge && echo ON)|$(test -f auto && echo ON)"
}
case "$1" in
check) report;;
trial) set -- $(state);[ "$1" = - ] || { echo "热点还开着，请先手动关闭热点，保留 WiFi";exit 1; }; startap && touch tested;;
charge) if [ -f charge ];then echo 已启用;else probe;fi;;
uncharge) rm -f charge;restore;;
auto) [ -f tested ] && touch auto;;
manual) rm -f auto;;
stop) rm -f auto charge;touch stop;restore;;
run)
 [ ! -f pid ] || ! kill -0 "$(cat pid)" 2>/dev/null || exit 0
 echo $$ > pid
 trap 'restore; rm -f pid' EXIT
 trap 'exit' INT TERM HUP
 restore
 tries=0; lost=0
 while [ ! -f stop ]; do
   battery
   if [ -f auto ];then
     set -- $(state)
     if [ "$1" = - ];then
       if [ "$tries" -lt 3 ];then tries=$((tries+1));startap;fi
     else
       tries=0
     fi
     case "$2" in null|'')
       lost=$((lost+1))
       if [ "$lost" = 3 ] && [ "$(settings get global airplane_mode_on)" = 0 ] && [ "$(settings get global wifi_on)" = 1 ];then
         cmd wifi start-scan >/dev/null 2>&1
       fi;;
     *) lost=0;;esac
   fi
   sleep 30 &
   wait $!
 done;;
esac
ANDROID
main if __FILE__ == $0
