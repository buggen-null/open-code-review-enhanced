// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package viewer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/alibaba/open-code-review/internal/llm"
	"github.com/alibaba/open-code-review/internal/model"
	"github.com/alibaba/open-code-review/internal/session"
)

func savedProfilesForm(cfg viewerSettings, token string) url.Values {
	form := url.Values{"admin_token": {token}, "default_profile": {cfg.DefaultProfile}, "git_base": {cfg.GitBase}, "git_user": {cfg.GitUser}, "code_root": {cfg.CodeRoot}, "repositories": {cfg.Repositories}}
	for _, p := range cfg.Profiles {
		form.Add("profile_id", p.ID)
		form.Set("api_url_"+p.ID, p.APIURL)
		form.Set("protocol_"+p.ID, p.Protocol)
		form.Set("model_"+p.ID, p.Model)
		form.Set("profile_name_"+p.ID, p.Name)
	}
	return form
}

func TestSettingsLifecycle(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OCR_VIEWER_ADMIN_TOKEN", "")
	q := &reviewQueue{repoRoot: filepath.Join(dir, "repos")}
	if err := q.settings.load(dir); err != nil {
		t.Fatal(err)
	}
	do := func(form url.Values, origin string, code int) string {
		t.Helper()
		req := httptest.NewRequest("GET", "http://viewer/settings", nil)
		if form != nil {
			req = httptest.NewRequest("POST", "http://viewer/settings", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("Origin", origin)
		}
		rr := httptest.NewRecorder()
		q.settings.handle(rr, req)
		if rr.Code != code {
			t.Fatalf("%d: %s", rr.Code, rr.Body.String())
		}
		return rr.Body.String()
	}
	if !strings.Contains(do(nil, "", 200), "viewer-admin.key") {
		t.Fatal("no bootstrap instructions")
	}
	token, err := os.ReadFile(filepath.Join(dir, "viewer-admin.key"))
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(dir, "checkout")
	form := url.Values{"api_url": {"https://gateway.example.test/v1/"}, "api_key": {"api-example-secret"}, "protocol": {"openai"}, "model": {"sample"},
		"git_base": {"https://git.example.test/team/"}, "git_user": {"tester"}, "git_password": {"git-example-secret"}, "repositories": {"web.git\r\nbackend.git"}, "code_root": {root}}
	do(form, "http://viewer", 403)
	form.Set("admin_token", strings.TrimSpace(string(token)))
	do(form, "https://wrong.example.test", 403)
	do(form, "http://viewer", 303)
	body := do(nil, "", 200)
	data, err := os.Stat(filepath.Join(dir, "viewer-settings.json"))
	if err != nil || runtime.GOOS != "windows" && data.Mode().Perm()&0077 != 0 {
		t.Fatal("settings permissions", err)
	}
	if strings.Contains(body, "example-secret") || strings.Contains(body, form.Get("admin_token")) || !strings.Contains(body, "web.git") {
		t.Fatal("wrong secret handling")
	}
	var again settingsStore
	if err := again.load(dir); err != nil || !reflect.DeepEqual(again.get(), q.settings.get()) {
		t.Fatal("settings lost", err)
	}
	cfg := again.get()
	choices := q.projectChoices(context.Background())
	if len(choices) != 2 || choices[0].GitURL != "https://git.example.test/team/backend.git" || choices[0].RepoDir != filepath.Join(root, "backend") {
		t.Fatalf("choices %v", choices)
	}
	req := httptest.NewRequest("POST", "/submit", nil)
	req.PostForm = url.Values{"git_url": {"sales.git\nops.git"}}
	item, err := q.submissionFromForm(req)
	if err != nil || q.resolveProjectDirs(&item) != nil || len(item.Projects) != 2 || item.Projects[0].RepoDir != filepath.Join(root, "ops") {
		t.Fatalf("manual URLs: %v %v", item, err)
	}
	if raw, _ := json.Marshal(item); strings.Contains(string(raw), "secret") {
		t.Fatal("credentials in queue")
	}
	if len(cfg.Profiles) != 1 || cfg.Profiles[0].ID != cfg.DefaultProfile || !strings.Contains(body, `name="api_key_`+cfg.DefaultProfile+`"`) {
		t.Fatal("missing saved model")
	}
	form = savedProfilesForm(cfg, form.Get("admin_token"))
	form.Set("model_"+cfg.DefaultProfile, "other")
	do(form, "http://viewer", 303)
	if q.settings.get().Profiles[0].APIKey != cfg.Profiles[0].APIKey || q.settings.get().GitPassword != cfg.GitPassword {
		t.Fatal("blank secrets lost")
	}
	cfg = q.settings.get()
	form = savedProfilesForm(cfg, form.Get("admin_token"))
	form.Set("git_user", "another-user")
	if !strings.Contains(do(form, "http://viewer", 200), errSettingsRekey.Error()) || q.settings.get().GitUser != cfg.GitUser {
		t.Fatal("reused a saved password with a different account")
	}
	form.Set("git_user", cfg.GitUser)
	form.Set("api_url_"+cfg.DefaultProfile, "https://new.example.test/v1")
	if !strings.Contains(do(form, "http://viewer", 200), errSettingsRekey.Error()) {
		t.Fatal("redirected old secret")
	}
	form.Set("remove_"+cfg.DefaultProfile, "on")
	form.Set("clear_git", "on")
	do(form, "http://viewer", 303)
	if len(q.settings.get().Profiles) != 0 || q.settings.get().GitPassword != "" {
		t.Fatal("clear failed")
	}
}

func TestSettingsScopeAndValidation(t *testing.T) {
	for _, cfg := range []viewerSettings{
		{Profiles: []modelProfile{{ID: "a", APIURL: "http://gateway"}}}, {CodeRoot: "relative"}, {GitBase: "http://name:pw@git.test"},
		{GitUser: "name"}, {Repositories: "invalid"}, {Profiles: []modelProfile{{ID: "a", APIURL: "file:///tmp", APIKey: "key", Model: "m", Protocol: "openai"}}},
		{Profiles: []modelProfile{{ID: "a", Model: "m", APIURL: "https://gateway", APIKey: "key", Protocol: "unknown"}}},
		{GitUser: "bad:name", GitBase: "https://example.test", GitPassword: "secret"},
	} {
		if cfg.validate() == nil {
			t.Errorf("accepted %+v", cfg)
		}
	}
	t.Setenv("OCR_VIEWER_ADMIN_TOKEN", "test-admin-secret")
	t.Setenv("OCR_VIEWER_JOINT_REVIEW", "unexpected")
	t.Setenv("OCR_VIEWER_GATEWAY", "unexpected")
	t.Setenv("OCR_LLM_TOKEN", "inherited-llm-secret")
	if !strings.Contains(strings.Join((viewerSettings{}).reviewerEnv(nil), "\n"), "inherited-llm-secret") {
		t.Fatal("missing server credentials when no gateway is configured")
	}
	if strings.Contains(strings.Join((viewerSettings{}).reviewerEnv(nil), "\n"), "OCR_VIEWER_GATEWAY=") {
		t.Fatal("an unconfigured task must use server defaults")
	}
	t.Setenv("GIT_CONFIG_COUNT", "0")
	profile := modelProfile{ID: "a", APIURL: "https://gateway.test/v1", APIKey: "example-llm-key", Protocol: llm.ProtocolOpenAIChatCompletions, Model: "example"}
	cfg := viewerSettings{Profiles: []modelProfile{profile}, DefaultProfile: "a",
		GitBase: "https://git.example.test/team", GitUser: "example", GitPassword: "example-git-password"}
	auth := base64.StdEncoding.EncodeToString([]byte(cfg.GitUser + ":" + cfg.GitPassword))
	for _, remote := range []string{"http://git.example.test/team/a", "https://git.example.test/teams/a", "https://git.example.test.other/team", "https://git.example.test:8000/team", "https://git.example.test/team/../other", "https://git.example.test/team/%2e%2e/other", "git@git.example.test:team/a"} {
		if strings.Contains(strings.Join(cfg.gitEnv(remote), "\n"), auth) {
			t.Fatalf("credential out of scope for %s", remote)
		}
	}
	git := strings.Join(cfg.gitEnv("https://git.example.test/team/a.git"), "\n")
	review := strings.Join(cfg.reviewerEnv([]reviewProject{{GitURL: "web"}, {GitURL: "orders"}}), "\n")
	if strings.Contains(git+review, "inherited-llm-secret") {
		t.Fatal("server key inherited by Git or another model")
	}
	if !strings.Contains(git, auth) || strings.Contains(git, profile.APIKey) || strings.Contains(review, cfg.GitPassword) || strings.Contains(review, auth) || strings.Contains(review+git, "test-admin-secret") {
		t.Fatal("credential separation failed")
	}
	if !strings.Contains(review, "OCR_LLM_TOKEN="+profile.APIKey) || !strings.Contains(review, `OCR_VIEWER_JOINT_REVIEW=["web","orders"]`) || !strings.Contains(review, "OCR_VIEWER_GATEWAY=1") || strings.Contains(strings.Join(cfg.reviewerEnv(nil), "\n"), "OCR_VIEWER_JOINT_REVIEW=") {
		t.Fatal("wrong reviewer configuration")
	}
}

func TestConfiguredGitHTTP(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_ALLOW_PROTOCOL", "http")
	t.Setenv("NO_PROXY", "127.0.0.1")
	seen := make(chan bool, 8)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, password, _ := r.BasicAuth()
		seen <- user == "example" && password == "test-secret"
		http.Error(w, "missing project", http.StatusNotFound)
	}))
	defer srv.Close()
	cfg := viewerSettings{GitBase: srv.URL + "/team", GitUser: "example", GitPassword: "test-secret"}
	ctx := context.WithValue(context.Background(), settingsKey{}, cfg)
	for _, name := range []string{"/team/web.git", "/another/web.git"} {
		u := srv.URL + name
		if err := runRemoteGit(ctx, u, "ls-remote", u); err == nil || strings.Contains(err.Error(), "test-secret") {
			t.Fatal("unsafe error")
		}
		select {
		case authorized := <-seen:
			if authorized != strings.HasPrefix(name, "/team/") {
				t.Fatal("incorrect Git authorization", name)
			}
		default:
			t.Fatal("no Git request")
		}
	}
}

