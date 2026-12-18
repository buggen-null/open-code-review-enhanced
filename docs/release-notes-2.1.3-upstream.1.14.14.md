# 2.1.3-upstream.1.14.14 · 上游集成测试版

从上一测试版 `2.1.2-upstream.1.14.4` 升级，完整合入 Alibaba OCR [v1.14.14](https://github.com/alibaba/open-code-review/compare/v1.14.4...v1.14.14)。本版仅用于 npm 的 `upstream` 测试通道。

- **减少漏审**：正确识别 .gitignore 中重新纳入目录的规则；被忽略的文件在覆盖报告中列出原因。修复模板占位符误改待审核代码的问题。
- **减少无效等待**：模型连续无工具调用的重试受无进展和上下文预算约束。搜索长行时显示匹配附近内容，支持按字节读取后续片段。
- **网页状态和进度**：通过写入锁区别正在运行与中断的会话，保留增强版的中文状态、逐文件进度、会话对比与导出。旧版无结束记录且无锁的会话按中断处理。
- **工作区快照**：审核未提交改动时固定输入，支持可选行为分析；服务器按分支提交的任务仍使用指定的提交范围。
- **存储与集成**：可用绝对路径 `OCR_HOME` 设置数据目录；默认位置不变，不会自动搬迁历史数据。同时更新模型预设、GitLab CI 发布错误处理、GitHub 评论去重和 IDE 集成。
- **私有 GitLab 仓库**：网页任务拉取 HTTP(S) 仓库时禁用 Git 终端密码提示。使用运行服务的系统账号预先配置凭据；审核表单须使用相同的 HTTPS 仓库地址。无需把密码填入网页或 URL。

## 更新、验证和回退

先等运行中的任务结束，再更新并按原部署方式重启 Viewer。不要同时启动两个实例使用同一端口或数据目录。

```bash
npm install -g open-code-review-enhanced@2.1.3-upstream.1.14.14
ocr --version
```

长期跟踪测试版可使用 `npm install -g open-code-review-enhanced@upstream`。回退到上次测试版使用 `npm install -g open-code-review-enhanced@2.1.2-upstream.1.14.4`；正式版使用 `npm install -g open-code-review-enhanced@2.1.1`。回退前保留数据目录备份。
