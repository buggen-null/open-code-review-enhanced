// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package viewer

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/alibaba/open-code-review/internal/gitcmd"
)

func prepareProject(ctx context.Context, p reviewProject, joint bool) error {
	if _, err := os.Stat(filepath.Join(p.RepoDir, ".git")); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(p.RepoDir), 0o755); err != nil {
			return err
		}
		args := []string{"clone"}
		if joint {
			args = append(args, "--no-checkout")
		}
		if err := runTaskCommand(ctx, "git", append(args, "--", p.GitURL, p.RepoDir)...); err != nil {
			return err
		}
	}
	remote, err := runTaskCommandOutput(ctx, "git", "-C", p.RepoDir, "config", "--local", "--get", "remote.origin.url")
	if err != nil {
		return fmt.Errorf("cannot read origin for %s: %w", p.Name(), err)
	}
	if sameGitURL(string(remote), p.GitURL) {
		return nil
	}
	if joint {
		return fmt.Errorf("代码目录的 origin 和所选仓库不一致，请检查代码存放目录") // allow-non-english: viewer validation
	}
	return runTaskCommand(ctx, "git", "-C", p.RepoDir, "remote", "set-url", "origin", p.GitURL)
}

func jointReviewBackground(item ReviewSubmission) string {
	var names []string
	for _, p := range item.Projects {
		names = append(names, fmt.Sprintf("%q", p.snapshotName()))
	}
	return "Review these projects as one change across repositories. Each top-level directory is a separate project: " +
		strings.Join(names, ", ") + ". Trace callers and consumers across the frontend and backend services. " +
		"Use code_search, file_read and file_read_diff across project directories, including files outside the current group. " +
		"Check API routes and methods, request and response fields, types, optionality, enums, error handling and event contracts. " +
		"For a confirmed mismatch, cite both project paths and explain the trigger and impact. Anchor the finding on a changed line in the current group.\n\n" +
		item.ExtraPrompt
}

type projectTrees struct {
	objects, format, base, head string
}

func projectReviewTrees(ctx context.Context, p reviewProject, from, to string) (projectTrees, error) {
	var trees projectTrees
	if err := prepareProject(ctx, p, true); err != nil {
		return trees, err
	}
	// Explicit refspecs fail if a branch was deleted even when a stale
	// remote-tracking ref still exists in a cached checkout.
	args := []string{"-C", p.RepoDir, "fetch", "--no-tags", "origin"}
	for _, ref := range []string{from, to} {
		branch := strings.TrimPrefix(ref, "origin/")
		if err := runTaskCommand(ctx, "git", "check-ref-format", "refs/heads/"+branch); err != nil {
			return trees, fmt.Errorf("invalid branch %q", branch)
		}
		args = append(args, "+refs/heads/"+branch+":refs/remotes/"+ref)
	}
	if err := runTaskCommand(ctx, "git", args...); err != nil {
		return trees, fmt.Errorf("fetch %s and %s: %w", from, to, err)
	}
	read := func(args ...string) (string, error) {
		out, err := runTaskCommandOutput(ctx, "git", append([]string{"-C", p.RepoDir}, args...)...)
		return strings.TrimSuffix(string(out), "\n"), err
	}
	base, err := read("merge-base", "refs/remotes/"+from, "refs/remotes/"+to)
	if err != nil {
		return trees, fmt.Errorf("cannot find merge base of %s and %s: %w", from, to, err)
	}
	trees.base, err = read("rev-parse", "--verify", base+"^{tree}")
	if err != nil {
		return trees, err
	}
	trees.head, err = read("rev-parse", "--verify", "refs/remotes/"+to+"^{tree}")
	if err != nil {
		return trees, err
	}
	trees.format, err = read("rev-parse", "--show-object-format")
	if err != nil {
		return trees, err
	}
	trees.objects, err = read("rev-parse", "--path-format=absolute", "--git-path", "objects")
	if err != nil || !filepath.IsAbs(trees.objects) || strings.ContainsAny(trees.objects, "\r\n") {
		return trees, fmt.Errorf("cannot resolve Git object directory")
	}
	return trees, nil
}

// Two temporary commits expose all projects to both the diff provider and
// the reviewer's code tools. Each project's base is its own merge base.
func prepareJointReview(ctx context.Context, item ReviewSubmission) (err error) {
	from, to := remoteRef(item.BaseBranch), remoteRef(item.TargetBranch)
	var alternates, base, head strings.Builder
	var format string
	for _, p := range item.Projects {
		trees, err := projectReviewTrees(ctx, p, from, to)
		if err != nil {
			return fmt.Errorf("%s: %s", p.Name(), safeTaskError(err))
		}
		if format != "" && trees.format != format {
			return fmt.Errorf("%s: cannot combine Git object formats %s and %s", p.Name(), format, trees.format)
		}
		format = trees.format
		fmt.Fprintln(&alternates, trees.objects)
		fmt.Fprintf(&base, "040000 tree %s\t%s\x00", trees.base, p.snapshotName())
		fmt.Fprintf(&head, "040000 tree %s\t%s\x00", trees.head, p.snapshotName())
	}
	dir := item.RepoDir
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0o700); err != nil {
		return fmt.Errorf("create joint review directory: %w", err)
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(dir)
		}
	}()
	target := strings.TrimPrefix(to, "origin/")
	if err := runTaskCommand(ctx, "git", "-C", dir, "init", "--quiet", "--template=", "--object-format="+format, "--initial-branch="+target); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, ".git", "objects", "info", "alternates"), []byte(alternates.String()), 0o600); err != nil {
		return err
	}
	runner := gitcmd.New(1)
	var parent string
	for _, side := range []struct{ ref, entries string }{{from, base.String()}, {to, head.String()}} {
		tree, err := runner.OutputWithInput(ctx, dir, strings.NewReader(side.entries), "mktree", "-z")
		if err != nil {
			return fmt.Errorf("assemble %s tree: %w", side.ref, err)
		}
		args := []string{"-c", "user.name=OCR", "-c", "user.email=ocr@localhost", "-c", "commit.gpgSign=false",
			"commit-tree", strings.TrimSpace(string(tree)), "-m", "Joint review snapshot"}
		if parent != "" {
			args = append(args, "-p", parent)
		}
		commit, err := runner.Output(ctx, dir, args...)
		if err != nil {
			return fmt.Errorf("create %s snapshot: %w", side.ref, err)
		}
		parent = strings.TrimSpace(string(commit))
		if err := runTaskCommand(ctx, "git", "-C", dir, "update-ref", "refs/remotes/"+side.ref, parent); err != nil {
			return err
		}
	}
	return runTaskCommand(ctx, "git", "-C", dir, "update-ref", "HEAD", parent)
}
