// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package model

import (
	"slices"
	"strings"
)

const ChainTool = "trace_call_chain"
const ChainGapTool = "explain_chain_gap"

type CallStep struct {
	Previous bool   `json:"previous"`
	Path     string `json:"path"`
	Line     int    `json:"line"`
	Quote    string `json:"quote"`
	Via      string `json:"via"`
	Action   string `json:"action"`
	ActionZH string `json:"action_zh,omitempty"`
}

type CallChain struct {
	Gap          *ChainGap         `json:"gap,omitempty"`
	Covered      []string          `json:"covered,omitempty"`
	Name         string            `json:"name"`
	NameZH       string            `json:"name_zh,omitempty"`
	Status       string            `json:"status"`
	Conclusion   string            `json:"conclusion"`
	ConclusionZH string            `json:"conclusion_zh,omitempty"`
	Steps        []CallStep        `json:"steps"`
	Checks       map[string]string `json:"checks"`
	ChecksZH     map[string]string `json:"checks_zh,omitempty"`
}

type ChainGap struct {
	SearchText string `json:"search_text"`
	Kind       string `json:"kind"`
	NextStep   string `json:"next_step"`
	NextStepZH string `json:"next_step_zh,omitempty"`
}

var ChainGapKinds = []string{"source", "external", "runtime"}

// A name alone cannot identify a flow across concurrent review groups.
func (c CallChain) IncludesEvidence(other CallChain) bool {
	if strings.TrimSpace(other.Name) == "" || c.Name != other.Name {
		return false
	}
	for _, file := range other.Covered {
		if !slices.Contains(c.Covered, file) {
			return false
		}
	}
	for _, old := range other.Steps {
		if !slices.ContainsFunc(c.Steps, func(step CallStep) bool {
			return old.Path == step.Path && old.Line == step.Line && old.Previous == step.Previous
		}) {
			return false
		}
	}
	return true
}

func (c CallChain) SameTrace(other CallChain) bool {
	return c.Status == other.Status && c.Name == other.Name && slices.Equal(c.Covered, other.Covered) &&
		slices.EqualFunc(c.Steps, other.Steps, func(a, b CallStep) bool {
			return a.Path == b.Path && a.Line == b.Line && a.Previous == b.Previous && a.Via == b.Via
		})
}

var ChainChecks = []string{"contracts", "data_flow", "state", "persistence", "failures", "idempotency", "events", "compatibility"}
