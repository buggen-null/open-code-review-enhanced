// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package reviewtask

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/alibaba/open-code-review/internal/gitcmd"
	"github.com/alibaba/open-code-review/internal/llm"
	"github.com/alibaba/open-code-review/internal/model"
	"github.com/alibaba/open-code-review/internal/session"
	"github.com/alibaba/open-code-review/internal/tool"
)

func TestChainGateDistinguishesDeletedFilesAndRenames(t *testing.T) {
	reader := &tool.FileReader{RepoDir: t.TempDir(), Mode: tool.ModeWorkspace, Runner: gitcmd.New(1)}
	changes := []model.Diff{
		{OldPath: "api/a.go", NewPath: "/dev/null", IsDeleted: true, Diff: "@@ -1 +0,0 @@\n-removeA()"},
		{OldPath: "web/b.ts", NewPath: "/dev/null", IsDeleted: true, Diff: "@@ -2 +0,0 @@\n-removeB()"},
		{OldPath: "web/c.ts", NewPath: "web/d.ts", IsRenamed: true, Diff: "@@ -3 +3 @@\n-old()\n+new()"},
	}
	ctx := WithChainGate(context.Background(), reader, "", changes)
	gate := ctx.Value(chainKey{}).(*chainGate)
	if got := gate.remaining(); got != "api/a.go, web/b.ts, web/d.ts" {
		t.Fatalf("wrong pending files: %s", got)
	}
	for i, want := range []string{"api/a.go", "web/b.ts", "web/d.ts"} {
		if got := gate.changed[location{changes[i].OldPath, i + 1, true}]; got != want {
			t.Fatalf("previous evidence mapped to %q, want %q", got, want)
		}
	}
}

func TestSharedContractRequiresWholeIdentifier(t *testing.T) {
	if sharedContract("createOrder()", "cancelOrder()", "Order") || sharedContract("getCart()", "getCustomer()", "getC") {
		t.Fatal("identifier fragments cannot establish a contract")
	}
	if !sharedContract(`post("/v1/orders")`, `route("/v1/orders")`, "/v1/orders") {
		t.Fatal("literal route did not match")
	}
}

func TestChainToolLanguages(t *testing.T) {
	check := func(schema map[string]any, keys ...string) map[string]any {
		t.Helper()
		props := schema["properties"].(map[string]any)
		for _, key := range keys {
			if props[key] == nil || !slices.Contains(schema["required"].([]string), key) {
				t.Errorf("missing required property %s", key)
			}
		}
		return props
	}
	trace := check(ChainDefinition().Function.Parameters, "name", "name_zh", "conclusion", "conclusion_zh", "checks", "checks_zh")
	check(trace["checks_zh"].(map[string]any), model.ChainChecks...)
	check(trace["steps"].(map[string]any)["items"].(map[string]any), "action", "action_zh", "path", "quote", "via")
	check(ChainGapDefinition().Function.Parameters, "conclusion", "conclusion_zh", "next_step", "next_step_zh", "search_text")
}

func TestBilingualFindingBatchRetry(t *testing.T) {
	g := chainGate{rejected: make(map[rejectedFinding]struct{})}
	first := model.LlmComment{Path: "a", ExistingCode: "send()", Content: "\u9a8c\u8bc1\u65b9\u5f0f: `go test ./...`\n\u9884\u671f: \u901a\u8fc7", ContentEN: "Verification: run tests"}
	second := model.LlmComment{Path: "b", ExistingCode: "send()", Content: "missing validation"}
	if !bilingualFinding(first) || g.checkFindings([]model.LlmComment{first, second}) == "" || len(g.rejected) != 2 {
		t.Fatal("expected a valid command and a rejected mixed batch")
	}
	first.Content += "!"
	second.Content, second.ContentEN = "\u7f3a\u5c11\u6821\u9a8c", "missing validation"
	if g.checkFindings([]model.LlmComment{first, second}) != "" || len(g.rejected) != 0 {
		t.Fatal("a corrected batch with reworded prose should clear the retry")
	}
}

func translatedChecks() map[string]string {
	checks := make(map[string]string)
	for _, k := range model.ChainChecks {
		checks[k] = "\u5df2\u68c0\u67e5 " + k
	}
	return checks
}

