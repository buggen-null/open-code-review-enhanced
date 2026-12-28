// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package viewer

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/alibaba/open-code-review/internal/ocrhome"
	reviewSession "github.com/alibaba/open-code-review/internal/session"
)

const defaultReviewLimit = 5
const defaultReviewTimeout = 24 * time.Hour

// A zero CLI timeout lets large files finish; the queue's overall review
// deadline still bounds a task through configuredReviewTimeout.
const defaultReviewTaskTimeout = 0

func configuredReviewLimit() int {
	value := strings.TrimSpace(os.Getenv("OCR_VIEWER_MAX_RUNNING_REVIEWS"))
	if value == "" {
		return defaultReviewLimit
	}
	var limit int
	if _, err := fmt.Sscanf(value, "%d", &limit); err != nil || limit < 1 || limit > 32 {
		return defaultReviewLimit
	}
	return limit
}

func configuredReviewTimeout() time.Duration {
	value := strings.TrimSpace(os.Getenv("OCR_VIEWER_REVIEW_TIMEOUT"))
	if value == "" {
		return defaultReviewTimeout
	}
	d, err := time.ParseDuration(value)
	if err != nil || d < time.Minute || d > 24*time.Hour {
		return defaultReviewTimeout
	}
	return d
}

func configuredReviewTaskTimeout() int {
	value := strings.TrimSpace(os.Getenv("OCR_VIEWER_REVIEW_TASK_TIMEOUT"))
	if value == "" {
		return defaultReviewTaskTimeout
	}
	var minutes int
	if _, err := fmt.Sscanf(value, "%d", &minutes); err != nil || minutes < 0 || minutes > 1440 {
		return defaultReviewTaskTimeout
	}
	return minutes
}

type ReviewSubmission struct {
	ID              string          `json:"id"`
	ProfileID       string          `json:"profile_id,omitempty"`
	ProfileLabel    string          `json:"profile_label,omitempty"`
	Projects        []reviewProject `json:"projects,omitempty"`
	GitURL          string          `json:"git_url"`
	RepoDir         string          `json:"repo_dir"`
	TargetBranch    string          `json:"target_branch"`
	BaseBranch      string          `json:"base_branch"`
	SubmittedAt     time.Time       `json:"submitted_at"`
	SubmittedBy     string          `json:"submitted_by"`
	ResumeSessionID string          `json:"resume_session_id,omitempty"`
	DefaultPrompt   bool            `json:"default_prompt"`
	ExtraPrompt     string          `json:"extra_prompt,omitempty"`
	Status          string          `json:"status"`
	ChainStatus     *chainStatus    `json:"chain_status,omitempty"`
	QueuePosition   int             `json:"queue_position,omitempty"`
	StartedAt       time.Time       `json:"started_at,omitempty"`
	FinishedAt      time.Time       `json:"finished_at,omitempty"`
	SessionID       string          `json:"session_id,omitempty"`
	Error           string          `json:"error,omitempty"`
}

// A worker keeps its checkouts reserved even if its task row is deleted.
type activeReview struct {
	cancel   context.CancelFunc
	projects []reviewProject
}

type reviewQueue struct {
	settings     settingsStore
	mu           sync.Mutex
	path         string
	repoRoot     string
	limit        int
	items        []ReviewSubmission
	active       map[string]activeReview
	dispatchOnce sync.Once
}

