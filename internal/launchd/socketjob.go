//go:build darwin

package launchd

import (
	"bytes"
	"net"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/pranshuparmar/witr/internal/safefile"
	"github.com/pranshuparmar/witr/internal/sysbin"
)

// SocketJob is a loaded launchd job with a socket on a port.
type SocketJob struct {
	Info    *LaunchdInfo // label, domain, plist, triggers and output files
	Program string       // the program launchd starts for a connection
}

var socketJobs = newCache[*SocketJob]()

// FindSocketJob finds the loaded job whose launchd socket listens on port.
// Until a connection starts a socket-activated job, and again after it
// exits, launchd alone holds the socket, so the port reads as launchd's.
// The jobs that declare sockets are found in the usual plist folders, and
// launchd confirms which of them is loaded with a socket on port. When none
// is, launchd is asked about the jobs loaded from anywhere else (an app's
// own folder, a plist loaded by hand). nil when none is, or when more than
// one is.
func FindSocketJob(port int) *SocketJob {
	return socketJobs.get(strconv.Itoa(port), func() *SocketJob { return findSocketJob(port) })
}

func findSocketJob(port int) *SocketJob {
	folders := plistFolders()
	cands, known := socketPlists(folders)
	jobs := askEach(cands, func(c socketPlist) *SocketJob { return c.loadedJob(port) })
	if len(jobs) == 0 {
		jobs = askEach(loadedElsewhere(folders, known), func(j loadedJob) *SocketJob {
			job, _ := socketJobAt(j.domain, j.label, "", port)
			return job
		})
	}
	var found *SocketJob
	for _, job := range jobs {
		if found != nil && found.Info.Label != job.Info.Label {
			return nil // two jobs claim the port: launchd stays the answer
		}
		found = job
	}
	return found
}

// askEach calls ask for each of items, a few at a time, as each asks launchctl
// something that takes a few milliseconds, and returns the jobs found.
func askEach[T any](items []T, ask func(T) *SocketJob) []*SocketJob {
	jobs := make([]*SocketJob, len(items))
	work := make(chan int)
	var wg sync.WaitGroup
	for range blameWorkers {
		wg.Go(func() {
			for i := range work {
				jobs[i] = ask(items[i])
			}
		})
	}
	for i := range items {
		work <- i
	}
	close(work)
	wg.Wait()
	return slices.DeleteFunc(jobs, func(j *SocketJob) bool { return j == nil })
}

// loadedJob is a job loaded in a domain.
type loadedJob struct{ domain, label string }

// loadedElsewhere lists the jobs loaded in the folders' domains that none of
// the folders has a plist named after (known).
func loadedElsewhere(folders []plistFolder, known map[string]bool) []loadedJob {
	var out []loadedJob
	seen := map[string]bool{}
	for _, f := range folders {
		for _, domain := range f.domains {
			if seen[domain] {
				continue
			}
			seen[domain] = true
			for _, j := range printedDomain(domain) {
				if !known[j.label] {
					out = append(out, loadedJob{domain, j.label})
				}
			}
		}
	}
	return out
}

// socketPlist is a plist that declares sockets, with the domains its job
// loads in.
type socketPlist struct {
	path    string
	domains []string
}

// loadedJob asks launchd for c's job in each of its domains, and returns it
// when it's loaded with a socket on port. The label is usually the file's
// name; the plist's own Label is read only when that isn't loaded.
func (c socketPlist) loadedJob(port int) *SocketJob {
	labels := []string{strings.TrimSuffix(filepath.Base(c.path), ".plist")}
	for i := 0; i < len(labels); i++ {
		for _, domain := range c.domains {
			if job, loaded := socketJobAt(domain, labels[i], c.path, port); loaded {
				return job
			}
		}
		if i == 0 {
			if l := plistLabel(c.path); l != "" && l != labels[0] {
				labels = append(labels, l)
			}
		}
	}
	return nil
}

// socketJobAt asks launchd for the job label in domain: loaded is whether
// it's there, and job is nil unless it has a socket on port. plist is the
// job's plist where launchd names none.
func socketJobAt(domain, label, plist string, port int) (job *SocketJob, loaded bool) {
	out, err := launchctlPrint(domain + "/" + label)
	if err != nil {
		return nil, false
	}
	socks, program := parseSocketPrint(out)
	if !slices.ContainsFunc(socks, func(s jobSocket) bool { return s.port() == port }) {
		return nil, true
	}
	files := parseJobPrint(out)
	if isPlistFile(files.plist) {
		plist = files.plist // launchd's own path wins: the label may be loaded from another copy
	}
	return &SocketJob{Info: jobInfo(label, domain, plist, files), Program: program}, true
}

