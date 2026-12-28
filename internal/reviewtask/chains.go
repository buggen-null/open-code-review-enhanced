// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package reviewtask

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/alibaba/open-code-review/internal/diff"
	"github.com/alibaba/open-code-review/internal/llm"
	"github.com/alibaba/open-code-review/internal/model"
	"github.com/alibaba/open-code-review/internal/session"
	"github.com/alibaba/open-code-review/internal/tool"
)

const ChainInstructions = `Mandatory joint review. Before code_comment or task_done, use trace_call_chain for each affected business flow in this group, even when no defect exists. Submit separate chains for distinct flows. Cover each file with a nonblank changed line. Use the original path and previous=true for removed lines. Files without such lines remain uncovered in the report. Continue reviewing the other files.
The final report needs cross-project evidence and source steps for every selected project, even if unchanged. A group is not a project boundary. Search outside it for upstream callers and downstream implementations. For each unverified flow include a distinctive route, symbol or topic in a quote. Then use code_search across all projects (literal search, no file patterns) for that identifier. Inspect matches and read relevant mappings, callers and receivers. If resolved, resubmit verified or issue with the same flow name and all original source locations. Otherwise use explain_chain_gap after reading the search result. Do not repeat the trace or downgrade it to local. Batch independent searches. Call task_done last.
Follow upstream callers back to the entry point and downstream calls through services, storage, events, consumers and responses. Search unchanged callers and callees in all selected projects. Supply ordered steps with exact snapshot paths, 1-based lines, a distinctive literal quote and what each step does. When crossing project boundaries, place the caller and receiver side by side. Set via on the receiver to a distinctive shared route, RPC name, event topic or contract identifier (at least 3 letters or digits) present in both quotes. Use an empty via for the first step and within a project. Cite intermediate mappings if the names differ.
Check request and response contracts, field propagation, state transitions, writes, transaction failures and compensation, retries and duplicate actions, messages, and compatibility with existing callers. Give a concrete result or explain why a check is inapplicable. Use verified for supported cross-project flows, issue for a proven mismatch and local only for a demonstrably isolated change with an explanation.
This is static review. Lack of a live test alone is not a gap if the entire contract is established in source. If a required mapping depends on dynamic configuration, a missing service or a runtime decision, trace as far as the evidence allows and mark the flow unverified. Never invent an edge. Report actionable defects with code_comment after covering the group, including defects in unverified flows.`

const ChainLanguage = `For joint reviews, submit each finding exactly once with code_comment. In the same item write content and pending_confirmation in Simplified Chinese, and content_en and pending_confirmation_en in English, regardless of the interface language. Translate every heading and all prose including the title, example, impact, fix, verification and follow-up. Chinese headings with English explanations are invalid. Keep all requested fields in order, use the same facts, and leave both pending fields empty if none. Preserve literal code, identifiers, paths, API routes, severity and category. Never invent authors.
For trace_call_chain and explain_chain_gap, write name, conclusion, each action, all checks and next_step in concise English and their matching _zh fields in Simplified Chinese. Use the same facts and identifiers in both. Never translate source evidence, paths, via, search_text, keys or enum values. Reuse the original English name when rechecking a flow.`

func ChainDefinition() llm.ToolDef {
	str := map[string]any{"type": "string"}
	object := func(props map[string]any, required []string) map[string]any {
		return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
	}
	checks := make(map[string]any)
	for _, k := range model.ChainChecks {
		checks[k] = str
	}
	step := object(map[string]any{
		"path": str, "line": map[string]any{"type": "integer", "minimum": 1},
		"quote": str, "via": str, "action": str, "action_zh": str, "previous": map[string]any{"type": "boolean"},
	}, []string{"path", "line", "quote", "via", "action", "action_zh", "previous"})
	return llm.ToolDef{Type: "function", Function: llm.FunctionDef{
		Name: model.ChainTool, Description: "Record one business call chain with source evidence, including flows without defects. Use previous=false for the target revision. Use English for prose and Simplified Chinese for matching _zh fields.",
		Parameters: object(map[string]any{
			"name": str, "name_zh": str, "conclusion": str, "conclusion_zh": str,
			"status":    map[string]any{"type": "string", "enum": []string{"verified", "issue", "local", "unverified"}},
			"steps":     map[string]any{"type": "array", "items": step},
			"checks":    object(checks, model.ChainChecks),
			"checks_zh": object(checks, model.ChainChecks),
		}, []string{"name", "name_zh", "status", "conclusion", "conclusion_zh", "steps", "checks", "checks_zh"}),
	}}
}

