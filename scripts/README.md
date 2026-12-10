# V2bX 脚本说明

本目录是 V2bX 的**一键安装与管理脚本**，已合并入主仓库（原独立的 V2bX-script 仓库）。

源码：[maogepw/V2bX](https://github.com/maogepw/V2bX)（基于 [InazumaV/V2bX](https://github.com/InazumaV/V2bX) 的分支，内核已升级 Xray / sing-box / Hysteria2）

如对脚本不放心，可先用沙箱测一遍再使用：https://killercoda.com/playgrounds/scenario/ubuntu

## 脚本组成

| 文件 | 作用 |
|------|------|
| `install.sh` | 一键安装：下载二进制、写示例配置、注册 systemd 服务、安装管理脚本 |
| `V2bX.sh` | 管理脚本，安装为 `/usr/bin/V2bX`，提供交互菜单与子命令 |
| `initconfig.sh` | 交互式配置向导（首次安装时由 `install.sh` 调用） |
| `V2bX.service` | systemd 服务单元模板 |

## 一键安装

```
wget -N https://raw.githubusercontent.com/maogepw/V2bX/refs/heads/dev_new/scripts/install.sh && bash install.sh
```

需 **root** 权限。脚本执行流程：

1. 识别发行版（CentOS / Debian / Ubuntu / Alpine / Arch / Fedora 等）与架构（amd64 / arm64）。
2. 从 GitHub Releases 下载对应的 `V2bX-linux-*.zip`（arm64 对 v0.4.2 及更早的旧命名 `V2bX-linux-arm64-v8a.zip` 自动回退）。
3. 安装二进制到 `/usr/local/V2bX/V2bX`。
4. 拷贝示例配置到 `/etc/V2bX/`：`config.json`、`dns.json`、`route.json`、`sing_origin.json`、`custom_inbound.json`、`custom_outbound.json`，以及 geoip/geosite 数据文件。
5. 写入 `/etc/systemd/system/V2bX.service` 并 `enable` + `start`。
6. 下载 `V2bX.sh` 安装为 `/usr/bin/V2bX`，并建软链 `/usr/bin/v2bx`。
7. 首次安装询问是否运行配置向导（`initconfig.sh`）。

## 安装后的文件位置

| 路径 | 说明 |
|------|------|
| `/usr/local/V2bX/V2bX` | 主程序二进制 |
| `/etc/V2bX/` | 配置目录（`config.json` 等） |
| `/etc/systemd/system/V2bX.service` | systemd 服务单元 |
| `/usr/bin/V2bX`（软链 `/usr/bin/v2bx`） | 管理脚本 |

## 管理命令

直接运行 `V2bX` 进入交互菜单（编号 0–17）；也可带子命令执行：

| 命令 | 说明 |
|------|------|
| `V2bX` | 交互菜单（功能最全） |
| `V2bX start` / `stop` / `restart` | 启动 / 停止 / 重启服务 |
| `V2bX status` | 查看运行状态 |
| `V2bX log` | 查看日志 |
| `V2bX enable` / `disable` | 设置 / 取消开机自启 |
| `V2bX config` | 用 vi 编辑 `config.json`，保存后自动重启并检查状态 |
| `V2bX generate` | 交互式生成配置文件 |
| `V2bX x25519` | 生成 X25519 密钥对 |
| `V2bX update` | 更新到最新版 |
| `V2bX update x.x.x` | 安装指定版本 |
| `V2bX version` | 查看版本 |
| `V2bX install` / `uninstall` | 安装 / 卸载 |
| `V2bX update_shell` | 升级管理脚本自身 |

交互菜单额外项：修改配置、一键安装 BBR（最新内核）、放行 VPS 全部网络端口、升级维护脚本、退出。

## 配置向导（initconfig.sh）

`V2bX generate` 或首次安装时运行，交互式引导生成配置：

1. 选择节点核心类型：`1` xray / `2` singbox / `3` hysteria2（输入无效会原地重新询问）。
2. 填写面板地址（`ApiHost`）与通信密钥（`ApiKey`）。
3. 生成 `/etc/V2bX/config.json` 等配置文件并重启服务。

> `V2bX.sh` 与 `initconfig.sh` 各自内置一份等价的向导函数（`add_node_config` / `generate_config_file`），分别服务于 `V2bX generate` 子命令与首次安装流程。

## 详细使用教程

[教程](https://v2bx.v-50.me/)