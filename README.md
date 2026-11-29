# Open Code Review Enhanced · 中文增强版

**在命令行 AI 代码审查的基础上，补充中文使用体验、网页审查任务管理和结果跟踪。**

`open-code-review-enhanced` 是基于 [Alibaba Open Code Review](https://github.com/alibaba/open-code-review) 的独立增强分支，由本仓库维护，安装后的命令仍为 `ocr`。它继承上游的 Git diff 审查、全文件扫描、模型配置和会话记录能力，并针对日常团队审查流程做了扩展。

[![npm](https://img.shields.io/npm/v/open-code-review-enhanced?label=npm&color=2563eb)](https://www.npmjs.com/package/open-code-review-enhanced)
[![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/LICENSE)

[简体中文](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/README.md) · [日本語](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/i18n/README.ja-JP.md) · [한국어](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/i18n/README.ko-KR.md) · [Русский](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/i18n/README.ru-RU.md)

[增强版源码](https://github.com/buggen-null/open-code-review-enhanced/tree/v1.1.42) · [版本发布](https://github.com/buggen-null/open-code-review-enhanced/releases) · [问题反馈](https://github.com/buggen-null/open-code-review-enhanced/issues)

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

- `latest`：正式版，当前为 `1.1.42`。
- `test`：独立测试通道，按需通过 `npm install -g open-code-review-enhanced@test` 安装。

## 快速开始

### 1. 配置模型

```bash
ocr config provider
ocr config model
ocr llm test
```

按交互提示选择服务商、填写 API key 和模型。使用自建或中转 API 时，参见[中文 CLI 指南](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/cli-usage.zh-CN.md)中的 OpenAI 兼容端点配置示例。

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

### 4. 对比和导出结果

```bash
ocr session list
ocr session compare <before-session-id> <after-session-id>
ocr session export --format md -o review.md
ocr session export --format html -o review.html
```

将占位符替换为实际会话 ID；不指定导出会话时，默认导出当前仓库最新会话。网页中也可执行会话对比、导出和删除操作。

## 文档与版本

- [中文 CLI 使用指南](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/cli-usage.zh-CN.md)：模型配置、分支／提交审查、恢复会话及常用命令。
- [查看器增强说明](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/viewer-enhancements.zh-CN.md)：会话对比、Markdown 导出和删除行为。
- [1.1.42 发布说明](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/release-notes-1.1.42.md)：本次主要更新包首页、增强说明和项目链接，审查功能沿用 1.1.41。
- [上游文档](https://open-codereview.ai/docs)：基础配置、规则、扫描、代理集成等通用能力；具体参数以当前 `ocr --help` 为准。

## 上游来源与许可证

本项目基于 [alibaba/open-code-review](https://github.com/alibaba/open-code-review)，遵循 [Apache-2.0 许可证](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/LICENSE)，保留上游版权与许可声明。感谢上游维护者和贡献者。

这是独立维护的增强分支。上游公布的基准测试、排行榜成绩和认证属于上游项目，不作为本增强版的独立测试或认证结果。AI 审查建议仍需结合实际代码和业务背景人工确认。
