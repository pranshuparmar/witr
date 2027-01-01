package proc

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/safefile"
)

// maxGitFile bounds what witr reads of a .git file or HEAD. Both are in a
// process's working folder, which its user controls: Read refuses a FIFO or
// a device there, which would block or never end.
const maxGitFile = 4096

// detectGitInfo finds the git repository holding cwd: its name, and the branch
// checked out, or the commit when HEAD is detached.
func detectGitInfo(cwd string) (repo, branch, commit string) {
	c := checkouts.Get(cwd, func() checkout {
		repo, branch, commit := readGitInfo(cwd)
		return checkout{repo, branch, commit}
	})
	return c.repo, c.branch, c.commit
}

type checkout struct{ repo, branch, commit string }

// checkouts are the repositories by working folder, which many processes share.
var checkouts batch.Memo[string, checkout]

func readGitInfo(cwd string) (repo, branch, commit string) {
	// Only a path can hold a repository. What stands in for a folder witr
	// can't name ("", "unknown", Linux's "invalid", FreeBSD's "(deleted)") is
	// relative, and would be looked up in witr's own working folder.
	if !filepath.IsAbs(cwd) {
		return "", "", ""
	}
	if !MayLook(cwd) {
		return "", "", ""
	}
	// A working folder that was deleted may have been a repository of its
	// own, whose .git went with it: the repository above it isn't its.
	if _, err := os.Stat(cwd); errors.Is(err, fs.ErrNotExist) {
		return "", "", ""
	}

	searchDir := cwd
	for depth := 0; depth < 10; depth++ {
		gitPath := filepath.Join(searchDir, ".git")
		if !MayLook(gitPath) {
			return "", "", "" // it may be one, so the one above it isn't its
		}
		if fi, err := os.Stat(gitPath); err == nil {
			gitDir := gitPath
			if !fi.IsDir() {
				// In a worktree or submodule, .git is a file holding a
				// "gitdir: <path>" pointer to the real git directory.
				gitDir = gitDirFromFile(gitPath, searchDir)
			}
			if gitDir != "" {
				branch, commit := gitHEAD(gitDir)
				return filepath.Base(searchDir), branch, commit
			}
		}

		parent := filepath.Dir(searchDir)
		if parent == searchDir {
			break
		}
		searchDir = parent
	}

	return "", "", ""
}

// gitDirFromFile parses the "gitdir: <path>" pointer in a .git file (used by
// worktrees and submodules) and returns the real git directory as an absolute
// path, or "" if it can't be read.
func gitDirFromFile(gitFile, baseDir string) string {
	data, err := safefile.Read(gitFile, maxGitFile)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		rest, ok := strings.CutPrefix(strings.TrimSpace(line), "gitdir:")
		if !ok {
			continue
		}
		dir := strings.TrimSpace(rest)
		if dir == "" {
			return ""
		}
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(baseDir, dir)
		}
		return dir
	}
	return ""
}

// gitHEAD reads <gitDir>/HEAD: the checked-out branch, or the commit when HEAD
// is detached; both "" when it's unreadable.
func gitHEAD(gitDir string) (branch, commit string) {
	path := filepath.Join(gitDir, "HEAD")
	if !MayLook(path) {
		return "", ""
	}
	head, err := safefile.Read(path, maxGitFile)
	if err != nil {
		return "", ""
	}
	h := strings.TrimSpace(string(head))
	if ref, ok := strings.CutPrefix(h, "ref: "); ok {
		return strings.TrimPrefix(ref, "refs/heads/"), ""
	}
	if (len(h) == 40 || len(h) == 64) && strings.Trim(h, "0123456789abcdef") == "" {
		return "", h
	}
	return "", ""
}