type chainKey struct{}

func ChainGapDefinition() llm.ToolDef {
	str := map[string]any{"type": "string"}
	return llm.ToolDef{Type: "function", Function: llm.FunctionDef{
		Name: model.ChainGapTool, Description: "After inspecting code_search results, document one remaining gap. Use source for missing code evidence, external for an unavailable implementation, runtime for deployment or live behavior. Give exact search_text, findings in conclusion and a concrete next_step in English with Simplified Chinese translations in the _zh fields. This never verifies a flow.",
		Parameters: map[string]any{
			"type": "object", "additionalProperties": false,
			"properties": map[string]any{
				"id":          map[string]any{"type": "integer", "minimum": 1},
				"kind":        map[string]any{"type": "string", "enum": model.ChainGapKinds},
				"search_text": str, "conclusion": str, "conclusion_zh": str, "next_step": str, "next_step_zh": str,
			},
			"required": []string{"id", "kind", "search_text", "conclusion", "conclusion_zh", "next_step", "next_step_zh"},
		},
	}}
}

type chainRecheck struct {
	flow     model.CallChain
	searches map[string]int
	resolved bool
}

const recheckHelp = "Run code_search across all projects (side=new, literal, file_patterns=[]) for a whole identifier from a quote (at least 3 letters or digits). Inspect both ends. Resubmit trace_call_chain with verified/issue evidence and the original name and locations, or explain_chain_gap with the id and exact search_text after seeing the result."

func (g *chainGate) trackGap(c model.CallChain) string {
	for i, gap := range g.gaps {
		if !gap.resolved && gap.flow.SameTrace(c) {
			if gap.flow.Gap != nil {
				return " Gap already documented. It remains unverified."
			}
			g.gaps[i].flow = c
			return fmt.Sprintf(" Gap id=%d still requires follow-up. %s", i+1, recheckHelp)
		}
	}
	g.gaps = append(g.gaps, chainRecheck{flow: c, searches: make(map[string]int)})
	return fmt.Sprintf(" Gap id=%d. %s", len(g.gaps), recheckHelp)
}

func (g *chainGate) noteSearch(args map[string]any, result string, rec *session.TaskRecord) {
	if rec == nil || len(g.gaps) == 0 || result == "" || strings.HasPrefix(result, "Error:") || args["side"] == "old" || args["use_perl_regexp"] == true {
		return
	}
	patterns, err := tool.NormalizeFilePatterns(args["file_patterns"])
	query, _ := args["search_text"].(string)
	if err != nil || len(patterns) != 0 || query != strings.TrimSpace(query) {
		return
	}
	contract := contractPattern(query)
	if contract == nil {
		return
	}
	for _, gap := range g.gaps {
		if gap.resolved || gap.flow.Gap != nil {
			continue
		}
		for _, step := range gap.flow.Steps {
			if contract.MatchString(step.Quote) {
				if _, seen := gap.searches[query]; !seen {
					gap.searches[query] = rec.RequestNo
				}
				break
			}
		}
	}
}

