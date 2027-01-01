//go:build linux

package ending

import (
	"cmp"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sys/unix"

	"github.com/pranshuparmar/witr/internal/batch"
)

// killWords find the kernel's messages that tell of a process's end.
const killWords = "Killed process|oom-kill:|segfault at|traps:"

// How long the kernel's messages may take to read: for one thing that was
// asked for, and for everything that is down.
const (
	kernelTimeout    = 5 * time.Second
	kernelTimeoutAll = 10 * time.Second
)

// maxKills bounds how many of the kernel's messages count, the latest first.
const maxKills = 5000

// Where journald keeps its files, in a folder named by the machine's ID.
var (
	journalFolders = []string{"/run/log/journal", "/var/log/journal"}
	machineID      = "/etc/machine-id"
)

// kernelMessages are the kernel's messages since a time that tell of a
// process's end: from the journal, or without one from the kernel itself,
// which keeps the latest. unread is set when the journal took longer than
// limit: messages from before that time may be missing. recent are the
// journalctl arguments for since.
func kernelMessages(systemd bool, since time.Time, limit time.Duration, recent ...string) (found []entry, unread time.Time) {
	if systemd {
		files := systemJournal(since)
		if len(files) == 0 { // journalctl may know where they are
			files = []logFile{{written: time.Now()}}
		}
		found, unread = searchKernel(files, limit, recent)
		if len(found) > 0 || !unread.IsZero() || len(journal("-n", "1", "_TRANSPORT=kernel")) > 0 {
			return found, unread
		}
	}
	return ringMessages(since), time.Time{}
}

// logFile is a file of the journal. Without a path it stands for all.
type logFile struct {
	path    string
	written time.Time // the last time
}

// systemJournal lists the files of the system's journal that were written to
// since a time and that witr may read, the latest first. The kernel's messages
// are in none of the users' own files.
func systemJournal(since time.Time) []logFile {
	id, err := os.ReadFile(machineID)
	if err != nil {
		return nil
	}
	var out []logFile
	for _, folder := range journalFolders {
		paths, _ := filepath.Glob(filepath.Join(folder, strings.TrimSpace(string(id)), "system*.journal*"))
		for _, p := range paths {
			fi, err := os.Stat(p)
			if err != nil || !fi.Mode().IsRegular() || unix.Access(p, unix.R_OK) != nil {
				continue
			}
			f := logFile{path: p, written: fi.ModTime()}
			if filepath.Base(p) == "system.journal" {
				f.written = time.Now() // the one in use
			} else if f.written.Before(since.Add(-24 * time.Hour)) {
				continue
			}
			out = append(out, f)
		}
	}
	slices.SortStableFunc(out, func(a, b logFile) int {
		return cmp.Or(b.written.Compare(a.written), cmp.Compare(a.path, b.path))
	})
	return out
}

// searchKernel looks for killWords in files, several at a time and the latest
// first. Asked for all files at once, journalctl puts their entries in order
// one by one, which took it 7 to 14 seconds for 50,000 messages in 100 files,
// where the files by themselves took 0.3. What it had found is lost when it is
// stopped, so each file's answer also stands by itself.
func searchKernel(files []logFile, limit time.Duration, recent []string) (found []entry, unread time.Time) {
	ctx, cancel := context.WithTimeout(batch.Context(), limit)
	defer cancel()
	answers := make([][]entry, len(files))
	missed := make([]bool, len(files))
	var enough atomic.Int64
	var wg sync.WaitGroup
	slots := make(chan struct{}, 4)
	for i, f := range files {
		slots <- struct{}{}
		if enough.Load() >= maxKills {
			break
		}
		wg.Add(1)
		go func() {
			defer func() { <-slots; wg.Done() }()
			var ok bool
			answers[i], ok = kills(ctx, f, recent)
			missed[i] = !ok
			enough.Add(int64(len(answers[i])))
		}()
	}
	wg.Wait()
	if i := slices.Index(missed, true); i >= 0 {
		unread = files[i].written
	}
	for _, a := range slices.Backward(answers) {
		found = append(found, a...)
	}
	slices.SortStableFunc(found, func(a, b entry) int { return a.at.Compare(b.at) })
	return found[max(len(found)-maxKills, 0):], unread
}

// kills asks for the messages with killWords in f, those that recent asks for.
// Not ok when journalctl ran out of time.
func kills(ctx context.Context, f logFile, recent []string) (found []entry, ok bool) {
	args := slices.Concat(recent, []string{"_TRANSPORT=kernel", "-n", itoa(maxKills)})
	if f.path != "" {
		args = append(args, "--file="+f.path)
	}
	found, said, ok := journalWithin(ctx, append(args, "--grep="+killWords)...)
	if len(found) == 0 && said != "" && ok { // a journalctl built without --grep
		found, _, ok = journalWithin(ctx, args...)
	}
	return found, ok
}

// unreadNote says that the kernel's messages from before a time weren't all
// read.
func unreadNote(unread time.Time) string {
	before := ""
	if time.Since(unread) > time.Minute {
		before = " from before " + unread.Local().Format("Mon 2006-01-02 15:04:05")
	}
	return "The kernel's messages" + before + " weren't all read, as the journal took too long to answer: crashes and kills for lack of memory may be missing"
}
