// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package viewer

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/alibaba/open-code-review/internal/session"
)

func writeJSONL(t *testing.T, path string, lines ...string) {
	t.Helper()
	var content string
	for _, l := range lines {
		content += l + "\n"
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestBuildGroupingIndex(t *testing.T) {
	// The list mirrors buildFileList([%d] ) + formatDiffEntry (STATUS   path (+N/-M))
	// across every status, plus a path with a space to prove the "(+N/-M)" anchor.
	content := "Group the following changed files:\n\n" +
		"[0] ADDED   internal/auth/handler.go (+10/-0)\n" +
		"[1] MODIFIED   internal/auth/handler_test.go (+5/-2)\n" +
		"[2] RENAMED   cmd/app/main.go (+2/-1)\n" +
		"[3] DELETED   docs/old notes.md (+0/-7)\n\n" +
		"Respond with a JSON array"
	msgs := []any{
		map[string]any{"role": "system", "content": "You are a file grouping assistant."},
		map[string]any{"role": "user", "content": content},
	}
	index := buildGroupingIndex(msgs)
	want := map[int]string{
		0: "internal/auth/handler.go",
		1: "internal/auth/handler_test.go",
		2: "cmd/app/main.go",
		3: "docs/old notes.md",
	}
	if len(index) != len(want) {
		t.Fatalf("got %d entries, want %d: %v", len(index), len(want), index)
	}
	for k, v := range want {
		if index[k] != v {
			t.Errorf("index[%d] = %q, want %q", k, index[k], v)
		}
	}

	if buildGroupingIndex(nil) != nil {
		t.Error("nil messages should yield nil index")
	}
	if buildGroupingIndex([]any{map[string]any{"role": "user", "content": "no file list here"}}) != nil {
		t.Error("content without a file list should yield nil index")
	}
}

func TestBuildGroupingIndex_IgnoresSystemMessage(t *testing.T) {
	// Only the user message's list may seed the map. A worked example living in
	// the system prompt (which users can reword onto its own line) must not
	// pollute the index — otherwise an out-of-range index would render as a bogus
	// path instead of "#idx".
	msgs := []any{
		map[string]any{"role": "system", "content": "e.g.\n[0] MODIFIED   bogus/from-prompt.go (+1/-1)\n"},
		map[string]any{"role": "user", "content": "[0] MODIFIED   real/file.go (+2/-1)\n"},
	}
	index := buildGroupingIndex(msgs)
	if index[0] != "real/file.go" {
		t.Errorf("index[0] = %q, want the user message's path (system example must be ignored)", index[0])
	}
}

func TestParseGroupingGroups(t *testing.T) {
	t.Run("plain index JSON", func(t *testing.T) {
		groups, ok := parseGroupingGroups(`[{"label":"auth","files":[0,1]},{"label":"docs","files":[2]}]`)
		if !ok {
			t.Fatal("expected ok")
		}
		if len(groups) != 2 || groups[0].Label != "auth" || len(groups[0].Files) != 2 || groups[0].Files[1] != 1 {
			t.Errorf("unexpected parse: %+v", groups)
		}
	})
	t.Run("markdown fenced", func(t *testing.T) {
		groups, ok := parseGroupingGroups("```json\n" + `[{"label":"all","files":[0,1]}]` + "\n```")
		if !ok || len(groups) != 1 || len(groups[0].Files) != 2 {
			t.Errorf("fenced parse failed: ok=%v groups=%+v", ok, groups)
		}
	})
	t.Run("legacy path-string response is not index-shaped", func(t *testing.T) {
		// Sessions recorded before the index switch had "files" as path strings.
		if _, ok := parseGroupingGroups(`[{"label":"auth","files":["a.go","b.go"]}]`); ok {
			t.Error("path-string files should report ok=false so the viewer falls back to raw text")
		}
	})
	t.Run("garbage", func(t *testing.T) {
		if _, ok := parseGroupingGroups("not json at all"); ok {
			t.Error("non-JSON should report ok=false")
		}
	})
	t.Run("truncated response is not index-shaped", func(t *testing.T) {
		// One-shot Unmarshal of a cut-off array fails, so the viewer falls back to
		// the raw text — the same call the backend recorded.
		if _, ok := parseGroupingGroups(`[{"label":"g1","files":[0,1]},{"label":"g2","fil`); ok {
			t.Error("a truncated response should report ok=false")
		}
	})
}

func TestGroupingView(t *testing.T) {
	req := []any{map[string]any{"role": "user", "content": "" +
		"[0] MODIFIED   a.go (+1/-1)\n" +
		"[1] MODIFIED   b.go (+2/-0)\n"}}

	t.Run("resolves indices to paths, flags out-of-range", func(t *testing.T) {
		card := &TaskCard{
			RequestMessages: req,
			ResponseContent: `[{"label":"g","files":[0,1,9]}]`,
		}
		views := groupingView(card)
		if len(views) != 1 || len(views[0].Files) != 3 {
			t.Fatalf("unexpected views: %+v", views)
		}
		if !views[0].Files[0].Resolved || views[0].Files[0].Path != "a.go" {
			t.Errorf("file 0 = %+v, want resolved a.go", views[0].Files[0])
		}
		if views[0].Files[2].Resolved {
			t.Errorf("index 9 should be unresolved, got %+v", views[0].Files[2])
		}
	})
	t.Run("nil when request list missing", func(t *testing.T) {
		card := &TaskCard{ResponseContent: `[{"label":"g","files":[0]}]`}
		if groupingView(card) != nil {
			t.Error("missing request list should yield nil (fall back to raw)")
		}
	})
	t.Run("nil when response not index-shaped", func(t *testing.T) {
		card := &TaskCard{RequestMessages: req, ResponseContent: `[{"label":"g","files":["a.go"]}]`}
		if groupingView(card) != nil {
			t.Error("legacy path response should yield nil (fall back to raw)")
		}
	})
	t.Run("nil card", func(t *testing.T) {
		if groupingView(nil) != nil {
			t.Error("nil card should yield nil")
		}
	})
	t.Run("nil when no referenced index resolves (format drift)", func(t *testing.T) {
		// Request list parses (index != nil) but every index the response cites is
		// out of range: the list shape drifted from what the response indexes into,
		// so a wall of "#idx" would mislead — fall back to raw instead.
		card := &TaskCard{RequestMessages: req, ResponseContent: `[{"label":"g","files":[8,9]}]`}
		if groupingView(card) != nil {
			t.Error("all-unresolved indices should yield nil (fall back to raw)")
		}
	})
}

func TestDiscoverRepos_Empty(t *testing.T) {
	root := t.TempDir()
	repos, err := DiscoverRepos(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 0 {
		t.Errorf("expected 0 repos, got %d", len(repos))
	}
}

func TestDiscoverRepos_NonExistentDir(t *testing.T) {
	repos, err := DiscoverRepos("/nonexistent/path/abc123")
	if err != nil {
		t.Fatal(err)
	}
	if repos != nil {
		t.Errorf("expected nil for non-existent dir, got %v", repos)
	}
}

func TestDiscoverRepos_SkipsFiles(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "stray.txt"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	repos, err := DiscoverRepos(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 0 {
		t.Errorf("expected 0 repos, got %d", len(repos))
	}
}

func TestDiscoverRepos_FindsRepos(t *testing.T) {
	root := t.TempDir()

	repoA := filepath.Join(root, "repo-a")
	repoB := filepath.Join(root, "repo-b")
	if err := os.MkdirAll(repoA, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(repoB, 0755); err != nil {
		t.Fatal(err)
	}

	writeJSONL(t, filepath.Join(repoA, "session1.jsonl"),
		`{"type":"session_start","timestamp":"2025-01-01T10:00:00Z"}`)
	writeJSONL(t, filepath.Join(repoA, "session2.jsonl"),
		`{"type":"session_start","timestamp":"2025-01-02T10:00:00Z"}`)
	writeJSONL(t, filepath.Join(repoB, "session3.jsonl"),
		`{"type":"session_start","timestamp":"2025-01-03T10:00:00Z"}`)

	// Ensure repo-b's file has a strictly later mtime so sort-by-ModTime is deterministic.
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(repoB, "session3.jsonl"), future, future); err != nil {
		t.Fatal(err)
	}

	repos, err := DiscoverRepos(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 2 {
		t.Fatalf("expected 2 repos, got %d", len(repos))
	}
	if repos[0].EncodedPath != "repo-b" {
		t.Errorf("expected most recent repo first, got %q", repos[0].EncodedPath)
	}
	if repos[1].SessionCount != 2 {
		t.Errorf("repo-a session count = %d, want 2", repos[1].SessionCount)
	}
}

func TestDiscoverRepos_SkipsDirsWithNoJSONL(t *testing.T) {
	root := t.TempDir()
	emptyRepo := filepath.Join(root, "empty-repo")
	if err := os.MkdirAll(emptyRepo, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(emptyRepo, "readme.txt"), []byte("hi"), 0644); err != nil {
		t.Fatal(err)
	}

	repos, err := DiscoverRepos(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 0 {
		t.Errorf("expected 0 repos for dir with no .jsonl, got %d", len(repos))
	}
}

func TestJointRepositoryDisplayAndHistory(t *testing.T) {
	root := t.TempDir()
	const encoded = "root-.opencodereview-joint-crm-canal-server+crm-mall-server+crm-mdm-web-63d015a52a59-956101c552b0d960"
	const older = "root-.opencodereview-joint-web+api-63d015a52a59"
	const compact = "root-.opencodereview-joint-3-projects-63d015a52a59-1b1308b9664c726d"
	header := `{"type":"session_start","sessionId":"abc","cwd":"/joint/tmp","joint_projects":["crm-canal-server","crm-mall-server","crm-mdm-web"]}`
	for dir, data := range map[string]string{encoded: header, older: `{"type":"session_start","cwd":"/joint/old"}`, compact: header, "opt-dims-code-crm-mall-server": `{"type":"session_start"}`} {
		if err := os.Mkdir(filepath.Join(root, dir), 0700); err != nil {
			t.Fatal(err)
		}
		writeJSONL(t, filepath.Join(root, dir, "abc.jsonl"), data, `{"type":"session_end"}`)
	}
	repos, err := DiscoverRepos(root)
	if err != nil || len(repos) != 4 {
		t.Fatal(repos, err)
	}
	for _, repo := range repos {
		switch repo.EncodedPath {
		case encoded, compact:
			if !strings.HasPrefix(repo.JointLabel, jointProjectLabel(3)) || repo.ProjectNames != "crm-canal-server · crm-mall-server · crm-mdm-web" {
				t.Fatal(repo)
			}
		case older:
			if repo.ProjectNames != "web · api" || !strings.HasSuffix(repo.JointLabel, "#63d015a5") {
				t.Fatal(repo)
			}
		default:
			if repo.JointLabel != "" || repo.ProjectNames != "" {
				t.Fatal("single project relabeled", repo)
			}
		}
	}
	if label, names := jointRepoDisplay(compact, nil); !strings.HasPrefix(label, jointProjectLabel(3)) || names != "" {
		t.Fatal(label, names)
	}
	rr := httptest.NewRecorder()
	handleRepos(rr, httptest.NewRequest("GET", "/", nil), root)
	body := rr.Body.String()
	if rr.Code != 200 || !strings.Contains(body, "#956101c5") || !strings.Contains(body, "#1b1308b9") || !strings.Contains(body, "crm-canal-server · crm-mall-server · crm-mdm-web") {
		t.Fatal("missing joint project label or unique task suffix")
	}
	for _, want := range []string{`href="/r/` + older + `"`, `data-delete-repository="/r/` + older + `/delete"`, `data-repository-name="` + older + `"`} {
		if !strings.Contains(strings.ReplaceAll(body, "&#43;", "+"), want) {
			t.Errorf("lost encoded path for %s", want)
		}
	}
	rr = httptest.NewRecorder()
	handleSessions(rr, httptest.NewRequest("GET", "/r/"+encoded, nil), root, encoded)
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), "#956101c5") {
		t.Fatal("session list did not reuse joint label")
	}
}

func TestListSessions(t *testing.T) {
	root := t.TempDir()
	repoDir := filepath.Join(root, "myrepo")
	if err := os.MkdirAll(repoDir, 0755); err != nil {
		t.Fatal(err)
	}

	writeJSONL(t, filepath.Join(repoDir, "aaa.jsonl"),
		`{"type":"session_start","timestamp":"2025-03-01T09:00:00Z","cwd":"/home/user/proj","gitBranch":"main","model":"gpt-4","reviewMode":"workspace"}`,
		`{"type":"session_end","duration_seconds":120.5,"files_reviewed":["a.go","b.go"],"llm_failures":1}`)

	writeJSONL(t, filepath.Join(repoDir, "bbb.jsonl"),
		`{"type":"session_start","timestamp":"2025-03-02T10:00:00Z","cwd":"/home/user/proj","gitBranch":"feat","model":"claude","reviewMode":"commit","diffCommit":"abc123"}`,
		`{"type":"session_end","duration_seconds":60.0,"files_reviewed":["c.go"],"llm_failures":0}`)

	// Non-jsonl file should be skipped
	if err := os.WriteFile(filepath.Join(repoDir, "notes.txt"), []byte("ignored"), 0644); err != nil {
		t.Fatal(err)
	}

	sessions, err := ListSessions(root, "myrepo")
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 2 {
		t.Fatalf("expected 2 sessions, got %d", len(sessions))
	}

	// Should be sorted newest first
	if sessions[0].SessionID != "bbb" {
		t.Errorf("expected newest session first, got %q", sessions[0].SessionID)
	}
	if sessions[0].Model != "claude" {
		t.Errorf("Model = %q", sessions[0].Model)
	}
	if sessions[0].ReviewMode != "commit" {
		t.Errorf("ReviewMode = %q", sessions[0].ReviewMode)
	}
	if sessions[0].DiffCommit != "abc123" {
		t.Errorf("DiffCommit = %q", sessions[0].DiffCommit)
	}
	if sessions[0].DurationSec != 60.0 {
		t.Errorf("DurationSec = %f", sessions[0].DurationSec)
	}
	if sessions[0].FileCount != 1 {
		t.Errorf("FileCount = %d", sessions[0].FileCount)
	}

	if sessions[1].SessionID != "aaa" {
		t.Errorf("second session = %q", sessions[1].SessionID)
	}
	if sessions[1].LLMFailures != 1 {
		t.Errorf("LLMFailures = %d", sessions[1].LLMFailures)
	}
}

func TestProgressPercentUsesManifestCoverage(t *testing.T) {
	summary := SessionSummary{
		RunManifest:    &session.RunManifest{},
		SelectedCount:  4,
		CompletedCount: 1,
		ReusedCount:    1,
		FailedCount:    1,
		WaivedCount:    1,
		FilesReadCount: 1,
	}
	if got := summary.ProgressPercent(); got != 100 {
		t.Fatalf("manifest progress = %d, want 100", got)
	}

	// A manifest with an incomplete coverage partition must still be bounded by
	// the selected denominator rather than reporting more than 100 percent.
	summary.CompletedCount = 1
	summary.ReusedCount = 0
	summary.FailedCount = 0
	summary.WaivedCount = 0
	if got := summary.ProgressPercent(); got != 25 {
		t.Fatalf("partial manifest progress = %d, want 25", got)
	}
}

func TestProgressPercentLegacyFallbacks(t *testing.T) {
	tests := []struct {
		name    string
		summary SessionSummary
		want    int
	}{
		{
			name: "checkpoint records",
			summary: SessionSummary{
				FileCount:      4,
				FilesReviewed:  []string{"a.go", "b.go", "c.go", "d.go"},
				FilesReadCount: 2,
			},
			want: 50,
		},
		{
			name: "files reviewed when checkpoints are absent",
			summary: SessionSummary{
				FileCount:     2,
				FilesReviewed: []string{"a.go", "b.go"},
			},
			want: 100,
		},
		{
			name: "active session uses observed files when denominator is absent",
			summary: SessionSummary{
				FileCount:      2,
				FilesReadCount: 2,
			},
			want: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.summary.ProgressPercent(); got != tt.want {
				t.Fatalf("progress = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestPeekSession(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.jsonl")
	writeJSONL(t, path,
		`{"type":"session_start","timestamp":"2025-06-15T14:30:00Z","cwd":"/repo","gitBranch":"dev","model":"gpt-4o","reviewMode":"range","diffFrom":"a1b2","diffTo":"c3d4"}`,
		`{"type":"llm_request","filePath":"main.go","taskType":"main_task","request_no":1}`,
		`{"type":"llm_response","filePath":"main.go","taskType":"main_task","content":"looks good"}`,
		`{"type":"session_end","duration_seconds":45.2,"files_reviewed":["main.go","util.go"],"llm_failures":2}`)

	s, err := peekSession(path)
	if err != nil {
		t.Fatal(err)
	}

	expected := time.Date(2025, 6, 15, 14, 30, 0, 0, time.UTC)
	if !s.Timestamp.Equal(expected) {
		t.Errorf("Timestamp = %v, want %v", s.Timestamp, expected)
	}
	if s.CWD != "/repo" {
		t.Errorf("CWD = %q", s.CWD)
	}
	if s.GitBranch != "dev" {
		t.Errorf("GitBranch = %q", s.GitBranch)
	}
	if s.Model != "gpt-4o" {
		t.Errorf("Model = %q", s.Model)
	}
	if s.ReviewMode != "range" {
		t.Errorf("ReviewMode = %q", s.ReviewMode)
	}
	if s.DiffFrom != "a1b2" {
		t.Errorf("DiffFrom = %q", s.DiffFrom)
	}
	if s.DiffTo != "c3d4" {
		t.Errorf("DiffTo = %q", s.DiffTo)
	}
	if s.DurationSec != 45.2 {
		t.Errorf("DurationSec = %f", s.DurationSec)
	}
	if len(s.FilesReviewed) != 2 {
		t.Errorf("FilesReviewed = %v", s.FilesReviewed)
	}
	if s.LLMFailures != 2 {
		t.Errorf("LLMFailures = %d", s.LLMFailures)
	}
	if s.FileCount != 2 {
		t.Errorf("FileCount = %d", s.FileCount)
	}
}

func TestPeekSessionProgressUsesTerminalCoverage(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "manifest-progress.jsonl")
	writeJSONL(t, path,
		`{"type":"session_start","timestamp":"2025-01-01T00:00:00Z"}`,
		`{"type":"review_item_done","filePath":"a.go","comments":[]}`,
		`{"type":"session_end","files_reviewed":["a.go"],"run_manifest":{"schema_version":"ocr.run-manifest/v1","run_id":"run-1","operation":"review","terminal_state":"partial","repository":{},"input":{"mode":"workspace"},"execution":{},"coverage":{"selected":[{"item_id":"a","path":"a.go"},{"item_id":"b","path":"b.go"},{"item_id":"c","path":"c.go"},{"item_id":"d","path":"d.go"}],"completed":[{"item_id":"a","path":"a.go"}],"reused":[],"failed":[{"item_id":"b","path":"b.go","classification":"provider"}],"waived":[{"item_id":"c","path":"c.go"},{"item_id":"d","path":"d.go"}]},"elapsed_ms":1}}`)

	summary, err := peekSession(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := summary.ProgressPercent(); got != 100 {
		t.Fatalf("manifest progress = %d, want 100", got)
	}
	if summary.FilesReadCount != 1 {
		t.Fatalf("FilesReadCount = %d, want 1", summary.FilesReadCount)
	}
}

func TestPeekSessionProgressUsesObservedFilesWithoutDenominator(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "active.jsonl")
	writeJSONL(t, path,
		`{"type":"session_start","timestamp":"2025-01-01T00:00:00Z"}`,
		`{"type":"review_item_done","filePath":"a.go","comments":[]}`)

	summary, err := peekSession(path)
	if err != nil {
		t.Fatal(err)
	}
	if summary.FileCount != 1 {
		t.Fatalf("active file count = %d, want 1", summary.FileCount)
	}
	if got := summary.ProgressPercent(); got != 100 {
		t.Fatalf("active progress = %d, want 100 from observed file", got)
	}
}

func TestPeekSessionProgressUsesRequestedFilesAsActiveDenominator(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "active-requests.jsonl")
	writeJSONL(t, path,
		`{"type":"session_start","timestamp":"2025-01-01T00:00:00Z"}`,
		`{"type":"llm_request","filePath":"a.go","taskType":"main_task"}`,
		`{"type":"llm_request","filePath":"b.go","taskType":"main_task"}`,
		`{"type":"review_item_done","filePath":"a.go","comments":[{"content":"finding"}]}`)

	summary, err := peekSession(path)
	if err != nil {
		t.Fatal(err)
	}
	if summary.FileCount != 2 || summary.ProgressPercent() != 75 {
		t.Fatalf("active request progress = %d%% with %d files, want 75%% with 2 files", summary.ProgressPercent(), summary.FileCount)
	}
}

func TestPeekSessionProgressKeepsLegacyRequestActiveUntilCheckpoint(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "active-legacy-request.jsonl")
	writeJSONL(t, path,
		`{"type":"session_start","timestamp":"2025-01-01T00:00:00Z"}`,
		`{"type":"llm_request","filePath":"a.js,b.js","taskType":"main_task"}`,
		`{"type":"llm_response","filePath":"a.js,b.js","taskType":"main_task","content":"tool call"}`,
		`{"type":"review_item_done","filePath":"a.js","comments":[{"content":"finding"}]}`)

	summary, err := peekSession(path)
	if err != nil {
		t.Fatal(err)
	}
	if summary.FileCount != 2 || summary.CompletedCount != 1 || summary.ActiveCount != 1 || summary.ProgressPercent() != 75 {
		t.Fatalf("legacy active progress = %d%% with %d total, %d completed, %d processing; want 75%%, 2, 1, 1", summary.ProgressPercent(), summary.FileCount, summary.CompletedCount, summary.ActiveCount)
	}
}

func TestPeekSessionProgressUsesPersistedActiveDenominator(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "active-progress.jsonl")
	writeJSONL(t, path,
		`{"type":"session_start","timestamp":"2025-01-01T00:00:00Z"}`,
		`{"type":"review_progress","selected_count":4}`,
		`{"type":"review_item_done","filePath":"a.go","comments":[]}`)

	summary, err := peekSession(path)
	if err != nil {
		t.Fatal(err)
	}
	if summary.FileCount != 4 || summary.SelectedCount != 4 {
		t.Fatalf("active denominator = file count %d, selected count %d; want 4/4", summary.FileCount, summary.SelectedCount)
	}
	if summary.CompletedCount != 1 || summary.FilesReadCount != 1 {
		t.Fatalf("active counts = completed %d, read %d; want 1/1", summary.CompletedCount, summary.FilesReadCount)
	}
	if got := summary.ProgressPercent(); got != 25 {
		t.Fatalf("active progress = %d, want 25", got)
	}
}

func TestPeekSessionProgressCountsStartedGroupItems(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "active-group.jsonl")
	writeJSONL(t, path,
		`{"type":"session_start","timestamp":"2025-01-01T00:00:00Z"}`,
		`{"type":"review_progress","selected_count":4,"selected_paths":["a.js","b.js","c.js","d.js"]}`,
		`{"type":"review_item_started","file_paths":["a.js","b.js","c.js","d.js"]}`,
		`{"type":"review_item_done","filePath":"a.js","comments":[{"content":"finding"}]}`)

	summary, err := peekSession(path)
	if err != nil {
		t.Fatal(err)
	}
	if summary.ActiveCount != 3 || summary.CompletedCount != 1 || summary.ProgressPercent() != 62 {
		t.Fatalf("active progress = %d%%, completed %d, processing %d; want 62%%, 1, 3", summary.ProgressPercent(), summary.CompletedCount, summary.ActiveCount)
	}
}

func TestPeekSessionProgressKeepsFrozenDenominator(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "active-progress-frozen.jsonl")
	writeJSONL(t, path,
		`{"type":"session_start","timestamp":"2025-01-01T00:00:00Z"}`,
		`{"type":"review_progress","selected_count":4}`,
		`{"type":"review_progress","selected_count":8}`,
		`{"type":"review_item_done","filePath":"a.go","comments":[]}`)

	summary, err := peekSession(path)
	if err != nil {
		t.Fatal(err)
	}
	if summary.FileCount != 4 || summary.SelectedCount != 4 || summary.ProgressPercent() != 25 {
		t.Fatalf("progress denominator changed: file count %d, selected count %d, percent %d", summary.FileCount, summary.SelectedCount, summary.ProgressPercent())
	}
}

func TestPeekSessionIgnoresReviewTypeTextInOtherRecords(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "text.jsonl")
	writeJSONL(t, path,
		`{"type":"session_start","timestamp":"2025-01-01T00:00:00Z"}`,
		`{"type":"llm_response","filePath":"fake.go","content":"the literal review_item_done text is not a checkpoint"}`,
		`{"type":"session_end","files_reviewed":["real.go"]}`)

	summary, err := peekSession(path)
	if err != nil {
		t.Fatal(err)
	}
	if summary.FilesReadCount != 0 {
		t.Fatalf("FilesReadCount = %d, want 0", summary.FilesReadCount)
	}
	if got := summary.ProgressPercent(); got != 100 {
		t.Fatalf("legacy progress = %d, want 100", got)
	}
}