func TestSettingsFailureRejectsSubmissions(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OCR_HOME", dir)
	root := filepath.Join(dir, "sessions")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "viewer-settings.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	mux := newMux(root)
	for _, path := range []string{"/submit", "/submissions"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("POST", path, nil))
		if w.Code != 503 {
			t.Fatalf("%s allowed submission with invalid settings: %d", path, w.Code)
		}
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/repos", nil))
	if w.Code != 200 {
		t.Fatalf("history unavailable: %d", w.Code)
	}
}

func TestSettingsPreserveCheckoutAndServerSelection(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "api")
	origin := "https://example.test/a/api.git"
	other := "https://example.test/b/api.git"
	jointGit(t, root, "init", "api")
	jointGit(t, dir, "remote", "add", "origin", origin)
	q := &reviewQueue{repoRoot: root}
	q.settings.current.Repositories = other
	ctx := context.Background()
	if choices := q.projectChoices(ctx); len(choices) != 1 || choices[0].GitURL != origin {
		t.Fatalf("wrong checkout displayed: %+v", choices)
	}
	if err := prepareProject(ctx, reviewProject{GitURL: other, RepoDir: dir}, false); err == nil || jointGit(t, dir, "config", "remote.origin.url") != origin {
		t.Fatal("single review replaced a different checkout")
	}
	w := httptest.NewRecorder()
	handleReviewSubmissions(w, httptest.NewRequest("GET", "/submit?profile_id=server", nil), q)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `name="profile_id" value="server"`) {
		t.Fatal("server selection missing")
	}
}

