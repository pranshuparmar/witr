package proc

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// othersMounts are where FUSE file systems of users other than root and uid
// are mounted, from mountinfo. A program of theirs answers for each file in
// them. When it doesn't, whoever asked is stuck, and can't even be killed:
// giving up on the answer isn't enough for witr to end.
func othersMounts(mountinfo string, uid int) []string {
	var points []string
	for line := range strings.Lines(mountinfo) {
		mount, system, _ := strings.Cut(line, " - ")
		fields, options := strings.Fields(mount), strings.Fields(system)
		if len(fields) < 5 || len(options) < 3 {
			continue
		}
		kind, _, _ := strings.Cut(options[0], ".") // fuse.sshfs, but not the kernel's own fusectl
		if kind != "fuse" && kind != "fuseblk" || hasOption(options[2], "user_id=0") || hasOption(options[2], "user_id="+strconv.Itoa(uid)) {
			continue
		}
		points = append(points, mountPath.Replace(fields[4]))
	}
	return points
}

func hasOption(options, option string) bool {
	return strings.Contains(","+options+",", ","+option+",")
}

// mountPath undoes how mountinfo writes a path.
var mountPath = strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)

var ownView struct {
	sync.Mutex
	read   time.Time
	points []string
}

// ownMounts is othersMounts for witr, read anew every second.
func ownMounts() []string {
	ownView.Lock()
	defer ownView.Unlock()
	if ownView.read.IsZero() || time.Since(ownView.read) > time.Second {
		data, _ := os.ReadFile("/proc/self/mountinfo")
		ownView.read, ownView.points = time.Now(), othersMounts(string(data), os.Geteuid())
	}
	return ownView.points
}

// maxLinks is how many symlinks one path may lead over.
const maxLinks = 40

// mayLook reports whether witr may look at path, an absolute one: neither it
// nor a symlink on the way is on another user's FUSE file system. Whoever owns
// a folder can have a link in it lead to theirs, so each step is checked
// before it's taken.
func mayLook(path string) bool {
	points := ownMounts()
	if len(points) == 0 {
		return true
	}
	real, left := "/", strings.Split(path, "/")
	for links := 0; len(left) > 0; {
		part := left[0]
		left = left[1:]
		if part == "" || part == "." {
			continue
		}
		if part == ".." {
			real = filepath.Dir(real)
			continue
		}
		next := filepath.Join(real, part)
		for _, p := range points {
			if next == p || strings.HasPrefix(next, p+"/") {
				return false
			}
		}
		to, err := os.Readlink(next)
		if err != nil { // no symlink, or nothing there
			real = next
			continue
		}
		if links++; links > maxLinks {
			return true // the kernel gives up on it too
		}
		if filepath.IsAbs(to) {
			real = "/"
		}
		left = append(strings.Split(to, "/"), left...)
	}
	return true
}