func TestPeekSession_MissingFile(t *testing.T) {
	_, err := peekSession("/nonexistent/path/session.jsonl")
	if err == nil {
		t.Error("expected error for missing file")
	}
}

func TestPeekSession_NoSessionEnd(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "partial.jsonl")
	writeJSONL(t, path,
		`{"type":"session_start","timestamp":"2025-01-01T00:00:00Z","cwd":"/x","model":"m"}`)

	s, err := peekSession(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.CWD != "/x" {
		t.Errorf("CWD = %q", s.CWD)
	}
	if s.DurationSec != 0 {
		t.Errorf("DurationSec should be 0 without session_end, got %f", s.DurationSec)
	}
	if s.FileCount != 0 {
		t.Errorf("FileCount should be 0 without session_end, got %d", s.FileCount)
	}
	if !s.Aborted || s.Legacy {
		t.Fatalf("unfinished session flags = aborted:%v legacy:%v", s.Aborted, s.Legacy)
	}
}

func TestPeekAndLoadSessionLiveness(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	repoDir := t.TempDir()

	t.Run("running", func(t *testing.T) {
		sh := session.New(repoDir, "main", "test-model", session.SessionOptions{AnalysisEnabled: true})
		// Release the live writer when this subtest returns, before the parent
		// TempDir cleanup. Finalize would write session_end and clear Running.
		// Windows cannot delete a session file that still has an open handle.
		t.Cleanup(func() { session.CloseWithoutFinalize(sh) })
		path := sessionFilePath(t, repoDir, sh.SessionID)
		s, err := peekSession(path)
		if err != nil {
			t.Fatalf("peekSession: %v", err)
		}
		if s.Aborted || !s.Running {
			t.Fatalf("live peek flags = aborted:%v running:%v", s.Aborted, s.Running)
		}
		if s.Model != "test-model" {
			t.Fatalf("live peek model = %q", s.Model)
		}
		root, encoded := splitSessionPath(path)
		vs, err := LoadSession(root, encoded, sh.SessionID)
		if err != nil {
			t.Fatalf("LoadSession: %v", err)
		}
		if vs.Summary.Aborted || !vs.Summary.Running {
			t.Fatalf("live load flags = aborted:%v running:%v", vs.Summary.Aborted, vs.Summary.Running)
		}
		if !s.AnalysisEnabled || !vs.Summary.AnalysisEnabled {
			t.Fatal("analysis metadata missing before first checkpoint")
		}
		sh.RecordReviewProgress(2, "a.go", "b.go")
		sh.RecordReviewItemsStarted("a.go", "b.go")
		rr := httptest.NewRecorder()
		handleSessionProgress(rr, httptest.NewRequest("GET", "/", nil), root, encoded, sh.SessionID)
		if !strings.Contains(rr.Body.String(), `"active":true`) || !strings.Contains(rr.Body.String(), `"percent":50`) {
			t.Fatalf("live progress: %s", rr.Body.String())
		}
		runtime.KeepAlive(sh)
	})

	t.Run("aborted", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "partial.jsonl")
		writeJSONL(t, path, `{"type":"session_start","timestamp":"2025-01-01T00:00:00Z","cwd":"/x","model":"m"}`)
		s, err := peekSession(path)
		if err != nil {
			t.Fatalf("peekSession: %v", err)
		}
		if !s.Aborted || s.Running {
			t.Fatalf("interrupted peek flags = aborted:%v running:%v", s.Aborted, s.Running)
		}
		root, encoded := splitSessionPath(path)
		vs, err := LoadSession(root, encoded, "partial")
		if err != nil {
			t.Fatalf("LoadSession: %v", err)
		}
		if !vs.Summary.Aborted || vs.Summary.Running {
			t.Fatalf("interrupted load flags = aborted:%v running:%v", vs.Summary.Aborted, vs.Summary.Running)
		}
	})

	t.Run("completed", func(t *testing.T) {
		sh := session.New(repoDir, "main", "test-model", session.SessionOptions{})
		if err := sh.Finalize(); err != nil {
			t.Fatalf("Finalize: %v", err)
		}
		path := sessionFilePath(t, repoDir, sh.SessionID)
		s, err := peekSession(path)
		if err != nil {
			t.Fatalf("peekSession: %v", err)
		}
		if s.Aborted || s.Running {
			t.Fatalf("completed peek flags = aborted:%v running:%v", s.Aborted, s.Running)
		}
	})
}

