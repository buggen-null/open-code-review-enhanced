// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package viewer

import (
	"context"
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/alibaba/open-code-review/internal/diff"
	"github.com/alibaba/open-code-review/internal/gitcmd"
	"github.com/alibaba/open-code-review/internal/model"
	"github.com/alibaba/open-code-review/internal/tool"
)

func jointGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func jointFixture(t *testing.T, dir, name string) reviewProject {
	t.Helper()
	remote := filepath.Join(dir, "sources", name)
	if err := os.MkdirAll(remote, 0o700); err != nil {
		t.Fatal(err)
	}
	jointGit(t, remote, "init", "-b", "main")
	write := func(file, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(remote, file), []byte(content+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		jointGit(t, remote, "add", file)
		jointGit(t, remote, "-c", "user.email=test@example.org", "-c", "user.name=Test", "commit", "-m", file)
	}
	write("shared.ts", "const initial = true;")
	jointGit(t, remote, "checkout", "-b", "feature/order")
	write("shared.ts", "export const project = '"+name+"';")
	jointGit(t, remote, "checkout", "main")
	write("unrelated.ts", "const baseOnly = true;")

	p := reviewProject{GitURL: "https://example.test/team/" + name + ".git", RepoDir: filepath.Join(dir, "repos", name)}
	jointGit(t, dir, "config", "--global", "url."+filepath.ToSlash(remote)+".insteadOf", p.GitURL)
	return p
}

func TestJointReviewRangeAndTools(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(root, "gitconfig"))
	t.Setenv("GIT_ALLOW_PROTOCOL", "file")
	ctx := context.Background()
	q := reviewQueue{repoRoot: filepath.Join(root, "repos")}
	item := ReviewSubmission{BaseBranch: "origin/main", TargetBranch: "feature/order", ExtraPrompt: "Check order totals."}
	for _, name := range []string{"web", "orders", "billing", "vendor"} {
		item.Projects = append(item.Projects, jointFixture(t, root, name))
	}
	if err := q.resolveProjectDirs(&item); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(filepath.Base(item.RepoDir), "billing+orders+vendor+web-") {
		t.Fatalf("unexpected session group: %s", item.RepoDir)
	}
	if err := prepareJointReview(ctx, item); err != nil {
		t.Fatal(err)
	}
	if got := jointGit(t, item.RepoDir, "branch", "--show-current"); got != item.TargetBranch {
		t.Fatalf("unexpected branch %q", got)
	}
	provider := diff.NewProvider(item.RepoDir, remoteRef(item.BaseBranch), remoteRef(item.TargetBranch), gitcmd.New(1))
	diffs, err := provider.GetDiff(ctx)
	if err != nil || len(diffs) != 4 {
		t.Fatalf("combined range: %v, %v", diffs, err)
	}
	background := jointReviewBackground(item)
	if !strings.Contains(background, item.ExtraPrompt) || !strings.Contains(background, "file_read_diff") {
		t.Fatalf("incomplete background: %s", background)
	}
	reader := tool.FileReader{RepoDir: item.RepoDir, Mode: tool.ModeRange, Ref: remoteRef(item.TargetBranch), Runner: gitcmd.New(1)}
	for i, p := range item.Projects {
		path := p.snapshotName() + "/shared.ts"
		if diffs[i].NewPath != path || !strings.Contains(background, p.snapshotName()) {
			t.Fatalf("project %s missing from range or background", p.Name())
		}
		if got, err := reader.Read(ctx, path); err != nil || !strings.Contains(got, p.Name()) {
			t.Fatalf("wrong target for %s: %s, %v", path, got, err)
		}
		if got := jointGit(t, item.RepoDir, "show", "origin/main:"+path); !strings.Contains(got, "initial") {
			t.Fatalf("wrong base for %s: %s", path, got)
		}
	}
	if choices := q.projectChoices(ctx); len(choices) != 4 {
		t.Fatalf("expected 4 cached projects, got %v", choices)
	}
	if err := os.RemoveAll(item.RepoDir); err != nil {
		t.Fatal(err)
	}
	p := item.Projects[0]
	if err := os.WriteFile(filepath.Join(p.RepoDir, "shared.ts"), []byte("local edits"), 0o600); err != nil {
		t.Fatal(err)
	}
	jointGit(t, filepath.Join(root, "sources", p.Name()), "branch", "-D", item.TargetBranch)
	if err := prepareJointReview(ctx, item); err == nil || !strings.Contains(err.Error(), p.Name()) || !strings.Contains(err.Error(), item.TargetBranch) {
		t.Fatalf("expected project-specific failure for stale branch, got %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(p.RepoDir, "shared.ts")); err != nil || string(data) != "local edits" {
		t.Fatalf("checkout changed: %q, %v", data, err)
	}
	p.GitURL = "https://example.test/other.git"
	if err := prepareProject(ctx, p, true); err == nil {
		t.Fatal("joint review replaced an unrelated origin")
	}
}

func TestJointAttributionUsesOriginalCommits(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(root, "gitconfig"))
	t.Setenv("GIT_ALLOW_PROTOCOL", "file")
	ctx := context.Background()
	q := reviewQueue{repoRoot: filepath.Join(root, "repos")}
	item := ReviewSubmission{BaseBranch: "main", TargetBranch: "feature/order"}
	heads := make(map[string]string)
	for _, name := range []string{"web", "vendor"} {
		p := jointFixture(t, root, name)
		item.Projects = append(item.Projects, p)
		dir := filepath.Join(root, "sources", name)
		jointGit(t, dir, "checkout", item.TargetBranch)
		jointGit(t, dir, "config", "user.name", name)
		jointGit(t, dir, "config", "user.email", name+"@example.org")
		if err := os.WriteFile(filepath.Join(dir, "shared.ts"), []byte("export const project = '"+name+"';\nexport const added = 1;\n"), 0600); err != nil {
			t.Fatal(err)
		}
		jointGit(t, dir, "commit", "-am", "add line")
		heads[name] = jointGit(t, dir, "rev-parse", "HEAD")
	}
	if err := q.resolveProjectDirs(&item); err != nil {
		t.Fatal(err)
	}
	if err := prepareJointReview(ctx, item); err != nil {
		t.Fatal(err)
	}
	provider := diff.NewProvider(item.RepoDir, remoteRef(item.BaseBranch), remoteRef(item.TargetBranch), gitcmd.New(1))
	diffs, err := provider.GetDiff(ctx)
	if err != nil || len(diffs) != 2 {
		t.Fatalf("combined range: %v, %v", diffs, err)
	}
	input := provider.ResolveInput(ctx)
	a := diff.NewAttributor(item.RepoDir, input, nil)
	a.UseJointSources()
	for _, p := range item.Projects {
		name := p.Name()
		path := p.snapshotName() + "/shared.ts"
		var d *model.Diff
		for i := range diffs {
			if diffs[i].NewPath == path {
				d = &diffs[i]
			}
		}
		if d == nil {
			t.Fatalf("missing %s", path)
		}
		base := jointGit(t, p.RepoDir, "merge-base", "origin/main", heads[name])
		jointGit(t, p.RepoDir, "update-ref", "refs/remotes/origin/"+item.TargetBranch, base)
		cm := model.LlmComment{Path: path, ExistingCode: d.NewFileContent}
		if !diff.ResolveComment(&cm, d) {
			t.Fatal("cannot locate new content")
		}
		got := a.Attribute(ctx, cm, d)
		if got.Path != path || got.Ref != heads[name] || got.Side != "new" || len(got.Authors) != 2 ||
			got.Authors[0].Name != "Test" || got.Authors[1].Email != name+"@example.org" ||
			got.Authors[1].StartLine != 2 || got.Authors[1].Commit != heads[name] {
			t.Fatalf("incorrect attribution for %s: %+v", path, got)
		}
		removed := model.LlmComment{Path: path, ExistingCode: "const initial = true;"}
		if !diff.ResolveComment(&removed, d) || !removed.OldSide {
			t.Fatal("cannot locate removed line")
		}
		old := a.Attribute(ctx, removed, d)
		if old.Side != "old" || old.Ref != base || len(old.Authors) != 1 || old.Authors[0].Commit != base {
			t.Fatalf("wrong old revision: %+v", old)
		}
		stale := diff.NewAttributor(item.RepoDir, diff.InputResolution{ResolvedHead: input.ResolvedHead}, nil)
		stale.UseJointSources()
		if got := stale.Attribute(ctx, cm, d); got.Status != "unavailable" || len(got.Authors) != 0 {
			t.Fatalf("accepted stale mapping: %+v", got)
		}
	}
}

