// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package viewer

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"

	"github.com/alibaba/open-code-review/internal/model"
	"github.com/alibaba/open-code-review/internal/session"
)

type chainReport struct {
	Flows           []model.CallChain
	Missing         []string
	Incomplete      bool
	CrossProject    bool
	Unverified      int
	Projects        []string
	MissingProjects []string
	Selected        int
	Excluded        int
	Invalid         bool
	Notice          string
}

// A matching name alone cannot disambiguate flows in concurrent review groups.
func resolvesChain(next, gap model.CallChain) bool {
	if gap.Status != "unverified" || strings.TrimSpace(gap.Name) == "" || next.Name != gap.Name {
		return false
	}
	for _, file := range gap.Covered {
		if !slices.Contains(next.Covered, file) {
			return false
		}
	}
	for _, old := range gap.Steps {
		if !slices.ContainsFunc(next.Steps, func(step model.CallStep) bool {
			return old.Path == step.Path && old.Line == step.Line && old.Previous == step.Previous
		}) {
			return false
		}
	}
	return true
}

func (r *chainReport) add(raw string) {
	var flow model.CallChain
	if json.Unmarshal([]byte(raw), &flow) != nil || len(flow.Covered) == 0 || len(flow.Steps) == 0 {
		r.Invalid = true
		return
	}
	switch flow.Status {
	case "verified", "issue":
		r.CrossProject = true
		if r.Unverified > 0 {
			before := len(r.Flows)
			r.Flows = slices.DeleteFunc(r.Flows, func(gap model.CallChain) bool { return resolvesChain(flow, gap) })
			r.Unverified -= before - len(r.Flows)
		}
	case "local":
	case "unverified":
		r.Unverified++
	default:
		r.Invalid = true
		return
	}
	r.Flows = append(r.Flows, flow)
}

func (r *chainReport) finish(m *session.RunManifest) {
	r.Missing, r.MissingProjects = nil, nil
	covered := make(map[string]bool)
	seen := make(map[string]bool)
	for _, flow := range r.Flows {
		for _, step := range flow.Steps {
			project, _, _ := strings.Cut(step.Path, "/")
			seen[project] = true
		}
		for _, file := range flow.Covered {
			covered[file] = true
		}
	}
	for _, name := range r.Projects {
		if !seen[name] {
			r.MissingProjects = append(r.MissingProjects, name)
		}
	}
	if m != nil {
		for _, item := range m.Coverage.Selected {
			if !covered[item.Path] {
				r.Missing = append(r.Missing, item.Path)
			}
		}
		r.Selected = len(m.Coverage.Selected)
		r.Excluded = len(m.Coverage.Excluded)
	}
	r.Incomplete = r.Invalid || !r.CrossProject || r.Selected == 0 || len(r.MissingProjects) > 0 ||
		len(r.Missing) > 0 || r.Unverified > 0 || m == nil || m.TerminalState != session.StateComplete ||
		m.RunFailure != nil || len(m.Coverage.Waived) > 0 || len(m.Coverage.Failed) > 0
	if r.Incomplete {
		r.Notice = r.gapNotice(m)
	}
}

// An assistant request may still be rejected. Count only accepted tool records.
func (r *chainReport) read(typ string, rec map[string]any) *chainReport {
	if typ == "session_start" {
		if projects, ok := rec["joint_projects"].([]any); ok {
			r = &chainReport{}
			for _, p := range projects {
				if name, ok := p.(string); ok {
					r.Projects = append(r.Projects, name)
				}
			}
		}
	}
	if r != nil && typ == "tool_call" && rec["tool_name"] == model.ChainTool && rec["ok"] == true {
		raw, _ := rec["arguments"].(string)
		r.add(raw)
	}
	return r
}

func (r *chainReport) apply(summary *SessionSummary) {
	if r == nil {
		return
	}
	r.finish(summary.RunManifest)
	summary.chainGap = r.Notice
	if r.Incomplete && summary.RunManifest != nil && summary.RunManifest.RunFailure == nil && summary.RunManifest.TerminalState != session.StateFailed {
		summary.TerminalState = "incomplete"
	}
	summary.chainsVerified = !r.Incomplete
}

// Only revisit the generic notice written by older viewers. Timeouts, failures
// and explicit cancellation have their own lifecycle and must be preserved.
func (item *ReviewSubmission) restoreSessionDetails() {
	if item.SessionID == "" {
		return
	}
	if item.ProfileLabel == "" {
		item.readSessionModel()
	}
	if len(item.Projects) == 0 || item.Status != "incomplete" || item.Error != chainNotice {
		return
	}
	file, err := session.SessionFilePath(item.RepoDir, item.SessionID)
	if err != nil {
		return
	}
	s, err := peekSession(file)
	if err != nil || s.Aborted || s.Running || s.SessionID != item.SessionID || filepath.Clean(s.CWD) != filepath.Clean(item.RepoDir) || s.RunManifest == nil || s.RunManifest.RunFailure != nil {
		return
	}
	if s.chainsVerified {
		item.Status, item.Error = "success", ""
	} else if s.TerminalState == "incomplete" && s.chainGap != "" {
		item.Error = s.chainGap
	}
}

func (q *reviewQueue) finish(item ReviewSubmission, id string, success bool, fallback string) {
	if len(item.Projects) > 0 {
		var summary SessionSummary
		file, err := session.SessionFilePath(item.RepoDir, id)
		if err == nil {
			summary, err = peekSession(file)
		}
		if success && (err != nil || !summary.chainsVerified) || summary.TerminalState == "incomplete" {
			notice := summary.chainGap
			if err != nil || notice == "" {
				notice = chainUnavailable
			}
			q.update(item.ID, "incomplete", id, notice)
			return
		}
	}
	if !success {
		q.update(item.ID, "failed", id, reviewSessionFailureMessage(item.RepoDir, id, fallback))
		return
	}
	q.update(item.ID, "success", id, reviewSessionNotice(item.RepoDir, id))
}
