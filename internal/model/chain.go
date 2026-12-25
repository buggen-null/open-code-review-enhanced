// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package model

const ChainTool = "trace_call_chain"

type CallStep struct {
	Previous bool   `json:"previous"`
	Path     string `json:"path"`
	Line     int    `json:"line"`
	Quote    string `json:"quote"`
	Via      string `json:"via"`
	Action   string `json:"action"`
}

type CallChain struct {
	Covered    []string          `json:"covered,omitempty"`
	Name       string            `json:"name"`
	Status     string            `json:"status"`
	Conclusion string            `json:"conclusion"`
	Steps      []CallStep        `json:"steps"`
	Checks     map[string]string `json:"checks"`
}

var ChainChecks = []string{"contracts", "data_flow", "state", "persistence", "failures", "idempotency", "events", "compatibility"}
