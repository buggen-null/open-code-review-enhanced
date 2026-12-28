// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package viewer

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/alibaba/open-code-review/internal/session"
)

var (
	errSettingsOrigin   = errors.New("无法验证请求来源，设置未保存。请重新打开公共设置页，使用同一地址提交。")
	errSettingsInput    = errors.New("请检查账号、密钥和模型名称，不能包含换行或非法字符。")
	errSettingsAdmin    = errors.New("管理口令不正确，请返回设置页重试。")
	errSettingsWrite    = errors.New("无法读写设置，请检查 OCR_HOME 目录权限。")
	errSettingsLLM      = errors.New("请填写完整的中转站 HTTP(S) 地址、协议、模型和 API Key。")
	errSettingsProfile  = errors.New("模型配置重复，请填写不同的配置别名。")
	errSettingsMissing  = errors.New("模型配置已变更或删除，请刷新页面并重新选择模型。")
	errSettingsToken    = errors.New("新口令至少需要 16 个字符，不能与原口令相同或包含首尾空格。请确认两次输入一致。")
	errSettingsExternal = errors.New("管理口令由环境变量控制，请在服务器上修改 OCR_VIEWER_ADMIN_TOKEN 并重启服务。")
	errSettingsGit      = errors.New("请检查 Git HTTP(S) 地址，使用认证时必须同时提供地址、账号和密码。")
	errSettingsDir      = errors.New("请输入服务器上有效的绝对目录路径。")
	errSettingsRepos    = errors.New("请检查公共仓库地址，每行填写一个仓库。")
	errSettingsRekey    = errors.New("更换中转站地址、Git 地址或账号时，请重新输入对应密钥或密码，或勾选清除。")
)

const incompleteLabel = "审核不完整"
const pendingChainsWarning = " 审核后的会话仍有待验证链路，请结合调用链报告确认跨项目修复。"

func (s chainStatus) Label() string {
	switch s.State {
	case "pending":
		return "链路待验证"
	case "complete":
		return "链路已核查"
	default:
		return "链路核查不完整"
	}
}

func jointProjectLabel(count int) string {
	return fmt.Sprintf("联合评审 · %d 个项目", count)
}

const chainNotice = "调用链证据或文件覆盖不完整，请查看会话中的业务调用链报告。"
const chainUnavailable = "无法读取调用链报告，请检查会话记录。"

func legacyChainNotice(message string) bool {
	if message == chainNotice {
		return true
	}
	count, ok := strings.CutPrefix(message, "未验证链路 ")
	count = strings.TrimSuffix(count, " · 缺少跨项目调用证据，无法确认上下游是否一致。")
	n, err := strconv.Atoi(count)
	return ok && err == nil && n > 0
}

func (r *chainReport) gapNotice(m *session.RunManifest) string {
	if m == nil {
		return "缺少审核结果清单，请检查会话是否正常结束。"
	}
	var gaps []string
	if n := len(m.Coverage.Failed); n > 0 {
		gaps = append(gaps, fmt.Sprintf("审核失败文件 %d · %s", n, truncateText(90, m.Coverage.Failed[0].Path)))
	}
	if n := len(m.Coverage.Waived); n > 0 {
		gaps = append(gaps, fmt.Sprintf("跳过文件 %d · %s", n, truncateText(90, m.Coverage.Waived[0].Path)))
	}
	if r.Invalid {
		gaps = append(gaps, "调用链记录格式异常")
	}
	if r.Selected == 0 {
		gaps = append(gaps, "没有入选的改动文件，请检查分支和排除规则。")
	} else {
		if r.Unverified > 0 {
			gaps = append(gaps, fmt.Sprintf("未验证链路 %d", r.Unverified))
			for _, kind := range []string{"source", "external", "runtime", "unclassified"} {
				if count := r.GapCounts[kind]; count > 0 {
					gaps = append(gaps, fmt.Sprintf("%s %d", chainLabel(kind), count))
				}
			}
		}
		if len(r.MissingProjects) > 0 {
			gaps = append(gaps, "缺少证据的项目 "+truncateText(100, strings.Join(r.MissingProjects, ", ")))
		}
		if len(r.Missing) > 0 {
			gaps = append(gaps, fmt.Sprintf("缺少证据的文件 %d/%d · %s", len(r.Missing), r.Selected, truncateText(90, r.Missing[0])))
		}
		if !r.CrossProject {
			gaps = append(gaps, "缺少跨项目调用证据，无法确认上下游是否一致。")
		}
	}
	if len(gaps) == 0 {
		gaps = append(gaps, "文件审核未完成")
	}
	return strings.Join(gaps, " · ")
}

