# 2.1.1

本次发布按维护者指定升级版本号，主要完善安装和部署文档，审查逻辑与 1.1.42 相同。

- 补充 macOS、Windows、Linux 安装和升级步骤，包括 Homebrew、WinGet、PowerShell 命令与 PATH 排查。
- 区分监听地址、浏览器访问地址和客户端来源 IP，说明 TCP 端口放行与 403 forbidden host 的排查。
- 在前台、后台及自启示例中明确配置 OCR_VIEWER_ALLOWED_HOSTS。
- 增加 Linux／macOS 临时后台运行、Windows 隐藏窗口运行，以及日志、停止和进程核对步骤。
- 增加 systemd、Windows 任务计划程序和 macOS launchd 示例，区分无人登录的开机自启与登录后自启。
- 单列常用命令速查，同步四份本地化 README 与中文 CLI 指南。
- 主包与六个平台二进制包统一为 2.1.1，正式发布至 latest 通道。

## 安装与验证

```bash
npm install -g open-code-review-enhanced@latest
ocr --version
```

Windows PowerShell 可使用 npm.cmd 和 ocr.cmd。

本次文档及发布准备使用 OpenAI Codex（GPT-6）辅助完成。