func (g *chainGate) explainGap(raw string, rec *session.TaskRecord) tool.TaskCheckpoint {
	var input struct {
		model.ChainGap
		ID           int    `json:"id"`
		Conclusion   string `json:"conclusion"`
		ConclusionZH string `json:"conclusion_zh"`
	}
	if json.Unmarshal([]byte(raw), &input) != nil || input.ID < 1 || input.ID > len(g.gaps) || !slices.Contains(model.ChainGapKinds, input.Kind) || strings.TrimSpace(input.NextStep) == "" || strings.TrimSpace(input.Conclusion) == "" {
		return tool.Of("Error: provide a pending gap id, kind (source, external or runtime), search_text, conclusion and next_step.")
	}
	if !translatedProse(input.Conclusion, input.ConclusionZH) || !translatedProse(input.NextStep, input.NextStepZH) {
		return tool.Of("Error: provide conclusion and next_step in English with Chinese translations in conclusion_zh and next_step_zh.")
	}
	gap := &g.gaps[input.ID-1]
	if gap.resolved || gap.flow.Gap != nil {
		return tool.Of("Error: this gap has already been addressed.")
	}
	// Tools in one response are dispatched serially but the model has not seen their results.
	if request, ok := gap.searches[input.SearchText]; !ok || rec == nil || request >= rec.RequestNo {
		return tool.Of("Error: no matching follow-up search in an earlier turn. " + recheckHelp)
	}
	gap.flow.Gap = &input.ChainGap
	gap.flow.Conclusion = input.Conclusion
	gap.flow.ConclusionZH = input.ConclusionZH
	data, _ := json.Marshal(gap.flow)
	message := "Follow-up recorded. The flow remains unverified. Report any findings before task_done."
	rec.AddToolResult(model.ChainGapTool, string(data), message)
	return tool.Of(message)
}

func (g *chainGate) checkCompletion(rec *session.TaskRecord) string {
	if rec != nil && rec.Response != nil {
		calls := rec.Response.ToolCalls
		for i, call := range calls {
			if call.Function.Name == "task_done" && i != len(calls)-1 {
				return "Send task_done once, last in the response."
			}
		}
	}
	var pending []string
	for i, gap := range g.gaps {
		if !gap.resolved && gap.flow.Gap == nil {
			step := gap.flow.Steps[0]
			pending = append(pending, fmt.Sprintf("id=%d %q (%s:%d)", i+1, gap.flow.Name, step.Path, step.Line))
		}
	}
	if len(pending) > 0 {
		return "Follow-up required before task_done: " + strings.Join(pending, ", ") + ". " + recheckHelp
	}
	return ""
}

type chainGate struct {
	current, previous *tool.FileReader
	changed           map[location]string
	pending           map[string]bool
	gaps              []chainRecheck
	crossProject      bool
	rejected          map[rejectedFinding]struct{}
}
type rejectedFinding struct {
	path, code, content string
}

// In older responses the headings alone were Chinese. Inspect prose fields
// separately so a method name or a translated label cannot mask that mistake.
var findingProse = regexp.MustCompile(`(?m)^[ \t*]*(标题|问题描述|影响分析|修复方案|验证方式)[* \t]*[:：]([^\n]*)`) // allow-non-english: bundled finding headings
var inlineCode = regexp.MustCompile("`[^`\n]+`")

func hasChinese(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return unicode.Is(unicode.Han, r) })
}

func hasEnglish(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return unicode.Is(unicode.Latin, r) })
}

func translatedProse(en, zh string) bool {
	return hasEnglish(en) && hasChinese(zh) && strings.TrimSpace(en) != strings.TrimSpace(zh)
}

func bilingualFinding(cm model.LlmComment) bool {
	zh, en := strings.TrimSpace(cm.Content), strings.TrimSpace(cm.ContentEN)
	if !translatedProse(en, zh) || findingProse.MatchString(en) {
		return false
	}
	for _, field := range findingProse.FindAllStringSubmatch(zh, -1) {
		value := inlineCode.ReplaceAllString(field[2], "")
		if hasEnglish(value) && !hasChinese(value) {
			return false
		}
	}
	question, translation := strings.TrimSpace(cm.PendingConfirmation), strings.TrimSpace(cm.PendingConfirmationEN)
	return question == "" && translation == "" || translatedProse(translation, question)
}

