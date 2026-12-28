// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package viewer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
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

func TestSettingsFormOrigin(t *testing.T) {
	const origin = "http://192.0.2.10:5483"
	t.Setenv("OCR_VIEWER_ADMIN_TOKEN", "test-admin")
	q := &reviewQueue{settings: settingsStore{dir: t.TempDir()}}
	store := &q.settings
	handler := securityHeaders(forwardedPrefixHTML(http.HandlerFunc(q.handleSettings)))
	request := func(form url.Values, source, site string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, origin+"/settings", nil)
		if form != nil {
			req = httptest.NewRequest(http.MethodPost, origin+"/settings", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("Origin", source)
			if site != "" {
				req.Header.Set("Sec-Fetch-Site", site)
			}
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		return w
	}
	form := url.Values{"admin_token": {"test-admin"}, "git_base": {"https://git.example.test"}}
	checkForm := func(w *httptest.ResponseRecorder) {
		t.Helper()
		if w.Code != http.StatusOK || w.Header().Get("Referrer-Policy") != "same-origin" {
			t.Fatalf("settings form: status %d, Referrer-Policy %q", w.Code, w.Header().Get("Referrer-Policy"))
		}
	}
	checkForm(request(nil, "", ""))
	for _, tc := range []struct{ origin, site string }{
		{"null", ""},
		{"https://other.example.test", ""},
		{origin, "cross-site"},
	} {
		w := request(form, tc.origin, tc.site)
		if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), errSettingsOrigin.Error()) || store.get().GitBase != "" {
			t.Fatalf("unexpected result for origin %q, site %q: %d", tc.origin, tc.site, w.Code)
		}
	}
	form.Set("git_base", "invalid")
	checkForm(request(form, origin, "same-origin"))
	form.Set("git_base", "https://git.example.test")
	if w := request(form, origin, ""); w.Code != http.StatusSeeOther || store.get().GitBase != form.Get("git_base") {
		t.Fatalf("could not save settings from the same origin: %d", w.Code)
	}
}

