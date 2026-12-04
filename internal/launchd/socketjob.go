//go:build darwin

package launchd

import (
	"bytes"
	"net"
	"os"
	"os/user"
	"path/filepath"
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
// launchd confirms which of them is loaded with a socket on port. nil when
// none is, or when more than one is.
func FindSocketJob(port int) *SocketJob {
	return socketJobs.get(strconv.Itoa(port), func() *SocketJob { return findSocketJob(port) })
}

func findSocketJob(port int) *SocketJob {
	// One launchctl call per plist, a few milliseconds each, so a few at once.
	cands := socketPlists()
	jobs := make([]*SocketJob, len(cands))
	work := make(chan int)
	var wg sync.WaitGroup
	for range blameWorkers {
		wg.Go(func() {
			for i := range work {
				jobs[i] = cands[i].loadedJob(port)
			}
		})
	}
	for i := range cands {
		work <- i
	}
	close(work)
	wg.Wait()

	var found *SocketJob
	for _, job := range jobs {
		if job == nil {
			continue
		}
		if found != nil && found.Info.Label != job.Info.Label {
			return nil // two jobs claim the port: launchd stays the answer
		}
		found = job
	}
	return found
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
			out, err := sysbin.Command("launchctl", "print", domain+"/"+labels[i]).Output()
			if err != nil {
				continue
			}
			socks, program := parseSocketPrint(string(out))
			for _, s := range socks {
				if s.port() != port {
					continue
				}
				files := parseJobPrint(string(out))
				plist := c.path // launchd's own path wins: the label may be loaded from another copy
				if files.plist != "" {
					if _, err := os.Stat(files.plist); err == nil {
						plist = files.plist
					}
				}
				return &SocketJob{Info: jobInfo(labels[i], domain, plist, files), Program: program}
			}
			return nil // loaded, with no socket on port
		}
		if i == 0 {
			if l := plistLabel(c.path); l != "" && l != labels[0] {
				labels = append(labels, l)
			}
		}
	}
	return nil
}

// plistLabel reads a plist's Label.
func plistLabel(path string) string {
	out, err := sysbin.Command("plutil", "-extract", "Label", "raw", "-o", "-", path).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// socketPlists lists the plists in the usual folders that declare a socket.
// Reading each file for the key is quick, and binary plists keep their key
// names as plain bytes too. Agents load in the session of the user whose
// agents they are: witr's own, or under sudo the user who ran it.
func socketPlists() []socketPlist {
	type folder struct {
		dir     string
		domains []string
	}
	var folders []folder
	if uid, home := agentOwner(); uid > 0 {
		agents := []string{"gui/" + strconv.Itoa(uid), "user/" + strconv.Itoa(uid)}
		if home != "" {
			folders = append(folders, folder{filepath.Join(home, "Library", "LaunchAgents"), agents})
		}
		folders = append(folders, folder{"/Library/LaunchAgents", agents}, folder{"/System/Library/LaunchAgents", agents})
	}
	folders = append(folders, folder{"/Library/LaunchDaemons", []string{"system"}}, folder{"/System/Library/LaunchDaemons", []string{"system"}})

	var out []socketPlist
	for _, f := range folders {
		entries, err := os.ReadDir(f.dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".plist") {
				continue
			}
			path := filepath.Join(f.dir, e.Name())
			if data, err := safefile.Read(path, 1<<20); err == nil && bytes.Contains(data, []byte("SockServiceName")) {
				out = append(out, socketPlist{path, f.domains})
			}
		}
	}
	return out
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