func (g *chainGate) checkFindings(comments []model.LlmComment) string {
	var invalid []string
	batch := make(map[rejectedFinding]struct{}, len(comments))
	for i, cm := range comments {
		key := rejectedFinding{cm.Path, cm.ExistingCode, cm.Content}
		batch[key] = struct{}{}
		if !bilingualFinding(cm) {
			invalid = append(invalid, fmt.Sprintf("comments[%d]", i))
		}
	}
	// Match exact retries first, then consume one outstanding finding per
	// reworded item at the same source location.
	var reworded []rejectedFinding
	for key := range batch {
		if _, found := g.rejected[key]; found {
			delete(g.rejected, key)
		} else {
			reworded = append(reworded, key)
		}
	}
	for _, key := range reworded {
		for prior := range g.rejected {
			if prior.path == key.path && prior.code == key.code {
				delete(g.rejected, prior)
				break
			}
		}
	}
	if len(g.pending) == 0 && len(invalid) == 0 {
		return ""
	}
	for key := range batch {
		g.rejected[key] = struct{}{}
	}
	if len(g.pending) > 0 {
		return "Error: use trace_call_chain first, then resubmit each finding in both languages. Missing files: " + g.remaining()
	}
	return "Error: no findings in this batch were saved. Resubmit the batch with unchanged paths and existing_code. Correct " + strings.Join(invalid, ", ") + ": write all headings and prose in Simplified Chinese in content and in English in content_en. Provide both pending_confirmation translations or leave both empty."
}

type location struct {
	path     string
	line     int
	previous bool
}

// One gate per concurrent group. A second review pass may reuse its evidence.
func WithChainGate(ctx context.Context, reader *tool.FileReader, base string, diffs []model.Diff) context.Context {
	previous := tool.RevisionReader(reader.RepoDir, base, reader.Runner)
	gate := &chainGate{
		current: reader, previous: &previous, changed: make(map[location]string),
		pending: make(map[string]bool), rejected: make(map[rejectedFinding]struct{}),
	}
	for _, d := range diffs {
		file := d.NewPath
		if file == "/dev/null" || file == "" {
			file = d.OldPath
		}
		for _, h := range diff.ParseHunks(d.Diff) {
			old, current := h.OldStart, h.NewStart
			for _, l := range h.Lines {
				// Unquotable changes stay missing in the report without blocking other findings.
				if l.Type != diff.HunkContext && strings.TrimSpace(l.Content) != "" {
					gate.pending[file] = true
				}
				switch l.Type {
				case diff.HunkAdded:
					gate.changed[location{d.NewPath, current, false}] = file
					current++
				case diff.HunkDeleted:
					gate.changed[location{d.OldPath, old, true}] = file
					old++
				default:
					old++
					current++
				}
			}
		}
	}
	return context.WithValue(ctx, chainKey{}, gate)
}

func (g *chainGate) remaining() string {
	var files []string
	for f := range g.pending {
		files = append(files, f)
	}
	slices.Sort(files)
	return strings.Join(files, ", ")
}

func sharedContract(a, b, via string) bool {
	if len(strings.TrimSpace(via)) > min(len(a), len(b)) {
		return false
	}
	contract := contractPattern(via)
	return contract != nil && contract.MatchString(a) && contract.MatchString(b)
}

func contractPattern(via string) *regexp.Regexp {
	via = strings.ToLower(strings.TrimSpace(via))
	switch via {
	case "get", "post", "put", "patch", "delete", "http", "https", "api", "return", "export", "const", "public", "private", "string", "function", "async", "await", "void", "class", "true", "false", "null":
		return nil
	}
	letters := 0
	for _, r := range via {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			letters++
		}
	}
	if letters < 3 {
		return nil
	}
	contract, _ := regexp.Compile(`(?i)(^|[^\pL\pN_])` + regexp.QuoteMeta(via) + `($|[^\pL\pN_])`)
	return contract
}

