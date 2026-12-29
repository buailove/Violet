# Violet 3.1

**把闲置的红米 Note 7 Pro 变成可用浏览器管理的随身路由器。**

红米连接上游 Wi-Fi，再用热点给其他设备上网。另一台手机连上热点后，就能查看网速、管理接入设备和设置充电保护。插卡后还可以查看移动流量和系统提供的 LTE 信息。

[安装与回退](docs/INSTALL.md) · [安装包校验值](SHA256SUMS) · [版本记录](CHANGELOG.md) · [安全说明](SECURITY.md)

<p align="center">
  <img src="docs/overview.png" width="43%" alt="浅色总览，显示 Wi-Fi 中继和实时上下行曲线">
  <img src="docs/network.png" width="43%" alt="深色网络详情，显示双卡状态和移动网络控制">
</p>

上图为模拟数据。实机已验证无卡 Wi-Fi 中继、3.1 登录和总览显示。插卡后的数据切换、基站字段和不同内核的充电控制仍需分别验证。

## Android 客户端

[下载 Violet 管理 1.4 精简版 APK](https://github.com/buailove/Violet/raw/main/dist/VioletManager-1.4.apk) · [登录指南和客户端源码](manager/)

安装在连接红米热点的手机上，支持 Android 11 及以上版本。首次核对证书后，可勾选「记住登录」，下次使用指纹或锁屏密码解锁。原签名 1.0 至 1.3 和 1.4 Beta 1 可覆盖升级。红米只需运行 3.1 后台服务，无需安装管理 APK。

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
| 已有 3.1 | 无需重复安装 |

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

根目录是 3.1 的 Go 服务、网页和安装模板，`preview/` 保存 3.0 的对应文件。模板不能直接在手机执行。两个旧版安装器位于 `legacy/`，其中的 relay.dex 和 2.1 后台只有编译产物。本仓库可以重建 3.x，无法从源码重建全部旧版组件。

## 反馈

请在 [Issues](https://github.com/buailove/Violet/issues) 中说明设备代号、Android 版本、安装阶段和错误提示。请先遮挡所有凭据、地址及可识别设备的信息。