func sessionFilePath(t *testing.T, repoDir, sessionID string) string {
	t.Helper()
	summary, err := session.LoadSummary(repoDir, sessionID)
	if err != nil {
		t.Fatalf("LoadSummary: %v", err)
	}
	return summary.FilePath
}

func splitSessionPath(path string) (root, encoded string) {
	dir := filepath.Dir(path)
	return filepath.Dir(dir), filepath.Base(dir)
}

func TestPeekSessionUsesV1ManifestCoverage(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "manifest.jsonl")
	writeJSONL(t, path,
		`{"type":"session_start","timestamp":"2025-01-01T00:00:00Z","cwd":"/x","model":"m"}`,
		`{"type":"session_end","duration_seconds":2,"files_reviewed":["legacy.go"],"run_manifest":{"schema_version":"ocr.run-manifest/v1","run_id":"run-1","operation":"review","terminal_state":"partial","repository":{},"input":{"mode":"workspace"},"execution":{},"coverage":{"selected":[{"item_id":"a","path":"a.go"},{"item_id":"b","path":"b.go"}],"completed":[{"item_id":"a","path":"a.go"}],"reused":[],"failed":[{"item_id":"b","path":"b.go","classification":"provider"}],"waived":[]},"elapsed_ms":2000}}`)

	s, err := peekSession(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.Aborted || s.Legacy || s.RunManifest == nil {
		t.Fatalf("manifest flags = aborted:%v legacy:%v manifest:%v", s.Aborted, s.Legacy, s.RunManifest)
	}
	if s.TerminalState != "partial" || s.FileCount != 2 || s.SelectedCount != 2 || s.CompletedCount != 1 || s.FailedCount != 1 {
		t.Fatalf("manifest summary = %+v", s)
	}
}

func TestPeekSessionUnknownManifestIsLegacy(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "future.jsonl")
	writeJSONL(t, path,
		`{"type":"session_start","timestamp":"2025-01-01T00:00:00Z"}`,
		`{"type":"session_end","files_reviewed":["a.go"],"run_manifest":{"schema_version":"ocr.run-manifest/v2","terminal_state":"complete"}}`)
	s, err := peekSession(path)
	if err != nil {
		t.Fatal(err)
	}
	if !s.Legacy || s.RunManifest != nil || s.FileCount != 1 {
		t.Fatalf("future schema summary = %+v", s)
	}
}
