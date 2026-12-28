// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package viewer

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/alibaba/open-code-review/internal/llm"
)

type modelProfile struct {
	ID       string `json:"id"`
	Name     string `json:"name,omitempty"`
	APIURL   string `json:"api_url,omitempty"`
	APIKey   string `json:"api_key,omitempty"`
	Protocol string `json:"protocol,omitempty"`
	Model    string `json:"model,omitempty"`
}

func (p modelProfile) Label() string {
	if p.Name == "" {
		return p.Model
	}
	return p.Name + " · " + p.Model
}

type viewerSettings struct {
	Profiles       []modelProfile `json:"profiles,omitempty"`
	DefaultProfile string         `json:"default_profile,omitempty"`
	GitBase        string         `json:"git_base,omitempty"`
	GitUser        string         `json:"git_user,omitempty"`
	GitPassword    string         `json:"git_password,omitempty"`
	Repositories   string         `json:"repositories,omitempty"`
	CodeRoot       string         `json:"code_root,omitempty"`
}

type settingsStore struct {
	mu      sync.RWMutex
	dir     string
	current viewerSettings
}

func (s *settingsStore) load(dir string) error {
	s.dir = dir
	data, err := os.ReadFile(filepath.Join(dir, "viewer-settings.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var stored struct {
		viewerSettings
		modelProfile
	}
	if err = json.Unmarshal(data, &stored); err != nil {
		return fmt.Errorf("invalid viewer settings")
	}
	cfg := stored.viewerSettings
	// The original settings file stored one gateway at the top level.
	if len(cfg.Profiles) == 0 && (stored.APIURL != "" || stored.APIKey != "" || stored.Model != "") {
		stored.modelProfile.ID = "legacy"
		cfg.Profiles = []modelProfile{stored.modelProfile}
		cfg.DefaultProfile = "legacy"
	}
	if err = cfg.validate(); err != nil {
		return err
	}
	s.current = cfg
	return nil
}

func (s *settingsStore) get() viewerSettings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cfg := s.current
	cfg.Profiles = slices.Clone(cfg.Profiles)
	return cfg
}

func (s *settingsStore) adminToken() (string, error) {
	if token := strings.TrimSpace(os.Getenv("OCR_VIEWER_ADMIN_TOKEN")); token != "" {
		return token, nil
	}
	if s.dir == "" {
		return "", errors.New("settings are unavailable")
	}
	file := filepath.Join(s.dir, "viewer-admin.key")
	data, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		token := rand.Text()
		f, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return "", err
		}
		_, err = f.WriteString(token + "\n")
		if err = errors.Join(err, f.Close()); err != nil {
			return "", errors.Join(err, os.Remove(file))
		}
		return token, nil
	}
	return strings.TrimSpace(string(data)), err
}

func (s *settingsStore) save(cfg viewerSettings) error {
	if err := cfg.validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := s.writePrivate("viewer-settings.json", data); err != nil {
		return err
	}
	s.current = cfg
	return nil
}

