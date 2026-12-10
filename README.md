# V2bX

一个基于多内核（Xray / sing-box / Hysteria2）的 V2board / Xboard 节点服务端，修改自 XrayR，支持 Vmess/Vless、Trojan、Shadowsocks、Hysteria1/2 等协议。

本仓库为 [wyx2685/V2bX](https://github.com/wyx2685/V2bX) 的维护分支（maogepw/V2bX），已升级至 go1.27 + 最新版三大内核（xray-core、sing-box v1.14、hysteria v2.12）。

**当前发布：[v0.4.3](https://github.com/maogepw/V2bX/releases/tag/v0.4.3)**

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
| `Dockerfile` | 多阶段镜像构建（golang:1.27-alpine → alpine） |
| `.github/workflows/release.yml` | CI：构建 5 平台并发布 Release 资产 |
| `.github/workflows/Publish Docker image.yml` | CI：多架构 Docker 镜像推送至 ghcr |

## 下载安装

### 一键安装（Linux）

以 **root** 运行。脚本自动识别发行版与架构（x86_64 / arm64），下载对应二进制、写入示例配置、注册并启用 systemd 服务，最后安装 `V2bX` 管理命令：

```
wget -N https://raw.githubusercontent.com/maogepw/V2bX/refs/heads/dev_new/scripts/install.sh && bash install.sh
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

### Docker 部署

多架构镜像（linux/amd64、linux/arm64）托管于 GitHub Container Registry，每次发布 Release 时推送，标签与版本号一致（如 `v0.4.3`），具体标签见 [v2bx 包页面](https://github.com/users/maogepw/packages/container/package/v2bx)。

镜像内不含配置文件，需自行准备配置目录后挂载：

```bash
mkdir -p /etc/V2bX
# 从发布包中解压 example/*.json 到 /etc/V2bX/ 并按需修改（字段见下文"配置节点"）
docker run -d --name V2bX --network host \
  -v /etc/V2bX:/etc/V2bX --restart unless-stopped \
  ghcr.io/maogepw/v2bx:v0.4.3
```

容器入口为 `V2bX server --config /etc/V2bX/config.json`，日志用 `docker logs -f V2bX` 查看。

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

## 使用说明

从安装到节点出流量的完整流程（Docker 部署同理，配置方法一致）：

1. **面板侧准备。** 使用[修改版 V2board](https://github.com/wyx2685/v2board) 或 Xboard，在面板中添加节点，记下 **节点 ID**，并确认节点配置中 V2bX 对接方式与通信密钥。

2. **生成节点配置。** 二选一：
   * 交互向导：`V2bX generate`——选择核心类型（xray / singbox / hysteria2）→ 填面板地址、通信密钥、节点 ID 与协议，自动写入 `/etc/V2bX/config.json` 并重启服务。
   * 手动编辑：`V2bX config`（vi 打开 `config.json`，保存退出后自动重启并检查状态）。

   节点信息写在 `config.json` 的 `Nodes` 数组中，每个节点的关键字段：

   | 字段 | 含义 |
   |------|------|
   | `Core` | 该节点使用的内核，需与 `Cores[].Type` 一致（`xray` / `sing` / `hysteria2`） |
   | `ApiHost` | 面板地址，如 `https://panel.example.com` |
   | `ApiKey` | 与面板一致的通信密钥 |
   | `NodeID` | 面板中的节点 ID |
   | `NodeType` | 节点协议（`vmess` / `vless` / `trojan` / `shadowsocks` / `hysteria` 等） |

   完整可复制示例见发布包内的 `example/config.json`。

3. **启动与验证。** `V2bX start` 后依次 `V2bX status` 查看服务状态、`V2bX log` 观察日志：日志能成功拉取节点配置并监听端口即为正常；随后面板侧同步节点状态。若报 `Invalid token` 之类的错误，通常是 `ApiHost` / `ApiKey` 与面板不一致。

4. **修改配置。** `V2bX config` 保存后自动重启生效；直接编辑 `/etc/V2bX/` 下其他文件（`dns.json`、`route.json` 等）后重启亦可。

5. **升级。** `V2bX update` 更新到最新版，或 `V2bX update x.x.x` 安装指定版本；`V2bX update_shell` 只升级管理脚本本身。

## 配置文件

配置位于 `/etc/V2bX/`，主配置为 `config.json`（内核选择 `Cores`、各节点 `Nodes`、日志等）。修改后 V2bX 会自动重启加载。字段详细说明见[使用教程](https://v2bx.v-50.me/)。

## 构建

``` bash
# 通过 -tags 选项指定要编译的内核，可选 xray、sing、hysteria2
# 需要 go >= 1.27，Windows 下可执行文件名需加 .exe 后缀
GOEXPERIMENT=jsonv2 go build -v -o build_assets/V2bX -tags "sing xray hysteria2 with_quic with_grpc with_utls with_wireguard with_acme with_gvisor" -trimpath -ldflags "-checklinkname=0 -s -w -buildid="
```

CI（`.github/workflows/`）触发关系：

| 工作流 | 触发 | 行为 |
|--------|------|------|
| `release.yml`（Build and Release） | push 到 master/dev_new 且改动 `*.go` / `go.mod` / `go.sum` / 该工作流 | 构建 5 平台，产出 artifact（不发布） |
| | 发布 Release（打 tag） | 构建 5 平台并将 zip 上传到该 Release |
| | 手动（Actions → Run workflow） | 构建 artifact，用于验证编译 |
| `Publish Docker image.yml` | 发布 Release / PR 到 dev_new / 手动 | 构建 linux/amd64 + linux/arm64 多架构镜像，推送 ghcr |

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