func TestJointReviewFormAndRetry(t *testing.T) {
	root := t.TempDir()
	q := &reviewQueue{repoRoot: filepath.Join(root, "repos"), path: filepath.Join(root, "tasks.json")}
	q.dispatchOnce.Do(func() {})
	web := reviewProject{GitURL: "https://example.test/team/web.git", RepoDir: filepath.Join(root, "custom", "web")}
	q.items = []ReviewSubmission{{GitURL: web.GitURL, RepoDir: web.RepoDir, Status: "success"}}
	request := func(method, path string, body url.Values, want int) string {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		handleReviewSubmissions(w, r, q)
		if w.Code != want {
			t.Fatalf("%s %s: status %d, want %d: %s", method, path, w.Code, want, w.Body.String())
		}
		return w.Body.String()
	}
	body := request("GET", "/submit", nil, 200)
	if !strings.Contains(body, web.Key()) || !strings.Contains(body, "web.git") {
		t.Fatal("previously submitted project missing from form")
	}
	values := url.Values{
		"project": {web.Key()}, "git_url": {"https://example.test/orders.git\r\n\r\ngit@example.test:team/billing.git"},
		"target_branch": {"feature/order"}, "base_branch": {"main"}, "extra_prompt": {"Compare totals."}, "default_prompt": {"on"},
	}
	request("POST", "/submit", values, http.StatusSeeOther)
	data, err := os.ReadFile(q.path)
	if err != nil {
		t.Fatal(err)
	}
	var saved []ReviewSubmission
	if err := json.Unmarshal(data, &saved); err != nil || len(saved) != 2 || len(saved[1].Projects) != 3 {
		t.Fatalf("expected exactly one new task with three projects: %s, %v", data, err)
	}
	item := saved[1]
	if item.Projects[2] != web || item.Projects[0].RepoDir != filepath.Join(q.repoRoot, "billing") || !item.DefaultPrompt || item.QueuePosition != 1 {
		t.Fatalf("unexpected joint submission: %+v", item)
	}
	q.items[1].Status = "failed"
	body = request("GET", "/tasks", nil, 200)
	link := regexp.MustCompile(`href="(submit\?project=[^"]+)"`).FindStringSubmatch(body)
	if len(link) != 2 {
		t.Fatalf("missing retry link: %s", body)
	}
	body = request("GET", "/"+html.UnescapeString(link[1]), nil, 200)
	for _, p := range item.Projects {
		if !strings.Contains(body, `value="`+p.Key()+`" checked`) {
			t.Fatalf("%s not selected on retry: %s", p.Name(), body)
		}
	}
	if !strings.Contains(body, "feature/order") || !strings.Contains(body, "Compare totals.") {
		t.Fatal("retry lost branch or background")
	}
	values.Set("resume_session_id", "old")
	request("POST", "/submit", values, 400)
	values.Del("resume_session_id")
	values.Set("project", "missing")
	request("POST", "/submit", values, 400)
	values.Set("project", web.Key())
	values.Set("git_url", web.GitURL)
	request("POST", "/submit", values, 400)
	values.Set("git_url", "https://example.test/other.git")
	values.Set("target_branch", "origin/main")
	request("POST", "/submit", values, 400)
	values.Set("target_branch", "feature/order")
	values.Set("git_url", "https://example.test/../.git")
	request("POST", "/submit", values, 400)
	values.Del("git_url")
	request("POST", "/submit", values, 400)
	values.Set("submitted_by", "Reviewer")
	request("POST", "/submit", values, 303)
	if len(q.items) != 3 || q.items[2].GitURL != web.GitURL || len(q.items[2].Projects) != 0 {
		t.Fatal("single project selection did not use the original review flow")
	}
}

