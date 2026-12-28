// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package reviewtask

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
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
	first := `{"path":"web/a.ts","content":"missing amount","existing_code":"sendOrder()"}`
	second := `{"path":"api/b.go","content":"missing validation","existing_code":"sendOrder()"}`
	report := func(items ...string) tool.TaskCheckpoint {
		return call(ctx, "code_comment", `{"comments":[`+strings.Join(items, ",")+`]}`)
	}
	if cp := report(first, second); !strings.Contains(cp.Data, "trace_call_chain first") {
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
	if call(ctx, "task_done", "{}").Completed {
		t.Fatal("accepted a partial resubmission")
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
