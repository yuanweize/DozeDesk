# DozeDesk 中文使用说明

默认局域网直连，一次安装，iPhone 主屏幕一键请求显示器休眠，电脑继续按原本的电源设置运行。

## 躺在床上，一个入口控制电脑

新版 DozeDesk（原 ScreenOff）保留原关屏快捷指令，同时提供网页音量、静音、关屏、睡前场景和持久化定时器。显示器硬件亮度和媒体控制根据实际适配器启用。手机不需要安装独立 App。首次扫码配对后，在网页设置下载 DozeDesk 快捷指令并添加到 iPhone 控制中心。

现有 Mac 用户运行 `~/.local/bin/dozedesk remote pair --personalized`，Windows 用户运行 `dozedesk.exe remote pair`。原关屏 Key 不会自动获得高级权限。详见 [完整功能和限制](DOZEDESK.md)。

## 一键安装与更新

macOS Terminal：

```bash
installer="$(curl -fsSL https://github.com/yuanweize/DozeDesk/releases/latest/download/bootstrap.sh)" && bash -c "$installer"
```

Windows PowerShell：

```powershell
$p = Join-Path ([IO.Path]::GetTempPath()) ("dozedesk-" + [guid]::NewGuid() + ".ps1"); Invoke-WebRequest -UseBasicParsing https://github.com/yuanweize/DozeDesk/releases/latest/download/bootstrap.ps1 -OutFile $p -ErrorAction Stop; try { powershell.exe -NoProfile -ExecutionPolicy Bypass -File $p } finally { Remove-Item -LiteralPath $p -Force -ErrorAction SilentlyContinue }
```

自动识别架构、下载、SHA-256 校验、解压、交互式安装并清理临时文件。不需要安装 Go。自动选择最新正式发行版；重复运行同一命令即升级，默认保留现有地址、端口、密钥和网络模式。无需修改命令中的版本号。[手动下载](https://github.com/yuanweize/DozeDesk/releases/latest)。

## 安装

macOS 下载对应架构发行包解压后在 Terminal 中运行：

```bash
./dozedesk install
```

源码目录也可直接运行 `./scripts/install.sh`。安装器自动识别当前默认路由的私有 IPv4 地址，支持 LAN（默认）、Tailscale、Both。Mac 可选择个性化签名，Apple 会收到一份包含专用关屏凭据的快捷指令用于签名验证；若不希望提交凭据，选择通用签名模板。

Windows 下载对应架构 ZIP，解压后在 CMD 中运行 `dozedesk.exe install` 或 `install.cmd`；源代码安装使用 PowerShell 中的 `scripts\install.ps1`。Windows 原生不能动态签名 iOS 快捷指令，因此使用项目自带的无密钥签名模板，导入时一次性粘贴配对网页显示的 URL 和 Authorization。不需要重新选择网络模式。

## 手机操作

1. iPhone 与电脑连接同一可信 Wi-Fi，扫描 CLI 二维码。
2. 打开私有配对网页，点击 Add to Shortcuts。
3. 若 Safari 下载文件，在“文件”中打开并确认添加。iOS 首次运行可能要求网络权限。
4. 将快捷指令添加到主屏幕；可从配对网页下载 SVG 或按需导出同款主屏幕图片。

LAN 版本不调用 Tailscale；Tailscale 版本尽量恢复执行前的连接状态（请求发生错误时，iOS 可能提前退出，无法保证自动断开）。

## 日常维护

- 新建配对链接：`dozedesk pair --personalized`（Mac）或 `dozedesk pair`（通用）。
- 健康检查：`dozedesk doctor`。
- 卸载：`dozedesk uninstall`；加 `--purge` 删除本地配置与密钥。
- 建议在路由器上为电脑设置 DHCP 地址保留，避免 IP 变化后需要重新导入。
- 局域网 HTTP 未加密，只在可信网络使用。需要外网访问时使用 Tailscale，不在路由器上开放公网端口。

macOS CLI 默认位置：`~/.local/bin/dozedesk`。Windows：`%APPDATA%\DozeDesk\bin\dozedesk.exe`。

## 已验证范围

Mac Apple Silicon 本机已安装、启动并通过 LAN HTTP 健康检查、签名文件下载和鉴权测试；Windows x64/ARM64 编译通过，尚未完成 Windows 实机和新快捷指令的 iPhone 端到端验收。首次发布不宣称全面兼容。

## v0.2.0：macOS 按需启动

launchd 持有已配置的私有 TCP 套接字；有请求时启动 DozeDesk，最后一个连接关闭且空闲 20 秒后正常退出。Windows 仍使用单个常驻 Agent。现有 LAN API 地址、端口和密钥不变。实测数据和技术决策见 [工程报告](engineering/socket-activation.md)。若登录时 IP 未配置、IP 改变或绑定失败，需要重新安装/配对；建议路由器保留 DHCP 地址。


## 0.3.1 维护与更名

使用一键安装命令自动迁移原 ScreenOff 的配置与配对状态，不需要更改 IP、端口或密钥。迁移期间有待执行睡眠定时器时会拒绝切换。旧版 API 和已导入关屏指令仍兼容。详见 [维护审计](engineering/maintenance-v0.3.1.md) 与 [后续路线图](ROADMAP.md)。
