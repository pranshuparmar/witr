package proc

import (
	"os"
	"path/filepath"
	"testing"
)

func mustMkdir(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDetectGitInfo(t *testing.T) {
	root := t.TempDir()

	// Normal repo: <root>/repo/.git/ is a directory, HEAD on "main".
	repo := filepath.Join(root, "repo")
	repoGit := filepath.Join(repo, ".git")
	mustMkdir(t, repoGit)
	mustWrite(t, filepath.Join(repoGit, "HEAD"), "ref: refs/heads/main\n")

	if name, branch, _ := detectGitInfo(repo); name != "repo" || branch != "main" {
		t.Errorf("dir repo: got (%q, %q), want (repo, main)", name, branch)
	}

	// A nested subdirectory walks up to the repo.
	sub := filepath.Join(repo, "a", "b")
	mustMkdir(t, sub)
	if name, branch, _ := detectGitInfo(sub); name != "repo" || branch != "main" {
		t.Errorf("subdir: got (%q, %q), want (repo, main)", name, branch)
	}

	// Worktree: <root>/wt/.git is a FILE pointing at a worktree gitdir under the
	// main repo, which carries its own HEAD on "feature".
	wt := filepath.Join(root, "wt")
	mustMkdir(t, wt)
	wtGitDir := filepath.Join(repoGit, "worktrees", "wt")
	mustMkdir(t, wtGitDir)
	mustWrite(t, filepath.Join(wtGitDir, "HEAD"), "ref: refs/heads/feature\n")
	mustWrite(t, filepath.Join(wt, ".git"), "gitdir: "+wtGitDir+"\n")

	if name, branch, _ := detectGitInfo(wt); name != "wt" || branch != "feature" {
		t.Errorf("worktree: got (%q, %q), want (wt, feature)", name, branch)
	}

	// A detached HEAD has no branch, only its commit.
	detached := filepath.Join(root, "detached")
	mustMkdir(t, filepath.Join(detached, ".git"))
	const sha = "1a2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4d"
	mustWrite(t, filepath.Join(detached, ".git", "HEAD"), sha+"\n")
	if name, branch, commit := detectGitInfo(detached); name != "detached" || branch != "" || commit != sha {
		t.Errorf("detached: got (%q, %q, %q), want (detached, \"\", %s)", name, branch, commit, sha)
	}

	// No .git within reach: the walk caps at 10 ancestors, so a directory 12
	// levels below <root>/repo can never see <root>/repo/.git. Starting from
	// inside the repo (not beside it) also keeps the cap honest: raising the
	// cap would surface repo/.git and fail this assertion. The probe stays
	// hermetic on hosts where the temp dir sits inside a repository (dotfiles
	// checkouts, agent sandboxes, CI workspaces) — detectGitInfo cannot
	// escape far enough to find those, and must report empty.
	deep := repo
	for i := 0; i < 12; i++ {
		deep = filepath.Join(deep, "d")
		mustMkdir(t, deep)
	}
	if name, branch, _ := detectGitInfo(deep); name != "" || branch != "" {
		t.Errorf("no repo in reach: got (%q, %q), want empty", name, branch)
	}
}

// A working folder witr couldn't name is a placeholder, not a path: with witr
// run from the top of a checkout, a process whose folder was deleted
// (FreeBSD's "(deleted)") mustn't be given witr's own repository.
func TestDetectGitInfoIgnoresPlaceholders(t *testing.T) {
	top := t.TempDir()
	mustMkdir(t, filepath.Join(top, ".git"))
	mustWrite(t, filepath.Join(top, ".git", "HEAD"), "ref: refs/heads/witrs-own\n")
	t.Chdir(top)

	for _, cwd := range []string{"", "unknown", "invalid", "(deleted)"} {
		if name, branch, commit := detectGitInfo(cwd); name != "" || branch != "" || commit != "" {
			t.Errorf("detectGitInfo(%q) = (%q, %q, %q), want nothing", cwd, name, branch, commit)
		}
	}
	if name, branch, _ := detectGitInfo(top); name != filepath.Base(top) || branch != "witrs-own" {
		t.Errorf("detectGitInfo(%q) = (%q, %q), want (%s, witrs-own)", top, name, branch, filepath.Base(top))
	}
}

// A deleted working folder may have been a repository of its own: the
// repository above it isn't named, whether Linux adds " (deleted)" or not.
func TestDetectGitInfoDeletedFolder(t *testing.T) {
	top := t.TempDir()
	mustMkdir(t, filepath.Join(top, ".git"))
	mustWrite(t, filepath.Join(top, ".git", "HEAD"), "ref: refs/heads/outer\n")
	inner := filepath.Join(top, "inner")
	mustMkdir(t, filepath.Join(inner, ".git"))
	mustWrite(t, filepath.Join(inner, ".git", "HEAD"), "ref: refs/heads/inner\n")
	if name, branch, _ := detectGitInfo(inner); name != "inner" || branch != "inner" {
		t.Fatalf("before: (%q, %q), want (inner, inner)", name, branch)
	}
	if err := os.RemoveAll(inner); err != nil {
		t.Fatal(err)
	}
	for _, cwd := range []string{inner, inner + " (deleted)"} {
		if name, branch, commit := detectGitInfo(cwd); name != "" || branch != "" || commit != "" {
			t.Errorf("detectGitInfo(%q) = (%q, %q, %q), want nothing", cwd, name, branch, commit)
		}
	}
}

func TestGitDirFromFile(t *testing.T) {
	dir := t.TempDir()

	// Absolute pointer: returned unchanged. Derive the target from the temp dir
	// so it is absolute on every OS — a bare "/abs/..." is not absolute on
	// Windows, where git writes drive-letter paths like C:/repo/.git/worktrees/x.
	absTarget := filepath.Join(dir, "real", ".git", "worktrees", "x")
	mustWrite(t, filepath.Join(dir, "abs.git"), "gitdir: "+absTarget+"\n")
	if got := gitDirFromFile(filepath.Join(dir, "abs.git"), dir); got != absTarget {
		t.Errorf("absolute: got %q, want %q", got, absTarget)
	}

	mustWrite(t, filepath.Join(dir, "rel.git"), "gitdir: ../parent/.git/worktrees/x\n")
	want := filepath.Join(dir, "../parent/.git/worktrees/x")
	if got := gitDirFromFile(filepath.Join(dir, "rel.git"), dir); got != want {
		t.Errorf("relative: got %q, want %q", got, want)
	}

	if got := gitDirFromFile(filepath.Join(dir, "missing.git"), dir); got != "" {
		t.Errorf("missing file: got %q, want empty", got)
	}
}

func TestGitHEAD(t *testing.T) {
	dir := t.TempDir()

	mustWrite(t, filepath.Join(dir, "HEAD"), "ref: refs/heads/dev\n")
	if branch, commit := gitHEAD(dir); branch != "dev" || commit != "" {
		t.Errorf("ref HEAD: got (%q, %q), want (dev, \"\")", branch, commit)
	}

	// A detached HEAD (a raw commit) yields the commit, no branch.
	const sha = "0123456789abcdef0123456789abcdef01234567"
	mustWrite(t, filepath.Join(dir, "HEAD"), sha+"\n")
	if branch, commit := gitHEAD(dir); branch != "" || commit != sha {
		t.Errorf("detached HEAD: got (%q, %q), want (\"\", %s)", branch, commit, sha)
	}

	// Anything else is neither.
	mustWrite(t, filepath.Join(dir, "HEAD"), "garbage\n")
	if branch, commit := gitHEAD(dir); branch != "" || commit != "" {
		t.Errorf("garbage HEAD: got (%q, %q), want empty", branch, commit)
	}
}
