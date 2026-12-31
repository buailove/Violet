#!/bin/bash
cd "$(dirname "$0")" || exit 1
bin="Violet 6.7.1.app/Contents/Helpers/VioletService"
[ -f "$bin" ] || bin="/Applications/$bin"
echo "Violet 6.7.1 · 独立窗口诊断"
if [ -f "$bin" ];then
 "$bin" --diagnose
 echo "窗口已关闭，退出码 $?"
else
 echo "请完整解压，将应用与本文件放在同一文件夹中。"
fi
read -r -p "按回车结束"