func TestSettingsInheritServerDefaults(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OCR_HOME", dir)
	t.Setenv("OCR_VIEWER_ADMIN_TOKEN", "admin-fixture")
	t.Setenv("OCR_LLM_URL", "https://env.test/v1")
	t.Setenv("OCR_LLM_TOKEN", "private-env-key")
	t.Setenv("OCR_LLM_PROTOCOL", "openai")
	t.Setenv("OCR_LLM_MODEL", "env-model")
	t.Setenv("OCR_LLM_TIMEOUT", "")
	t.Setenv("OCR_LLM_EXTRA_HEADERS", "")
	root := filepath.Join(dir, "repos")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	jointGit(t, root, "init", "web")
	jointGit(t, filepath.Join(root, "web"), "remote", "add", "origin", "https://git.test/team/web.git")
	q := &reviewQueue{repoRoot: root, items: []ReviewSubmission{
		{GitURL: "https://git.test/team/api.git", RepoDir: filepath.Join(dir, "custom", "api")},
		{GitURL: "https://git.test/team/other.git?token=private-query", RepoDir: filepath.Join(dir, "other")},
	}}
	start := func(q *reviewQueue) *httptest.Server {
		t.Helper()
		if err := q.settings.load(dir); err != nil {
			t.Fatal(err)
		}
		mux := http.NewServeMux()
		mux.HandleFunc("/settings", q.handleSettings)
		mux.HandleFunc("/submit", func(w http.ResponseWriter, r *http.Request) { handleReviewSubmissions(w, r, q) })
		srv := httptest.NewServer(securityHeaders(forwardedPrefixHTML(mux)))
		t.Cleanup(srv.Close)
		return srv
	}
	srv := start(q)
	page := func(path string) string {
		t.Helper()
		resp, err := srv.Client().Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		body := string(data)
		if err != nil || resp.StatusCode != http.StatusOK || strings.Contains(body, "private-") || strings.Contains(body, "admin-fixture") {
			t.Fatalf("%s failed or exposed a secret", path)
		}
		return body
	}
	save := func(form url.Values) {
		t.Helper()
		r, err := http.NewRequest(http.MethodPost, srv.URL+"/settings", strings.NewReader(form.Encode()))
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("Origin", srv.URL)
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := srv.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK || resp.Request.URL.Query().Get("saved") != "1" {
			t.Fatalf("save failed: %d", resp.StatusCode)
		}
	}
	settings := page("/settings")
	for _, want := range []string{"env-model", "https://env.test", "OCR environment", root, "team/api.git", "team/web.git", q.items[0].RepoDir, `name="default_profile" value=""`} {
		if !strings.Contains(settings, want) {
			t.Errorf("missing inherited value %q", want)
		}
	}
	settingsPath := filepath.Join(dir, "viewer-settings.json")
	if _, err := os.Stat(settingsPath); !os.IsNotExist(err) {
		t.Fatal("viewing defaults wrote a settings file")
	}
	if body := page("/submit"); !strings.Contains(body, "env-model") || strings.Contains(body, "env.test") {
		t.Fatal("submission should show the inherited name only")
	}
	configPath := filepath.Join(dir, "config.json")
	const config = `{"provider":"gateway","custom_providers":{"gateway":{"model":"config-model","protocol":"openai-responses","url":"https://api.test/private-path","api_key":"private-file-key","extra_headers":{"X-Extra":"private-header"}}}}`
	if err := os.WriteFile(configPath, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	form := savedProfilesForm(viewerSettings{}, "admin-fixture")
	form.Set("git_base", "https://git.test/team")
	form.Set("git_user", "tester")
	form.Set("git_password", "private-git-password")
	form.Set("repositories", "web.git")
	save(form)
	data, err := os.ReadFile(settingsPath)
	if err != nil || strings.Contains(string(data), "private-file") || strings.Contains(string(data), "private-env") || strings.Contains(string(data), "api.test") || strings.Contains(string(data), "api.git") || strings.Contains(string(data), "code_root") {
		t.Fatal("inherited settings were persisted")
	}
	srv.Close()
	q = &reviewQueue{repoRoot: root, items: q.items}
	srv = start(q)
	settings = page("/settings")
	if !strings.Contains(settings, "config-model") || !strings.Contains(settings, "https://api.test") || strings.Contains(settings, "env-model") || strings.Count(settings, "team/web.git") != 1 {
		t.Fatal("config priority or repository deduplication lost on restart")
	}
	form = savedProfilesForm(q.settings.get(), "admin-fixture")
	form.Set("model", "web-model")
	form.Set("api_url", "https://web.test/v1")
	form.Set("api_key", "private-web-key")
	form.Set("protocol", "openai")
	save(form)
	cfg := q.settings.get()
	if len(cfg.Profiles) != 1 || cfg.DefaultProfile != "" || cfg.GitPassword != "private-git-password" || !strings.Contains(page("/submit"), "config-model") {
		t.Fatal("a new alternative replaced the server default or lost Git credentials")
	}
	form = savedProfilesForm(cfg, "admin-fixture")
	form.Set("default_profile", cfg.Profiles[0].ID)
	save(form)
	if body := page("/submit"); strings.Contains(body, "config-model") || !strings.Contains(body, "selected>web-model") {
		t.Fatal("explicit viewer selection did not win")
	}
	form.Set("default_profile", "")
	form.Set("clear_git", "on")
	save(form)
	if !strings.Contains(page("/submit"), "config-model") || q.settings.get().GitPassword != "" {
		t.Fatal("failed to restore server settings")
	}
	if data, err := os.ReadFile(configPath); err != nil || string(data) != config {
		t.Fatal("server configuration modified")
	}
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
		q.handleSettings(rr, req)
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

func TestTaskModelFollowsRecordedSession(t *testing.T) {
	home := t.TempDir()
	t.Setenv("OCR_HOME", home)
	t.Setenv("OCR_LLM_URL", "https://gateway.test/v1")
	t.Setenv("OCR_LLM_MODEL", "queued-model")
	t.Setenv("OCR_LLM_PROTOCOL", "openai")
	t.Setenv("OCR_LLM_TOKEN", "private-fixture")
	t.Setenv("OCR_LLM_TIMEOUT", "")
	t.Setenv("OCR_LLM_EXTRA_HEADERS", "")
	q := &reviewQueue{path: filepath.Join(home, "tasks.json"), repoRoot: filepath.Join(home, "repos")}
	q.dispatchOnce.Do(func() {})
	if err := q.settings.load(home); err != nil {
		t.Fatal(err)
	}
	if err := q.submit(ReviewSubmission{GitURL: "https://example.test/web.git", TargetBranch: "topic", BaseBranch: "main", SubmittedBy: "tester"}); err != nil {
		t.Fatal(err)
	}
	item := q.items[0]
	if item.ProfileLabel != "queued-model" || item.ProfileID != "server" {
		t.Fatal("missing server model at submission")
	}
	id := "run-1"
	file, err := session.SessionFilePath(item.RepoDir, id)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(reviewSessionStart{Type: "session_start", SessionID: id, CWD: item.RepoDir, Model: "actual-model"})
	if err := os.WriteFile(file, data, 0600); err != nil {
		t.Fatal(err)
	}
	q.update(item.ID, "running", id, "")
	t.Setenv("OCR_LLM_MODEL", "new-default")
	w := httptest.NewRecorder()
	handleReviewSubmissions(w, httptest.NewRequest("GET", "/tasks", nil), q)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "actual-model") || strings.Contains(w.Body.String(), "private-fixture") {
		t.Fatal("task page did not use the session model")
	}
	item.SessionID, item.Status, item.ProfileLabel = id, "success", ""
	item.restoreSessionDetails()
	if item.ProfileLabel != "actual-model" {
		t.Fatal("old server task lost its model")
	}
	item.ProfileID, item.ProfileLabel = "custom", "alias"
	item.readSessionModel()
	if item.ProfileLabel != "alias" {
		t.Fatal("custom profile overwritten")
	}
	item.ProfileID, item.ProfileLabel, item.SessionID = "server", "", "missing"
	item.restoreSessionDetails()
	if item.ProfileLabel != "" {
		t.Fatal("assigned current model to an unknown session")
	}
}

func TestChainReportCollapsedAndBilingual(t *testing.T) {
	flow := model.CallChain{
		Name: "Order <entry>", NameZH: "\u4e0b\u5355 <entry>", Status: "unverified", Covered: []string{"web/a.ts"},
		Conclusion: "Route unknown", ConclusionZH: "\u8def\u7531\u672a\u77e5",
		Gap:    &model.ChainGap{Kind: "runtime", SearchText: "sendOrder", NextStep: "Check <route>", NextStepZH: "\u68c0\u67e5 <route>"},
		Steps:  []model.CallStep{{Path: "web/a.ts", Line: 9, Action: "Send", ActionZH: "\u53d1\u9001", Quote: "sendOrder(a < b)", Via: "/order"}},
		Checks: map[string]string{"contracts": "Matched", "state": "Single language"}, ChecksZH: map[string]string{"contracts": "\u4e00\u81f4"},
	}
	line := func() string {
		raw, _ := json.Marshal(flow)
		record, _ := json.Marshal(map[string]any{"type": "tool_call", "tool_name": model.ChainTool, "ok": true, "arguments": string(raw)})
		return string(record)
	}
	first := line()
	flow = model.CallChain{Name: "Old flow", Status: "issue", Covered: []string{"api/b.go"}, Steps: []model.CallStep{{Path: "api/b.go", Line: 7}}, Checks: map[string]string{"state": "Legacy check"}}
	root := sessionFixture(t, `{"type":"session_start","joint_projects":["web","api"]}`, first, line(), fixtureEnd)
	for _, lang := range []string{"", "zh-CN", "en"} {
		var out strings.Builder
		if lang == "" {
			w := httptest.NewRecorder()
			handleSession(w, httptest.NewRequest("GET", "/r/repo/sess1", nil), root, "repo", "sess1")
			out.WriteString(w.Body.String())
		} else if err := ExportSessionWithLanguage(&out, root, "repo", "sess1", lang); err != nil {
			t.Fatal(err)
		}
		if lang != "" && !strings.Contains(out.String(), `<html lang="`+lang+`">`) {
			t.Fatalf("wrong export language %q", lang)
		}
		_, report, found := strings.Cut(out.String(), `<details class="token-summary chain-report" id="call-chains">`)
		summary, body, _ := strings.Cut(report, "</summary>")
		if !found || !strings.Contains(summary, "</strong> 2") || !strings.Contains(summary, "</strong> 1") || strings.Count(body, `<details class="chain-flow">`) != 2 {
			t.Fatalf("missing collapsed report, counts or flows for %q", lang)
		}
		for _, want := range []string{
			`lang="en">Order &lt;entry&gt;`, `lang="zh-CN">` + "\u4e0b\u5355 &lt;entry&gt;", "Route unknown", "\u8def\u7531\u672a\u77e5", "Check &lt;route&gt;", "\u68c0\u67e5 &lt;route&gt;",
			"Send", "\u53d1\u9001", "Matched", "\u4e00\u81f4", "<code>web/a.ts:9</code>", "<code>/order</code>", "<code>sendOrder(a &lt; b)</code>", "<code>sendOrder</code>",
			"data-chain-original>Single language", "data-chain-original>Old flow", "data-chain-original>Legacy check",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("language %q: missing %q", lang, want)
			}
		}
	}
}