func newReviewQueue(root string, limit int) (*reviewQueue, error) {
	if limit < 1 || limit > 32 {
		return nil, fmt.Errorf("review concurrency must be between 1 and 32")
	}
	home, err := ocrhome.Dir()
	if err != nil {
		return nil, err
	}
	repoRoot := filepath.Join(home, "repos")
	q := &reviewQueue{path: filepath.Join(filepath.Dir(root), "review-submissions.json"), repoRoot: repoRoot, limit: limit, active: make(map[string]activeReview)}
	if err := q.settings.load(filepath.Dir(q.path)); err != nil {
		return nil, err
	}
	if data, err := os.ReadFile(q.path); err == nil {
		if err := json.Unmarshal(data, &q.items); err != nil {
			return nil, fmt.Errorf("load review submissions: %w", err)
		}
		for i := range q.items {
			q.items[i].restoreSessionDetails()
			// Older viewers persisted the parent directory until the clone ran.
			if q.items[i].Status == "queued" {
				if err := q.resolveProjectDirs(&q.items[i]); err != nil {
					q.items[i].Status = "failed"
					q.items[i].Error = safeTaskError(err)
					q.items[i].FinishedAt = time.Now()
				}
			}
			if q.items[i].Status == "running" || q.items[i].Status == "preparing" || q.items[i].Status == "fetching" {
				finalizeOrphanedSessionForRepo(filepath.Join(q.repoRoot, "..", "sessions"), q.items[i].RepoDir, q.items[i].SessionID)
				q.items[i].Status = "failed"
				q.items[i].Error = "viewer restarted before the task completed"
				q.items[i].FinishedAt = time.Now()
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read review submissions: %w", err)
	}
	q.reindexLocked()
	if err := q.persistLocked(); err != nil {
		return nil, err
	}
	q.dispatchOnce.Do(func() { go q.dispatch() })
	return q, nil
}

var sessionIDRE = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

func validBranchName(branch string) bool {
	branch = strings.TrimSpace(branch)
	if branch == "" || len([]rune(branch)) > 200 || strings.Contains(branch, "..") {
		return false
	}
	for _, r := range branch {
		if unicode.IsSpace(r) || r < 0x20 || r == 0x7f || strings.ContainsRune("~^:?*[\\", r) {
			return false
		}
	}
	return true
}

func validateSubmission(in ReviewSubmission) error {
	if len(in.Projects) > 0 {
		if err := validateJointProjects(in); err != nil {
			return err
		}
	} else if err := validateProjectURL(in.GitURL); err != nil {
		return err
	}
	if !validBranchName(in.TargetBranch) {
		return fmt.Errorf("审核分支 %q 格式不正确，请填写合法的 Git 分支名", in.TargetBranch) // allow-non-english: preserve enhanced Chinese user-facing text
	}
	if !validBranchName(in.BaseBranch) {
		return fmt.Errorf("对比分支 %q 格式不正确，请填写合法的 Git 分支名", in.BaseBranch) // allow-non-english: preserve enhanced Chinese user-facing text
	}
	if (in.SubmittedBy == "" && len(in.Projects) == 0) || len(in.SubmittedBy) > 120 || strings.ContainsAny(in.SubmittedBy, "\r\n") {
		return fmt.Errorf("提交人不能为空，且不能超过 120 个字符") // allow-non-english: preserve enhanced Chinese user-facing text
	}
	if in.ResumeSessionID != "" && !sessionIDRE.MatchString(in.ResumeSessionID) {
		return fmt.Errorf("恢复会话 ID 格式不正确") // allow-non-english: preserve enhanced Chinese user-facing text
	}
	return nil
}

func validGitURL(raw string) bool {
	if strings.HasPrefix(raw, "git@") {
		return strings.Contains(raw, ":") && !strings.ContainsAny(raw, "\r\n")
	}
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "ssh") && u.Host != "" && u.User == nil && !strings.ContainsAny(raw, "\r\n")
}

func (q *reviewQueue) submit(item ReviewSubmission) error {
	if err := validateSubmission(item); err != nil {
		return err
	}
	settings := q.settings.get()
	if item.ProfileID == "server" && settings.DefaultProfile != "" {
		return errSettingsMissing
	}
	cfg, err := settings.forReview(item.ProfileID)
	if err != nil {
		return err
	}
	item.ProfileID, item.ProfileLabel = "server", ""
	if len(cfg.Profiles) != 0 {
		item.ProfileID, item.ProfileLabel = cfg.DefaultProfile, cfg.Profiles[0].Label()
	} else if info := q.settings.serverModel(); info != nil {
		item.ProfileLabel = info.Model
	}
	id := make([]byte, 8)
	if _, err := rand.Read(id); err != nil {
		return err
	}
	item.ID = hex.EncodeToString(id)
	if err := q.resolveProjectDirs(&item); err != nil {
		return err
	}
	item.SubmittedAt = time.Now()
	item.Status = "queued"
	q.mu.Lock()
	defer q.mu.Unlock()
	q.items = append(q.items, item)
	q.reindexLocked()
	if err := q.persistLocked(); err != nil {
		q.items = q.items[:len(q.items)-1]
		q.reindexLocked()
		return err
	}
	q.dispatchOnce.Do(func() { go q.dispatch() })
	return nil
}

func (q *reviewQueue) snapshot() []ReviewSubmission {
	q.mu.Lock()
	defer q.mu.Unlock()
	items := append([]ReviewSubmission(nil), q.items...)
	sort.SliceStable(items, func(i, j int) bool { return items[i].SubmittedAt.After(items[j].SubmittedAt) })
	return items
}

func (q *reviewQueue) reindexLocked() {
	position := 0
	for i := range q.items {
		if q.items[i].Status != "queued" {
			q.items[i].QueuePosition = 0
			continue
		}
		position++
		q.items[i].QueuePosition = position
	}
}

func (q *reviewQueue) persistLocked() error {
	if err := os.MkdirAll(filepath.Dir(q.path), 0o700); err != nil {
		return fmt.Errorf("create task data directory: %w", err)
	}
	data, err := json.MarshalIndent(q.items, "", "  ")
	if err != nil {
		return err
	}
	tmp := q.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("write review submissions: %w", err)
	}
	if err := os.Rename(tmp, q.path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("save review submissions: %w", err)
	}
	return nil
}

