# Violet 安装与回退

只适用于已取得 Magisk Root 的 Redmi Note 7 Pro（代号 `violet`），Android 17。先备份重要数据，保持手机可本地操作，并使用可信任的网络。脚本可能重启管理进程。请勿在不匹配的设备上跳过版本检查。

## 1. 确认起点

在红米的 ADB Shell 中分别运行以下命令。Bugjaeger 的 Shell 中无需添加 `adb shell` 前缀。

```sh
getprop ro.product.device
getprop ro.build.version.release
su -c id
```

预期依次为 `violet`、`17`、含 `uid=0` 的输出。首次授权需在红米上确认。只复制命令，勿把提示符或返回结果粘回终端。

- 首次部署从第 2 节开始。
- 已安装 2.1 且 8443 可登录，跳到第 3 节。
- 已安装 3.0 且 8444 显示监测预览版，跳到第 4 节。
- 若已显示 3.1，无需再次安装。

## 2. 首次部署基础服务和 2.1

1. 从仓库下载 ZIP 并解压，在项目根目录打开 macOS 终端。安装 Ruby 和 Android Platform Tools，检查 `~/android-tools/platform-tools/adb` 可执行。只用 USB 连接目标手机，开启 USB 调试并确认授权。
2. 先核对两个文件的输出与仓库 [SHA256SUMS](../SHA256SUMS) 对应行一致。

```sh
shasum -a 256 legacy/Violet.command legacy/Violet21.command
```

3. 运行 `ruby legacy/Violet.command`，选择 1。按提示保持 Wi-Fi 联网、手动关闭热点，再进行启动测试。用另一台设备连接热点并关闭该设备的移动数据，确认能访问网页后再决定是否开启热点恢复。选择 0 退出。
4. 充电保护是可选功能。仅在原脚本的充电测试通过后启用。若内核不支持充电开关，保留系统默认控制。
5. 运行 `ruby legacy/Violet21.command`，选择 1 安装管理服务。选择 2 查看地址、证书指纹和随机管理员密码，妥善保存。若版本不匹配，停止安装并检查现有服务。
6. 在红米本机打开 `https://127.0.0.1:8443/` 或从热点客户端打开终端显示的热点地址。核对证书指纹，确认可登录后再继续。

## 3. 从 2.1 安装监测预览版

下载 [Violet3.sh](../dist/Violet3.sh)，通过 Bugjaeger 的 Files 页面上传到红米 `/sdcard/Download/`。也可从电脑执行 `adb push dist/Violet3.sh /sdcard/Download/`。

在红米的 ADB Shell 执行下列单行命令。它先复制到权限受限的临时文件，再校验该副本。只有校验匹配才会安装。

```sh
su -c 'set -e; f=$(mktemp /data/adb/v3.XXXXXX); trap "rm -f $f" EXIT; cp /sdcard/Download/Violet3.sh "$f"; sha256sum "$f" | grep -q "^f592a3c301bfafa201249d81a4df9b3e0b9998fdd2deba062fec6ae26afb2978 " || { echo BAD_HASH; exit 1; }; sh "$f"'
```

出现 `V3_READY` 后保存查看码，不要公开终端截图。预览版仅监测，重启后不会自动运行。继续升级前保持原 8443 服务在线。

## 4. 从 3.0 升级到 3.1

下载 [Violet31.sh](../dist/Violet31.sh) 并上传到红米 `/sdcard/Download/`。电脑端可执行 `adb push dist/Violet31.sh /sdcard/Download/`。

```sh
su -c 'set -e; f=$(mktemp /data/adb/v31.XXXXXX); trap "rm -f $f" EXIT; cp /sdcard/Download/Violet31.sh "$f"; sha256sum "$f" | grep -q "^cdb0dbb7f469a8b5d183f227135bdc27c2bb0b65a8e64600cb02eaa9fd626ae5 " || { echo BAD_HASH; exit 1; }; sh "$f"'
```

出现 `V31_INSTALLED` 表示完成。安装会备份原监测程序、短暂重启 8444 服务，并写入 Magisk 的 `service.d/violet31.sh`。不要卸载 2.1。

打开终端显示的 HTTPS 地址，核对指纹后使用 **2.1 管理员密码**。若只有本机地址，请检查热点是否开启，等待下一轮采样后从 2.1 查看热点地址，把端口改成 8444。热点网关可能改变，不能用无线 ADB 的地址代替。

| 提示 | 处理 |
| --- | --- |
| BAD_HASH | 检查下载内容及文件名，重新下载原始脚本 |
| WEB_MISMATCH / AGENT_MISMATCH / V3_MISMATCH | 旧程序和预期版本不一致。停止升级，核对安装顺序 |
| CHECK_8443 | 先检查红米本机的 2.1 服务和证书 |
| V30_RESTORED | 已回到 3.0，用旧查看码访问 |
| ALREADY_INSTALLED | 检查 8444 页面及备份状态，不要删除备份强制重装 |

<a id="upgrade40"></a>
## 从 3.1 升级到 4.0（可选）

只适用于本仓库原版 3.1、Redmi Note 7 Pro、Android 17 和 Magisk。保持手机供电，确认 8443、8444 可用。先在主力手机覆盖安装 2.0 验证登录，红米端无需安装 APK。

下载 [Violet40.sh](../dist/Violet40.sh?raw=true)。主力手机连接红米热点，在管理应用的「系统 → 版本管理」选择脚本暂存，核对页面与 SHA256SUMS 中的校验值。随后在已连接红米的 Bugjaeger Shell 中只执行以下一行，命令会先复制并校验再运行。升级会短暂中断 8444。

```sh
su -c 'set -e; f=$(mktemp /data/adb/v40.XXXXXX); trap "rm -f $f" EXIT; cp /data/adb/violet3/pending.sh "$f"; sha256sum "$f" | grep -q "^c43e5ed551f5168fb3aca5bf5b35ecc18eb621ca9aa632197ff73fde295ef1e8 " || { echo BAD_HASH; exit 1; }; sh "$f"'
```

旧启动脚本可能先显示 V31_READY。最终出现 V40_INSTALLED 后，打开网络页查看上游变化。若显示 V31_RESTORED 则已恢复 3.1。若版本不匹配或已安装，请停止，不要删除备份。手动回到 3.1 请执行

```sh
su -c 'sh /data/adb/violet3/rollback40'
```

保留原启动脚本与使用记录。4.0 在每次服务重启后重新记录上游变化。若还要退回 3.0，先确认已恢复 3.1。

## 5. 回退和恢复

在已安装 3.1 的红米上执行以下命令回到 3.0。它会停止新版监测进程，恢复旧程序和启动脚本，并移除 3.1 自启项。原有 2.1 管理服务继续运行。

```sh
su -c 'sh /data/adb/violet3/rollback'
```

确认 `V30_RESTORED`。若 3.0 需要手动启动，可执行 `su -c 'sh /data/adb/violet3/start'`，输出中的查看码请保密。回退不会撤销已经通过管理面板更改的系统设置。

## 数据和权限

服务使用 `/data/adb/violet_relay`、`/data/adb/violet_web` 和 `/data/adb/violet3`。手机端的密码、证书、配置和流量记录不要上传至 GitHub。更多说明见[安全与隐私](../SECURITY.md)。
