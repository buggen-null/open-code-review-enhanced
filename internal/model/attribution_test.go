// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package model

import "testing"

func TestRemoveAttributionLine(t *testing.T) {
	content := "问题描述：存在风险。\n代码段最后修改人：无法确定\n修复方案：批量查询。" // allow-non-english: verifies localized review output cleanup
	want := "问题描述：存在风险。\n修复方案：批量查询。"                   // allow-non-english: expected localized review text
	if got := RemoveAttributionLine(content); got != want {
		t.Fatalf("RemoveAttributionLine = %q, want %q", got, want)
	}
	for _, line := range []string{
		"**代码段最后修改人：** OCR <ocr@localhost> (L23-L23)", // allow-non-english: localized Markdown label
		"**Last modified by**: model guess",
	} {
		if got := RemoveAttributionLine("Finding\n" + line + "\nFix"); got != "Finding\nFix" {
			t.Errorf("unexpected attribution in %q", got)
		}
	}
}

func TestRemoveFindingHeading(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "Chinese heading", in: "问题 1\n标题：空指针风险", want: "标题：空指针风险"},    // allow-non-english: localized viewer regression assertion
		{name: "multi digit heading", in: "\n问题 12\r\n标题：风险", want: "标题：风险"}, // allow-non-english: localized viewer regression assertion
		{name: "English heading", in: "Finding 3\nTitle: risk", want: "Title: risk"},
		{name: "body text unchanged", in: "标题：问题 1 会导致错误", want: "标题：问题 1 会导致错误"}, // allow-non-english: localized viewer regression assertion
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RemoveFindingHeading(tt.in); got != tt.want {
				t.Fatalf("RemoveFindingHeading = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCodeAttributionSummaryDistinguishesEvidence(t *testing.T) {
	for _, tc := range []struct {
		name     string
		evidence *CodeAttribution
		want     string
	}{
		{"absent", nil, ""},
		{"uncommitted", &CodeAttribution{Status: "uncommitted"}, "Uncommitted changes; Git author unavailable"},
		{"unavailable", &CodeAttribution{Status: "unavailable", Reason: "missing ref"}, "Unable to determine (missing ref)"},
		{"empty evidence", &CodeAttribution{Status: "confirmed", Reason: "no authors"}, "Unable to determine (no authors)"},
		{"verified ranges", &CodeAttribution{Status: "confirmed", Authors: []CodeAuthor{{Name: "Alice", Email: "alice@example.com", StartLine: 1, EndLine: 3}, {Name: "Bob", Email: "bob@example.com", StartLine: 4, EndLine: 4}}}, "Alice <alice@example.com> (L1-L3); Bob <bob@example.com> (L4-L4)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.evidence.Summary(); got != tc.want {
				t.Fatalf("summary = %q, want %q", got, tc.want)
			}
		})
	}
}