func (q *reviewQueue) dispatch() {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for range ticker.C {
		q.mu.Lock()
		for len(q.active) < q.limit {
			idx := q.nextQueuedLocked()
			if idx < 0 {
				break
			}
			if len(q.items[idx].Projects) > 0 {
				// An interrupted viewer may have left a snapshot behind. Never reuse
				// or delete a directory that this worker did not create.
				if _, err := os.Lstat(q.items[idx].RepoDir); err == nil {
					q.items[idx].RepoDir += "-" + q.items[idx].ID
				}
			}
			q.items[idx].StartedAt = time.Now()
			item := q.items[idx]
			ctx, cancel := context.WithTimeout(context.Background(), configuredReviewTimeout())
			q.active[item.ID] = activeReview{cancel: cancel, projects: item.projects()}
			q.items[idx].Status = "preparing"
			q.reindexLocked()
			_ = q.persistLocked()
			go q.run(ctx, item)
		}
		q.mu.Unlock()
	}
}

func (q *reviewQueue) update(id, status, sessionID, message string) {
	q.updateWithChains(id, status, sessionID, message, nil)
}

func (q *reviewQueue) updateWithChains(id, status, sessionID, message string, chains *chainStatus) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i := range q.items {
		if q.items[i].ID != id {
			continue
		}
		// Cancellation is terminal. The worker may observe context cancellation
		// slightly after the request has marked the item cancelled, so prevent
		// late progress or success updates from resurrecting it.
		if q.items[i].Status == "cancelled" {
			return
		}
		if q.items[i].Status == "success" || q.items[i].Status == "incomplete" || q.items[i].Status == "failed" {
			return
		}
		q.items[i].Status = status
		q.items[i].ChainStatus = chains
		q.items[i].SessionID = sessionID
		if sessionID != "" {
			q.items[i].readSessionModel()
		}
		q.items[i].Error = message
		if status == "success" || status == "incomplete" || status == "failed" || status == "cancelled" {
			q.items[i].FinishedAt = time.Now()
			if cancel := q.active[id].cancel; cancel != nil {
				cancel()
			}
		}
		break
	}
	q.reindexLocked()
	_ = q.persistLocked()
}

func (q *reviewQueue) cancel(id string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i := range q.items {
		if q.items[i].ID != id {
			continue
		}
		if q.items[i].Status == "queued" {
			q.items[i].Status = "cancelled"
			q.items[i].FinishedAt = time.Now()
			q.reindexLocked()
			_ = q.persistLocked()
			return true
		}
		if cancel := q.active[id].cancel; cancel != nil && (q.items[i].Status == "preparing" || q.items[i].Status == "fetching" || q.items[i].Status == "running") {
			cancel()
			q.items[i].Status = "cancelled"
			q.items[i].FinishedAt = time.Now()
			finalizeOrphanedSessionForRepo(filepath.Join(q.repoRoot, "..", "sessions"), q.items[i].RepoDir, q.items[i].SessionID)
			q.reindexLocked()
			_ = q.persistLocked()
			return true
		}
		return false
	}
	return false
}

func (q *reviewQueue) remove(id string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i := range q.items {
		if q.items[i].ID != id || q.items[i].Status == "queued" || q.items[i].Status == "preparing" || q.items[i].Status == "fetching" || q.items[i].Status == "running" {
			continue
		}
		q.items = append(q.items[:i], q.items[i+1:]...)
		q.reindexLocked()
		_ = q.persistLocked()
		return true
	}
	return false
}

