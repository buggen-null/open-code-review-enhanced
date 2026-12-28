> 修复保存公共设置时的 forbidden 错误。网页沿用服务器模型和 Git 认证，并显示已有仓库及代码目录。 [`2.1.7-upstream.1.14.14`](docs/release-notes-2.1.7-upstream.1.14.14.md) · `npm install -g open-code-review-enhanced@upstream`

# Open Code Review Enhanced · 中文增强版

**在命令行 AI 代码审查的基础上，补充中文使用体验、网页审查任务管理和结果跟踪。**

`open-code-review-enhanced` 是基于 [Alibaba Open Code Review](https://github.com/alibaba/open-code-review) 的独立增强分支，由本仓库维护，安装后的命令仍为 `ocr`。它继承上游的 Git diff 审查、全文件扫描、模型配置和会话记录能力，并针对日常团队审查流程做了扩展。

[![npm](https://img.shields.io/npm/v/open-code-review-enhanced?label=npm&color=2563eb)](https://www.npmjs.com/package/open-code-review-enhanced)
[![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/LICENSE)

[简体中文](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/README.md) · [日本語](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/i18n/README.ja-JP.md) · [한국어](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/i18n/README.ko-KR.md) · [Русский](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/i18n/README.ru-RU.md)

[增强版源码](https://github.com/buggen-null/open-code-review-enhanced/tree/v2.1.1) · [版本发布](https://github.com/buggen-null/open-code-review-enhanced/releases) · [问题反馈](https://github.com/buggen-null/open-code-review-enhanced/issues)

## 增强了哪些内容？

以下整理的是本分支持续扩展和改进的能力，不代表每项基础功能均由本分支原创。

| 方向 | 增强内容 |
| --- | --- |
| 中文体验 | 查看器支持中英文切换；提供中文 CLI 使用指南和可选的中文审查背景提示词。 |
| 网页提交审查 | 在浏览器填写仓库地址、代码存放目录、分支和提交人，提交审查任务；支持内网 HTTP Git 地址、父目录下克隆项目和扩展提示词。 |
| 任务管理 | 展示排队、运行、完成、失败和取消状态，以及进度、耗时和失败原因；支持取消、删除、重新提交，重新提交时回填原任务信息。 |
| 任务与结果关联 | 从任务进入对应审查会话，修复误关联历史会话的问题；删除相关会话或仓库时清理对应任务。 |
| 问题处理 | 在已有已修复／已忽略标记基础上增加状态筛选和计数，可与严重程度、类型、关键词组合筛选；支持完整路径查看与复制。 |
| 会话对比 | 对照修改前后的两次审查，区分新增、持续存在、已消失和未重新审查的问题，并按严重程度和类型给出处理优先级。 |
| 报告导出 | 在 HTML 报告之外补充 Markdown 导出，便于归档和分享；报告包含会话信息、问题位置和代码片段。 |
| Git 归因与输出 | 改进问题代码段的 Git 作者归属、获取失败时的回退处理，并清理模型重复输出的归属行和编号标题。 |
| 部署与稳定性 | 改进 Nginx 子路径反向代理下的链接、任务操作与进度请求；优化大仓库会话列表加载、长文本布局和大文件审查失败信息。 |

**使用边界：**“已消失”表示本次审查未再发现该问题，仍需人工确认；未成功重新审查的文件不能据此判定已修复。已修复／已忽略标记保存在浏览器本地，页面筛选和这些标记不会删减导出报告中的问题。

## 安装与升级

需要 **Node.js ≥ 14** 和 **Git ≥ 2.41**。提供 Windows、macOS、Linux 的 x64／ARM64 二进制包。

```bash
npm install -g open-code-review-enhanced@latest
ocr --version
```

安装包名为 `open-code-review-enhanced`，可执行命令为 `ocr`。如果已全局安装其他提供 `ocr` 命令的包，请先处理命令冲突。

- `latest`：正式版，当前为 `2.1.1`。
- `upstream` 用于上游集成测试。本版可用 `npm install -g open-code-review-enhanced@upstream` 安装。
- `test`：独立测试通道，按需通过 `npm install -g open-code-review-enhanced@test` 安装。

### macOS（Mac 终端）

支持 Apple 芯片（M 系列／ARM64）和 Intel（x64）；npm 会根据当前 Node.js 的架构选择平台包。

1. 安装 [Node.js LTS](https://nodejs.org/en/download)（包含 npm）和 [Git](https://git-scm.com/downloads/mac)。已有 Homebrew 时，也可以在终端执行：

```bash
brew install node git
```

2. 重新打开终端，检查环境并安装：

```bash
node --version
npm --version
git --version
npm install -g open-code-review-enhanced@latest
ocr --version
```

3. 打开本地网页工作台：

```bash
ocr viewer --addr 127.0.0.1:5483
```

升级时重新执行同一条 `npm install -g open-code-review-enhanced@latest` 命令即可。如果提示 `EACCES`，请使用用户级 Node.js 安装或可写的 npm 全局目录；详见 [npm 权限问题说明](https://docs.npmjs.com/resolving-eacces-permissions-errors-when-installing-packages-globally/)。

### Windows（PowerShell）

支持 x64 和 ARM64；npm 会根据当前 Node.js 的架构选择平台包。

1. 安装 [Node.js LTS](https://nodejs.org/en/download) 和 [Git for Windows](https://git-scm.com/downloads/win)。如果系统有 WinGet，也可以执行：

```powershell
winget install --id OpenJS.NodeJS.LTS --exact --source winget
winget install --id Git.Git --exact --source winget
```

2. 关闭并重新打开 PowerShell，检查环境并安装：

```powershell
node --version
npm.cmd --version
git --version
npm.cmd install -g open-code-review-enhanced@latest
ocr.cmd --version
```

3. 打开本地网页工作台：

```powershell
ocr.cmd viewer --addr 127.0.0.1:5483
```

升级时重新执行 `npm.cmd install -g open-code-review-enhanced@latest`。示例使用 `npm.cmd` 和 `ocr.cmd`，可避免 PowerShell 因执行策略拒绝加载 `npm.ps1`／`ocr.ps1`，无需修改执行策略。后续文档中的 `ocr` 命令同样可写为 `ocr.cmd`。

如果提示找不到命令，先重新打开终端；仍有问题时，用 `npm.cmd config get prefix` 查看全局安装目录，确认该目录已加入用户 `PATH`。

### Linux

安装 Node.js 和 Git 后，在终端执行：

```bash
npm install -g open-code-review-enhanced@latest
ocr --version
```

以上平台均可在浏览器访问 [http://127.0.0.1:5483](http://127.0.0.1:5483)。启动新的 AI 审查前，还需按下文配置模型。

## 快速开始

### 1. 配置模型

```bash
ocr config provider
ocr config model
ocr llm test
```

按交互提示选择服务商、填写 API key 和模型。使用自建或中转 API 时，参见[中文 CLI 指南](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/cli-usage.zh-CN.md)中的 OpenAI 兼容端点配置示例。

### 2. 审查代码

在待审查的 Git 仓库目录执行：

```bash
# 预览审查范围，不调用模型
ocr review --preview

# 审查当前工作区变更
ocr review

# 使用增强版内置中文审查背景，并追加业务需求
ocr review --default-prompt --background "检查登录流程的权限校验和异常处理"

# 审查分支差异：请替换为仓库中实际存在的分支
ocr review --from main --to feature-branch

# 扫描整个文件或目录
ocr scan --path src
```

中文审查背景需通过 `--default-prompt` 显式启用，也可通过 `ocr background-path` 找到 npm 包附带的模板并传给 `--background-file`。`--default-prompt` 与 `--background-file` 不能同时使用；不选择这两个选项时不会自动套用增强版背景模板。

### 3. 打开网页工作台

```bash
ocr viewer --addr 127.0.0.1:5483
```

在浏览器打开 [http://127.0.0.1:5483](http://127.0.0.1:5483)，查看仓库、会话和审查任务，切换语言，提交新任务，跟踪进度并打开对应结果。

以上命令仅允许本机访问。其他电脑访问请使用 `ocr viewer --addr 0.0.0.0:5483 --open=never`，浏览器访问服务器实际 IP，并按下方“网页访问地址与端口放行”配置网络。

**多项目联合评审（`upstream`）** 在「提交审核」填一次审核分支和对比分支，例如 `feature/order` 和 `main`，再勾选前端与后端项目。两个分支都要推送到各仓库。只选一个项目沿用原流程，选择多个项目会生成一个联合会话。

### 4. 对比和导出结果

```bash
ocr session list
ocr session compare <before-session-id> <after-session-id>
ocr session export --format md -o review.md
ocr session export --format html -o review.html
```

将占位符替换为实际会话 ID；不指定导出会话时，默认导出当前仓库最新会话。网页中也可执行会话对比、导出和删除操作。

## 网页访问地址与端口放行

`--addr` 指定程序**监听的本机地址和端口**，不是允许访问的客户端 IP。当前版本默认值为 `0.0.0.0:5483`，下面显式指定，避免混淆。

| 场景 | 启动命令 | 浏览器访问地址 |
| --- | --- | --- |
| 仅自己这台电脑访问 | `ocr viewer --addr 127.0.0.1:5483` | `http://127.0.0.1:5483` |
| 局域网／服务器远程访问 | `ocr viewer --addr 0.0.0.0:5483 --open=never` | `http://服务器实际IP:5483` |
| 仅监听某一张网卡 | `ocr viewer --addr 192.168.1.20:5483 --open=never` | `http://192.168.1.20:5483` |

第三行的 IP 必须替换为服务器网卡上真实存在的地址。Windows 把 `ocr` 换成 `ocr.cmd`。

**其他电脑访问时，不能把 `127.0.0.1` 当作服务器地址，也不要把 `0.0.0.0` 当作访问地址。** `127.0.0.1` 始终指访问者自己的电脑，`0.0.0.0` 表示监听本机所有 IPv4 网卡。启动日志可能显示本机访问 URL；远程浏览器仍须填写服务器实际 IP。云主机通常监听 `0.0.0.0`，浏览器使用云主机公网 IP，不必绑定未出现在网卡上的公网 IP。

### 关键配置：允许访问的 IP／域名（403 forbidden host）

程序会校验 HTTP `Host`。当前版本会允许本机回环地址、明确绑定的主机，以及监听所有网卡时检测到的本机网卡 IP；**域名和通过 NAT 映射的公网 IP 可能不在其中**。此时端口已通，但网页会返回 `403 forbidden host`。

启动前设置 `OCR_VIEWER_ALLOWED_HOSTS` 为浏览器地址栏使用的**服务器 IP／域名**，多个值用逗号分隔。不要填 `http://`、路径、端口、CIDR 网段或 `*`。例如将 `192.168.1.20,review.example.com` 替换为实际地址；如果用公网 IP 访问，也把该公网 IP 加入列表。

Linux／macOS：

```bash
export OCR_VIEWER_ALLOWED_HOSTS="192.168.1.20,review.example.com"
ocr viewer --addr 0.0.0.0:5483 --open=never
```

Windows PowerShell：

```powershell
$env:OCR_VIEWER_ALLOWED_HOSTS = "192.168.1.20,review.example.com"
ocr.cmd viewer --addr 0.0.0.0:5483 --open=never
```

例如浏览器使用 `http://192.168.1.20:5483`，列表就包含 `192.168.1.20`；使用 `https://review.example.com` 则包含 `review.example.com`。反向代理保留原始 `Host` 时，也须允许该域名。

这个变量不是客户端来源 IP 白名单；限制谁能访问仍靠防火墙、安全组、VPN 或代理认证。变量只在进程启动时读取，修改后必须重启 Viewer。终端内设置不会自动写入开机服务，以下自启示例分别给出了持久配置位置。

远程访问还需要放行服务器防火墙的 **TCP 5483**；云主机还需在安全组中允许来自你的客户端 IP／网段的入站流量。若使用其他端口，命令、防火墙和浏览器地址要一起修改。共享网络访问应限制到可信 IP；该工作台可查看代码内容并操作审查任务，公网部署应在带认证的反向代理或 VPN 后访问。

例如客户端位于 `192.168.1.0/24`，且服务器使用 UFW：

```bash
sudo ufw allow from 192.168.1.0/24 to any port 5483 proto tcp
```

Windows 服务器可在管理员 PowerShell 中添加对应的入站规则：

```powershell
New-NetFirewallRule -DisplayName "OCR Viewer 5483" -Direction Inbound -Action Allow -Protocol TCP -LocalPort 5483 -RemoteAddress 192.168.1.0/24
```

请替换为实际客户端网段，不要原样使用示例网段。macOS 如弹出防火墙提示，应允许该程序接收入站连接。

**访问不到时按顺序检查：**

1. 在服务器本机访问 `http://127.0.0.1:5483`（如果仅绑定某张网卡，则访问该网卡 IP）；本机也失败时先看进程日志与端口占用。
2. 确认远程访问使用 `--addr 0.0.0.0:5483` 或实际网卡 IP，而不是 `127.0.0.1`。
3. 如果返回 `403 forbidden host`，检查 `OCR_VIEWER_ALLOWED_HOSTS` 是否包含实际访问的服务器 IP／域名，修改后重启。
4. 从另一台电脑访问服务器 IP，检查防火墙、安全组、路由或 NAT 转发。
5. Windows 可执行 `Test-NetConnection 192.168.1.20 -Port 5483`；Linux/macOS 可用 `curl -I http://192.168.1.20:5483` 测试 HTTP 连通性。

## 后台运行

下面示例中的 IP／域名均需替换为实际访问地址。

下面以远程可访问的 `0.0.0.0:5483` 为例；只需本机访问时改成 `127.0.0.1:5483`。`--open=never` 仅禁止自动打开浏览器，**不会自动把程序转入后台**。同一端口只能启动一个实例；切换到开机启动服务前，先停止手动启动的实例。

### Linux／macOS：临时后台运行

```bash
mkdir -p "$HOME/.local/state/ocr-viewer"
export OCR_VIEWER_ALLOWED_HOSTS="192.168.1.20,review.example.com"
nohup ocr viewer --addr 0.0.0.0:5483 --open=never \
  > "$HOME/.local/state/ocr-viewer/viewer.log" 2>&1 < /dev/null &
echo $! > "$HOME/.local/state/ocr-viewer/viewer.pid"
tail -f "$HOME/.local/state/ocr-viewer/viewer.log"
```

最后一条只跟踪日志，按 `Ctrl+C` 退出日志跟踪不会停止服务。`nohup` 用于临时后台运行，不提供重启恢复或开机启动。

停止前核对 PID 对应的命令，确认是本次启动的 OCR 进程再终止：

```bash
viewer_pid=$(cat "$HOME/.local/state/ocr-viewer/viewer.pid")
ps -p "$viewer_pid" -o pid=,command=
kill "$viewer_pid"
```

### Windows：隐藏窗口后台运行

在 PowerShell 执行，使用当前用户已安装的 `ocr.cmd`：

```powershell
$env:OCR_VIEWER_ALLOWED_HOSTS = "192.168.1.20,review.example.com"
$ocrPath = (Get-Command ocr.cmd -ErrorAction Stop).Source
$logDir = Join-Path $env:LOCALAPPDATA "OCRViewer"
New-Item -ItemType Directory -Force -Path $logDir | Out-Null
$escapedOcrPath = $ocrPath.Replace("'", "''")
$command = "& '$escapedOcrPath' viewer --addr 0.0.0.0:5483 --open=never"
$encodedCommand = [Convert]::ToBase64String([Text.Encoding]::Unicode.GetBytes($command))
$viewerProcess = Start-Process -FilePath "$env:SystemRoot\System32\WindowsPowerShell\v1.0\powershell.exe" -ArgumentList "-NoProfile", "-NonInteractive", "-EncodedCommand", $encodedCommand -WindowStyle Hidden -RedirectStandardOutput (Join-Path $logDir "stdout.log") -RedirectStandardError (Join-Path $logDir "stderr.log") -PassThru
$viewerProcess.Id | Set-Content (Join-Path $logDir "viewer.pid")
Get-Content (Join-Path $logDir "stderr.log") -Tail 30
```

这会在当前用户会话下后台运行，**注销或重启后不会自动恢复**。停止时先核对 PID 对应的是上述 PowerShell 包装进程，再终止整个进程树：

```powershell
$viewerPid = [int](Get-Content (Join-Path $env:LOCALAPPDATA "OCRViewer\viewer.pid"))
Get-CimInstance Win32_Process -Filter "ProcessId = $viewerPid" | Select-Object ProcessId, Name, CommandLine
taskkill /PID $viewerPid /T /F
```

PID 文件可能过期，若对应其他进程不要执行 `kill`／`taskkill`。终止服务会中断其正在执行的审查任务。

## 开机启动与自动恢复

后台服务应使用**配置过 OCR 模型的同一个用户**运行，并能访问仓库目录。换成其他用户后，模型配置、Git 凭据和会话目录可能不同。下面的三种系统方案各自独立，选用当前系统对应的一种。

### Linux：systemd 用户服务（开机启动，无需登录）

先找到实际路径：

```bash
command -v ocr
command -v node
command -v git
mkdir -p "$HOME/.config/systemd/user"
```

新建 `~/.config/systemd/user/ocr-viewer.service`。将 `ExecStart` 换成 `command -v ocr` 输出的**绝对路径**，`PATH` 包含上述 Node.js、Git 和 OCR 所在目录；systemd 不会自动加载交互终端里的 nvm 配置。

```ini
[Unit]
Description=Open Code Review Enhanced Viewer

[Service]
Type=simple
ExecStart=/home/YOUR_USER/.local/bin/ocr viewer --addr 0.0.0.0:5483 --open=never
Environment="PATH=/home/YOUR_USER/.local/bin:/usr/local/bin:/usr/bin:/bin"
Environment="OCR_VIEWER_ALLOWED_HOSTS=192.168.1.20,review.example.com"
Restart=on-failure
RestartSec=5
KillMode=control-group

[Install]
WantedBy=default.target
```

上面的 `YOUR_USER`、路径和允许访问的 IP／域名是占位值，必须替换。然后执行：

```bash
systemctl --user daemon-reload
systemctl --user enable --now ocr-viewer.service
sudo loginctl enable-linger "$(id -un)"
systemctl --user status ocr-viewer.service
journalctl --user -u ocr-viewer.service -f
```

`enable-linger` 允许该用户的服务管理器在开机时启动、退出登录后继续运行；没有这一步，用户服务通常需登录才会启动。系统必须使用 systemd，普通容器不能直接套用此方案。

```bash
systemctl --user restart ocr-viewer.service
systemctl --user stop ocr-viewer.service
systemctl --user disable --now ocr-viewer.service
```

### Windows：任务计划程序（开机启动，无需登录）

1. 先用 `(Get-Command ocr.cmd).Source` 取得完整路径。运行 `taskschd.msc`，选择“创建任务”，命名为 `OCR Viewer`。
2. “常规”选择已配置模型和 Git 凭据的用户，选择“**不管用户是否登录都要运行**”。需要访问远程 Git 时，不要选择“不要存储密码，该任务将只有访问本地计算机资源的权限”；保存任务时根据系统提示输入该 Windows 账户的密码。
3. “触发器”选择“**启动时**”，可延迟 30 秒，等待网络就绪。
4. “操作”选择“启动程序”。程序填写 `C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`；参数使用下方示例，并替换 OCR 的实际路径。
5. “条件”按需要取消“只有在计算机使用交流电源时才启动”。“设置”取消默认的最长运行时间限制，设置失败后重新启动，并选择“如果任务已运行，则不启动新实例”。
6. 保存后右键“运行”，检查网页，再重启电脑验证自动启动。

```text
-NoProfile -NonInteractive -WindowStyle Hidden -Command "$env:OCR_VIEWER_ALLOWED_HOSTS='192.168.1.20,review.example.com'; & 'C:\Users\YOUR_USER\AppData\Roaming\npm\ocr.cmd' viewer --addr 0.0.0.0:5483 --open=never >> 'C:\Users\YOUR_USER\ocr-viewer.log' 2>&1; exit $LASTEXITCODE"
```

可从任务计划程序的“历史记录”和上面的日志排查问题。该任务用户的 `PATH` 需要包含 Node.js 和 Git。若环境不允许保存账户凭据，可改用“登录时”触发并仅在用户登录时运行，但这时是**登录自启**，不是无人登录时的开机自启。

停止或禁用请在任务计划程序操作；停止后确认端口已释放，若子进程仍在运行，核对进程后按前述方法终止进程树。升级包后重新运行任务。

### macOS：launchd（当前用户登录后自启）

推荐本地 Mac 使用 LaunchAgent，与当前用户的模型配置一致。它在**开机并登录该用户后**启动，并非登录界面出现前的系统服务。

先执行 `command -v ocr`、`command -v node`、`command -v git` 确认路径。创建 `~/Library/LaunchAgents` 和 `~/Library/Logs/OCRViewer`，在 `~/Library/LaunchAgents/com.ocr.viewer.plist` 保存：

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>com.ocr.viewer</string>
  <key>ProgramArguments</key>
  <array>
    <string>/opt/homebrew/bin/ocr</string>
    <string>viewer</string>
    <string>--addr</string><string>0.0.0.0:5483</string>
    <string>--open=never</string>
  </array>
  <key>EnvironmentVariables</key>
  <dict>
    <key>PATH</key><string>/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin</string>
    <key>OCR_VIEWER_ALLOWED_HOSTS</key><string>192.168.1.20,review.example.com</string>
  </dict>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>StandardOutPath</key><string>/Users/YOUR_USER/Library/Logs/OCRViewer/stdout.log</string>
  <key>StandardErrorPath</key><string>/Users/YOUR_USER/Library/Logs/OCRViewer/stderr.log</string>
</dict>
</plist>
```

替换 `YOUR_USER`、允许访问的 IP／域名、OCR 绝对路径和 `PATH`。Apple 芯片 Homebrew 通常位于 `/opt/homebrew/bin`，Intel 通常位于 `/usr/local/bin`；nvm 用户应填实际安装目录。plist 不展开 `~` 或 shell 变量，路径包含 `&` 等字符时需按 XML 规则转义。

```bash
mkdir -p "$HOME/Library/LaunchAgents" "$HOME/Library/Logs/OCRViewer"
plutil -lint "$HOME/Library/LaunchAgents/com.ocr.viewer.plist"
launchctl bootstrap "gui/$(id -u)" "$HOME/Library/LaunchAgents/com.ocr.viewer.plist"
launchctl kickstart -k "gui/$(id -u)/com.ocr.viewer"
launchctl print "gui/$(id -u)/com.ocr.viewer"
```

停止并取消下次登录自启：

```bash
launchctl bootout "gui/$(id -u)" "$HOME/Library/LaunchAgents/com.ocr.viewer.plist"
mv "$HOME/Library/LaunchAgents/com.ocr.viewer.plist" "$HOME/Library/LaunchAgents/com.ocr.viewer.plist.disabled"
```

`KeepAlive` 会在进程退出后重新启动；不要仅靠杀进程停用它。如确需 macOS 在无人登录时运行，应另行使用 `/Library/LaunchDaemons` 的系统级服务并配置专用运行用户；上面的 LaunchAgent 不能用于该场景。

## 常用命令速查

以下审查和会话命令默认在目标 Git 仓库目录执行。`feature-branch`、`COMMIT_ID`、`SESSION_ID` 等都是占位符，请替换为实际值；Windows PowerShell 可把 `npm`／`ocr` 换成 `npm.cmd`／`ocr.cmd`。

| 用途 | 命令 |
| --- | --- |
| 安装／升级正式版 | `npm install -g open-code-review-enhanced@latest` |
| 查看版本／帮助 | `ocr --version` / `ocr --help` |
| 选择模型服务商 | `ocr config provider` |
| 选择模型 | `ocr config model` |
| 测试模型连接 | `ocr llm test` |
| 预览变更范围，不调用模型 | `ocr review --preview` |
| 审查当前工作区 | `ocr review` |
| 使用中文审查背景 | `ocr review --default-prompt` |
| 追加本次业务背景 | `ocr review --default-prompt --background "本次新增登录限流"` |
| 审查分支差异 | `ocr review --from main --to feature-branch` |
| 审查一个提交 | `ocr review --commit COMMIT_ID` |
| 审查指定仓库 | `ocr review --repo "/path/to/repo"` |
| 扫描目录中的完整文件 | `ocr scan --path src` |
| 导出 JSON 审查结果 | `ocr review --format json --output review.json` |
| 列出／查看会话 | `ocr session list` / `ocr session show SESSION_ID` |
| 查看会话问题 | `ocr session comments SESSION_ID` |
| 恢复分支审查 | `ocr review --from main --to feature-branch --resume SESSION_ID` |
| 对比两次会话 | `ocr session compare BEFORE_ID AFTER_ID` |
| 导出指定会话 Markdown | `ocr session export SESSION_ID --format md -o review.md` |
| 导出指定会话 HTML | `ocr session export SESSION_ID --format html -o review.html` |
| 本机网页 | `ocr viewer --addr 127.0.0.1:5483` |
| 远程网页 | `ocr viewer --addr 0.0.0.0:5483 --open=never` |
| 查找中文提示词文件 | `ocr background-path` |

`--resume` 用于匹配原审查目标的分支范围／提交审查，不能用于工作区模式。前台网页服务用 `Ctrl+C` 停止；后台服务按对应系统的停止方式操作。

## 文档与版本

- [中文 CLI 使用指南](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/cli-usage.zh-CN.md)：模型配置、分支／提交审查、恢复会话及常用命令。
- [查看器增强说明](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/viewer-enhancements.zh-CN.md)：会话对比、Markdown 导出和删除行为。
- [2.1.1 发布说明](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/release-notes-2.1.1.md)：补充分系统安装、远程访问与 Host 白名单、后台与自启、常用命令；审查功能沿用 1.1.42。
- [上游文档](https://open-codereview.ai/docs)：基础配置、规则、扫描、代理集成等通用能力；具体参数以当前 `ocr --help` 为准。

## 上游来源与许可证

本项目基于 [alibaba/open-code-review](https://github.com/alibaba/open-code-review)，遵循 [Apache-2.0 许可证](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/LICENSE)，保留上游版权与许可声明。感谢上游维护者和贡献者。

这是独立维护的增强分支。上游公布的基准测试、排行榜成绩和认证属于上游项目，不作为本增强版的独立测试或认证结果。AI 审查建议仍需结合实际代码和业务背景人工确认。
