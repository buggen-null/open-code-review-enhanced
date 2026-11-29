# 2.1.2-upstream.1.14.4（上游集成测试版）

本次从增强主线 `dev` 的 `v2.1.1` 集成 Alibaba `open-code-review` 的 `v1.14.4`。本次仅从 `dev_open` 发布 npm `upstream` 测试通道，不合并回 `dev`；正式通道 `latest` 保持 `2.1.1`。

## 主要更新

- 可选 `ocr review --analysis` 行为与影响分析，网页可查看报告、证据引用与分析会话；该功能额外消耗模型请求及 Token。
- 工作区审核恢复能力、工具可用性与 MCP 调用修复，以及 SQL 等语言规则和 `.mts` / `.cts` 支持。
- 文件读取大小限制、特殊文件保护、子进程取消与超时处理，模型重试报告持久化；部分执行失败会保留已有结果并返回失败状态。
- 网页长列表分页、请求数据加载优化与代码块美元符号显示修复。

## 保留的增强能力

中文工作台与语言切换、网页发起审核、会话对比、问题标记、报告导出、审核进度、代码归属和默认提示词继续保留；默认单任务超时仍为 30 分钟。

## 兼容性

- 上游移除了自定义 `--tools` 参数，工具定义由任务管理。旧脚本使用此参数时需要移除。
- `--analysis` 的组合限制以 `ocr review --help` 为准；不要与 `--resume`、`--preview` 或 SARIF 输出组合使用。
- 源码构建需要 Go 1.26.10 或更新版本。npm 平台二进制安装不需要 Go。

## 后续版本约定

版本使用 `<增强版本>-upstream.<上游版本>`，例如 `2.1.2-upstream.1.14.4`。增强补丁递增后为 `2.1.3-upstream.1.14.4`；再次同步上游时同时更新后缀及 `package.json` 的 `ocrConfig.upstream` 来源记录。

该连字符后缀按 SemVer 属于预发布标识，因此使用独立 npm 标签 `upstream`，不覆盖 `latest`。主包、六个平台包和 optionalDependencies 必须使用同一版本，发布工作流会校验。自动更新检查也跟随 `upstream` 标签。

测试版安装：`npm install -g open-code-review-enhanced@upstream`，或指定完整版本 `2.1.2-upstream.1.14.4`。恢复正式版：`npm install -g open-code-review-enhanced@2.1.1`。不指定标签的普通安装继续使用正式版。

## 本地集成验证（2026-11-29）

- `make license-add`、`make check`、完整 `make test`（含 race 检测）通过；新增恢复与删除隔离测试也通过 race 检测。
- 完整 `make coverage` 通过，总覆盖率 90.1%，满足 90% 门槛。
- OpenCode 插件类型检查与测试通过：34 项通过、3 项按 Windows 平台限制跳过。
- Windows amd64、macOS arm64、Linux amd64 构建通过，CLI 显示完整上游标识版本。
- 网页交互 11 项测试、启动器、版本比较和发布一致性校验通过。
- 使用隔离会话目录实际启动 WebUI：中文仓库页、会话页、分析页、提交审核页及 HTML 导出通过 HTTP 冒烟检查。
- 执行模块快照仅更新了增强版工具 schema（必填建议代码及待确认事项）；20 份快照的请求、结果及运行记录等非工具定义内容与上游一致。
- GitHub Actions 完整脚本测试在 Windows 上受到 `/bin/bash`、符号链接权限与空设备路径差异影响，不能据此宣称 Linux CI 全绿；POSIX 安装权限测试需要在 Linux/macOS 运行。
- 按仓库要求执行了 OCR 提交前审核；模型请求超时，未取得有效模型审核结论。人工检查了冲突解法、归属迁移、取消传递、进度记录和版本渠道边界。

测试发布仅包含 `dev_open` 的集成结果；`dev` 保持不变，未合回增强主线。
