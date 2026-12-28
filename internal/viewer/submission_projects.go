// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package viewer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/alibaba/open-code-review/internal/diff"
)

type reviewProject struct {
	GitURL  string `json:"git_url"`
	RepoDir string `json:"repo_dir"`
}

func (p reviewProject) Name() string {
	path, _, _ := strings.Cut(p.GitURL, "?")
	path = strings.TrimRight(strings.ReplaceAll(path, "\\", "/"), "/")
	if strings.HasPrefix(path, "git@") {
		_, path, _ = strings.Cut(path, ":")
	}
	return strings.TrimSuffix(filepath.Base(path), ".git")
}

func (p reviewProject) Key() string {
	sum := sha256.Sum256([]byte(p.GitURL + "\x00" + p.RepoDir))
	return hex.EncodeToString(sum[:12])
}

func (p reviewProject) snapshotName() string {
	name := p.Name()
	if diff.ProviderDirPrefix(strings.ToLower(name)) != "" || strings.EqualFold(name, ".gitignore") {
		return "project-" + name
	}
	return name
}

func validateProjectURL(raw string) error {
	if strings.TrimSpace(raw) == "" {
		return fmt.Errorf("请选择项目或填写 Git 仓库地址") // allow-non-english: viewer validation
	}
	if !validGitURL(raw) {
		return fmt.Errorf("Git 仓库地址格式不正确，请使用 HTTP(S)、SSH 或 user@host:path 格式") // allow-non-english: viewer validation
	}
	name := (reviewProject{GitURL: raw}).Name()
	if !filepath.IsLocal(name) || name == "." || strings.EqualFold(name, ".git") || strings.ContainsAny(name, "\x00\r\n\t:") {
		return fmt.Errorf("无法从 Git 仓库地址推断代码目录") // allow-non-english: viewer validation
	}
	return nil
}

func validateJointProjects(item ReviewSubmission) error {
	if len(item.Projects) < 2 || item.GitURL != "" {
		return fmt.Errorf("invalid joint project selection")
	}
	if item.ResumeSessionID != "" {
		return fmt.Errorf("联合评审不支持恢复单仓库会话，请清空恢复会话 ID") // allow-non-english: viewer validation
	}
	if remoteRef(item.BaseBranch) == remoteRef(item.TargetBranch) {
		return fmt.Errorf("联合评审的审核分支和对比分支不能相同") // allow-non-english: viewer validation
	}
	names := make(map[string]bool)
	for _, project := range item.Projects {
		if err := validateProjectURL(project.GitURL); err != nil {
			return err
		}
		name := strings.ToLower(project.snapshotName())
		if names[name] {
			return fmt.Errorf("项目名称重复，请检查所选项目和 Git 地址：%s", project.Name()) // allow-non-english: viewer validation
		}
		names[name] = true
	}
	return nil
}

func (item ReviewSubmission) projects() []reviewProject {
	if len(item.Projects) != 0 {
		return item.Projects
	}
	return []reviewProject{{GitURL: item.GitURL, RepoDir: item.RepoDir}}
}

func projectDirKey(dir string) string {
	dir = filepath.Clean(dir)
	if runtime.GOOS == "windows" {
		return strings.ToLower(dir)
	}
	return dir
}

// A clone destination may not exist yet, but its ancestors can be symlinks.
func checkoutPath(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for parent := abs; ; parent = filepath.Dir(parent) {
		resolved, err := filepath.EvalSymlinks(parent)
		if err == nil {
			suffix, err := filepath.Rel(parent, abs)
			if err != nil {
				return "", err
			}
			return filepath.Join(resolved, suffix), nil
		}
		if !os.IsNotExist(err) || filepath.Dir(parent) == parent {
			return "", err
		}
	}
}

func (q *reviewQueue) resolveProjectDirs(item *ReviewSubmission) error {
	projects := item.projects()
	root := q.settings.get().root(q.repoRoot)
	dirs := make(map[string]bool)
	for i, p := range projects {
		dir := p.RepoDir
		if dir == "" {
			dir = filepath.Join(root, p.Name())
		} else if filepath.Base(filepath.Clean(dir)) != p.Name() {
			// A custom destination may be the checkout itself or its parent.
			if _, err := os.Stat(filepath.Join(dir, ".git")); os.IsNotExist(err) {
				dir = filepath.Join(dir, p.Name())
			}
		}
		abs, err := checkoutPath(dir)
		if err != nil {
			return err
		}
		key := projectDirKey(abs)
		if dirs[key] {
			return fmt.Errorf("项目代码目录重复：%s", abs) // allow-non-english: viewer validation
		}
		dirs[key] = true
		projects[i].RepoDir = abs
	}
	if len(projects) == 1 {
		item.RepoDir = projects[0].RepoDir
		return nil
	}
	sort.Slice(projects, func(i, j int) bool { return projects[i].Name() < projects[j].Name() })
	var keys, names []string
	for _, p := range projects {
		keys = append(keys, p.Key())
		names = append(names, p.Name())
	}
	sum := sha256.Sum256([]byte(strings.Join(keys, ",")))
	// Session lists show the directory name. Keep the label short enough
	// for Git metadata and session files to fit on Windows.
	label := strings.Join(names, "+")
	if len(label) > 60 || strings.Contains(label, "..") {
		label = fmt.Sprintf("%d-projects", len(projects))
	}
	item.RepoDir = filepath.Join(filepath.Dir(q.repoRoot), "joint", fmt.Sprintf("%s-%x", label, sum[:6]))
	return nil
}

