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

// Task history and session lists only need the outcome, not the full trace.
type chainStatus struct {
	State      string `json:"state"`
	Unverified int    `json:"unverified,omitempty"`
	Notice     string `json:"notice,omitempty"`
}

type chainReport struct {
	chainStatus
	Flows           []model.CallChain
	Missing         []string
	Incomplete      bool
	CrossProject    bool
	GapCounts       map[string]int
	Projects        []string
	MissingProjects []string
	Selected        int
	Excluded        int
	Invalid         bool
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
		r.Flows = slices.DeleteFunc(r.Flows, func(gap model.CallChain) bool {
			return gap.Status == "unverified" && flow.IncludesEvidence(gap)
		})
	case "local", "unverified":
	default:
		r.Invalid = true
		return
	}
	for i, old := range r.Flows {
		if flow.SameTrace(old) {
			if old.Gap == nil || flow.Gap != nil {
				r.Flows[i] = flow
			}
			return
		}
	}
	r.Flows = append(r.Flows, flow)
}

func (r *chainReport) finish(m *session.RunManifest) {
	r.Missing, r.MissingProjects = nil, nil
	r.Unverified, r.Notice = 0, ""
	r.GapCounts = make(map[string]int)
	covered := make(map[string]bool)
	seen := make(map[string]bool)
	tracedAcrossProjects := r.CrossProject
	for _, flow := range r.Flows {
		if flow.Status == "unverified" {
			r.Unverified++
			kind := "unclassified"
			if flow.Gap != nil && slices.Contains(model.ChainGapKinds, flow.Gap.Kind) {
				kind = flow.Gap.Kind
			}
			r.GapCounts[kind]++
		}
		var previousProject string
		for _, step := range flow.Steps {
			project, _, _ := strings.Cut(step.Path, "/")
			if flow.Status == "unverified" && previousProject != "" && project != "" && previousProject != project {
				tracedAcrossProjects = true
			}
			previousProject = project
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
	// A cited cross-project trace can cover a change without proving its contract.
	switch {
	case r.Invalid || !tracedAcrossProjects || r.Selected == 0 || len(r.MissingProjects) > 0 ||
		len(r.Missing) > 0 || m == nil || m.TerminalState != session.StateComplete ||
		m.RunFailure != nil || len(m.Coverage.Waived) > 0 || len(m.Coverage.Failed) > 0:
		r.State = "incomplete"
	case r.Unverified > 0:
		r.State = "pending"
	default:
		r.State = "complete"
	}
	r.Incomplete = r.State != "complete"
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
	if r != nil && typ == "tool_call" && (rec["tool_name"] == model.ChainTool || rec["tool_name"] == model.ChainGapTool) && rec["ok"] == true {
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
	summary.jointProjects = r.Projects
	status := r.chainStatus
	summary.ChainStatus = &status
	if r.State == "incomplete" && summary.RunManifest != nil && summary.RunManifest.RunFailure == nil && summary.RunManifest.TerminalState != session.StateFailed {
		summary.TerminalState = "incomplete"
	}
}

// Only revisit known chain notices written by older viewers. Timeouts, failures
// and explicit cancellation have their own lifecycle and must be preserved.
func (item *ReviewSubmission) restoreSessionDetails() {
	if item.SessionID == "" {
		return
	}
	if item.ProfileLabel == "" {
		item.readSessionModel()
	}
	if len(item.Projects) == 0 || item.ChainStatus != nil || (item.Status != "incomplete" && item.Status != "success") {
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
	if s.ChainStatus == nil || (item.Status == "incomplete" && !legacyChainNotice(item.Error) && item.Error != s.ChainStatus.Notice) {
		return
	}
	item.ChainStatus = s.ChainStatus
	if item.Status == "success" {
		return
	}
	if s.TerminalState == "complete" {
		item.Status, item.Error = "success", ""
	} else if s.TerminalState == "incomplete" && s.ChainStatus.Notice != "" {
		item.Error = s.ChainStatus.Notice
	}
}

func (q *reviewQueue) finish(item ReviewSubmission, id string, success bool, fallback string) {
	var chains *chainStatus
	if len(item.Projects) > 0 {
		var summary SessionSummary
		file, err := session.SessionFilePath(item.RepoDir, id)
		if err == nil {
			summary, err = peekSession(file)
		}
		chains = summary.ChainStatus
		if success && (err != nil || chains == nil || chains.State == "incomplete") {
			notice := chainUnavailable
			if err == nil && chains != nil && chains.Notice != "" {
				notice = chains.Notice
			}
			q.updateWithChains(item.ID, "incomplete", id, notice, chains)
			return
		}
	}
	if !success {
		q.updateWithChains(item.ID, "failed", id, reviewSessionFailureMessage(item.RepoDir, id, fallback), chains)
		return
	}
	q.updateWithChains(item.ID, "success", id, reviewSessionNotice(item.RepoDir, id), chains)
}