func chainLabel(k string) string {
	switch k {
	case "source":
		return "源码证据不足"
	case "external":
		return "缺少外部实现"
	case "runtime":
		return "需运行验证"
	case "unclassified":
		return "未分类"
	case "verified":
		return "已核查"
	case "issue":
		return "发现问题"
	case "unverified":
		return "未验证"
	case "local":
		return "项目内"
	case "contracts":
		return "接口契约"
	case "data_flow":
		return "字段传递"
	case "state":
		return "状态流转"
	case "persistence":
		return "数据读写"
	case "failures":
		return "事务与异常"
	case "idempotency":
		return "重试与幂等"
	case "events":
		return "消息与消费"
	case "compatibility":
		return "兼容性"
	}
	return k
}

func modeLabel(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "commit":
		return "提交对比"
	case "range":
		return "范围对比"
	case "workspace":
		return "工作区"
	case "staged":
		return "暂存区"
	case "branch":
		return "分支类型"
	case "merge", "merge_request", "pull_request":
		return "Merge 类型"
	default:
		if mode == "" {
			return "未设置"
		}
		return mode
	}
}

func statusLabel(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "complete":
		return "已完成"
	case "incomplete":
		return incompleteLabel
	case "partial":
		return "部分完成"
	case "failed":
		return "失败"
	case "skipped":
		return "已跳过"
	case "aborted":
		return "已中止"
	case "legacy":
		return "旧版会话"
	default:
		if status == "" {
			return "未知"
		}
		return status
	}
}

func severityLabel(severity string) string {
	switch normalizedCommentSeverity(severity) {
	case "critical":
		return "严重"
	case "high":
		return "高"
	case "medium":
		return "中"
	case "low":
		return "低"
	default:
		if severity == "" {
			return "未标注"
		}
		return severity
	}
}

func categoryLabel(category string) string {
	switch normalizedCommentCategory(category) {
	case "bug":
		return "BUG"
	case "security":
		return "安全"
	case "performance":
		return "性能"
	case "maintainability":
		return "可维护性"
	case "test":
		return "测试"
	case "style":
		return "代码风格"
	case "documentation":
		return "文档"
	default:
		return "其他"
	}
}

func taskLabel(t TaskType) string {
	switch t {
	case PlanTask:
		return "审核规划"
	case MainTask:
		return "代码审核"
	case GroupingTask:
		return "文件分组"
	case MemoryCompressionTask:
		return "上下文整理"
	case ReLocationTask:
		return "问题定位"
	default:
		return string(t)
	}
}
func viewerText(key string) string {
	if key == "File Grouping" {
		return "文件分组"
	}
	return key
}

func modeDifferenceWarning(before, after string) string {
	return "两次审核方式不同（" + modeLabel(before) + " → " + modeLabel(after) + "），对比结果可能覆盖了不同的文件范围。"
}

func legacyCoverageWarning() string {
	return " 审核后会话没有覆盖记录，疑似已修复的问题需要人工确认。"
}
func incompleteReviewWarning() string {
	return " 审核后会话未完整结束，请确认覆盖范围后再接受修复结果。"
}
func reversedChronologyWarning() string {
	return " 审核前会话时间晚于审核后会话，请检查选择是否正确。"
}

func (d comparePageData) markdownWarning() string {
	if d.Language != exportLanguageEnglish {
		return d.Warning
	}
	warning := d.Warning
	if mode := modeWarning(d.Before, d.After); mode != "" {
		warning = strings.Replace(warning, mode, "Review modes differ. File coverage may differ.", 1)
	}
	return strings.NewReplacer(
		legacyCoverageWarning(), " The later session has no coverage record. Confirm apparent fixes manually.",
		incompleteReviewWarning(), " The later session is incomplete. Check coverage before accepting fixes.",
		pendingChainsWarning, " Some flows remain unverified in the later session. Check the call chain report before accepting cross-project fixes.",
		reversedChronologyWarning(), " The earlier session has a later timestamp. Check your selection.",
	).Replace(warning)
}

var comparisonLabels = map[string]string{
	"Session comparison": "会话对比", "Repository": "仓库", "Before review": "审核前", "After review": "审核后",
	"Notice": "注意", "Results overview": "结果概览", "Status": "状态", "Count": "数量",
	"New": "新增问题", "Persisting": "未修复问题", "Resolved": "疑似已修复", "Not reviewed": "尚未复查",
	"No findings in this category.": "当前分类没有问题。", "Category": "类别", "Severity": "严重程度",
	"Recommendation": "处理建议", "Fix first": "优先修复", "Recommended fix": "建议修复", "Review and schedule": "评估后排期",
	"Pending confirmation": "需确认事项", "Existing code": "现有代码", "Suggested change": "建议修改",
}
