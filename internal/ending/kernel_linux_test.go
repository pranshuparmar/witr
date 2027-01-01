//go:build linux

package ending

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// journalOf makes a journal of files, each with how long ago it was written
// to, and a journalctl that runs script with its arguments. It returns the
// files' folder.
func journalOf(t *testing.T, files map[string]time.Duration, script string) string {
	t.Helper()
	dir := t.TempDir()
	folder := filepath.Join(dir, "journal", "0123abc")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, ago := range files {
		p := filepath.Join(folder, name)
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, time.Time{}, time.Now().Add(-ago)); err != nil {
			t.Fatal(err)
		}
	}
	id, sh := filepath.Join(dir, "machine-id"), filepath.Join(dir, "journalctl")
	for p, text := range map[string]string{id: "0123abc\n", sh: script} {
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	folders, machine, command := journalFolders, machineID, journalctl
	t.Cleanup(func() { journalFolders, machineID, journalctl = folders, machine, command })
	journalFolders, machineID = []string{filepath.Join(dir, "none"), filepath.Join(dir, "journal")}, id
	journalctl = func(ctx context.Context, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, "sh", append([]string{sh}, args...)...)
	}
	return folder
}

// kernelLine is a kernel message as `journalctl -o json` writes it.
func kernelLine(at time.Time, message string) string {
	return fmt.Sprintf(`{"__REALTIME_TIMESTAMP":"%d","_TRANSPORT":"kernel","MESSAGE":"%s"}`, at.UnixMicro(), message)
}

// A file of the journal that doesn't answer in time hides nothing that the
// others have, and the messages from before its end are said to be missing.
func TestKernelMessagesOfALongJournal(t *testing.T) {
	now := time.Now()
	crash := kernelLine(now.Add(-time.Minute), "app[812]: segfault at 0 ip 000055d0c0de sp 00007ffd error 4 in app[55d0c0d000+1000]")
	// From a server with 22 GB in one program, in a Docker container.
	task := kernelLine(now.Add(-26*time.Hour), "oom-kill:constraint=CONSTRAINT_NONE,nodemask=(null),cpuset=docker-c7282fe8ff3d.scope,mems_allowed=0,global_oom,task_memcg=/system.slice/docker-da0c6e2333bd.scope,task=uvicorn,pid=2968280,uid=0")
	kill := kernelLine(now.Add(-26*time.Hour), "Out of memory: Killed process 2968280 (uvicorn) total-vm:63267040kB, anon-rss:23222844kB, file-rss:8kB, shmem-rss:0kB, UID:0 pgtables:50564kB oom_score_adj:0")
	files := map[string]time.Duration{
		"system.journal":                     240 * time.Hour, // in use, whatever its time says
		"system@01-0000000000000009.journal": 24 * time.Hour,
		"system@0006-f69eb6ea3db7.journal~":  72 * time.Hour,
		"system@01-0000000000000001.journal": 96 * time.Hour,
		"system@00-0000000000000001.journal": 240 * time.Hour, // before what is asked for
		"user-1000.journal":                  time.Hour,
	}
	script := `echo "$*" >> "$0.asked"
case "$*" in
*/system.journal*) echo '` + crash + `' ;;
*0009.journal*) echo '` + kill + `'; echo '` + task + `' ;; # the latest first
*.journal~*) exec sleep 60 ;;
esac
`
	folder := journalOf(t, files, script)
	started := time.Now()
	found, unread := kernelMessages(true, now.Add(-5*24*time.Hour), 2*time.Second)
	if d := time.Since(started); d > 20*time.Second {
		t.Errorf("it took %v", d)
	}
	kills := parseOOMKills(found)
	if len(kills) != 1 || kills[0].name != "uvicorn" || kills[0].pid != 2968280 || kills[0].rss != 23222844<<10 || kills[0].limit != "" || !strings.Contains(kills[0].group, "docker-da0c6e2333bd.scope") {
		t.Errorf("kills = %+v", kills)
	}
	if faults := parseFaults(found); len(faults) != 1 || faults[0].name != "app" {
		t.Errorf("faults = %+v", faults)
	}
	if !slices.IsSortedFunc(found, func(a, b entry) int { return a.at.Compare(b.at) }) {
		t.Errorf("not in order: %+v", found)
	}
	if d := now.Add(-72 * time.Hour).Sub(unread); d < -time.Minute || d > time.Minute {
		t.Errorf("unread = %v, want 72 hours ago", unread)
	}
	if note := unreadNote(unread); !strings.HasPrefix(note, "The kernel's messages from before "+unread.Format("Mon 2006-01-02")) {
		t.Errorf("note = %q", note)
	}
	asked, err := os.ReadFile(filepath.Join(filepath.Dir(filepath.Dir(folder)), "journalctl.asked"))
	if err != nil {
		t.Fatal(err)
	}
	if s := string(asked); strings.Contains(s, "user-1000") || strings.Contains(s, "@00-") || strings.Count(s, "--file=") != 4 {
		t.Errorf("asked:\n%s", s)
	}
}

// When even the file in use doesn't answer, the note has no time.
func TestKernelMessagesUnanswered(t *testing.T) {
	journalOf(t, map[string]time.Duration{"system.journal": 0}, "exec sleep 60\n")
	found, unread := kernelMessages(true, time.Now().Add(-time.Hour), 200*time.Millisecond)
	if len(found) != 0 || unread.IsZero() {
		t.Fatalf("found %+v, unread %v", found, unread)
	}
	if note := unreadNote(unread); !strings.HasPrefix(note, "The kernel's messages weren't all read, ") {
		t.Errorf("note = %q", note)
	}
}

// A journalctl without --grep, and a journal whose files aren't where journald
// keeps them, are asked for all.
func TestKernelMessagesOtherwise(t *testing.T) {
	line := kernelLine(time.Now(), "Out of memory: Killed process 12 (Web Content) total-vm:1kB, anon-rss:2048kB")
	noGrep := `case "$*" in
*--grep*) echo "Compiled without pattern matching support" >&2; exit 1 ;;
*_TRANSPORT=kernel*) echo '` + line + `' ;;
esac
`
	for name, files := range map[string]map[string]time.Duration{"no grep": {"system.journal": 0}, "no files": nil} {
		journalOf(t, files, noGrep)
		found, unread := kernelMessages(true, time.Now().Add(-time.Hour), 20*time.Second)
		if kills := parseOOMKills(found); len(kills) != 1 || kills[0].name != "Web Content" || !unread.IsZero() {
			t.Errorf("%s: %+v, unread %v", name, kills, unread)
		}
	}
}
