// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package viewer

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
)

// ExportSession renders one persisted session as a single self-contained HTML
// document and writes it to out. It is the offline counterpart of the viewer's
// GET /r/{repo}/{sessionID} handler: the same template and the same data, with
// all /static/ assets inlined so the result opens over file:// with no network
// access at all.
//
// The two assets are handed to the template as template.CSS and template.JS
// rather than as plain strings. html/template refuses to interpolate an untyped
// string into a <style> or <script> context: the stylesheet would render as the
// literal ZgotmplZ and the script as a JSON string literal, both silently. The
// embedded assets are trusted by construction — they ship in the binary — so
// the typed conversion is the correct escape hatch here, matching the way
// cmd/cover inlines its own assets.
//
// The page is rendered fully in memory before a single byte reaches out.
// Callers pass a writer that creates its target lazily on the first write, so
// streaming a half-rendered page into it would leave a truncated file behind
// when Execute fails partway through.
func ExportSession(out io.Writer, root, encodedRepo, sessionID string) error {
	return ExportSessionWithLanguage(out, root, encodedRepo, sessionID, exportLanguageEnglish)
}

// ExportSessionWithLanguage renders the standalone HTML report in the requested language.
func ExportSessionWithLanguage(out io.Writer, root, encodedRepo, sessionID, language string) error {
	vs, err := LoadSession(root, encodedRepo, sessionID)
	if err != nil {
		return fmt.Errorf("load session %q: %w", sessionID, err)
	}
	language = normalizeExportLanguage(language)

	css, err := assets.ReadFile("static/style.css")
	if err != nil {
		return fmt.Errorf("read embedded stylesheet: %w", err)
	}
	// The exported page needs the a11y helpers (arrow scrolling for the
	// token breakdown) ahead of the session script that calls them.
	a11y, err := assets.ReadFile("static/a11y.js")
	if err != nil {
		return fmt.Errorf("read embedded a11y script: %w", err)
	}
	sessionJS, err := assets.ReadFile("static/session.js")
	if err != nil {
		return fmt.Errorf("read embedded script: %w", err)
	}
	languageJS, err := assets.ReadFile("static/language.js")
	if err != nil {
		return fmt.Errorf("read embedded language script: %w", err)
	}
	actions, err := assets.ReadFile("static/actions.js")
	if err != nil {
		return fmt.Errorf("read embedded actions: %w", err)
	}
	pager, err := assets.ReadFile("static/pager.js")
	if err != nil {
		return fmt.Errorf("read embedded pager: %w", err)
	}
	js := []byte("localStorage.setItem('ocr-viewer-language', '" + language + "');\n" + string(languageJS) + "\n" + string(pager) + "\n" + string(a11y) + "\n" + string(sessionJS) + "\n" + string(actions))

	tmpl, err := parseTemplate("session.html")
	if err != nil {
		return fmt.Errorf("parse session template: %w", err)
	}

	var analysis *analysisPage
	if vs.Summary.AnalysisEnabled {
		directory, err := openAnalysis(root, encodedRepo, sessionID)
		if err == nil {
			defer directory.Close()
		}
		page := readAnalysis(directory, sessionID)
		analysis = &page
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, sessionPageData{
		EncodedRepo: encodedRepo,
		RepoName:    sessionRepoName(vs.Summary.CWD, encodedRepo),
		Session:     vs,
		Analysis:    analysis,
		Static:      true,
		InlineCSS:   template.CSS(css),
		InlineJS:    template.JS(js),
		Language:    language,
	}); err != nil {
		return fmt.Errorf("render session %q: %w", sessionID, err)
	}

	_, err = out.Write(buf.Bytes())
	return err
}