func (s *settingsStore) writePrivate(name string, data []byte) error {
	f, err := os.CreateTemp(s.dir, ".viewer-settings-*")
	if err != nil {
		return errSettingsWrite
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if errors.Join(err, f.Close()) != nil || os.Rename(f.Name(), filepath.Join(s.dir, name)) != nil {
		return errSettingsWrite
	}
	return nil
}

func endpoint(raw string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(raw, "#") || strings.Contains(u.Host, "*") || strings.Contains(u.Path, "%") || strings.ContainsAny(u.Path, "\\\r\n\x00") || (u.Path != "" && u.Path != "/" && path.Clean(u.Path) != strings.TrimSuffix(u.Path, "/")) {
		return nil
	}
	return u
}

func (cfg viewerSettings) validate() error {
	if strings.ContainsAny(cfg.GitUser, ":\r\n\x00") || strings.ContainsAny(cfg.GitPassword, "\r\n\x00") {
		return errSettingsInput
	}
	ids, labels := make(map[string]bool), make(map[string]bool)
	for _, p := range cfg.Profiles {
		if !sessionIDRE.MatchString(p.ID) || p.ID == "server" || ids[p.ID] || labels[p.Label()] {
			return errSettingsProfile
		}
		ids[p.ID], labels[p.Label()] = true, true
		if strings.ContainsAny(p.APIKey+p.Model+p.Name, "\r\n\x00") {
			return errSettingsInput
		}
		if endpoint(p.APIURL) == nil || p.APIKey == "" || p.Model == "" {
			return errSettingsLLM
		}
		switch p.Protocol {
		case llm.ProtocolOpenAIChatCompletions, llm.ProtocolOpenAIResponses, llm.ProtocolAnthropic:
		default:
			return errSettingsLLM
		}
	}
	if cfg.DefaultProfile != "" && !ids[cfg.DefaultProfile] {
		return errSettingsMissing
	}
	if cfg.GitBase != "" && endpoint(cfg.GitBase) == nil {
		return errSettingsGit
	}
	if (cfg.GitUser != "") != (cfg.GitPassword != "") || cfg.GitPassword != "" && cfg.GitBase == "" {
		return errSettingsGit
	}
	if cfg.CodeRoot != "" {
		if !filepath.IsAbs(cfg.CodeRoot) || strings.ContainsAny(cfg.CodeRoot, "\r\n\x00") {
			return errSettingsDir
		}
		if info, err := os.Stat(cfg.CodeRoot); err == nil && !info.IsDir() || err != nil && !errors.Is(err, os.ErrNotExist) {
			return errSettingsDir
		}
	}
	for line := range strings.SplitSeq(cfg.Repositories, "\n") {
		if v := strings.TrimSpace(line); v != "" {
			remote := cfg.projectURL(v)
			if validateProjectURL(remote) != nil || strings.ContainsAny(remote, "?#") || strings.HasPrefix(remote, "http") && endpoint(remote) == nil {
				return errSettingsRepos
			}
		}
	}
	return nil
}

func (cfg viewerSettings) projectURL(v string) string {
	if cfg.GitBase != "" && !strings.Contains(v, ":") && !strings.HasPrefix(v, "/") && path.Clean(v) == v && v != ".." && !strings.HasPrefix(v, "../") {
		return strings.TrimRight(cfg.GitBase, "/") + "/" + v
	}
	return v
}

func (cfg viewerSettings) root(fallback string) string {
	if cfg.CodeRoot != "" {
		return cfg.CodeRoot
	}
	return fallback
}

func (s *settingsStore) serverModel() *llm.EndpointPreview {
	if s.dir == "" {
		return nil
	}
	return llm.PreviewEndpoint(filepath.Join(s.dir, "config.json"))
}

func (q *reviewQueue) handleSettings(w http.ResponseWriter, r *http.Request) {
	s := &q.settings
	setNoStore(w)
	if r.Method == http.MethodPost {
		if !sameOriginRequest(r) || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			http.Error(w, errSettingsOrigin.Error()+" Cannot verify the request origin. Reopen Settings and submit from the same address.", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 256<<10)
		if r.ParseForm() != nil {
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}
	}
	err := s.processForm(r)
	switch err {
	case errSettingsAdmin:
		http.Error(w, err.Error()+" Incorrect admin token. Return to Settings and try again.", http.StatusForbidden)
		return
	case errSettingsWrite:
		http.Error(w, err.Error()+" Cannot read or write settings. Check the OCR_HOME directory permissions.", http.StatusServiceUnavailable)
		return
	case nil:
		if r.Method == http.MethodPost {
			saved := "1"
			if r.PostForm.Get("action") == "rotate" {
				saved = "rotated"
			}
			http.Redirect(w, r, forwardedPathPrefix(r)+"/settings?saved="+saved, http.StatusSeeOther)
			return
		}
	}
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	cfg := s.get()
	hasGit := cfg.GitPassword != ""
	cfg.GitPassword = ""
	for i := range cfg.Profiles {
		cfg.Profiles[i].APIKey = ""
	}
	// With no-referrer, browsers can send Origin: null and omit Referer on a form POST.
	w.Header().Set("Referrer-Policy", "same-origin")
	renderTemplate(w, "settings.html", map[string]any{
		"Config": cfg, "NewProfile": modelProfile{}, "HasGit": hasGit, "Error": msg,
		"ServerModel": s.serverModel(), "RepoRoot": q.repoRoot, "Projects": q.projectChoices(r.Context()),
		"Saved":    r.URL.Query().Get("saved") == "1" && r.Method == http.MethodGet,
		"Rotated":  r.URL.Query().Get("saved") == "rotated" && r.Method == http.MethodGet,
		"TokenEnv": strings.TrimSpace(os.Getenv("OCR_VIEWER_ADMIN_TOKEN")) != "",
	})
}

func (s *settingsStore) processForm(r *http.Request) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	token, err := s.adminToken()
	if s.dir == "" || err != nil || token == "" {
		return errSettingsWrite
	}
	if r.Method != http.MethodPost {
		return nil
	}
	value := func(name string) string { return strings.TrimSpace(r.PostForm.Get(name)) }
	if subtle.ConstantTimeCompare([]byte(value("admin_token")), []byte(token)) != 1 {
		return errSettingsAdmin
	}
	if value("action") == "rotate" {
		if strings.TrimSpace(os.Getenv("OCR_VIEWER_ADMIN_TOKEN")) != "" {
			return errSettingsExternal
		}
		next := value("new_token")
		if len([]rune(next)) < 16 || strings.ContainsAny(next, "\r\n\x00") || next == token ||
			next != r.PostForm.Get("new_token") || next != r.PostForm.Get("confirm_token") {
			return errSettingsToken
		}
		return s.writePrivate("viewer-admin.key", []byte(next+"\n"))
	}
	old := s.current
	cfg := viewerSettings{
		GitBase: strings.TrimRight(value("git_base"), "/"), GitUser: value("git_user"), GitPassword: r.PostForm.Get("git_password"),
		Repositories: strings.ReplaceAll(value("repositories"), "\r\n", "\n"), CodeRoot: value("code_root")}
	if err := cfg.readProfiles(r.PostForm, old.Profiles); err != nil {
		return err
	}
	if value("clear_git") == "on" {
		cfg.GitUser, cfg.GitPassword = "", ""
	} else if cfg.GitPassword == "" && old.GitPassword != "" {
		if cfg.GitBase != old.GitBase || cfg.GitUser != old.GitUser {
			return errSettingsRekey
		}
		cfg.GitPassword = old.GitPassword
	}
	return s.save(cfg)
}