func TestJointChainSessionAndStatus(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OCR_HOME", dir)
	repo := filepath.Join(dir, "joint", "web-api")
	id := "abc123"
	file, err := session.SessionFilePath(repo, id)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}
	item := ReviewSubmission{ID: "test", RepoDir: repo, Status: "running", Projects: []reviewProject{{GitURL: "web"}, {GitURL: "api"}}}
	m := &session.RunManifest{SchemaVersion: session.ManifestSchemaVersion, TerminalState: session.StateComplete, Coverage: session.Coverage{Selected: []session.CoverageItem{{Path: "web/a.ts"}}}}
	for _, status := range []string{"verified", "unverified", "local", "invalid", "missing", "omitted", "partial", "failed"} {
		flow := model.CallChain{Name: "orders <script>", Status: status, Covered: []string{"web/a.ts"}, Steps: []model.CallStep{{Path: "web/a.ts", Line: 1}, {Path: "api/b.go", Line: 2}}}
		if status == "missing" {
			flow.Status = "verified"
			flow.Covered = []string{"other.go"}
		}
		if status == "omitted" {
			flow.Status = "verified"
		}
		if status == "partial" {
			m.TerminalState = session.StatePartial
			flow.Status = "verified"
		}
		if status == "failed" {
			m.TerminalState = session.StateFailed
			m.Coverage.Failed = m.Coverage.Selected
			flow.Status = "verified"
		}
		data, _ := json.Marshal(flow)
		var lines strings.Builder
		enc := json.NewEncoder(&lines)
		projects := []string{"web", "api"}
		if status == "omitted" {
			projects = append(projects, "billing")
		}
		enc.Encode(map[string]any{"type": "session_start", "cwd": repo, "joint_projects": projects})
		enc.Encode(map[string]any{"type": "tool_call", "tool_name": model.ChainTool, "ok": false, "arguments": string(data)})
		enc.Encode(map[string]any{"type": "tool_call", "tool_name": model.ChainTool, "ok": true, "arguments": string(data)})
		enc.Encode(map[string]any{"type": "session_end", "run_manifest": m})
		if err = os.WriteFile(file, []byte(lines.String()), 0600); err != nil {
			t.Fatal(err)
		}
		view, err := readSession(strings.NewReader(lines.String()), id)
		if err != nil || view.Chains == nil || view.Chains.Incomplete != (status != "verified") {
			t.Fatalf("invalid report %s %+v %v", status, view.Chains, err)
		}
		summary, err := peekSession(file)
		wantIncomplete := status != "verified" && status != "failed"
		if err != nil || summary.TerminalState != view.Summary.TerminalState || (summary.TerminalState == "incomplete") != wantIncomplete {
			t.Fatal("inconsistent chain status", summary.TerminalState, view.Summary.TerminalState, err)
		}
		if status == "omitted" && (len(view.Chains.MissingProjects) != 1 || view.Chains.MissingProjects[0] != "billing") {
			t.Fatal("omitted project not shown")
		}
		rr := httptest.NewRecorder()
		renderTemplate(rr, "session.html", sessionPageData{Session: view})
		if rr.Code != 200 || !strings.Contains(rr.Body.String(), "chain-report") || strings.Contains(rr.Body.String(), "orders <script>") {
			t.Fatal("unsafe or absent report")
		}
		q := &reviewQueue{path: filepath.Join(dir, "queue.json"), items: []ReviewSubmission{item}}
		q.finish(item, id, status != "failed", "execution failed")
		if status == "failed" && (summary.TerminalState != "failed" || q.items[0].Status != "failed" || q.items[0].Error != "execution failed") {
			t.Fatal("masked task failure", summary.TerminalState, q.items[0])
		}
		if (q.items[0].Status == "incomplete") != wantIncomplete || q.items[0].SessionID != id {
			t.Fatal(status, q.items[0])
		}
	}
}