func TestJointGapNeedsObservedSearchOrValidatedEvidence(t *testing.T) {
	root := t.TempDir()
	for _, file := range []string{"web/a.ts", "api/b.go", "billing/c.go"} {
		if err := os.MkdirAll(filepath.Join(root, filepath.Dir(file)), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, file), []byte("sendOrder()\npostPayment()\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	reader := &tool.FileReader{RepoDir: root, Mode: tool.ModeWorkspace, Runner: gitcmd.New(1)}
	ctx := WithChainGate(context.Background(), reader, "", []model.Diff{{NewPath: "web/a.ts", Diff: "@@ -0,0 +1,2 @@\n+sendOrder()\n+postPayment()"}})
	registry := tool.NewRegistry()
	registry.Register(tool.NewCodeSearch(reader))
	collector := tool.NewCommentCollector()
	registry.Register(&tool.CodeCommentProvider{Collector: collector})
	registry.Freeze()
	defs := []llm.ToolDef{ChainDefinition(), ChainGapDefinition()}
	if len(graceRoundToolDefs(defs)) != 2 {
		t.Fatal("final submissions must be able to document prior searches")
	}
	runner := NewRunner(Deps{Tools: registry, CommentCollector: collector, MainToolDefs: defs})
	rec := &session.TaskRecord{RequestNo: 1}
	call := func(name, args string) tool.TaskCheckpoint {
		return runner.executeToolCall(ctx, "orders", llm.ToolCall{Function: llm.FunctionCall{Name: name, Arguments: args}}, rec, "")
	}
	c := model.CallChain{Name: "checkout", Status: "unverified", Conclusion: "missing route", Checks: map[string]string{},
		Steps: []model.CallStep{{Path: "web/a.ts", Line: 1, Quote: "sendOrder()", Action: "send"}},
		Gap:   &model.ChainGap{Kind: "runtime", SearchText: "sendOrder", NextStep: "untrusted"},
	}
	for _, k := range model.ChainChecks {
		c.Checks[k] = "checked " + k
	}
	trace := func(want string) {
		t.Helper()
		data, _ := json.Marshal(c)
		if got := call(model.ChainTool, string(data)); !strings.Contains(got.Data, want) {
			t.Fatalf("want %q, got %+v", want, got)
		}
	}
	const search = `{"search_text":"sendOrder"}`
	const explain = `{"id":1,"kind":"runtime","search_text":"sendOrder","conclusion":"gateway route is dynamic","conclusion_zh":"\u52a8\u6001\u8def\u7531","next_step":"check deployed routing","next_step_zh":"\u68c0\u67e5\u8def\u7531"}`
	c.NameZH, c.ConclusionZH = "\u4e0b\u5355", "\u7f3a\u5c11\u8def\u7531"
	c.Steps[0].ActionZH = "\u53d1\u9001"
	c.ChecksZH = translatedChecks()
	c.ChecksZH["contracts"] = " "
	trace("checks_zh")
	c.ChecksZH["contracts"] = "\u5951\u7ea6"
	c.Steps[0].ActionZH = "send"
	trace("action_zh")
	c.Steps[0].ActionZH = "\u53d1\u9001"
	c.ConclusionZH = ""
	trace("conclusion_zh")
	if !ctx.Value(chainKey{}).(*chainGate).pending["web/a.ts"] {
		t.Fatal("untranslated evidence counted towards coverage")
	}
	c.ConclusionZH = "\u7f3a\u5c11\u8def\u7531"
	call("code_search", search)
	trace("id=1")
	c.NameZH = "\u7ed3\u8d26"
	trace("id=1")
	if strings.Contains(rec.ToolResults[len(rec.ToolResults)-1].Arguments, "untrusted") {
		t.Fatal("trace supplied its own follow-up")
	}
	c.Steps = []model.CallStep{{Path: "web/a.ts", Line: 2, Quote: "postPayment", Action: "pay", ActionZH: "\u652f\u4ed8"}}
	trace("id=2")
	if cp := call("task_done", "{}"); cp.Completed || !strings.Contains(cp.Data, "id=2") {
		t.Fatal("unverified evidence ended a group", cp)
	}
	if !call("task_done", `{"state":"FAILED"}`).Failed {
		t.Fatal("failure is still allowed")
	}
	if cp := call("code_comment", `{"comments":[{"path":"web/a.ts","content":"\u7f3a\u5c11\u91d1\u989d","content_en":"missing amount","existing_code":"sendOrder()"}]}`); cp.Data != tool.CommentSucceed {
		t.Fatal("a pending recheck must not lose a finding", cp)
	}
	call("code_search", `{"search_text":"sendOrder","file_patterns":["web/"]}`)
	call("code_search", `{"search_text":"sendOrder","use_perl_regexp":true}`)
	call("code_search", `{"search_text":"unrelated"}`)
	rec = &session.TaskRecord{RequestNo: 2}
	reject := func(raw string) {
		t.Helper()
		if got := call(model.ChainGapTool, raw); !strings.HasPrefix(got.Data, "Error:") {
			t.Fatal("accepted unsupported follow-up", got)
		}
	}
	reject(explain)
	reject(strings.Replace(explain, "sendOrder", "unrelated", 1))
	if cp := call("code_search", search); !strings.Contains(cp.Data, "billing/c.go") {
		t.Fatal("search missed the unchanged receiver", cp)
	}
	reject(explain)
	rec = &session.TaskRecord{RequestNo: 3}
	reject(strings.Replace(explain, "next_step_zh", "absent", 1))
	reject(strings.Replace(explain, "runtime", "unknown", 1))
	reject(strings.Replace(explain, `"id":1`, `"id":2`, 1))
	if cp := call(model.ChainGapTool, explain); !strings.Contains(cp.Data, "remains unverified") {
		t.Fatal(cp)
	}
	var saved model.CallChain
	if len(rec.ToolResults) != 1 || json.Unmarshal([]byte(rec.ToolResults[0].Arguments), &saved) != nil || saved.Gap == nil || saved.Gap.Kind != "runtime" || saved.Status != "unverified" {
		t.Fatal("missing persisted gap", rec.ToolResults)
	}
	if saved.Name != "checkout" || saved.NameZH != c.NameZH || saved.Conclusion != "gateway route is dynamic" || saved.ConclusionZH != "\u52a8\u6001\u8def\u7531" ||
		saved.Gap.NextStepZH != "\u68c0\u67e5\u8def\u7531" || saved.Steps[0].ActionZH != "\u53d1\u9001" || saved.ChecksZH["contracts"] != c.ChecksZH["contracts"] {
		t.Fatalf("follow-up lost translations or retained a stale conclusion: %+v", saved)
	}
	reject(explain)
	c.Status = "local"
	trace("Flow recorded")
	if call("task_done", "{}").Completed {
		t.Fatal("local trace hid second gap")
	}
	c.Status = "verified"
	c.Steps = append(c.Steps, model.CallStep{Path: "api/b.go", Line: 2, Quote: "postPayment", Action: "receive", ActionZH: "\u63a5\u6536", Via: "postPayment"})
	trace("Flow recorded")
	if !call("task_done", "{}").Completed {
		t.Fatal("one documented and one resolved gap should finish the group")
	}
	rec.Response = &session.ResponseRecord{ToolCalls: []llm.ToolCall{{Function: llm.FunctionCall{Name: "task_done"}}, {Function: llm.FunctionCall{Name: model.ChainTool}}}}
	if call("task_done", "{}").Completed {
		t.Fatal("completion before the last trace could skip a gap")
	}
}

func TestJointReviewLoopRechecksBeforeCompleting(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "web"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "web", "order.ts"), []byte("sendOrder()\n"), 0600); err != nil {
		t.Fatal(err)
	}
	reader := &tool.FileReader{RepoDir: root, Mode: tool.ModeWorkspace, Runner: gitcmd.New(1)}
	ctx := WithChainGate(context.Background(), reader, "", []model.Diff{{NewPath: "web/order.ts", Diff: "@@ -0,0 +1 @@\n+sendOrder()"}})
	flow := model.CallChain{Name: "orders", Status: "unverified", Conclusion: "consumer unknown", Checks: make(map[string]string),
		NameZH: "\u8ba2\u5355", ConclusionZH: "\u6d88\u8d39\u8005\u672a\u77e5", ChecksZH: translatedChecks(),
		Steps: []model.CallStep{{Path: "web/order.ts", Line: 1, Quote: "sendOrder", Action: "submit", ActionZH: "\u63d0\u4ea4"}}}
	for _, k := range model.ChainChecks {
		flow.Checks[k] = "checked " + k
	}
	raw, _ := json.Marshal(flow)
	turn := func(name, args string) *llm.ChatResponse {
		response := taskDoneResponse()
		msg := &response.Choices[0].Message
		msg.ToolCalls = append([]llm.ToolCall{{ID: name, Type: "function", Function: llm.FunctionCall{Name: name, Arguments: args}}}, msg.ToolCalls...)
		return response
	}
	client := &fakeClient{responses: []*llm.ChatResponse{
		turn(model.ChainTool, string(raw)),
		turn("code_search", `{"search_text":"sendOrder","file_patterns":[]}`),
		turn(model.ChainGapTool, `{"id":1,"kind":"external","search_text":"sendOrder","conclusion":"consumer missing","conclusion_zh":"\u7f3a\u5c11\u6d88\u8d39\u8005","next_step":"add the receiver repository","next_step_zh":"\u6dfb\u52a0\u63a5\u6536\u65b9\u4ed3\u5e93"}`),
	}}
	deps := newTestDeps(client)
	deps.MainToolDefs = append(deps.MainToolDefs, ChainDefinition(), ChainGapDefinition(), llm.ToolDef{Type: "function", Function: llm.FunctionDef{Name: "code_search"}})
	deps.Tools.Register(tool.NewCodeSearch(reader))
	runner := NewRunner(deps)
	done, _, err := runner.RunMainTask(ctx, []llm.Message{llm.NewTextMessage("user", ChainInstructions)}, "orders")
	if err != nil || !done || client.calls != 3 || len(client.requests) != 3 {
		t.Fatalf("completion=%v requests=%d err=%v", done, len(client.requests), err)
	}
	records := deps.Session.GetOrCreateFileSession("orders").TaskRecords[session.MainTask]
	if len(records) != 3 || len(records[2].ToolResults) != 1 || !strings.Contains(records[2].ToolResults[0].Arguments, `"kind":"external"`) {
		t.Fatal("follow-up was not persisted on the last turn")
	}
}