// removeSession forgets queue records that point at a session being deleted.
// A session can be removed from the repository page, so leaving its task row
// behind creates a dead "view session" link and makes the deletion appear to
// have failed.
func (q *reviewQueue) removeSession(repo, sessionID string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i := 0; i < len(q.items); i++ {
		itemRepo := filepath.Base(filepath.Clean(q.items[i].RepoDir))
		if (sessionID == "" || q.items[i].SessionID != sessionID) && itemRepo != repo {
			continue
		}
		if cancel := q.active[q.items[i].ID].cancel; cancel != nil {
			cancel()
		}
		q.items = append(q.items[:i], q.items[i+1:]...)
		i--
	}
	q.reindexLocked()
	_ = q.persistLocked()
}

func (q *reviewQueue) removeRepository(repo string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i := 0; i < len(q.items); i++ {
		if filepath.Base(filepath.Clean(q.items[i].RepoDir)) != repo {
			continue
		}
		if cancel := q.active[q.items[i].ID].cancel; cancel != nil {
			cancel()
		}
		q.items = append(q.items[:i], q.items[i+1:]...)
		i--
	}
	q.reindexLocked()
	_ = q.persistLocked()
}

func (q *reviewQueue) run(ctx context.Context, item ReviewSubmission) {
	defer func() {
		if ctx.Err() != nil {
			q.mu.Lock()
			active := false
			for _, current := range q.items {
				active = current.ID == item.ID && (current.Status == "preparing" || current.Status == "fetching" || current.Status == "running")
				if current.ID == item.ID {
					break
				}
			}
			q.mu.Unlock()
			if active {
				message := "审核任务已超时" // allow-non-english: preserve enhanced Chinese user-facing text
				if errors.Is(ctx.Err(), context.Canceled) {
					message = "审核任务被取消" // allow-non-english: preserve enhanced Chinese user-facing text
				}
				if len(item.Projects) > 0 && item.SessionID != "" {
					q.update(item.ID, "incomplete", item.SessionID, message)
				} else {
					q.update(item.ID, "failed", item.SessionID, message)
				}
				finalizeOrphanedSessionForRepo(filepath.Join(q.repoRoot, "..", "sessions"), item.RepoDir, item.SessionID)
			}
		}
		q.mu.Lock()
		delete(q.active, item.ID)
		q.mu.Unlock()
	}()
	fail := func(err error) {
		if ctx.Err() != nil {
			return
		}
		q.update(item.ID, "failed", "", safeTaskError(err))
	}
	cfg, err := q.settings.get().forReview(item.ProfileID)
	if err != nil {
		fail(err)
		return
	}
	ctx = context.WithValue(ctx, settingsKey{}, cfg)
	from, to := remoteRef(item.BaseBranch), remoteRef(item.TargetBranch)
	q.update(item.ID, "fetching", "", "")
	if len(item.Projects) > 0 {
		if err := prepareJointReview(ctx, item); err != nil {
			fail(err)
			return
		}
		defer os.RemoveAll(item.RepoDir)
		item.ExtraPrompt = jointReviewBackground(item)
	} else {
		project := item.projects()[0]
		if err := prepareProject(ctx, project, false); err != nil {
			fail(err)
			return
		}
		if err := runRemoteGit(ctx, item.GitURL, "-C", item.RepoDir, "fetch", "origin"); err != nil {
			fail(fmt.Errorf("git fetch origin failed: %w", err))
			return
		}
		for _, ref := range []string{to, from} {
			if _, err := runTaskCommandOutput(ctx, "git", "-C", item.RepoDir, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}"); err != nil {
				fail(fmt.Errorf("branch %q is unavailable after fetch: %w", ref, err))
				return
			}
		}
	}
	q.update(item.ID, "running", "", "")
	exe, err := os.Executable()
	if err != nil {
		fail(err)
		return
	}
	args := []string{"review", "--repo", item.RepoDir, "--from", from, "--to", to, "--format", "json", "--audience", "agent"}
	args = append(args, "--timeout", strconv.Itoa(configuredReviewTaskTimeout()))
	if item.DefaultPrompt {
		args = append(args, "--default-prompt")
	}
	if item.ExtraPrompt != "" {
		args = append(args, "--background", item.ExtraPrompt)
	}
	if item.ResumeSessionID != "" {
		args = append(args, "--resume", item.ResumeSessionID)
	}
	startedAt := item.StartedAt
	var discoveredSessionID string
	var sessionWatcherStarted bool
	var out []byte
	out, err, discoveredSessionID = runReviewProcess(ctx, exe, args, item.RepoDir, startedAt, item.Projects, func(id string) {
		if id == discoveredSessionID {
			return
		}
		discoveredSessionID = id
		item.SessionID = id
		// Bind the queue item as soon as the session file is created. The
		// reviewer may continue after its parent process reports an error.
		q.update(item.ID, "running", id, "")
		if !sessionWatcherStarted && len(item.Projects) == 0 {
			sessionWatcherStarted = true
			go q.watchReviewSession(ctx, item.ID, item.RepoDir, id)
		}
	})
	if err != nil {
		if discoveredSessionID != "" {
			if ended, success := waitForReviewSession(ctx, item.RepoDir, discoveredSessionID); ended {
				q.finish(item, discoveredSessionID, success, safeTaskError(err))
				return
			}
		}
		fail(fmt.Errorf("review failed: %w", err))
		return
	}
	var result struct {
		SessionID string `json:"session_id"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		if discoveredSessionID != "" {
			if ended, success := waitForReviewSession(ctx, item.RepoDir, discoveredSessionID); ended {
				q.finish(item, discoveredSessionID, success, "could not read review result session ID")
				return
			}
		}
		fail(fmt.Errorf("could not read review result session ID"))
		return
	}
	if result.SessionID == "" {
		result.SessionID = discoveredSessionID
	}
	if result.SessionID == "" {
		fail(fmt.Errorf("could not read review result session ID"))
		return
	}
	if ended, success := waitForReviewSession(ctx, item.RepoDir, result.SessionID); ended {
		q.finish(item, result.SessionID, success, "review session ended with failures")
	}
}

func (q *reviewQueue) watchReviewSession(ctx context.Context, taskID, repoDir, sessionID string) {
	ended, success := waitForReviewSession(ctx, repoDir, sessionID)
	if !ended {
		return
	}
	if success {
		q.update(taskID, "success", sessionID, reviewSessionNotice(repoDir, sessionID))
	} else {
		q.update(taskID, "failed", sessionID, reviewSessionFailureMessage(repoDir, sessionID, "review session ended with failures"))
	}
}

func reviewSessionNotice(repoDir, sessionID string) string {
	summary, err := reviewSession.LoadSummary(repoDir, sessionID)
	if err != nil || summary.RunManifest == nil || summary.RunManifest.TerminalState != "partial" || len(summary.RunManifest.Coverage.Failed) == 0 {
		return ""
	}
	failed := summary.RunManifest.Coverage.Failed[0]
	if failed.Reason == "" {
		return fmt.Sprintf("partial session: %d files failed", len(summary.RunManifest.Coverage.Failed))
	}
	return fmt.Sprintf("partial session: %d files failed; %s", len(summary.RunManifest.Coverage.Failed), failed.Reason)
}

func reviewSessionFailureMessage(repoDir, sessionID, fallback string) string {
	summary, err := reviewSession.LoadSummary(repoDir, sessionID)
	if err != nil || summary.RunManifest == nil || summary.RunManifest.RunFailure == nil {
		return fallback
	}
	failure := summary.RunManifest.RunFailure
	if failure.Reason == "" {
		return string(failure.Classification)
	}
	return fmt.Sprintf("%s: %s", failure.Classification, failure.Reason)
}

func finalizeOrphanedSession(root, sessionID string) {
	if sessionID == "" || !sessionIDRE.MatchString(sessionID) {
		return
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		path := filepath.Join(root, entry.Name(), sessionID+".jsonl")
		if _, err := os.Stat(path); err != nil {
			continue
		}
		f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return
		}
		payload, _ := json.Marshal(map[string]any{
			"type": "session_end", "timestamp": time.Now().UTC().Format(time.RFC3339Nano),
			"duration_seconds": 0, "files_reviewed": []string{}, "llm_failures": 1,
		})
		_, _ = f.Write(append(payload, '\n'))
		_ = f.Close()
		return
	}
}

// finalizeOrphanedSessionForRepo recovers the session ID when an interrupted
// reviewer never returned its JSON result to the queue.
func finalizeOrphanedSessionForRepo(root, repoDir, sessionID string) {
	if sessionID != "" {
		finalizeOrphanedSession(root, sessionID)
		return
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	var newestID string
	var newestTime time.Time
	for _, dir := range entries {
		if !dir.IsDir() {
			continue
		}
		files, err := os.ReadDir(filepath.Join(root, dir.Name()))
		if err != nil {
			continue
		}
		for _, file := range files {
			if file.IsDir() || !strings.HasSuffix(file.Name(), ".jsonl") {
				continue
			}
			path := filepath.Join(root, dir.Name(), file.Name())
			f, err := os.Open(path)
			if err != nil {
				continue
			}
			var rec map[string]any
			err = json.NewDecoder(f).Decode(&rec)
			_ = f.Close()
			if err != nil || rec["type"] != "session_start" || rec["cwd"] != repoDir {
				continue
			}
			info, err := file.Info()
			if err == nil && info.ModTime().After(newestTime) {
				newestTime = info.ModTime()
				newestID = strings.TrimSuffix(file.Name(), ".jsonl")
			}
		}
	}
	if newestID != "" {
		finalizeOrphanedSession(root, newestID)
	}
}

func remoteRef(branch string) string {
	if strings.HasPrefix(branch, "origin/") {
		return branch
	}
	return "origin/" + branch
}

func runTaskCommand(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	if name == "git" {
		cmd.Env = viewerSettings{}.gitEnv("")
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %s", name, strings.TrimSpace(string(out)))
	}
	return nil
}

func runTaskCommandOutput(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if name == "git" {
		cmd.Env = viewerSettings{}.gitEnv("")
	}
	return cmd.Output()
}

// runReviewProcess starts the reviewer and watches the session directory while
// it runs. The CLI process can return before a child reviewer has finished, so
// the queue must discover and persist the session ID independently of stdout.
func runReviewProcess(ctx context.Context, exe string, args []string, repoDir string, startedAt time.Time, projects []reviewProject, onSession func(string)) ([]byte, error, string) {
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Env = runSettings(ctx).reviewerEnv(projects)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err, ""
	}
	if err := cmd.Start(); err != nil {
		return nil, err, ""
	}
	outputCh := make(chan []byte, 1)
	waitCh := make(chan error, 1)
	go func() {
		output, readErr := io.ReadAll(stdout)
		if readErr != nil {
			outputCh <- nil
			return
		}
		outputCh <- output
	}()
	go func() { waitCh <- cmd.Wait() }()

	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	var sessionID string
	for {
		select {
		case <-ticker.C:
			if id := findReviewSession(repoDir, startedAt); id != "" {
				if id != sessionID {
					sessionID = id
					onSession(id)
				}
			}
		case waitErr := <-waitCh:
			if id := findReviewSession(repoDir, startedAt); id != "" && id != sessionID {
				sessionID = id
				onSession(id)
			}
			select {
			case output := <-outputCh:
				return output, waitErr, sessionID
			default:
				// A child reviewer can keep stdout open after the parent exits.
				// The session file is authoritative in that case; do not wait for
				// EOF before allowing the queue to observe its terminal state.
				return nil, waitErr, sessionID
			}
		}
	}
}

type reviewSessionStart struct {
	JointProjects []string `json:"joint_projects,omitempty"`
	Type          string   `json:"type"`
	SessionID     string   `json:"sessionId"`
	CWD           string   `json:"cwd"`
	Timestamp     string   `json:"timestamp"`
	Model         string   `json:"model"`
}

func readReviewStart(path, repoDir string) (reviewSessionStart, bool) {
	start := sessionHeader(path)
	return start, start.SessionID != "" && filepath.Clean(start.CWD) == filepath.Clean(repoDir)
}

func sessionHeader(path string) reviewSessionStart {
	var start reviewSessionStart
	file, err := os.Open(path)
	if err != nil {
		return start
	}
	defer file.Close()
	if json.NewDecoder(io.LimitReader(file, 64<<10)).Decode(&start) != nil || start.Type != "session_start" {
		return reviewSessionStart{}
	}
	return start
}

func (item *ReviewSubmission) readSessionModel() {
	if item.SessionID == "" || item.ProfileID != "server" && item.ProfileID != "" {
		return
	}
	file, err := reviewSession.SessionFilePath(item.RepoDir, item.SessionID)
	if err != nil {
		return
	}
	if start, ok := readReviewStart(file, item.RepoDir); ok && start.SessionID == item.SessionID && strings.TrimSpace(start.Model) != "" {
		item.ProfileLabel = start.Model
	}
}

func findReviewSession(repoDir string, startedAt time.Time) string {
	dir, err := reviewSession.SessionsDir(repoDir)
	if err != nil {
		return ""
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	var newest string
	var newestTime time.Time
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".jsonl") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		start, ok := readReviewStart(path, repoDir)
		if !ok {
			continue
		}
		candidateTime := info.ModTime()
		if parsed, parseErr := time.Parse(time.RFC3339Nano, start.Timestamp); parseErr == nil {
			candidateTime = parsed
		}
		if !startedAt.IsZero() && candidateTime.Before(startedAt.Add(-2*time.Second)) {
			continue
		}
		if candidateTime.After(newestTime) {
			newestTime = candidateTime
			newest = strings.TrimSuffix(entry.Name(), ".jsonl")
		}
	}
	return newest
}

// waitForReviewSession waits for session_end after the reviewer process has
// failed. This keeps the queue state aligned with the actual session rather
// than the short-lived parent process.
func waitForReviewSession(ctx context.Context, repoDir, sessionID string) (ended, success bool) {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		if summary, err := reviewSession.LoadSummary(repoDir, sessionID); err == nil && !summary.Running && !summary.Aborted {
			// A partial or skipped session is still a finished audit: its
			// per-file failures are recorded in the session manifest. Only an
			// explicit failed terminal state means the audit itself failed.
			if summary.RunManifest == nil || summary.RunManifest.TerminalState == "" || summary.RunManifest.TerminalState == "complete" || summary.RunManifest.TerminalState == "partial" || summary.RunManifest.TerminalState == "skipped" {
				return true, true
			}
			return true, false
		}
		select {
		case <-ctx.Done():
			return false, false
		case <-ticker.C:
		}
	}
}

func safeTaskError(err error) string {
	message := strings.TrimSpace(err.Error())
	lowerMessage := strings.ToLower(message)
	if strings.Contains(lowerMessage, "terminal prompts disabled") || strings.Contains(lowerMessage, "authentication failed") || strings.Contains(lowerMessage, "could not read username") {
		return "Git 仓库认证失败：后台任务无法交互式输入账号密码。请为运行 OCR 的系统账号配置 Git 凭据，并确认仓库地址正确。" // allow-non-english: preserve enhanced Chinese user-facing text
	}
	if len(message) > 500 {
		message = message[:500]
	}
	return message
}

func sameGitURL(a, b string) bool {
	normalize := func(value string) string {
		return strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(value), "/"), ".git")
	}
	return normalize(a) == normalize(b)
}

func handleReviewSubmissions(w http.ResponseWriter, r *http.Request, q *reviewQueue) {
	setNoStore(w)
	if r.Method == http.MethodGet {
		if r.URL.Path == "/submit" || r.URL.Path == "/submissions" {
			params := r.URL.Query()
			selected := make(map[string]bool)
			for _, key := range params["project"] {
				selected[key] = true
			}
			cfg := q.settings.get()
			profiles := make(map[string]string, len(cfg.Profiles))
			for _, p := range cfg.Profiles {
				profiles[p.ID] = p.Label()
			}
			id := params.Get("profile_id")
			if id == "" {
				id = cfg.DefaultProfile
			}
			_, available := profiles[id]
			missing := !available && !(cfg.DefaultProfile == "" && (id == "" || id == "server"))
			var serverModel string
			if cfg.DefaultProfile == "" {
				if info := q.settings.serverModel(); info != nil {
					serverModel = info.Model
				}
			}
			renderTemplate(w, "submit.html", map[string]any{
				"Profiles": profiles, "ProfileID": id, "ServerDefault": cfg.DefaultProfile == "", "ServerModel": serverModel, "MissingProfile": missing,
				"RepoRoot": cfg.root(q.repoRoot), "GitURL": params.Get("git_url"), "RepoDir": params.Get("repo_dir"),
				"TargetBranch": params.Get("target_branch"), "BaseBranch": params.Get("base_branch"),
				"SubmittedBy": params.Get("submitted_by"), "ResumeSessionID": params.Get("resume_session_id"),
				"ExtraPrompt": params.Get("extra_prompt"), "DefaultPrompt": params.Get("default_prompt") != "0",
				"Projects": q.projectChoices(r.Context()), "Selected": selected,
			})
			return
		}
		items := q.snapshot()
		counts := map[string]int{"all": len(items)}
		for _, item := range items {
			counts[item.Status]++
		}
		renderTemplate(w, "tasks.html", map[string]any{"Items": items, "Counts": counts, "MaxRunning": q.limit})
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form data", http.StatusBadRequest)
		return
	}
	item, err := q.submissionFromForm(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := q.submit(item); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, tasksRedirectPath(r), http.StatusSeeOther)
}

func tasksRedirectPath(r *http.Request) string {
	if prefix := forwardedPathPrefix(r); prefix != "" {
		return prefix + "/tasks"
	}
	return "/tasks"
}

func handleCancelReviewSubmission(w http.ResponseWriter, r *http.Request, q *reviewQueue, id string) {
	setNoStore(w)
	if !sessionIDRE.MatchString(id) || !q.cancel(id) {
		http.Error(w, "task cannot be cancelled", http.StatusConflict)
		return
	}
	http.Redirect(w, r, tasksRedirectPath(r), http.StatusSeeOther)
}

func handleDeleteReviewSubmission(w http.ResponseWriter, r *http.Request, q *reviewQueue, id string) {
	setNoStore(w)
	if !sessionIDRE.MatchString(id) || !q.remove(id) {
		http.Error(w, "任务只能在结束后删除", http.StatusConflict) // allow-non-english: preserve enhanced Chinese user-facing text
		return
	}
	http.Redirect(w, r, tasksRedirectPath(r), http.StatusSeeOther)
}

func sameOriginRequest(r *http.Request) bool {
	// A reverse proxy may hide the public scheme and host. Prefer forwarded
	// metadata, then use agreement between Origin and Referer as a safe fallback.
	scheme := firstForwarded(r.Header.Get("X-Forwarded-Proto"))
	host := firstForwarded(r.Header.Get("X-Forwarded-Host"))
	port := firstForwarded(r.Header.Get("X-Forwarded-Port"))
	if forwarded := firstForwarded(r.Header.Get("Forwarded")); forwarded != "" {
		for _, part := range strings.Split(forwarded, ";") {
			key, value, ok := strings.Cut(strings.TrimSpace(part), "=")
			if !ok {
				continue
			}
			value = strings.Trim(strings.TrimSpace(value), "\"")
			switch strings.ToLower(key) {
			case "proto":
				if scheme == "" {
					scheme = value
				}
			case "host":
				if host == "" {
					host = value
				}
			}
		}
	}
	if scheme == "" {
		scheme = "http"
		if r.TLS != nil {
			scheme = "https"
		}
	}
	if host == "" {
		host = r.Host
	}
	if port != "" && !strings.Contains(host, ":") {
		host = net.JoinHostPort(host, port)
	}
	var originURL, refererURL *url.URL
	var proxyOriginURL *url.URL
	if value := strings.TrimSpace(r.Header.Get("Via")); value != "" {
		if parsed, err := url.Parse(value); err == nil && parsed.Scheme != "" && parsed.Host != "" && parsed.User == nil && parsed.Path == "" {
			proxyOriginURL = parsed
		}
	}
	if value := r.Header.Get("Origin"); value != "" {
		origin, err := url.Parse(value)
		if err == nil {
			originURL = origin
		}
		if err == nil && sameOriginURL(origin, scheme, host) && origin.Path == "" {
			return true
		}
	}
	if value := r.Header.Get("Referer"); value != "" {
		origin, err := url.Parse(value)
		if err == nil {
			refererURL = origin
		}
		if err == nil && sameOriginURL(origin, scheme, host) {
			return true
		}
	}
	if originURL != nil && refererURL != nil && sameBrowserOrigin(originURL, refererURL) {
		return true
	}
	if proxyOriginURL != nil {
		if originURL != nil && sameBrowserOrigin(originURL, proxyOriginURL) {
			return true
		}
		if refererURL != nil && sameBrowserOrigin(refererURL, proxyOriginURL) {
			return true
		}
	}
	// Some same-origin form submissions arrive without Origin or Referer after
	// a reverse proxy strips browser metadata. There is no trustworthy evidence
	// of a cross-origin request in that case, so allow the application request.
	return originURL == nil && refererURL == nil && proxyOriginURL == nil
}
func sameOriginURL(origin *url.URL, scheme, host string) bool {
	if origin == nil || origin.User != nil || !strings.EqualFold(origin.Scheme, scheme) {
		return false
	}
	want, err := url.Parse("//" + host)
	return err == nil && strings.EqualFold(origin.Hostname(), want.Hostname()) && origin.Port() == want.Port()
}

func sameBrowserOrigin(origin, referer *url.URL) bool {
	return origin.User == nil && referer.User == nil &&
		strings.EqualFold(origin.Scheme, referer.Scheme) &&
		strings.EqualFold(origin.Host, referer.Host)
}

func firstForwarded(value string) string {
	if comma := strings.IndexByte(value, ','); comma >= 0 {
		value = value[:comma]
	}
	return strings.TrimSpace(value)
}
