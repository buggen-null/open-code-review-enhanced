// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package viewer

import (
	"encoding/json"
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
}

func (r *chainReport) add(raw string) {
	var flow model.CallChain
	if json.Unmarshal([]byte(raw), &flow) != nil || len(flow.Covered) == 0 || len(flow.Steps) == 0 {
		r.Incomplete = true
		return
	}
	switch flow.Status {
	case "verified", "issue":
		r.CrossProject = true
	case "local":
	case "unverified":
		r.Unverified++
	default:
		r.Incomplete = true
		return
	}
	r.Flows = append(r.Flows, flow)
}

func (r *chainReport) finish(m *session.RunManifest) {
	if m == nil {
		r.Incomplete = true
		return
	}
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
	for _, item := range m.Coverage.Selected {
		if !covered[item.Path] {
			r.Missing = append(r.Missing, item.Path)
		}
	}
	r.Selected = len(m.Coverage.Selected)
	r.Excluded = len(m.Coverage.Excluded)
	r.Incomplete = r.Incomplete || !r.CrossProject || r.Selected == 0 || len(r.MissingProjects) > 0 || len(r.Missing) > 0 || r.Unverified > 0 || m.TerminalState != session.StateComplete || len(m.Coverage.Waived) > 0 || len(m.Coverage.Failed) > 0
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
	if r.Incomplete && summary.RunManifest != nil && summary.RunManifest.RunFailure == nil && summary.RunManifest.TerminalState != session.StateFailed {
		summary.TerminalState = "incomplete"
	}
	summary.chainsVerified = !r.Incomplete
}

func (q *reviewQueue) finish(item ReviewSubmission, id string, success bool, fallback string) {
	if len(item.Projects) > 0 {
		var summary SessionSummary
		file, err := session.SessionFilePath(item.RepoDir, id)
		if err == nil {
			summary, err = peekSession(file)
		}
		if success && (err != nil || !summary.chainsVerified) || summary.TerminalState == "incomplete" {
			q.update(item.ID, "incomplete", id, chainNotice)
			return
		}
	}
	if !success {
		q.update(item.ID, "failed", id, reviewSessionFailureMessage(item.RepoDir, id, fallback))
		return
	}
	q.update(item.ID, "success", id, reviewSessionNotice(item.RepoDir, id))
}