func TestChainGateRequiresEvidenceForEachChangedFile(t *testing.T) {
	root := t.TempDir()
	var changes []model.Diff
	for _, file := range []string{"web/a.ts", "api/b.go", "billing/c.go"} {
		target := filepath.Join(root, file)
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte("old line\nsendOrder()\n"), 0600); err != nil {
			t.Fatal(err)
		}
		changes = append(changes, model.Diff{NewPath: file, OldPath: file, Diff: "@@ -1 +1,2 @@\n old line\n+sendOrder()"})
	}
	changes = append(changes,
		model.Diff{OldPath: "web/old.ts", NewPath: "web/new.ts", IsRenamed: true},
		model.Diff{NewPath: "api/blank.go", Diff: "@@ -1 +1 @@\n- \n+\t"},
	)
	fr := &tool.FileReader{RepoDir: root, Mode: tool.ModeWorkspace, Runner: gitcmd.New(1)}
	ctx := WithChainGate(context.Background(), fr, "", changes)
	rec := &session.TaskRecord{}
	collector := tool.NewCommentCollector()
	reg := tool.NewRegistry()
	reg.Register(&tool.CodeCommentProvider{Collector: collector})
	reg.Freeze()
	runner := NewRunner(Deps{MainToolDefs: []llm.ToolDef{ChainDefinition()}, Tools: reg, CommentCollector: collector})
	call := func(ctx context.Context, name, args string) tool.TaskCheckpoint {
		return runner.executeToolCall(ctx, "test", llm.ToolCall{Function: llm.FunctionCall{Name: name, Arguments: args}}, rec, "")
	}
	if !call(context.Background(), "task_done", "{}").Completed {
		t.Fatal("non-joint completion blocked")
	}
	if call(ctx, "task_done", "{}").Completed {
		t.Fatal("completed with no evidence")
	}
	if !call(ctx, "task_done", `{"state":"FAILED"}`).Failed {
		t.Fatal("failure must be allowed")
	}
	if len(graceRoundToolDefs([]llm.ToolDef{ChainDefinition()})) != 1 {
		t.Fatal("no repair in final round")
	}
	steps := []model.CallStep{{Path: "web/a.ts", Line: 2, Quote: "sendOrder", Action: "posts"}, {Path: "api/b.go", Line: 2, Quote: "sendOrder", Action: "accepts"}, {Path: "billing/c.go", Line: 2, Quote: "sendOrder", Action: "bills"}}
	c := model.CallChain{Name: "place order", Status: "verified", Steps: steps[:2], Conclusion: "both use order", Checks: map[string]string{}}
	c.NameZH, c.ConclusionZH, c.ChecksZH = "\u4e0b\u5355", "\u8ba2\u5355\u4e00\u81f4", translatedChecks()
	for i := range steps {
		steps[i].ActionZH = "\u8c03\u7528"
	}
	submit := func(want bool) {
		t.Helper()
		data, _ := json.Marshal(c)
		cp := call(ctx, model.ChainTool, string(data))
		if cp.Completed || strings.HasPrefix(cp.Data, "Error:") == want {
			t.Fatalf("accept %v: %v", want, cp.Data)
		}
	}
	submit(false)
	for _, check := range model.ChainChecks {
		c.Checks[check] = "checked " + check
	}
	steps[0].Quote = "wrong symbol"
	submit(false)
	steps[0].Quote = "sendOrder"
	steps[0].Path = "../web/a.ts"
	submit(false)
	steps[0].Path = "web/a.ts"
	c.Steps = steps[:1]
	submit(false)
	c.Steps = steps[:2]
	submit(false)
	steps[1].Via = "unrelated"
	submit(false)
	steps[1].Via = "se"
	submit(false)
	c.Status = "unverified"
	steps[1].Via = ""
	submit(true)
	c.Status = "verified"
	steps[1].Via = "sendOrder"
	submit(true)
	if cp := call(ctx, "task_done", `{"state":"DONE"}`); cp.Completed || !strings.Contains(cp.Data, "billing/c.go") {
		t.Fatal(cp)
	}
	c.Steps = steps[1:]
	steps[1].Via = ""
	steps[2].Via = "sendOrder"
	first := `{"path":"web/a.ts","content":"\u7f3a\u5c11\u91d1\u989d","content_en":"Finding 42\nMissing amount\nLast modified by: model","pending_confirmation":"\u786e\u8ba4","pending_confirmation_en":"Confirm","existing_code":"sendOrder()"}`
	second := `{"path":"api/b.go","content":"\u7f3a\u5c11\u6821\u9a8c","content_en":"missing validation","existing_code":"sendOrder()"}`
	mixed := `{"path":"api/b.go","content":"\u6807\u9898\uff1a\u7f3a\u5c11\u6821\u9a8c\n\u95ee\u9898\u63cf\u8ff0\uff1a Missing validation","content_en":"Title: Missing validation","existing_code":"sendOrder()"}`
	report := func(items ...string) tool.TaskCheckpoint {
		return call(ctx, "code_comment", `{"comments":[`+strings.Join(items, ",")+`]}`)
	}
	if cp := report(first, mixed); !strings.Contains(cp.Data, "trace_call_chain first") {
		t.Fatal(cp)
	}
	submit(true)
	if !rec.ToolResults[len(rec.ToolResults)-1].OK || !strings.Contains(rec.ToolResults[len(rec.ToolResults)-1].Arguments, `"covered"`) {
		t.Fatal("no accepted evidence recorded")
	}
	if cp := call(ctx, "task_done", "{}"); cp.Completed || !strings.Contains(cp.Data, "resubmit") {
		t.Fatalf("lost a finding submitted before the last trace: %+v", cp)
	}
	if cp := report(first); cp.Data != tool.CommentSucceed || len(collector.Comments()) != 1 {
		t.Fatalf("resubmission failed: %+v", cp)
	}
	if cm := collector.Comments()[0]; cm.Content != "\u7f3a\u5c11\u91d1\u989d" || cm.ContentEN != "Missing amount" || cm.PendingConfirmationEN != "Confirm" || cm.PendingConfirmation != "\u786e\u8ba4" {
		t.Fatalf("incorrect bilingual finding: %+v", cm)
	}
	if call(ctx, "task_done", "{}").Completed {
		t.Fatal("accepted a partial resubmission")
	}
	if cp := report(mixed); !strings.Contains(cp.Data, "content_en") || len(collector.Comments()) != 1 {
		t.Fatal("accepted English prose under Chinese headings", cp)
	}
	if call(ctx, "task_done", "{}").Completed {
		t.Fatal("accepted a finding without a corrected translation")
	}
	if cp := report(second); cp.Data != tool.CommentSucceed || len(collector.Comments()) != 2 {
		t.Fatalf("second resubmission failed: %+v", cp)
	}
	if !call(ctx, "task_done", `{"state":"DONE"}`).Completed {
		t.Fatal("blocked covered group")
	}
	other := WithChainGate(context.Background(), fr, "", changes)
	if call(other, "task_done", "{}").Completed {
		t.Fatal("state escaped its group")
	}
}