func (cfg *viewerSettings) readProfiles(form url.Values, saved []modelProfile) error {
	read := func(id string) modelProfile {
		field := func(name string) string {
			if id != "" {
				name += "_" + id
			}
			return strings.TrimSpace(form.Get(name))
		}
		return modelProfile{ID: id, Name: field("profile_name"), Model: field("model"), APIKey: field("api_key"),
			APIURL: strings.TrimRight(field("api_url"), "/"), Protocol: field("protocol")}
	}
	cfg.DefaultProfile = form.Get("default_profile")
	if len(form["profile_id"]) != len(saved) {
		return errSettingsMissing
	}
	for i, old := range saved {
		if form["profile_id"][i] != old.ID {
			return errSettingsMissing
		}
		if form.Get("remove_"+old.ID) == "on" {
			if cfg.DefaultProfile == old.ID {
				cfg.DefaultProfile = ""
			}
			continue
		}
		p := read(old.ID)
		if p.APIKey == "" {
			if p.APIURL != old.APIURL {
				return errSettingsRekey
			}
			p.APIKey = old.APIKey
		}
		// A queued review can pick up a rotated key, but must never be
		// silently redirected to a different endpoint or model.
		if p.APIURL != old.APIURL || p.Protocol != old.Protocol || p.Model != old.Model {
			p.ID = rand.Text()
			if cfg.DefaultProfile == old.ID {
				cfg.DefaultProfile = p.ID
			}
		}
		cfg.Profiles = append(cfg.Profiles, p)
	}
	p := read("")
	if p.APIURL != "" || p.APIKey != "" || p.Model != "" || p.Name != "" || form.Get("make_default") == "on" {
		p.ID = rand.Text()
		// An explicit empty default keeps the server model selected.
		if len(cfg.Profiles) == 0 && !form.Has("default_profile") || form.Get("make_default") == "on" {
			cfg.DefaultProfile = p.ID
		}
		cfg.Profiles = append(cfg.Profiles, p)
	}
	return nil
}

