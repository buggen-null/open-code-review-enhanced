// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package viewer

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/alibaba/open-code-review/internal/session"
)

func TestCancelPreventsLateWorkerUpdate(t *testing.T) {
	q := &reviewQueue{
		path:   filepath.Join(t.TempDir(), "submissions.json"),
		limit:  defaultReviewLimit,
		active: make(map[string]activeReview),
		items:  []ReviewSubmission{{ID: "task-1", Status: "running"}},
	}
	_, cancel := context.WithCancel(context.Background())
	q.active["task-1"] = activeReview{cancel: cancel}

	if !q.cancel("task-1") {
		t.Fatal("cancel() = false, want true")
	}
	q.update("task-1", "success", "session-1", "")

	if got := q.items[0].Status; got != "cancelled" {
		t.Fatalf("status after late update = %q, want cancelled", got)
	}
	if _, ok := q.active["task-1"]; !ok {
		t.Fatal("cancelled worker should remain active until its goroutine exits")
	}
}

func TestTerminalTaskRejectsLateWorkerUpdate(t *testing.T) {
	q := &reviewQueue{
		path:   filepath.Join(t.TempDir(), "submissions.json"),
		limit:  defaultReviewLimit,
		active: make(map[string]activeReview),
		items:  []ReviewSubmission{{ID: "task-1", Status: "running"}},
	}
	q.update("task-1", "failed", "session-1", "review session ended with failures")
	q.update("task-1", "success", "session-1", "")
	if got := q.items[0].Status; got != "failed" {
		t.Fatalf("status after late success = %q, want failed", got)
	}
}

func TestDefaultReviewLimitAllowsFiveConcurrentTasks(t *testing.T) {
	if defaultReviewLimit != 5 {
		t.Fatalf("defaultReviewLimit = %d, want 5", defaultReviewLimit)
	}
}