func TestJointQueueReservesEveryProject(t *testing.T) {
	web := reviewProject{RepoDir: "web"}
	api := reviewProject{RepoDir: "api"}
	q := &reviewQueue{
		items: []ReviewSubmission{
			{ID: "one", Status: "running", Projects: []reviewProject{web, api}},
			{ID: "two", Status: "queued", RepoDir: "api"},
			{ID: "three", Status: "queued", Projects: []reviewProject{{RepoDir: "other"}, web}},
			{ID: "four", Status: "queued", RepoDir: "other"},
		},
		active: map[string]activeReview{"one": {cancel: func() {}, projects: []reviewProject{web, api}}},
	}
	if i := q.nextQueuedLocked(); i != 3 {
		t.Fatalf("selected %d despite overlapping projects", i)
	}
	q.items[0].Status = "cancelled"
	if i := q.nextQueuedLocked(); i != 3 {
		t.Fatal("released a cancelled worker's projects before cleanup")
	}
	delete(q.active, "one")
	if i := q.nextQueuedLocked(); i != 1 {
		t.Fatalf("did not release projects, selected %d", i)
	}
	q.active["two"] = activeReview{cancel: func() {}, projects: []reviewProject{api}}
	q.items[1].Status = "running"
	q.items[0].Status = "queued"
	if i := q.nextQueuedLocked(); i != 2 {
		t.Fatalf("queued joint task overlapped single review, selected %d", i)
	}
}