func (g *chainGate) validate(ctx context.Context, c model.CallChain) ([]string, error) {
	if strings.TrimSpace(c.Name) == "" || strings.TrimSpace(c.Conclusion) == "" || len(c.Steps) == 0 || len(c.Steps) > 100 {
		return nil, fmt.Errorf("provide a flow name, a conclusion and 1-100 evidence steps")
	}
	if !slices.Contains([]string{"verified", "issue", "local", "unverified"}, c.Status) {
		return nil, fmt.Errorf("invalid status")
	}
	if !translatedProse(c.Name, c.NameZH) || !translatedProse(c.Conclusion, c.ConclusionZH) {
		return nil, fmt.Errorf("provide name and conclusion in English with Chinese translations in name_zh and conclusion_zh")
	}
	for _, k := range model.ChainChecks {
		if !translatedProse(c.Checks[k], c.ChecksZH[k]) {
			return nil, fmt.Errorf("explain check %s or why it is inapplicable in English (checks) and Chinese (checks_zh)", k)
		}
	}
	projects := make(map[string]bool)
	var covered []string
	var lastProject string
	for i, s := range c.Steps {
		if !translatedProse(s.Action, s.ActionZH) {
			return nil, fmt.Errorf("step %d needs an English action and a Chinese action_zh", i+1)
		}
		project, _, ok := strings.Cut(s.Path, "/")
		quote := strings.TrimSpace(s.Quote)
		if !ok || project == "" || path.Clean(s.Path) != s.Path || project == ".." || strings.ContainsAny(s.Path, "\\:\x00") || s.Line < 1 || quote == "" || strings.TrimSpace(s.Action) == "" {
			return nil, fmt.Errorf("step %d needs a project-relative path, line, literal quote and action", i+1)
		}
		reader := g.current
		if s.Previous {
			reader = g.previous
		}
		lines, _, err := reader.ReadLines(ctx, s.Path, s.Line, 1)
		if err != nil || len(lines) != 1 || !strings.Contains(lines[0], quote) {
			return nil, fmt.Errorf("step %d is not supported by the cited source line, read the correct revision and retry", i+1)
		}
		if i > 0 && lastProject != project && c.Status != "unverified" && !sharedContract(c.Steps[i-1].Quote, quote, s.Via) {
			return nil, fmt.Errorf("step %d needs a distinctive shared contract in via and both adjacent quotes; include the caller and receiver or mark the flow unverified", i+1)
		}
		lastProject = project
		projects[project] = true
		if f := g.changed[location{s.Path, s.Line, s.Previous}]; f != "" && !slices.Contains(covered, f) {
			covered = append(covered, f)
		}
	}
	if len(covered) == 0 {
		return nil, fmt.Errorf("cite a changed line in this group: %s", g.remaining())
	}
	if (c.Status == "verified" || c.Status == "issue") && len(projects) < 2 {
		return nil, fmt.Errorf("trace both ends across projects or explain the unverified boundary")
	}
	if c.Status == "local" && len(projects) != 1 {
		return nil, fmt.Errorf("local is only for a single project")
	}
	return covered, nil
}

func (g *chainGate) record(ctx context.Context, raw string, rec *session.TaskRecord) tool.TaskCheckpoint {
	var c model.CallChain
	err := json.Unmarshal([]byte(raw), &c)
	c.Gap = nil // Only a completed follow-up may supply search evidence.
	c.Name = strings.TrimSpace(c.Name)
	if err == nil {
		c.Covered, err = g.validate(ctx, c)
	}
	if err != nil {
		message := "Error: " + err.Error()
		if rec != nil {
			rec.AddToolFailure(model.ChainTool, raw, message, 0)
		}
		return tool.Of(message)
	}
	for _, f := range c.Covered {
		delete(g.pending, f)
	}
	if c.Status == "verified" || c.Status == "issue" {
		g.crossProject = true
		for i := range g.gaps {
			if c.IncludesEvidence(g.gaps[i].flow) {
				g.gaps[i].resolved = true
			}
		}
	}
	message := "Flow recorded."
	if len(g.pending) > 0 {
		message += " Trace these changed files before reporting findings: " + g.remaining() + "."
	}
	if c.Status == "unverified" {
		message += g.trackGap(c)
	} else if !g.crossProject && len(g.pending) == 0 {
		message += " Only local evidence so far. Search unchanged callers and receivers across the selected projects before finishing. Cite any supported cross-project flow, without inventing a connection."
	}
	if rec != nil {
		data, _ := json.Marshal(c)
		rec.AddToolResult(model.ChainTool, string(data), message)
	}
	return tool.Of(message)
}
