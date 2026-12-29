#!/bin/bash
set -eu
export PATH="$HOME/platform-tools:/opt/homebrew/bin:/usr/local/bin:$PATH"
command -v adb >/dev/null || { echo '未找到 adb，请先安装 Android Platform Tools。'; exit 1; }
device=$(adb -d shell getprop ro.product.device | tr -d '\r')
[ "$device" = violet ] || { echo '请选择唯一一台 USB 连接的 Redmi Note 7 Pro。'; exit 1; }
echo '目标为 Redmi Note 7 Pro。请先通过 Violet 管理 2.1 暂存内置 4.1 升级包。'
echo '将核对 SHA-256，备份 4.0 后重启管理服务。请保持供电。'
read -r -p '输入 41 并按回车确认，其他输入取消：' answer
[ "$answer" = 41 ] || exit 0
adb -d shell <<'ANDROID'
su -c 'set -e; f=$(mktemp /data/adb/v41.XXXXXX); trap "rm -f $f" EXIT; cp /data/adb/violet3/pending.sh "$f"; sha256sum "$f" | grep -q "^360cb185123266ea314f3c051725426708e4f9dd04d04506764788a111c31d70 " || { echo BAD_HASH; exit 1; }; sh "$f"'
ANDROID