func TestChainFollowUpCountsAndHistory(t *testing.T) {
	r := &chainReport{Projects: []string{"web", "api"}}
	flow := model.CallChain{Name: "orders", Status: "unverified", Covered: []string{"web/a.ts"}, Steps: []model.CallStep{{Path: "web/a.ts", Line: 1}}}
	add := func(name string, ok bool) {
		raw, _ := json.Marshal(flow)
		r.read("tool_call", map[string]any{"tool_name": name, "ok": ok, "arguments": string(raw)})
	}
	manifest := &session.RunManifest{TerminalState: session.StateComplete, Coverage: session.Coverage{Selected: []session.CoverageItem{{Path: "web/a.ts"}}}}
	for i, kind := range model.ChainGapKinds {
		flow.Steps[0].Line = i + 1
		flow.Gap = nil
		add(model.ChainTool, true)
		add(model.ChainTool, true)
		flow.Gap = &model.ChainGap{SearchText: "sendOrder", Kind: kind, NextStep: "check <route>"}
		add(model.ChainGapTool, true)
		add(model.ChainGapTool, true)
	}
	flow.Steps[0].Previous = true
	flow.Gap = nil
	add(model.ChainTool, true)
	flow.Gap = &model.ChainGap{Kind: "source"}
	add(model.ChainGapTool, false)
	r.finish(manifest)
	if !r.Incomplete || len(r.Flows) != 4 || r.Unverified != 4 || len(r.Missing) != 0 || len(r.GapCounts) != 4 {
		t.Fatalf("inconsistent summary: %+v", r)
	}
	for _, kind := range []string{"source", "external", "runtime", "unclassified"} {
		if r.GapCounts[kind] != 1 || !strings.Contains(r.Notice, chainLabel(kind)) {
			t.Fatal(kind, r.Notice)
		}
	}
	rr := httptest.NewRecorder()
	renderTemplate(rr, "session.html", sessionPageData{Session: &ViewSession{Chains: r}})
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), "check &lt;route&gt;") || !strings.Contains(rr.Body.String(), "sendOrder") {
		t.Fatal("missing or unescaped follow-up details")
	}
	flow.Gap, flow.Status = nil, "issue"
	flow.Steps = append(flow.Steps, model.CallStep{Path: "api/b.go", Line: 7})
	add(model.ChainTool, true)
	add(model.ChainTool, true)
	r.finish(manifest)
	if !r.Incomplete || r.Unverified != 3 || r.GapCounts["unclassified"] != 0 || len(r.Flows) != 4 {
		t.Fatal("resolved unrelated evidence", r)
	}
	flow.Steps[0].Previous = false
	for i := 1; i <= 3; i++ {
		flow.Steps[0].Line = i
		add(model.ChainTool, true)
	}
	r.finish(manifest)
	if r.Incomplete || r.Unverified != 0 || r.Notice != "" || len(r.Flows) != 4 {
		t.Fatal("validated follow-up did not clear gaps", r)
	}
}