func TestConfiguredReviewTaskTimeout(t *testing.T) {
	if got := configuredReviewTaskTimeout(); got != defaultReviewTaskTimeout {
		t.Fatalf("default review task timeout = %d, want %d", got, defaultReviewTaskTimeout)
	}
	for _, tc := range []struct {
		value string
		want  int
	}{
		{value: "45", want: 45},
		{value: "0", want: 0},
		{value: "1441", want: defaultReviewTaskTimeout},
		{value: "invalid", want: defaultReviewTaskTimeout},
	} {
		t.Run(tc.value, func(t *testing.T) {
			t.Setenv("OCR_VIEWER_REVIEW_TASK_TIMEOUT", tc.value)
			if got := configuredReviewTaskTimeout(); got != tc.want {
				t.Fatalf("configuredReviewTaskTimeout() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestRemoveSessionCancelsTaskBeforeSessionIDIsKnown(t *testing.T) {
	q := &reviewQueue{
		path:   filepath.Join(t.TempDir(), "submissions.json"),
		limit:  defaultReviewLimit,
		active: make(map[string]activeReview),
		items:  []ReviewSubmission{{ID: "task-1", RepoDir: filepath.Join("/tmp", "crm"), Status: "running"}},
	}
	ctx, cancel := context.WithCancel(context.Background())
	q.active["task-1"] = activeReview{cancel: cancel, projects: q.items[0].projects()}
	q.removeSession("crm", "")
	select {
	case <-ctx.Done():
	default:
		t.Fatal("session deletion did not cancel the active task")
	}
	if len(q.items) != 0 {
		t.Fatalf("items after session deletion = %d, want 0", len(q.items))
	}
	q.items = append(q.items, ReviewSubmission{ID: "next", Status: "queued", RepoDir: filepath.Join("/tmp", "crm")})
	if q.nextQueuedLocked() != -1 {
		t.Fatal("deleted session released a worker's checkout before cleanup")
	}
}

func TestWaitForReviewSessionRequiresSessionEnd(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	repoDir := filepath.Join(t.TempDir(), "repo")
	path, err := session.SessionFilePath(repoDir, "session-1")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	start := fmt.Sprintf(`{"type":"session_start","sessionId":"session-1","cwd":%q}`+"\n", repoDir)
	if err := os.WriteFile(path, []byte(start), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if ended, _ := waitForReviewSession(ctx, repoDir, "session-1"); ended {
		t.Fatal("unfinished session was reported as terminal")
	}
	if err := os.WriteFile(path, []byte(start+`{"type":"session_end","files_reviewed":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if ended, success := waitForReviewSession(context.Background(), repoDir, "session-1"); !ended || !success {
		t.Fatalf("completed session = ended:%v success:%v, want true,true", ended, success)
	}
	partial := fmt.Sprintf(`{"type":"session_start","sessionId":"session-1","cwd":%q}`+"\n", repoDir)
	partial += fmt.Sprintf(`{"type":"session_end","run_manifest":{"schema_version":%q,"terminal_state":"partial"}}`, session.ManifestSchemaVersion)
	if err := os.WriteFile(path, []byte(partial), 0o600); err != nil {
		t.Fatal(err)
	}
	if ended, success := waitForReviewSession(context.Background(), repoDir, "session-1"); !ended || !success {
		t.Fatalf("partial session = ended:%v success:%v, want true,true", ended, success)
	}
}

func TestFindReviewSessionIgnoresSessionsStartedBeforeTask(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	repoDir := filepath.Join(t.TempDir(), "repo")
	oldStart := time.Date(2026, 10, 10, 9, 0, 0, 0, time.UTC)
	taskStart := oldStart.Add(time.Minute)
	for _, tc := range []struct {
		id    string
		start time.Time
	}{
		{id: "old-session", start: oldStart},
		{id: "new-session", start: taskStart.Add(time.Second)},
	} {
		path, err := session.SessionFilePath(repoDir, tc.id)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		line := fmt.Sprintf(`{"type":"session_start","sessionId":%q,"cwd":%q,"timestamp":%q}`+"\n", tc.id, repoDir, tc.start.Format(time.RFC3339Nano))
		if err := os.WriteFile(path, []byte(line), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if got := findReviewSession(repoDir, taskStart); got != "new-session" {
		t.Fatalf("findReviewSession() = %q, want new-session", got)
	}
}

// Recovery must still close the interrupted session after upstream changes to
// session loading, without finalizing another repository's review.
func TestFinalizeInterruptedReviewPreservesOtherRepositories(t *testing.T) {
	root := t.TempDir()
	repoDir := filepath.Join(t.TempDir(), "project")
	id := "12345678-1234-1234-1234-123456789abc"
	otherID := "87654321-1234-1234-1234-123456789abc"
	for _, repo := range []string{"project", "other"} {
		if err := os.Mkdir(filepath.Join(root, repo), 0700); err != nil {
			t.Fatal(err)
		}
	}
	target := filepath.Join(root, "project", id+".jsonl")
	other := filepath.Join(root, "other", otherID+".jsonl")
	writeJSONL(t, target, fmt.Sprintf(`{"type":"session_start","cwd":%q}`, repoDir))
	writeJSONL(t, other, `{"type":"session_start","cwd":"other-repository"}`)
	writeJSONL(t, filepath.Join(root, "project", "broken.jsonl"), `not-json`)
	writeJSONL(t, filepath.Join(root, "project", "ignored.txt"), `ignored`)
	writeJSONL(t, filepath.Join(root, "ignored.txt"), `ignored`)
	if err := os.Mkdir(filepath.Join(root, "project", "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	finalizeOrphanedSessionForRepo(root, repoDir, "")
	recovered, err := LoadSession(root, "project", id)
	if err != nil {
		t.Fatal(err)
	}
	if recovered.Summary.Aborted || recovered.Summary.LLMFailures != 1 {
		t.Fatalf("interrupted review was not finalized as a failure: %+v", recovered.Summary)
	}
	untouched, err := LoadSession(root, "other", otherID)
	if err != nil || !untouched.Summary.Aborted {
		t.Fatalf("other repository changed: %v", err)
	}
	finalizeOrphanedSessionForRepo(root, "other-repository", otherID)
	finished, err := LoadSession(root, "other", otherID)
	if err != nil || finished.Summary.Aborted {
		t.Fatalf("explicit session recovery failed: %v", err)
	}
	finalizeOrphanedSession(root, "../outside")
	finalizeOrphanedSession(root, "")
	finalizeOrphanedSession(filepath.Join(root, "missing"), id)
	finalizeOrphanedSessionForRepo(filepath.Join(root, "missing"), repoDir, "")
}
