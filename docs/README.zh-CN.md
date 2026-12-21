# DozeDesk 中文使用与维护指南

**正式版：v0.4.3。** [v0.4.4 Apple Silicon 预览版](https://github.com/yuanweize/DozeDesk/releases/tag/v0.4.4) 已提供；下文的新版登录自启行为适用于该预览版。 这是为躺在床上看电影、听音乐、准备睡觉设计的轻量电脑遥控器，不是远程桌面。不需要安装独立手机 App，不需要云服务，默认局域网直连。

[English README](../README.md) · [全部文档](README.md) · [后续路线图](ROADMAP.md)

## 一键安装与更新

macOS Terminal：

```bash
installer="$(curl -fsSL https://github.com/yuanweize/DozeDesk/releases/latest/download/bootstrap.sh)" && bash -c "$installer"
```

Windows PowerShell：

```powershell
$p = Join-Path ([IO.Path]::GetTempPath()) ("dozedesk-" + [guid]::NewGuid() + ".ps1"); Invoke-WebRequest -UseBasicParsing https://github.com/yuanweize/DozeDesk/releases/latest/download/bootstrap.ps1 -OutFile $p -ErrorAction Stop; try { powershell.exe -NoProfile -ExecutionPolicy Bypass -File $p } finally { Remove-Item -LiteralPath $p -Force -ErrorAction SilentlyContinue }
```

自动选择最新正式发行版和 CPU 架构、下载、SHA-256 校验、解压、安装、清理。普通使用不需要 Go、Python、Docker 或管理员权限。[手动下载](https://github.com/yuanweize/DozeDesk/releases/latest)。首次选择 LAN（默认）、Tailscale 或 Both，默认端口 18745。重复执行同一命令升级，原网络模式、IP、端口、密钥及设备授权默认保留。

原 ScreenOff 自动迁移为 DozeDesk；迁移前要求没有待执行旧定时器及冲突配置目录。新服务健康检查成功后清理旧服务和程序。不要用旧版二进制直接降级覆盖新版状态。详见 [运维与迁移](OPERATIONS.md)。

## 手机：一个入口控制电脑

1. iPhone 和电脑连接同一可信 Wi-Fi，扫描安装器二维码。
2. 点击 **Open DozeDesk**，浏览器自动完成一次性配对，无须手动填写 Key。
3. 点击右上角设置图标，展开「控制中心与快捷指令」（Control Center & shortcuts），选择「下载签名快捷指令」，从下载或文件 App 中打开签名文件，确认添加。也可在快捷指令中自行创建 URL → Open URLs，使用面板提供的复制地址。
4. 下拉 iPhone 控制中心，添加 Shortcut 控件并选择 DozeDesk。以后点击这一个入口即可打开整个面板。
5. 可选保留原 Screen Off 独立快捷指令，直接请求关屏；主屏幕 Web App 也可选。

已安装用户可直接生成新的配对二维码：

```bash
~/.local/bin/dozedesk remote pair --personalized
```

Windows 使用安装目录中的 `dozedesk.exe remote pair`。Mac 的个性化浏览器启动器只包含 URL，不包含设备 Cookie 或 API Key；通用签名模板需要一次性填写面板 URL。注意：如果选择对旧版 Screen Off 指令个性化签名，则其专用关屏 Key 会随指令交给 Apple 签名；可选通用模板避免。所有系统导入确认仍由用户完成。

浏览器邀请有效 10 分钟且只能使用一次；旧关屏配对网页有效 15 分钟。设备授权最长 180 天。更换地址、清除 Cookie 或使用独立主屏幕 Web App 时可能需要重新配对。详细步骤见 [iPhone 指南](IOS.md)。

## 多语言

默认根据浏览器语言优先级自动选择；右上角可以手动选择或恢复自动模式，选择保存在当前浏览器。支持 16 种语言：简体中文、繁体中文、英语、捷克语、德语、西班牙语、法语、葡萄牙语、意大利语、俄语、日语、韩语、阿拉伯语、印地语、波兰语、土耳其语。不支持的语言回退英文。配对网页、遥控器和设置均采用同一套本地字典；没有翻译云服务或额外 Go 运行依赖。详见 [多语言架构](LOCALIZATION.md)。

## 当前功能与兼容性

| 功能 | macOS | Windows |
| --- | --- | --- |
| 关屏 | pmset 请求显示器休眠 | Win32 显示器电源请求 |
| 音量与静音 | 系统 AppleScript，需可调输出设备 | Core Audio；x64 音量/静音，ARM64 音量设置须通过运行时 ABI 自检 |
| 亮度 | 优先可选 m1ddc DDC；失败则 CoreGraphics 软件调光 | DXVA2，支持且无歧义的主显示器 |
| 媒体 | 可选 Spotify/Music，需运行中及权限 | 可选全局媒体按键，不保证明确暂停 |
| 观影模式 | 可自定义，默认 Normal 100%、Movie 45%、Night Movie 20% 且音量上限 25% | 亮度可用时同样支持 |
| Good Night | 静音、关屏；可选明确暂停 | 静音、关屏，不盲目切换播放状态 |
| 睡眠定时器 | 持久化，等待期间同一工作进程 | 持久化，现有单 Agent 执行 |

观影模式不关屏、不暂停、不擅自取消静音。默认 Normal 软件模式恢复当前拥有的基准色彩表；不是背光最大值。软件调光范围 15–100%，可能影响 HDR/颜色。无法安全调光的显示器仍按实际能力禁用。默认不自动安装亮度工具，不要求全局系统权限。IINA/mpv 可通过私有套接字接入播放进度、暂停、快进快退及音轨字幕切换；Plex Companion、多屏、切换音频设备、完整 HTTPS PWA 等仍待独立验收。

定时器支持 1–180 分钟，手机支持自定义 1–180 分钟，另有预设 15/30/60 分钟；每台电脑同一时间只有一个，只有拥有者能取消或替换。手机断开不影响已设置任务。电脑实际休眠、断电时不保证执行；迟到超过五分钟丢弃。任务先认领再执行，避免重启后重复关屏，但执行过程中崩溃可能导致遗漏或部分完成。

## 安全和网络

LAN HTTP 未加密，只在可信家庭网络使用。不要映射公网端口。外地可选 Tailscale 加密隧道。旧 Tailscale 关屏指令在正常成功时尝试恢复原连接状态，发生错误可能需手动断开；网页启动器不会自动断开 VPN。

旧关屏 Key 与浏览器授权隔离，普通用户扫码即可使用基础功能。媒体权限默认关闭，由电脑本地启用或撤销：

```bash
dozedesk remote devices
dozedesk remote enable-media ID
dozedesk remote disable-media ID
dozedesk remote revoke ID
```

没有任意 Shell、远程解锁、文件浏览或关机接口。详细安全边界见 [安全说明](SECURITY.md)。

## 运行架构和资源占用

从 v0.4.4 起，macOS 安装器自动注册用户登录项。登录桌面后启动一个 Go 进程，没有 Dock 图标或独立窗口。局域网或 Tailscale 的已配置地址暂时没就绪时，会独立重试，不监听其他地址。关闭网页停止浏览器轮询；没有待执行定时器时后台等待通知，不重复读取亮度，也不额外启动定时器进程。Windows 仍在当前登录用户会话中运行一个原生 Agent。

最近一次资源测量 v0.4.2（历史版本）（Apple M4 Mac mini，macOS 27.0.1）：

| 指标 | 实测 |
| --- | ---: |
| 被动 Worker Physical Footprint | 12.4M |
| RSS | 18,768 KiB |
| CPU 瞬时采样 | 0.0% |
| 本地可执行文件 | 9,622,978 bytes |
| Gamma 比较临时分配 | 12,288 → 0 B/op |

[当前原始资源数据](evidence/dozedesk-v0.4.2-resources.json)。单次进程采样不构成严格前后对照；历史样本见性能报告。

上面的零常驻架构与资源数据不能当作 v0.4.4 的测量。CPU 为瞬时采样，延迟是同主机 HTTP 测量，不代表手机端或外网实测。详见 [性能报告与原始数据](engineering/performance.md)、[当前架构](engineering/dozedesk-architecture.md)。

## 运维与验证

macOS CLI 为 `~/.local/bin/dozedesk`，配置目录为 `~/Library/Application Support/DozeDesk`。不用手动在“登录时打开”添加 CLI；如果系统阻止后台项目，到“系统设置 → 通用 → 登录项与扩展”检查，再重新运行安装器。服务在登录桌面后启动，不在解锁界面启动。Windows CLI 为 `%APPDATA%\\DozeDesk\\bin\\dozedesk.exe`。

| 操作 | 命令 |
| --- | --- |
| 查看版本 | `dozedesk version` |
| 检查健康 | `dozedesk doctor` |
| 生成浏览器配对 | `dozedesk remote pair` |
| 生成旧关屏配对及浏览器邀请 | `dozedesk pair` |
| 停止并取消自启动 | `dozedesk uninstall` |
| 同时清理配置和全部授权 | `dozedesk uninstall --purge` |

建议路由器保留 DHCP 地址；IP 变化后需显式重新配置模式、地址和端口。macOS 查看空闲状态可用 `launchctl print gui/$(id -u)/eu.hktse.dozedesk`，不会触发 HTTP 激活。

v0.4.1 GitHub CI 五项与 Release 四项全部通过，实际公开安装包与校验和已重新核验。v0.4.2 本机测试包括 16 种语言、双进程调光、原生 launchd 与定时器恢复。Windows 实体音频/显示器、iPhone 实际导入、DDC 硬件、整机休眠/重启及长期运行仍需要独立验收。未测试能力不标记为通过。详见 [测试报告](engineering/TESTING.md) 与 [完整运维指南](OPERATIONS.md)。

当前 v0.4.3 支持浏览器及 CLI 多语言、可配置观影预设、亮度方式选择和共享显示器安全，其他新增能力继续按路线图评估。

## 意外黑屏排查

v0.3.3 新增本地关屏事件日志 `display-actions.jsonl` 及上一份轮转文件。记录 UTC 时间、快捷指令/网页/定时器来源、请求 IP（如适用）、设备摘要前缀和系统调用结果；不记录密钥或 Cookie。两个文件总容量约 256 KiB，只有关屏操作才写入。通过日志可区分 DozeDesk 请求与其他软件或硬件黑屏，但不能确认物理显示器实际状态。详见 [排查方法](OPERATIONS.md#unexpected-display-blanking)。

## 手机界面与快捷指令

取消已在实际 iPhone 上失败的局域网直接导入入口；本地签名不等于 iCloud 分享链接。现在提供签名文件下载及手动 URL → Open URLs 两条路径。Chrome、Safari 的配对 Cookie 可能独立，使用同一个浏览器配对和打开控制面板。设置面板有明确关闭按钮、外部点击关闭及键盘关闭；实际浏览器测试了重复开关、断线恢复和四种屏幕宽度。[UI 验收](engineering/TESTING.md#v035-ui-acceptance)。


## 历史 v0.4.0 亮度实验与当前 Apple 分享

实际 ASUS PB277 的 DDC 读取失败，软件亮度从 100% → 85% → Movie 45% → 100% 回读成功，手机无请求 22 秒仍保留调光，恢复后 Worker 退出（仅 v0.4.0 历史设计；v0.4.1 起不再这样退出）。Movie 不改变音量；Night Movie 的上限逻辑通过模拟测试，实际非静音输出未强制改变音量。Windows 实体硬件及 iPhone 导入仍待实机验证。

Apple 官方分享链接须由 Shortcuts 的 Copy iCloud Link 生成。签名 CLI 不能生成 iCloud 分享 ID。可选本地登记真实链接：`dozedesk remote share-link URL`，清除：`dozedesk remote share-link clear`。没有链接就只显示可靠的文件下载及手动创建方式。详见 [iPhone 指南](IOS.md) 和 [亮度报告](engineering/brightness-v0.4.0.md)。


## 当前亮度与设置

设置选择 Auto（优先硬件）、Hardware 或 Software；仅可用的方式可新选。Normal、Movie、Night Movie 的亮度及音量策略可分别配置：保持、限幅或指定音量。保存只保存当前浏览器的配置，点击场景才执行，不更改静音/播放。外部应用调整 Gamma 后，DozeDesk 不再拥有该色彩表；下一次主动调节使用最新表作为基准。软件 100% 是当前基准，不是绝对背光。硬件调整不自动撤销软件调光。

实际双进程实验发现旧 Gamma 写入者退出可使外部最新调光被 macOS 重置，故 v0.4.1 起使用单 Worker 被动会话保留策略，明确停止或升级服务可能触发系统恢复。详见 [共享显示器工程报告](engineering/brightness-v0.4.1.md)。

历史 v0.4.1 被动会话实测 Physical Footprint 13.1M，瞬时 CPU 0.0%。[原始资源证据](evidence/dozedesk-v0.4.1-resources.json)。单次采样，非长期平均。


## CLI 与播放器（v0.4.3）

CLI 自动识别系统语言，手动使用 `dozedesk --lang zh-CN --help` 或 `dozedesk --lang cs doctor`，版本号和底层诊断保持稳定。支持 16 种语言，详见 [多语言架构](LOCALIZATION.md)。

IINA/mpv 接入仅允许电脑所有者主动启用的私有 UNIX Socket，不转发任意 IPC 指令、不自动启动播放器或更改其设置。详见 [媒体指南](MEDIA.md)。当前本机 IINA 库独立加载存在依赖版本问题，未修改安装；CI 使用独立标准 mpv 测试。Windows ARM64 原生 CI 和运行时 ABI 检查不等于所有物理设备已验证。