func TestJointReviewPendingChainsAndBilingualFindings(t *testing.T) {
	lines := []string{`{"type":"session_start","sessionId":"sess1","cwd":"/demo","joint_projects":["web","api","events"]}`}
	add := func(rec map[string]any) {
		raw, err := json.Marshal(rec)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, string(raw))
	}
	m := session.RunManifest{SchemaVersion: session.ManifestSchemaVersion, TerminalState: session.StateComplete}
	for i := range 74 {
		m.Coverage.Selected = append(m.Coverage.Selected, session.CoverageItem{Path: fmt.Sprintf("web/%d.ts", i)})
	}
	m.Coverage.Completed = m.Coverage.Selected
	m.Coverage.Excluded = make([]session.ExcludedItem, 3)
	for i := range 206 {
		path := m.Coverage.Selected[i%74].Path
		flow := model.CallChain{Name: fmt.Sprintf("flow %d", i), Status: "verified", Covered: []string{path}, Steps: []model.CallStep{{Path: path, Line: i + 1}, {Path: "api/b.go", Line: 2}, {Path: "events/c.go", Line: 3}}}
		if i < 46 {
			flow.Status = "unverified"
			kind := "runtime"
			if i < 4 {
				kind = "source"
			} else if i < 18 {
				kind = "external"
			}
			flow.Gap = &model.ChainGap{Kind: kind}
		}
		raw, _ := json.Marshal(flow)
		add(map[string]any{"type": "tool_call", "tool_name": model.ChainTool, "ok": true, "arguments": string(raw)})
	}
	cm := model.LlmComment{Path: "web/0.ts", Content: "\u9000\u6b3e <sku>", ContentEN: "Refund <sku>", PendingConfirmation: "\u786e\u8ba4", PendingConfirmationEN: "Confirm gift", ExistingCode: "getCode()", SuggestionCode: "isGift()", Severity: "medium"}
	add(map[string]any{"type": "review_item_done", "filePath": cm.Path, "comments": []model.LlmComment{cm}})
	add(map[string]any{"type": "session_end", "run_manifest": m})
	root := sessionFixture(t, lines...)
	view, err := LoadSession(root, "repo", "sess1")
	if err != nil {
		t.Fatal(err)
	}
	if view.Summary.TerminalState != "complete" || view.Summary.CompletedCount != 74 || view.Chains.State != "pending" || len(view.Chains.Flows) != 206 || view.Chains.Unverified != 46 || view.Chains.Excluded != 3 || !reflect.DeepEqual(view.Chains.GapCounts, map[string]int{"source": 4, "runtime": 28, "external": 14}) {
		t.Fatalf("incorrect review or chain status: %s %+v", view.Summary.TerminalState, view.Summary.ChainStatus)
	}
	cm.ID = "1"
	if got := toLlmComments(view.Comments); len(got) != 1 || !reflect.DeepEqual(got[0], cm) {
		t.Fatalf("changed finding: %+v", got)
	}
	progress := httptest.NewRecorder()
	handleSessionProgress(progress, httptest.NewRequest("GET", "/", nil), root, "repo", "sess1")
	var data map[string]any
	if json.Unmarshal(progress.Body.Bytes(), &data) != nil || data["state"] != "complete" || data["chain_state"] != "pending" || data["unverified"] != float64(46) || data["findings"] != float64(1) {
		t.Fatal(progress.Body.String())
	}
	list := httptest.NewRecorder()
	handleSessions(list, httptest.NewRequest("GET", "/r/repo", nil), root, "repo")
	if !strings.Contains(list.Body.String(), "sess1#call-chains") || !strings.Contains(list.Body.String(), view.Chains.Label()+" 46") {
		t.Fatal("chain status missing from list")
	}
	for _, lang := range []string{"zh-CN", "en"} {
		var out strings.Builder
		if err := ExportSessionWithLanguage(&out, root, "repo", "sess1", lang); err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{`lang="zh-CN">` + "\u9000\u6b3e &lt;sku&gt;", `lang="en">Refund &lt;sku&gt;`, `lang="en">Confirm gift`, `getCode()`, `isGift()`, `chain-pending`} {
			if !strings.Contains(out.String(), want) {
				t.Errorf("missing %s in %s", want, lang)
			}
		}
		if strings.Count(out.String(), `class="comment-card"`) != 1 {
			t.Error("duplicated finding")
		}
		out.Reset()
		if err := ExportSessionMarkdownWithLanguage(&out, root, "repo", "sess1", lang); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(out.String(), cm.ContentEN) != (lang == "en") || strings.Contains(out.String(), cm.Content) != (lang == "zh-CN") || strings.Contains(out.String(), cm.PendingConfirmationEN) != (lang == "en") {
			t.Fatal("wrong markdown language")
		}
		request := httptest.NewRequest("GET", "/?before=sess1&after=sess1&lang="+lang, nil)
		md := httptest.NewRecorder()
		handleCompareFormat(md, request, root, "repo", false, true)
		if text := md.Body.String(); strings.Contains(text, cm.ContentEN) != (lang == "en") || strings.Contains(text, cm.Content) != (lang == "zh-CN") || strings.Contains(text, cm.PendingConfirmationEN) != (lang == "en") || !strings.Contains(text, cm.SuggestionCode) {
			t.Fatalf("wrong comparison language: %s", text)
		}
		html := httptest.NewRecorder()
		handleCompareFormat(html, request, root, "repo", true, false)
		if text := html.Body.String(); !strings.Contains(text, `<html lang="`+lang+`">`) || !strings.Contains(text, "window.ocrT") || !strings.Contains(text, "Confirm gift") || !strings.Contains(text, ">ID 1</span>") {
			t.Fatal("missing localized comparison HTML")
		}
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
	for _, status := range []string{"verified", "unverified", "local", "invalid", "missing", "omitted", "repaired", "unrelated", "partial", "failed"} {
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
		enc.Encode(map[string]any{"type": "session_start", "sessionId": id, "cwd": repo, "joint_projects": projects, "model": "historical"})
		if status == "repaired" || status == "unrelated" {
			flow.Status = "unverified"
			gap, _ := json.Marshal(flow)
			enc.Encode(map[string]any{"type": "tool_call", "tool_name": model.ChainTool, "ok": true, "arguments": string(gap)})
			flow.Status = "verified"
			if status == "unrelated" {
				flow.Steps[0].Previous = true
			}
			data, _ = json.Marshal(flow)
		}
		enc.Encode(map[string]any{"type": "tool_call", "tool_name": model.ChainTool, "ok": false, "arguments": string(data)})
		enc.Encode(map[string]any{"type": "tool_call", "tool_name": model.ChainTool, "ok": true, "arguments": string(data)})
		enc.Encode(map[string]any{"type": "session_end", "run_manifest": m})
		if err = os.WriteFile(file, []byte(lines.String()), 0600); err != nil {
			t.Fatal(err)
		}
		view, err := readSession(strings.NewReader(lines.String()), id)
		complete := status == "verified" || status == "repaired"
		if err != nil || view.Chains == nil || view.Chains.Incomplete == complete {
			t.Fatalf("invalid report %s %+v %v", status, view.Chains, err)
		}
		summary, err := peekSession(file)
		pending := status == "unverified" || status == "unrelated"
		wantIncomplete := !complete && !pending && status != "failed"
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
		if wantIncomplete && (q.items[0].Error == chainNotice || q.items[0].Error == "" || q.items[0].Error != view.Chains.Notice) {
			t.Fatalf("missing reason for %s: %s", status, q.items[0].Error)
		}
		if pending {
			chains := summary.ChainStatus
			if summary.TerminalState != "complete" || chains == nil || chains.State != "pending" || chains.Unverified != 1 || chains.Notice == "" || q.items[0].Status != "success" || q.items[0].Error != "" || !reflect.DeepEqual(q.items[0].ChainStatus, chains) {
				t.Fatalf("unexpected pending outcome for %s: %+v %+v", status, chains, q.items[0])
			}
			if !strings.Contains(rr.Body.String(), `meta-status status-complete`) || !strings.Contains(rr.Body.String(), `status-pill chain-pending`) || strings.Contains(rr.Body.String(), incompleteLabel) {
				t.Fatal("review completion must be distinct from pending verification")
			}
			w := httptest.NewRecorder()
			handleReviewSubmissions(w, httptest.NewRequest("GET", "/tasks", nil), q)
			for _, want := range []string{chains.Label(), chains.Notice, "session/" + id + "#call-chains", "submit?project="} {
				if !strings.Contains(w.Body.String(), want) {
					t.Fatalf("missing pending task detail %q", want)
				}
			}
			old := item
			old.Status, old.SessionID, old.Error = "incomplete", id, chains.Notice
			old.restoreSessionDetails()
			if old.Status != "success" || old.Error != "" || !reflect.DeepEqual(old.ChainStatus, chains) {
				t.Fatalf("categorized historical notice was not restored: %+v", old)
			}
		}
		if status == "missing" || status == "omitted" {
			if !strings.Contains(rr.Body.String(), "meta-status status-complete") || summary.TerminalState != "incomplete" {
				t.Fatal("missing chain evidence changed the file review outcome")
			}
			want := map[string]string{"missing": "web/a.ts", "omitted": "billing"}[status]
			w := httptest.NewRecorder()
			handleReviewSubmissions(w, httptest.NewRequest("GET", "/tasks", nil), q)
			if !strings.Contains(w.Body.String(), want) || !strings.Contains(w.Body.String(), "session/"+id+"#call-chains") {
				t.Fatalf("missing task details for %s", status)
			}
		}
		if status == "repaired" || status == "unrelated" {
			old := item
			old.Status, old.Error, old.SessionID, old.ProfileID = "incomplete", chainNotice, id, "server"
			old.restoreSessionDetails()
			if old.Status != q.items[0].Status || old.Error != q.items[0].Error || old.ProfileLabel != "historical" {
				t.Fatalf("inconsistent historical task for %s: %+v", status, old)
			}
		}
		if status == "unverified" {
			old := item
			old.Status, old.SessionID, old.Error = "incomplete", id, "未验证链路 68" // allow-non-english: historical viewer summary
			old.restoreSessionDetails()
			if old.Status != "success" || old.Error != "" || old.ChainStatus == nil || !strings.Contains(old.ChainStatus.Notice, chainLabel("unclassified")) {
				t.Fatalf("unexpected legacy gap update: %s", old.Error)
			}
			old.Status, old.ChainStatus, old.Error = "incomplete", nil, "未验证链路 1 · 缺少跨项目调用证据，无法确认上下游是否一致。" // allow-non-english: historical viewer summary
			old.restoreSessionDetails()
			if old.Status != "success" || old.Error != "" || !reflect.DeepEqual(old.ChainStatus, summary.ChainStatus) {
				t.Fatal("lost legacy pending cross-project trace")
			}
			old.Status, old.ChainStatus, old.Error = "incomplete", nil, "review timed out"
			old.restoreSessionDetails()
			if old.Status != "incomplete" || old.ChainStatus != nil || old.Error != "review timed out" {
				t.Fatal("overwrote an unrelated failure")
			}
		}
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
			q.handleSettings(w, r)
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