func (q *reviewQueue) nextQueuedLocked() int {
	busy := make(map[string]bool)
	for _, worker := range q.active {
		for _, p := range worker.projects {
			busy[projectDirKey(p.RepoDir)] = true
		}
	}
next:
	for i, item := range q.items {
		if item.Status != "queued" {
			continue
		}
		for _, p := range item.projects() {
			if busy[projectDirKey(p.RepoDir)] {
				continue next
			}
		}
		return i
	}
	return -1
}

func (q *reviewQueue) projectChoices(ctx context.Context) []reviewProject {
	var choices []reviewProject
	seen := make(map[string]bool)
	knownDirs := make(map[string]bool)
	add := func(p reviewProject) {
		if validateProjectURL(p.GitURL) != nil || strings.ContainsAny(p.GitURL, "?#") || seen[p.Key()] {
			return
		}
		seen[p.Key()] = true
		knownDirs[projectDirKey(p.RepoDir)] = true
		choices = append(choices, p)
	}
	for _, item := range q.snapshot() {
		for _, p := range item.projects() {
			add(p)
		}
	}
	cfg := q.settings.get()
	root := cfg.root(q.repoRoot)
	for line := range strings.SplitSeq(cfg.Repositories, "\n") {
		if v := strings.TrimSpace(line); v != "" {
			p := reviewProject{GitURL: cfg.projectURL(v)}
			p.RepoDir = filepath.Join(root, p.Name())
			if _, err := os.Stat(filepath.Join(p.RepoDir, ".git")); !os.IsNotExist(err) {
				// Discovery below will list the actual origin of this checkout.
				continue
			}
			add(p)
		}
	}
	entries, _ := os.ReadDir(root)
	for _, entry := range entries {
		dir := filepath.Join(root, entry.Name())
		if !entry.IsDir() || knownDirs[projectDirKey(dir)] || ctx.Err() != nil {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
			continue
		}
		remote, err := runTaskCommandOutput(ctx, "git", "-C", dir, "config", "--local", "--get", "remote.origin.url")
		if err == nil {
			add(reviewProject{GitURL: strings.TrimSpace(string(remote)), RepoDir: dir})
		}
	}
	sort.SliceStable(choices, func(i, j int) bool { return choices[i].Name() < choices[j].Name() })
	return choices
}

func (q *reviewQueue) submissionFromForm(r *http.Request) (ReviewSubmission, error) {
	item := ReviewSubmission{
		TargetBranch:    strings.TrimSpace(r.FormValue("target_branch")),
		BaseBranch:      strings.TrimSpace(r.FormValue("base_branch")),
		SubmittedBy:     strings.TrimSpace(r.FormValue("submitted_by")),
		ResumeSessionID: strings.TrimSpace(r.FormValue("resume_session_id")),
		ExtraPrompt:     r.FormValue("extra_prompt"),
		DefaultPrompt:   r.FormValue("default_prompt") == "on",
		ProfileID:       strings.TrimSpace(r.PostForm.Get("profile_id")),
	}
	var projects []reviewProject
	if keys := r.PostForm["project"]; len(keys) > 0 {
		choices := make(map[string]reviewProject)
		for _, p := range q.projectChoices(r.Context()) {
			choices[p.Key()] = p
		}
		for _, key := range keys {
			p, ok := choices[key]
			if !ok {
				return item, fmt.Errorf("项目列表已更新，请刷新页面后重新选择") // allow-non-english: viewer validation
			}
			projects = append(projects, p)
		}
	}
	dir := strings.TrimSpace(r.FormValue("repo_dir"))
	urls, posted := r.PostForm["git_url"]
	if !posted && len(projects) == 0 {
		urls = []string{r.FormValue("git_url")}
	}
	selected := len(projects)
	cfg := q.settings.get()
	for _, raw := range urls {
		for line := range strings.SplitSeq(raw, "\n") {
			if rawURL := strings.TrimSpace(line); rawURL != "" {
				projects = append(projects, reviewProject{GitURL: cfg.projectURL(rawURL), RepoDir: dir})
			}
		}
	}
	if dir != "" && len(projects)-selected > 1 {
		for i := selected; i < len(projects); i++ {
			projects[i].RepoDir = filepath.Join(dir, projects[i].Name())
		}
	}
	if len(projects) == 1 {
		item.GitURL, item.RepoDir = projects[0].GitURL, projects[0].RepoDir
	} else {
		item.Projects = projects
	}
	return item, nil
}