func TestProjectFormDestinations(t *testing.T) {
	root := t.TempDir()
	q := &reviewQueue{repoRoot: filepath.Join(root, "repos")}
	parent := filepath.Join(root, "web")
	if err := os.MkdirAll(filepath.Join(parent, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	web := "https://example.test/web.git"
	parse := func(values url.Values) ReviewSubmission {
		t.Helper()
		r := httptest.NewRequest("POST", "/submit?git_url="+url.QueryEscape(web), strings.NewReader(values.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		item, err := q.submissionFromForm(r)
		if err != nil {
			t.Fatal(err)
		}
		if err := q.resolveProjectDirs(&item); err != nil {
			t.Fatal(err)
		}
		return item
	}
	item := parse(url.Values{"git_url": {web + "\nhttps://example.test/api.git"}, "repo_dir": {parent}})
	if len(item.Projects) != 2 {
		t.Fatalf("unexpected projects: %v", item.Projects)
	}
	resolved, err := filepath.EvalSymlinks(parent)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range item.Projects {
		if p.RepoDir != filepath.Join(resolved, p.Name()) {
			t.Fatalf("wrong checkout for %s: %s", p.Name(), p.RepoDir)
		}
	}
	single := parse(url.Values{"repo_dir": {parent}})
	if single.GitURL != web || single.RepoDir != resolved {
		t.Fatalf("legacy query submission: %+v", single)
	}
	q.items = []ReviewSubmission{item}
	picked := parse(url.Values{"project": {item.Projects[0].Key()}})
	if picked.GitURL != item.Projects[0].GitURL || len(picked.Projects) != 0 {
		t.Fatalf("query URL overrode an explicit selection: %+v", picked)
	}
}

func TestCheckoutPathWithMissingChildren(t *testing.T) {
	root := t.TempDir()
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(root, alias); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	got, err := checkoutPath(filepath.Join(alias, "repos", "web"))
	want, wantErr := checkoutPath(filepath.Join(root, "repos", "web"))
	if err != nil || wantErr != nil || got != want {
		t.Fatalf("checkout paths: %s (%v), %s (%v)", got, err, want, wantErr)
	}
}
