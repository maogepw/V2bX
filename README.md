# V2bX

一个基于多内核（Xray / sing-box / Hysteria2）的 V2board / Xboard 节点服务端，修改自 XrayR，支持 Vmess/Vless、Trojan、Shadowsocks、Hysteria1/2 等协议。

本仓库为 [wyx2685/V2bX](https://github.com/wyx2685/V2bX) 的维护分支（maogepw/V2bX），已升级至 go1.27 + 最新版三大内核（xray-core、sing-box v1.14、hysteria v2.12）。

**注意：需搭配[修改版 V2board](https://github.com/wyx2685/v2board) 或 Xboard 使用。**

## 特点

* 永久开源且免费。
* 支持 Vmess/Vless、Trojan、Shadowsocks、Hysteria1/2 多种协议及 Vless、XTLS 等新特性。
* 单实例对接多节点，无需重复启动；修改配置自动重启实例。
* 支持在线 IP 限制、TCP 连接数限制、节点/用户级别限速。
* 自动申请与续签 TLS 证书，自定义 DNS，审计规则。
* 支持条件编译，可仅编译需要的内核。
* 内置一键安装与管理脚本（见 [scripts/](scripts/)），安装后即可用 `V2bX` 命令管理。

## 目录结构

| 路径 | 说明 |
|------|------|
| `main.go` `cmd/` `node/` `core/` `common/` `conf/` | 主程序源码 |
| `api/` | 面板 API 客户端（拉取节点/用户配置） |
| `limiter/` | 限速与连接数限制 |
| `example/` | 示例配置，随发布包分发 |
| `scripts/` | 一键安装与管理脚本（原 V2bX-script 仓库已合并至此） |
| `.github/workflows/release.yml` | CI：构建 5 平台并发布 |

## 下载安装

### 一键安装（Linux）

以 **root** 运行。脚本自动识别发行版与架构（x86_64 / arm64），下载对应二进制、写入示例配置、注册并启用 systemd 服务，最后安装 `V2bX` 管理命令：

```
wget -N https://raw.githubusercontent.com/maogepw/V2bX/dev_new/scripts/install.sh && bash install.sh
```

首次安装会询问是否自动生成配置文件，输入 `y` 进入交互式向导（见 [scripts/README.md](scripts/README.md)）。

### 手动下载

| 平台 | 下载 |
|------|------|
| Linux x86_64 | [V2bX-linux-64.zip](https://github.com/maogepw/V2bX/releases/latest/download/V2bX-linux-64.zip) |
| Linux arm64 | [V2bX-linux-arm64.zip](https://github.com/maogepw/V2bX/releases/latest/download/V2bX-linux-arm64.zip) |
| Windows x86_64 | [V2bX-windows-64.zip](https://github.com/maogepw/V2bX/releases/latest/download/V2bX-windows-64.zip) |
| Windows arm64 | [V2bX-windows-arm64.zip](https://github.com/maogepw/V2bX/releases/latest/download/V2bX-windows-arm64.zip) |
| macOS Apple Silicon | [V2bX-macos-arm64.zip](https://github.com/maogepw/V2bX/releases/latest/download/V2bX-macos-arm64.zip) |

全部发布版本见 [Releases](https://github.com/maogepw/V2bX/releases)。压缩包内含 V2bX 二进制、示例配置（`config.json`、`dns.json`、`route.json`、`sing_origin.json`、`custom_inbound.json`、`custom_outbound.json`）与 geoip/geosite 数据文件。

> 说明：上表为 v0.4.3 起的资产命名。更早版本（如 v0.4.2）的 arm64 包名为 `V2bX-linux-arm64-v8a.zip`；一键安装脚本已对该旧命名做自动回退，无需手动处理。

### 手动安装教程

[手动安装教程](https://v2bx.v-50.me/v2bx/v2bx-xia-zai-he-an-zhuang/install/manual)

## 管理命令

安装完成后可用 `V2bX`（或 `v2bx`，大小写不敏感）管理。直接运行 `V2bX` 进入交互菜单；也可带子命令：

| 命令 | 说明 |
|------|------|
| `V2bX` | 显示交互菜单（功能最全） |
| `V2bX start` / `stop` / `restart` | 启动 / 停止 / 重启服务 |
| `V2bX status` | 查看运行状态 |
| `V2bX log` | 查看日志 |
| `V2bX enable` / `disable` | 设置 / 取消开机自启 |
| `V2bX config` | 编辑 `config.json` 并自动重启 |
| `V2bX generate` | 交互式生成配置文件 |
| `V2bX x25519` | 生成 X25519 密钥对 |
| `V2bX update [x.x.x]` | 更新到最新版 / 指定版本 |
| `V2bX version` | 查看版本 |
| `V2bX install` / `uninstall` | 安装 / 卸载 |

交互菜单另含：修改配置、一键安装 BBR、升级维护脚本、放行 VPS 全部端口等。完整命令与脚本说明见 [scripts/README.md](scripts/README.md)。

## 配置文件

配置位于 `/etc/V2bX/`，主配置为 `config.json`（面板地址 `ApiHost`、通信密钥 `ApiKey`、各节点配置等）。修改后 V2bX 会自动重启加载。字段详细说明见[使用教程](https://v2bx.v-50.me/)。

## 构建

``` bash
# 通过 -tags 选项指定要编译的内核，可选 xray、sing、hysteria2
# 需要 go >= 1.27，Windows 下可执行文件名需加 .exe 后缀
GOEXPERIMENT=jsonv2 go build -v -o build_assets/V2bX -tags "sing xray hysteria2 with_quic with_grpc with_utls with_wireguard with_acme with_gvisor" -trimpath -ldflags "-checklinkname=0 -s -w -buildid="
```

CI（`.github/workflows/release.yml`）在打 tag 发布时构建 5 个平台并上传资产到该 Release；也可在 Actions 页手动触发（Build and Release → Run workflow）。

## 问题反馈

使用中遇到问题请在 [Issues](https://github.com/maogepw/V2bX/issues) 反馈。

## Thanks

* [XrayR](https://github.com/XrayR/XrayR)（项目起源）
* [Project X / Xray](https://github.com/XTLS/)
* [sing-box](https://github.com/SagerNet/sing-box)
* [Hysteria](https://github.com/apernet/hysteria)
* [V2board](https://github.com/v2board/v2board) / [Xboard](https://github.com/xboard-panel/xboard)

## License

[MIT](LICENSE)