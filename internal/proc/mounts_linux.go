package proc

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
)

// othersMounts are where FUSE file systems of users other than root and uid
// are mounted, from mountinfo. A program of theirs answers for each file in
// them. When it doesn't, whoever asked is stuck, and can't even be killed:
// giving up on the answer isn't enough for witr to end.
func othersMounts(mountinfo string, uid int) []string {
	return fuseMounts(mountinfo, func(_, options string) bool {
		return !hasOption(options, "user_id=0") && !hasOption(options, "user_id="+strconv.Itoa(uid))
	})
}

// silentMounts are those that may not answer, whoever mounted them: all but
// root's disks of this computer (fuseblk, such as NTFS).
func silentMounts(mountinfo string) []string {
	return fuseMounts(mountinfo, func(kind, options string) bool { return kind != "fuseblk" || !hasOption(options, "user_id=0") })
}

func fuseMounts(mountinfo string, want func(kind, options string) bool) []string {
	return mountsOf(mountinfo, func(kind, options string) bool {
		kind, _, _ = strings.Cut(kind, ".") // fuse.sshfs, but not the kernel's own fusectl
		return (kind == "fuse" || kind == "fuseblk") && want(kind, options)
	})
}

// networkMounts are where the kernel's own network file systems are mounted. It
// waits for good for a server that is gone.
func networkMounts(mountinfo string) []string {
	return mountsOf(mountinfo, func(kind, _ string) bool { return slices.Contains(networkKinds, kind) })
}

var networkKinds = []string{"nfs", "nfs4", "cifs", "smb3", "smbfs", "ceph", "afs", "lustre", "gpfs", "beegfs"}

// mountsOf are where the file systems that want picks, by their kind and options,
// are mounted.
func mountsOf(mountinfo string, want func(kind, options string) bool) []string {
	var points []string
	for line := range strings.Lines(mountinfo) {
		mount, system, _ := strings.Cut(line, " - ")
		fields, options := strings.Fields(mount), strings.Fields(system)
		if len(fields) < 5 || len(options) < 3 {
			continue
		}
		if want(options[0], options[2]) {
			points = append(points, mountPath.Replace(fields[4]))
		}
	}
	return points
}

func hasOption(options, option string) bool {
	return strings.Contains(","+options+",", ","+option+",")
}

// mountPath undoes how mountinfo writes a path.
var mountPath = strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)

// MountPath is the path that field, one of mountinfo's, stands for.
func MountPath(field string) string { return mountPath.Replace(field) }

var ownView struct {
	sync.Mutex
	read    time.Time
	points  []string // of other users
	silent  []string // and all others that may not answer
	network []string
}

// ownMounts is othersMounts for witr, read anew every second, silentMounts and
// networkMounts.
func ownMounts() (others, silent, network []string) {
	ownView.Lock()
	defer ownView.Unlock()
	if ownView.read.IsZero() || time.Since(ownView.read) > time.Second {
		data, _ := os.ReadFile("/proc/self/mountinfo")
		info := string(data)
		ownView.read, ownView.points = time.Now(), othersMounts(info, os.Geteuid())
		ownView.silent, ownView.network = silentMounts(info), networkMounts(info)
	}
	return ownView.points, ownView.silent, ownView.network
}

// maxLinks is how many symlinks one path may lead over.
const maxLinks = 40

// lookWait is how long a disk has to answer for a look that nobody asked for.
const lookWait = 2 * time.Second

// MayLook reports whether witr may look at path, an absolute one: neither it
// nor a symlink on the way is on another user's FUSE file system, or on a disk
// that doesn't answer.
func MayLook(path string) bool {
	others, silent, network := ownMounts()
	_, theirs, gone := onMount(path, others, append(silent[:len(silent):len(silent)], network...), lookWait)
	return !theirs && !gone
}

// AbsPath is filepath.Abs, which looks at the working directory: for one that
// witr may not look at (MayLook), or whose disk doesn't answer, KernelPath.
func AbsPath(path string) (string, error) {
	if !filepath.IsAbs(path) {
		if dir, err := syscall.Getwd(); err == nil && (!MayLook(dir) || !DiskAnswers(dir, DiskWait)) {
			return filepath.Join(dir, path), nil
		}
	}
	return filepath.Abs(path)
}

// KernelPath is path made absolute by the kernel's name for the working
// directory, which may be another than the one the user went there by (a
// symlink). It looks nowhere.
func KernelPath(path string) (string, error) {
	if filepath.IsAbs(path) {
		return filepath.Clean(path), nil
	}
	dir, err := syscall.Getwd()
	return filepath.Join(dir, path), err
}

// OnOthersMount reports whether path, an absolute one, leads to another user's
// FUSE file system, and where on it, without looking there: symlinks on the way
// are followed, those on it aren't. Whoever owns a folder can have a link in it
// lead to theirs, so each step is checked before it's taken. ErrDiskSilent is that
// a disk on the way didn't answer.
func OnOthersMount(path string) (there string, theirs bool, err error) {
	others, silent, network := ownMounts()
	if len(others) == 0 {
		return "", false, nil
	}
	there, theirs, gone := onMount(path, others, append(silent[:len(silent):len(silent)], network...), DiskWait)
	if gone {
		err = ErrDiskSilent
	}
	return there, theirs, err
}

// OnSilentMount reports whether path leads to a FUSE file system that may not
// answer, whoever mounted it: for a look that nobody asked for, since a disk that
// doesn't (a network one that is gone) would keep witr from ending.
func OnSilentMount(path string) bool {
	_, silent, network := ownMounts()
	if len(silent) == 0 {
		return false
	}
	if !filepath.IsAbs(path) {
		dir, err := syscall.Getwd() // not os.Getwd, which looks there
		if err != nil {
			return true
		}
		path = dir + "/" + path // not joined, which would take "link/.." away
	}
	_, on, gone := onMount(path, silent, network, lookWait)
	return on || gone
}

// onMount follows path until it leads to one of points, and returns where on it.
// A disk mounted at one of ask is asked before it's entered; gone is that it
// didn't answer within wait.
func onMount(path string, points, ask []string, wait time.Duration) (there string, on, gone bool) {
	if len(points)+len(ask) == 0 {
		return "", false, false
	}
	asked := ""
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
		if mountOf(next, points) != "" {
			return filepath.Join(next, filepath.Join(left...)), true, false
		}
		if disk := mountOf(next, ask); disk != "" && disk != asked {
			if !diskAnswers(disk, next+"/"+strings.Join(left, "/"), wait) {
				return "", false, true
			}
			asked = disk
		}
		to, err := os.Readlink(next)
		if err != nil { // no symlink, or nothing there
			real = next
			continue
		}
		if links++; links > maxLinks {
			return "", false, false // the kernel gives up on it too
		}
		if filepath.IsAbs(to) {
			real = "/"
		}
		left = append(strings.Split(to, "/"), left...)
	}
	return "", false, false
}

// mountOf is the one of points that path is on, or "".
func mountOf(path string, points []string) string {
	for _, p := range points {
		if path == p || strings.HasPrefix(path, p+"/") {
			return p
		}
	}
	return ""
}

// diskAnswers is DiskAnswers for path on the disk mounted at disk. Within a run
// over many processes, a path is asked about once.
func diskAnswers(disk, path string, wait time.Duration) bool {
	return answered.Get(question{path, wait}, func() bool { return askDisk(disk, path, wait) })
}

type question struct {
	path string
	wait time.Duration
}

var answered batch.Memo[question, bool]
