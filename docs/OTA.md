# 服务端在线更新

## 已运行 4.1 至 4.8

保持供电，连接红米热点，在 2.1 至 3.1 客户端的「系统 → 服务端更新」检查并确认安装 4.9。重新连接后核对服务端版本。网页刷新或覆盖安装客户端 3.1 后可见新界面。Violet49.sh 是在线更新容器，不能直接运行。若检查仍显示 4.1，可稍后重试。若校验失败请停止并记录错误。

## 从 4.0 启用服务端在线更新

只适用于 Redmi Note 7 Pro（violet）、Android 17、原版 Violet 4.0 及目前的 Magisk 环境。服务端与客户端的版本号独立。需保留 2.1 旧后台、现有启动脚本及证书。红米无需安装 APK。

## 首次启用

1. 主力手机安装 [管理 2.1](../dist/VioletManager-2.1.apk?raw=true)，连接红米热点，进入「系统 → 服务端更新」。确认显示红米 4.0，点击「暂存内置 4.1 升级包」。等到显示校验通过。仅暂存不会升级。
2. 保持供电和热点，Mac 通过 USB 连接红米，下载 [Violet41.command](../scripts/Violet41.command?raw=true)。确认来源和脚本内容后在 Mac 终端运行 `bash ~/Downloads/Violet41.command`，输入 41 确认。已有 ADB Shell 的用户也可以只运行以下一行，二选一。

```sh
su -c 'set -e; f=$(mktemp /data/adb/v41.XXXXXX); trap "rm -f $f" EXIT; cp /data/adb/violet3/pending.sh "$f"; sha256sum "$f" | grep -q "^360cb185123266ea314f3c051725426708e4f9dd04d04506764788a111c31d70 " || { echo BAD_HASH; exit 1; }; sh "$f"'
```

3. 出现 V41_INSTALLED 后重新连接。启动过程中可能沿用 V31_READY 提示。若出现 V40_RESTORED 代表已恢复。BAD_HASH 时停止并核对暂存文件。版本不匹配请停止，不要改动备份。
4. 手动回到 4.0 可在 ADB Shell 执行 `su -c 'sh /data/adb/violet3/rollback41'`。仅在没有更新进行时使用。

## 日常操作

进入「系统 → 服务端更新 → 检查更新」。红米主动通过 HTTPS 请求 GitHub 的固定地址，只在有更高版本时提供确认选项。确认有效期为五分钟。确定后下载，校验并替换服务，8444 会短暂停止。保持供电，恢复连接后检查版本和状态。网络异常时不会跳过验证。若无法访问 GitHub，请更换可访问 GitHub 的上游后重试。没有后台自动安装。

更新范围为监测服务和内嵌网页。不会刷写 Android、替换启动脚本、更新 2.1 旧后台或安装手机 APK。启动失败或本机 HTTPS 版本检查失败会尝试恢复前一个程序。断电、磁盘损坏或旧进程无法停止时可能需要人工恢复。测试版未完成实机跨版本验证。

## 发布维护

服务端固定信任 ota/release.pub。私钥不在仓库，需由发布者单独保管。遗失私钥后需通过本地可信渠道重新部署信任锚。发布端使用 Go 1.24.6、Python 3.9+ 和 OpenSSL 3。已提交 ota/hotspot.dex。若需重建，设置 ANDROID_HOME，安装 Android SDK 35 和 Build Tools 35.0.0 后运行 `bash scripts/bridge.sh`。用 `bash scripts/build49.sh` 构建 4.9 在线包。重建 4.1 引导包请使用提交 5595968 的源码。后续同步递增 releaseCode 和 releaseVersion，保持 check、verify、status 和启动协议兼容，按编号生成 dist/VioletNN.sh。检查二进制后使用 python3 scripts/sign-update.py /安全路径/发布私钥 NN '版本说明' 生成 releases/stable.json。运行 go test ./...，审核签名及安装包后一起提交。客户端内置引导包始终对应 4.0 到 4.1。

清单签名覆盖设备、版本号、说明和解压后程序摘要。在线安装只读取 PAYLOAD 后的压缩程序，不执行下载的外层脚本。外层首次引导脚本由客户端固定校验完整文件，用户在 ADB 再次核对并执行。