func TestProfileSelectionRotationAndQueue(t *testing.T) {
	root := t.TempDir()
	t.Setenv("OCR_VIEWER_ADMIN_TOKEN", "test-admin")
	q := &reviewQueue{path: filepath.Join(root, "tasks.json"), repoRoot: filepath.Join(root, "repos")}
	q.dispatchOnce.Do(func() {})
	legacy := `{"model":"alpha","api_key":"first-secret","api_url":"https://alpha.test/v1","protocol":"openai","git_base":"https://git.test/team","git_user":"tester","git_password":"git-secret"}`
	if err := os.WriteFile(filepath.Join(root, "viewer-settings.json"), []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	if err := q.settings.load(root); err != nil {
		t.Fatal(err)
	}
	request := func(path string, form url.Values, status int) string {
		t.Helper()
		method := http.MethodGet
		if form != nil {
			method = http.MethodPost
		}
		r := httptest.NewRequest(method, "http://viewer"+path, strings.NewReader(form.Encode()))
		r.Header.Set("Origin", "http://viewer")
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		if path == "/settings" {
			q.settings.handle(w, r)
		} else {
			handleReviewSubmissions(w, r, q)
		}
		if w.Code != status || strings.Contains(w.Body.String(), "-secret") {
			t.Fatalf("unexpected status or secret in response from %s: %d", path, w.Code)
		}
		return w.Body.String()
	}
	first := q.settings.get()
	if len(first.Profiles) != 1 || first.Profiles[0].Model != "alpha" || first.DefaultProfile != first.Profiles[0].ID {
		t.Fatal("legacy profile lost")
	}
	f := savedProfilesForm(first, "test-admin")
	f.Set("api_url", "https://beta.test")
	f.Set("protocol", "anthropic")
	f.Set("model", "beta")
	f.Set("api_key", "second-secret")
	f.Set("make_default", "on")
	request("/settings", f, 303)
	cfg := q.settings.get()
	if len(cfg.Profiles) != 2 || cfg.DefaultProfile != cfg.Profiles[1].ID {
		t.Fatal("missing new default")
	}
	firstID, secondID := first.DefaultProfile, cfg.DefaultProfile
	body := request("/submit", nil, 200)
	if !strings.Contains(body, "alpha") || !strings.Contains(body, "selected>beta") || strings.Contains(body, "beta.test") {
		t.Fatal("wrong model picker")
	}
	task := url.Values{"git_url": {"web.git"}, "target_branch": {"feature"}, "base_branch": {"main"}, "submitted_by": {"Tester"}}
	request("/submit", task, 303)
	task.Set("git_url", "web.git\napi.git")
	task.Set("profile_id", firstID)
	request("/submit", task, 303)
	for _, stale := range []string{"server", "not-a-profile"} {
		task.Set("profile_id", stale)
		request("/submit", task, 400)
	}
	if len(q.items) != 2 || q.items[0].ProfileID != secondID || q.items[1].ProfileID != firstID || q.items[1].ProfileLabel != "alpha" {
		t.Fatal("review model was not pinned")
	}
	q.items[1].Status = "failed"
	if !strings.Contains(request("/tasks", nil, 200), "profile_id="+firstID) || !strings.Contains(request("/submit?profile_id="+firstID, nil, 200), "selected>alpha") {
		t.Fatal("retry lost model")
	}
	if data, err := os.ReadFile(q.path); err != nil || strings.Contains(string(data), "-secret") || strings.Contains(string(data), "beta.test") {
		t.Fatal("unexpected queue credentials")
	}
	firstRun, err := cfg.forReview(secondID)
	if err != nil {
		t.Fatal(err)
	}
	f = savedProfilesForm(cfg, "test-admin")
	f.Set("default_profile", firstID)
	f.Set("api_key_"+secondID, "rotated-secret")
	f.Set("git_password", "new-git-secret")
	request("/settings", f, 303)
	cfg = q.settings.get()
	if cfg.DefaultProfile != firstID || cfg.GitPassword != "new-git-secret" || cfg.Profiles[0].APIKey != "first-secret" {
		t.Fatal("default switch or independent key rotation failed")
	}
	queued, err := cfg.forReview(q.items[0].ProfileID)
	if err != nil {
		t.Fatal(err)
	}
	env := strings.Join(queued.reviewerEnv(nil), "\n")
	if !strings.Contains(env, "OCR_LLM_MODEL=beta") || !strings.Contains(env, "OCR_LLM_PROTOCOL=anthropic") || !strings.Contains(env, "OCR_LLM_TOKEN=rotated-secret") || strings.Contains(env, "first-secret") || strings.Contains(env, "git-secret") || !strings.Contains(strings.Join(firstRun.reviewerEnv(nil), "\n"), "second-secret") {
		t.Fatal("incorrect credentials after rotation")
	}
	f = savedProfilesForm(cfg, "test-admin")
	f.Set("api_url_"+secondID, "https://another.test")
	if !strings.Contains(request("/settings", f, 200), errSettingsRekey.Error()) {
		t.Fatal("reused old key")
	}
	f.Set("api_key_"+secondID, "another-secret")
	request("/settings", f, 303)
	if _, err := q.settings.get().forReview(secondID); err != errSettingsMissing {
		t.Fatal("silently redirected queued review")
	}
	if !strings.Contains(request("/settings", f, 200), errSettingsMissing.Error()) {
		t.Fatal("stale profile update")
	}
	if !strings.Contains(request("/submit?profile_id="+secondID, nil, 200), errSettingsMissing.Error()) {
		t.Fatal("missing retry warning")
	}
	q.run(context.Background(), q.items[0])
	if q.items[0].Status != "failed" || q.items[0].Error != errSettingsMissing.Error() {
		t.Fatal("stale job should fail before fetching")
	}
	f = savedProfilesForm(q.settings.get(), "test-admin")
	f.Set("default_profile", "")
	request("/settings", f, 303)
	if strings.Contains(strings.Join(q.settings.get().reviewerEnv(nil), "\n"), "OCR_VIEWER_GATEWAY=") {
		t.Fatal("server defaults did not take effect")
	}
}

func TestRotateAdminToken(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OCR_VIEWER_ADMIN_TOKEN", "")
	s := settingsStore{dir: dir}
	original, err := s.adminToken()
	if err != nil {
		t.Fatal(err)
	}
	change := func(current, next, confirm string) error {
		r := httptest.NewRequest("POST", "/settings", nil)
		r.PostForm = url.Values{"action": {"rotate"}, "admin_token": {current}, "new_token": {next}, "confirm_token": {confirm}}
		return s.processForm(r)
	}
	next := "replacement-secret-token"
	if change("bad", next, next) != errSettingsAdmin || change(original, next, "different") != errSettingsToken || change(original, "short", "short") != errSettingsToken {
		t.Fatal("invalid token change accepted")
	}
	if err := change(original, next, next); err != nil {
		t.Fatal(err)
	}
	if token, err := s.adminToken(); err != nil || token != next || change(original, next, next) != errSettingsAdmin {
		t.Fatal("token was not rotated")
	}
	t.Setenv("OCR_VIEWER_ADMIN_TOKEN", "external")
	if change("external", next, next) != errSettingsExternal {
		t.Fatal("environment token is read-only")
	}
	if data, err := os.ReadFile(filepath.Join(dir, "viewer-admin.key")); err != nil || strings.TrimSpace(string(data)) != next {
		t.Fatal("token file changed")
	}
}
