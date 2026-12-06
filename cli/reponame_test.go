package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRepoNameIsTheSameInEveryWorktree is bug 169: a repository with no
// remote was named by the directory ds ran in, so scanning it from a `git
// worktree` and from its main checkout wrote different names into the
// header and every row of ledger.tsv, refs.tsv and acks.tsv: a diff of
// three committed files over nothing. It is named by its main working tree
// now, from both, and a main checkout keeps the name it always had.
func TestRepoNameIsTheSameInEveryWorktree(t *testing.T) {
	t.Parallel()
	needGit(t)
	root := t.TempDir()
	main := filepath.Join(root, "demo-app")
	write(t, main, "run.sh", "#!/bin/sh\n# ds:def id=hello-k3m4n5p6\necho hello\n")
	write(t, main, "docs/a.md", "# Doc\n\nSee [hi](ds:block?id=hello-k3m4n5p6).\n")
	gitIn(t, main, "init", "-q", "-b", "main")
	if r := runGit(t, main, "init"); r.code != 0 {
		t.Fatalf("init: %+v", r)
	}
	if r := runGit(t, main, "scan"); r.code != 0 {
		t.Fatalf("scan: %+v", r)
	}
	if r := runGit(t, main, "ack", "hello-k3m4n5p6", "--all", "--note", "read"); r.code != 0 {
		t.Fatalf("ack: %+v", r)
	}
	gitIn(t, main, "add", "-A")
	gitIn(t, main, "commit", "-qm", "docs")
	wt := filepath.Join(root, "feature-wt")
	gitIn(t, main, "worktree", "add", "-q", wt)
	if r := runGit(t, wt, "scan"); r.code != 0 {
		t.Fatalf("scan in the worktree: %+v", r)
	}
	if r := runGit(t, wt, "ack", "hello-k3m4n5p6", "--all", "--note", "again"); r.code != 0 {
		t.Fatalf("ack in the worktree: %+v", r)
	}
	for _, f := range []string{"ledger.tsv", "refs.tsv", "acks.tsv"} {
		b, err := os.ReadFile(filepath.Join(wt, ".ds", f))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "feature-wt") || !strings.Contains(string(b), "repo=demo-app ") {
			t.Errorf("%s names the worktree, not the repository:\n%s", f, b)
		}
	}
	// The JSON envelope names it the same way.
	if r := runGit(t, wt, "audit", "--json"); !strings.Contains(r.out, `"repo": "demo-app"`) || strings.Contains(r.out, "feature-wt") {
		t.Errorf("audit --json in the worktree: %s %s", r.out, r.err)
	}
	g := Git{Dir: wt}
	if g.MainCheckoutName() != "demo-app" || (Git{Dir: main}).MainCheckoutName() != "demo-app" {
		t.Errorf("main checkout name = %q / %q", g.MainCheckoutName(), Git{Dir: main}.MainCheckoutName())
	}
	// A root in a subdirectory is named by that directory, the same in
	// every working tree, as it always was; outside git there is no answer.
	sub := filepath.Join(wt, "docs")
	if (Git{Dir: sub}).MainCheckoutName() != "" || (Git{Dir: t.TempDir()}).MainCheckoutName() != "" {
		t.Error("a subdirectory or a non-repository has a main checkout name")
	}
	// Paths that do not exist are compared as written.
	if !sameDir(filepath.Join(root, "gone"), filepath.Join(root, "gone")) || sameDir(filepath.Join(root, "gone"), filepath.Join(root, "other")) {
		t.Error("sameDir on missing paths")
	}
	// A worktree of a bare repository is named by the bare repository.
	bare := filepath.Join(root, "widgets.git")
	gitIn(t, root, "clone", "-q", "--bare", main, bare)
	bwt := filepath.Join(root, "bare-wt")
	gitIn(t, bare, "worktree", "add", "-q", bwt)
	if got := (Git{Dir: bwt}).MainCheckoutName(); got != "widgets" {
		t.Errorf("bare repository worktree = %q", got)
	}
	// A remote names it first, as before, even before the first scan.
	gitIn(t, main, "remote", "add", "origin", "https://example.com/org/acme.git")
	other := t.TempDir()
	gitIn(t, other, "init", "-q", "-b", "main")
	gitIn(t, other, "remote", "add", "origin", "https://example.com/org/acme.git")
	if r := runGit(t, other, "init"); r.code != 0 {
		t.Fatalf("init with a remote: %+v", r)
	}
	if b, _ := os.ReadFile(filepath.Join(other, ".ds", "ledger.tsv")); !strings.Contains(string(b), "repo=acme ") {
		t.Errorf("init names the directory, not the remote:\n%s", b)
	}
}