// plistLabel reads a plist's Label.
func plistLabel(path string) string {
	out, err := sysbin.Command("plutil", "-extract", "Label", "raw", "-o", "-", path).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// plistFolder is a folder launchd loads plists from, with the domains their
// jobs load in.
type plistFolder struct {
	dir     string
	domains []string
}

// plistFolders are the usual folders. Agents load in the session of the user
// whose agents they are: witr's own, or under sudo the user who ran it. A
// variable for tests.
var plistFolders = func() []plistFolder {
	var folders []plistFolder
	if uid, home := agentOwner(); uid > 0 {
		agents := []string{"gui/" + strconv.Itoa(uid), "user/" + strconv.Itoa(uid)}
		if home != "" {
			folders = append(folders, plistFolder{filepath.Join(home, "Library", "LaunchAgents"), agents})
		}
		folders = append(folders, plistFolder{"/Library/LaunchAgents", agents}, plistFolder{"/System/Library/LaunchAgents", agents})
	}
	return append(folders, plistFolder{"/Library/LaunchDaemons", []string{"system"}}, plistFolder{"/System/Library/LaunchDaemons", []string{"system"}})
}

// socketPlists lists the plists in folders that declare a socket, and the
// labels every plist there is named after. Reading each file for the key is
// quick, and binary plists keep their key names as plain bytes too.
func socketPlists(folders []plistFolder) (out []socketPlist, labels map[string]bool) {
	labels = map[string]bool{}
	for _, f := range folders {
		entries, err := os.ReadDir(f.dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			label, ok := strings.CutSuffix(e.Name(), ".plist")
			if e.IsDir() || !ok {
				continue
			}
			labels[label] = true
			path := filepath.Join(f.dir, e.Name())
			if data, err := safefile.Read(path, 1<<20); err == nil && bytes.Contains(data, []byte("SockServiceName")) {
				out = append(out, socketPlist{path, f.domains})
			}
		}
	}
	return out, labels
}

// agentOwner is the user whose launch agents count: witr's own user, or as
// root the one who ran sudo; uid 0 when there's none (root without sudo).
func agentOwner() (uid int, home string) {
	uid = os.Geteuid()
	if uid == 0 {
		n, err := strconv.Atoi(os.Getenv("SUDO_UID"))
		if err != nil || n <= 0 {
			return 0, ""
		}
		uid = n
	}
	if u, err := user.LookupId(strconv.Itoa(uid)); err == nil {
		home = u.HomeDir
	}
	return uid, home
}

// jobSocket is one socket in a job's `launchctl print`: its service, a port
// number or a name from /etc/services, and its type (stream or dgram).
type jobSocket struct {
	service, kind string
}

// port is the socket's port number, 0 when it can't be told.
func (s jobSocket) port() int {
	if n, err := strconv.Atoi(s.service); err == nil {
		return n
	}
	network := "tcp"
	if s.kind == "dgram" {
		network = "udp"
	}
	if n, err := net.LookupPort(network, s.service); err == nil {
		return n
	}
	return 0
}

// parseSocketPrint reads the sockets block of `launchctl print
// <domain>/<label>` and the program the job runs. Each socket is a block
// under "sockets", with "type" and "service name" lines; the "sockets" list
// inside a socket's block holds launchd's descriptors and isn't one.
func parseSocketPrint(out string) (socks []jobSocket, program string) {
	var stack []string
	current := -1
	inSocket := func() bool { return len(stack) == 3 && stack[1] == "sockets" }
	for line := range strings.Lines(out) {
		t := strings.TrimSpace(line)
		switch {
		case strings.HasSuffix(t, "{"):
			name := strings.TrimSpace(strings.TrimSuffix(t, "{"))
			stack = append(stack, strings.TrimSpace(strings.TrimSuffix(name, "=")))
			if inSocket() {
				socks = append(socks, jobSocket{})
				current = len(socks) - 1
			}
			continue
		case t == "}":
			if inSocket() {
				current = -1
			}
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			continue
		}
		k, v, ok := strings.Cut(t, " = ")
		switch {
		case len(stack) == 1 && ok && k == "program":
			program = v
		case len(stack) == 2 && stack[1] == "arguments" && !ok && program == "":
			program = t
		case inSocket() && ok && current >= 0:
			switch k {
			case "service name":
				socks[current].service = v
			case "type":
				socks[current].kind = v
			}
		}
	}
	return socks, program
}