// forReview keeps only the selected gateway in the worker's configuration.
func (cfg viewerSettings) forReview(id string) (viewerSettings, error) {
	if id == "" {
		id = cfg.DefaultProfile
	}
	if id == "" || id == "server" {
		cfg.Profiles, cfg.DefaultProfile = nil, ""
		return cfg, nil
	}
	for _, p := range cfg.Profiles {
		if p.ID == id {
			cfg.Profiles, cfg.DefaultProfile = []modelProfile{p}, id
			return cfg, nil
		}
	}
	return viewerSettings{}, errSettingsMissing
}

type settingsKey struct{}

func runSettings(ctx context.Context) viewerSettings {
	cfg, _ := ctx.Value(settingsKey{}).(viewerSettings)
	return cfg
}

func childEnv(inheritModel bool) []string {
	env := os.Environ()
	out := env[:0]
	for _, entry := range env {
		k, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(k) {
		case "OCR_VIEWER_ADMIN_TOKEN", "OCR_VIEWER_JOINT_REVIEW", "OCR_VIEWER_GATEWAY":
			continue
		case "OCR_LLM_URL", "OCR_LLM_TOKEN", "OCR_LLM_MODEL", "OCR_LLM_PROTOCOL", "OCR_LLM_AUTH_HEADER", "OCR_LLM_EXTRA_HEADERS":
			if !inheritModel {
				continue
			}
		}
		out = append(out, entry)
	}
	return out
}

func (cfg viewerSettings) reviewerEnv(projects []reviewProject) []string {
	env := childEnv(cfg.DefaultProfile == "")
	if len(projects) > 0 {
		names := make([]string, len(projects))
		for i, p := range projects {
			names[i] = p.snapshotName()
		}
		list, _ := json.Marshal(names)
		env = append(env, "OCR_VIEWER_JOINT_REVIEW="+string(list))
	}
	for _, p := range cfg.Profiles {
		if p.ID == cfg.DefaultProfile {
			env = append(env, "OCR_VIEWER_GATEWAY=1", "OCR_LLM_URL="+p.APIURL, "OCR_LLM_TOKEN="+p.APIKey, "OCR_LLM_MODEL="+p.Model, "OCR_LLM_PROTOCOL="+p.Protocol, "OCR_LLM_AUTH_HEADER=", "OCR_LLM_EXTRA_HEADERS=")
			break
		}
	}
	return env
}

func runRemoteGit(ctx context.Context, remote string, args ...string) error {
	cmd := exec.CommandContext(ctx, "git", args...)
	cfg := runSettings(ctx)
	cmd.Env = cfg.gitEnv(remote)
	if out, err := cmd.CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		message := strings.TrimSpace(string(out))
		if cfg.GitPassword != "" {
			for _, secret := range []string{base64.StdEncoding.EncodeToString([]byte(cfg.GitUser + ":" + cfg.GitPassword)), cfg.GitPassword} {
				message = strings.ReplaceAll(message, secret, "[redacted]")
			}
		}
		return fmt.Errorf("git: %s", message)
	}
	return nil
}

func (cfg viewerSettings) gitEnv(remote string) []string {
	env := append(childEnv(false), "GIT_TERMINAL_PROMPT=0", "GCM_INTERACTIVE=never")
	if cfg.GitPassword == "" {
		return env
	}
	base, u := endpoint(cfg.GitBase), endpoint(remote)
	if base == nil || u == nil || base.Scheme != u.Scheme || !strings.EqualFold(base.Host, u.Host) {
		return env
	}
	prefix := strings.TrimRight(base.Path, "/")
	if u.Path != prefix && !strings.HasPrefix(u.Path, prefix+"/") {
		return env
	}
	// Scope the header to this repository. Never persist it in the remote or pass it as a command argument.
	auth := base64.StdEncoding.EncodeToString([]byte(cfg.GitUser + ":" + cfg.GitPassword))
	n, _ := strconv.Atoi(os.Getenv("GIT_CONFIG_COUNT"))
	return append(env, fmt.Sprintf("GIT_CONFIG_COUNT=%d", n+2),
		fmt.Sprintf("GIT_CONFIG_KEY_%d=http.%s.extraHeader", n, u.String()), fmt.Sprintf("GIT_CONFIG_VALUE_%d=Authorization: Basic %s", n, auth),
		fmt.Sprintf("GIT_CONFIG_KEY_%d=http.followRedirects", n+1), fmt.Sprintf("GIT_CONFIG_VALUE_%d=false", n+1))
}
