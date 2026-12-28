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
The final report needs cross-project evidence and source steps for every selected project, even if unchanged. A group is not a project boundary. Search outside it for upstream callers and downstream implementations. If an unverified flow can be resolved, resubmit it with the same name and original source locations plus the additional evidence. Never label an unsupported connection as verified.
Follow upstream callers back to the entry point and downstream calls through services, storage, events, consumers and responses. Search unchanged callers and callees in all selected projects. Supply ordered steps with exact snapshot paths, 1-based lines, a distinctive literal quote and what each step does. When crossing project boundaries, place the caller and receiver side by side. Set via on the receiver to a distinctive shared route, RPC name, event topic or contract identifier (at least 3 letters or digits) present in both quotes. Use an empty via for the first step and within a project. Cite intermediate mappings if the names differ.
Check request and response contracts, field propagation, state transitions, writes, transaction failures and compensation, retries and duplicate actions, messages, and compatibility with existing callers. Give a concrete result or explain why a check is inapplicable. Use verified for supported cross-project flows, issue for a proven mismatch and local only for a demonstrably isolated change with an explanation. For missing evidence search again, then mark unverified and explain the gap. Never invent an edge. Report actionable defects with code_comment after covering the group, including defects in unverified flows.`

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
		"quote": str, "via": str, "action": str, "previous": map[string]any{"type": "boolean"},
	}, []string{"path", "line", "quote", "via", "action", "previous"})
	return llm.ToolDef{Type: "function", Function: llm.FunctionDef{
		Name: model.ChainTool, Description: "Record one business call chain with source evidence, including flows without defects. Use previous=false for the target revision.",
		Parameters: object(map[string]any{
			"name": str, "conclusion": str,
			"status": map[string]any{"type": "string", "enum": []string{"verified", "issue", "local", "unverified"}},
			"steps":  map[string]any{"type": "array", "items": step},
			"checks": object(checks, model.ChainChecks),
		}, []string{"name", "status", "conclusion", "steps", "checks"}),
	}}
}

type chainKey struct{}
type chainGate struct {
	current, previous *tool.FileReader
	changed           map[location]string
	pending           map[string]bool
	crossProject      bool
	rejected          map[rejectedFinding]bool
}
type rejectedFinding struct {
	path, code, content string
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
		pending: make(map[string]bool), rejected: make(map[rejectedFinding]bool),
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
	via = strings.ToLower(strings.TrimSpace(via))
	switch via {
	case "get", "post", "put", "patch", "delete", "http", "https", "api", "return", "export", "const", "public", "private", "string", "function", "async", "await", "void", "class", "true", "false", "null":
		return false
	}
	letters := 0
	for _, r := range via {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			letters++
		}
	}
	if letters < 3 || len(via) > len(a) || len(via) > len(b) {
		return false
	}
	contract, err := regexp.Compile(`(?i)(^|[^\pL\pN_])` + regexp.QuoteMeta(via) + `($|[^\pL\pN_])`)
	return err == nil && contract.MatchString(a) && contract.MatchString(b)
}

func (g *chainGate) validate(ctx context.Context, c model.CallChain) ([]string, error) {
	if strings.TrimSpace(c.Name) == "" || strings.TrimSpace(c.Conclusion) == "" || len(c.Steps) == 0 || len(c.Steps) > 100 {
		return nil, fmt.Errorf("provide a flow name, a conclusion and 1-100 evidence steps")
	}
	if !slices.Contains([]string{"verified", "issue", "local", "unverified"}, c.Status) {
		return nil, fmt.Errorf("invalid status")
	}
	for _, k := range model.ChainChecks {
		if strings.TrimSpace(c.Checks[k]) == "" {
			return nil, fmt.Errorf("explain check %s or why it is inapplicable", k)
		}
	}
	projects := make(map[string]bool)
	var covered []string
	var lastProject string
	for i, s := range c.Steps {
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
	}
	message := "Flow recorded."
	if len(g.pending) > 0 {
		message += " Trace these changed files before reporting findings: " + g.remaining() + "."
	}
	if c.Status == "unverified" {
		message += " This flow is still unverified. Search the other projects for both ends of the contract. If resolved, resubmit the same flow name and original source locations with the additional evidence. Otherwise leave it unverified."
	} else if !g.crossProject && len(g.pending) == 0 {
		message += " Only local evidence so far. Search unchanged callers and receivers across the selected projects before finishing. Cite any supported cross-project flow, without inventing a connection."
	}
	if rec != nil {
		data, _ := json.Marshal(c)
		rec.AddToolResult(model.ChainTool, string(data), message)
	}
	return tool.Of(message)
}
