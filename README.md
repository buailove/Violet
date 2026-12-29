# Violet 4.4 · 在线更新测试版

**把闲置的红米 Note 7 Pro 变成可用浏览器管理的随身路由器。**

红米连接上游 Wi-Fi，再用热点给其他设备上网。另一台手机连上热点后，就能查看网速、管理接入设备和设置充电保护。插卡后还可以查看移动流量和系统提供的 LTE 信息。

[安装与回退](docs/INSTALL.md) · [安装包校验值](SHA256SUMS) · [版本记录](CHANGELOG.md) · [安全说明](SECURITY.md)

<p align="center">
  <img src="docs/overview.png" width="43%" alt="浅色总览，显示 Wi-Fi 中继和实时上下行曲线">
  <img src="docs/network.png" width="43%" alt="深色网络详情，显示双卡状态和移动网络控制">
</p>

上图为模拟数据。实机已验证无卡 Wi-Fi 中继、3.1 登录和总览显示。插卡后的数据切换、基站字段和不同内核的充电控制仍需分别验证。

## 4.4 · Clash 订阅

红米 4.1、4.2 或 4.3 可从「系统 → 服务端更新 → 检查更新」确认升级到 4.4。保持供电，服务恢复后刷新网页，或在主力手机覆盖安装 [Violet 管理 2.4](https://github.com/buailove/Violet/raw/main/dist/VioletManager-2.4.apk)。

在「服务 → Clash 分流」填写已有 API 密钥（未设置可留空），然后点「Clash 订阅 → 读取订阅」。选择已有 HTTP 代理集合，可立即更新。点击「查看当前地址」确认后临时显示链接。兼容的配置还可以更换 HTTPS 链接、修改自动更新间隔。保存前请备份原配置，重新加载可能短暂中断连接。[支持范围与恢复说明](docs/SUBSCRIPTIONS.md)

## 4.2 功能回顾


- 总览按 RSRP 显示 LTE 信号等级。网络页补充 RSSI 和 TAC，取决于系统上报。
- 设备页显示热点驱动提供的单设备收发量。数字包含局域网传输，重连或计数器回绕时可能重置。驱动不支持时显示不可用。
- 系统页显示最近 20 次有效电池温度采样。充电预设仅填入阈值，请按需保存并检查保护开关。温度提醒不会改变系统温控。

已完成本地签名、解包和界面模拟测试。4.1 到 4.2 的实机升级及驱动支持仍待确认。

## 从 4.0 开启在线更新

1. 主力手机覆盖安装 [Violet 管理 2.1](https://github.com/buailove/Violet/raw/main/dist/VioletManager-2.1.apk)，在「系统 → 服务端更新」暂存内置 4.1 包。
2. 红米 4.0 只允许暂存。首次升级通过 [Mac 启用脚本](https://github.com/buailove/Violet/raw/main/scripts/Violet41.command) 或 [ADB 指南](docs/OTA.md) 执行一次，成功显示 V41_INSTALLED。
3. 重新打开「系统 → 服务端更新」，核对红米版本并点击「检查更新」。后续兼容的签名服务版本可从这里确认安装。主力手机 APK 仍需手动更新。

[4.1 独立安装包](https://github.com/buailove/Violet/raw/main/dist/Violet41.sh) 仅用于官方 4.0。4.0 到 4.1 的安装和检查更新已有实机反馈。仅需在线检查时才访问 GitHub，流量取决于上游网络。

## 4.0 和客户端 2.0（旧版）

**主力手机**　[下载 Violet 管理 2.0](https://github.com/buailove/Violet/raw/main/dist/VioletManager-2.0.apk) · [登录与构建说明](manager/)

Android 11 及以上可覆盖同签名的 1.4。兼容红米端 3.1。连接热点后，在总览中填写每月通用流量额度，达到阈值后在面板内提醒。设备页支持按备注、IP 和 MAC 搜索。保留快捷登录、断线恢复和网速统计。无来电、短信或蓝牙功能。

**红米热点端**　[下载 4.0 升级脚本](https://github.com/buailove/Violet/raw/main/dist/Violet40.sh) · [升级与回退](docs/INSTALL.md#upgrade40)

已装 3.1 可选升级，红米无需安装管理 APK。4.0 增加最近 12 条上游变化记录，流量文件无变化时跳过写入。通过本地构建、模拟面板和脚本回退测试，尚未在红米实机验证。建议先试客户端。

## 适用环境

| 条件 | 要求 |
| --- | --- |
| 设备 | Redmi Note 7 Pro，代号 `violet`，ARM64 |
| 系统 | Android 17，Magisk Root，支持 `/data/adb/service.d` |
| 网络 | 支持同时连接 Wi-Fi 和开启热点的系统。蜂窝网络最高 4G |
| 首次部署 | macOS、Ruby 和 Android Platform Tools。已有 2.1 或 3.0 可用另一部手机上的 Bugjaeger 升级 |

## 从哪里开始

| 当前状态 | 安装顺序 |
| --- | --- |
| 首次部署 | [热点服务](legacy/Violet.command) → [2.1 管理服务](legacy/Violet21.command) → [3.0 监测服务](dist/Violet3.sh) → [3.1 统一面板](dist/Violet31.sh) |
| 已有 2.1 | 依次运行 3.0、3.1 |
| 已有 3.0 预览版 | 只运行 3.1 |
| 已有 3.1 | 可继续使用，或按指南升级 4.0 |

**请先阅读[安装指南](docs/INSTALL.md)。** 脚本会使用 Root 权限。下载文件时选择 GitHub 的 Download raw file，或通过 Code → Download ZIP 获取完整项目。3.1 依赖 2.1，请保留原管理服务。

## 面板能做什么

- **总览**　当前上游、热点流量、最近 60 秒上下行曲线、CPU、内存和电池状态。
- **网络**　双卡状态、运营商、LTE 信号和小区信息，以及每日、本月和最近七天的移动流量。
- **设备**　查看近期设备、备注、限速和 IPv4 转发限制。近期记录可能包含已经离线的设备。
- **服务**　连接设备上已有的 Clash 和 AdGuard Home。安装包不附带这两个服务或订阅。
- **系统**　充电阈值、温度提醒、定时重启和升级文件暂存。支持深色、浅色和跟随系统。

移动数据备用由 Android 选择路由，开启后可能产生流量费用。面板不会强制切换 SIM。移动流量按北京时间累计，包含手机自身流量，不能替代运营商账单。

## 构建与测试

使用 Linux x86-64、Go 1.24.6、Bash、GNU coreutils 和 gzip。Go 部分只使用标准库。

```sh
go test ./...
bash scripts/build.sh
```

构建脚本生成 Android ARM64 的 3.0 和 3.1 安装包，解包比对并检查四个文件的 SHA-256。3.1 安装器会校验 3.0 的二进制版本，改动编译环境可能导致校验不匹配。请勿直接移除版本检查。

使用 Go 1.24.6 运行 `bash scripts/build40.sh` 构建 4.0，源码位于 `v4/`。

根目录是 3.1 的 Go 服务、网页和安装模板，`preview/` 保存 3.0 的对应文件。模板不能直接在手机执行。两个旧版安装器位于 `legacy/`，其中的 relay.dex 和 2.1 后台只有编译产物。本仓库可以重建 3.x，无法从源码重建全部旧版组件。

## 反馈

请在 [Issues](https://github.com/buailove/Violet/issues) 中说明设备代号、Android 版本、安装阶段和错误提示。请先遮挡所有凭据、地址及可识别设备的信息。
