//go:build darwin

package launchd

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// logDir is where launchd keeps its log: launchd.log, and the older ones it
// was rotated from, launchd.log.1 the newest of them. A variable for tests.
var logDir = "/var/log/com.apple.xpc.launchd"

// maxLogFile bounds what is read of one log file: launchd rotates them at
// about 10 MB.
const maxLogFile = 64 << 20

// AllHistories is Histories of the whole log, read once for the several jobs
// that a run of witr explains.
func AllHistories() map[string]*JobHistory {
	return allHistories.get("", func() map[string]*JobHistory { return Histories(ReadLog(time.Time{})) })
}

var allHistories = newCache[map[string]*JobHistory]()

// ReadLog reads launchd's log, the rotated files included, oldest first.
// since bounds how far back: a file last written before it is left out.
func ReadLog(since time.Time) []LogEntry {
	var entries []LogEntry
	for i := 9; i >= 0; i-- {
		path := filepath.Join(logDir, "launchd.log")
		if i > 0 {
			path += "." + strconv.Itoa(i)
		}
		fi, err := os.Lstat(path)
		if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxLogFile || fi.ModTime().Before(since) {
			continue
		}
		if data, err := os.ReadFile(path); err == nil {
			entries = append(entries, ParseLog(data)...)
		}
	}
	return entries
}

// StateOf asks launchd about the job label in domain; one that isn't loaded
// has the zero state.
func StateOf(domain, label string) (JobState, *LaunchdInfo) {
	out, err := launchctlPrint(domain + "/" + label)
	if err != nil {
		return JobState{}, nil
	}
	files := parseJobPrint(out)
	return parseJobState(out), jobInfo(label, domain, jobPlist(label, files), files)
}

// JobPlist is a job's plist in one of the folders launchd loads them from.
type JobPlist struct {
	Path    string
	Label   string   // as the file is named, which is the custom
	Domains []string // where its job loads
}

// JobPlists lists the plists of the folders launchd loads for the user whose
// jobs count (witr's own, or under sudo the one who ran it) and the system.
func JobPlists() []JobPlist {
	var out []JobPlist
	for _, f := range plistFolders() {
		entries, err := os.ReadDir(f.dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if label, ok := strings.CutSuffix(e.Name(), ".plist"); ok && !e.IsDir() {
				out = append(out, JobPlist{Path: filepath.Join(f.dir, e.Name()), Label: label, Domains: f.domains})
			}
		}
	}
	return out
}

// UserDomains are the domains of the user whose jobs count, and the system's.
func UserDomains() []string {
	domains := []string{"system"}
	if uid, _ := agentOwner(); uid > 0 {
		u := strconv.Itoa(uid)
		domains = append([]string{"gui/" + u, "user/" + u}, domains...)
	}
	return domains
}

// UserHome is the home folder of the user whose jobs count, "" for none.
func UserHome() string {
	_, home := agentOwner()
	return home
}

// LoadedJob is a job loaded in a domain.
type LoadedJob struct {
	Label  string
	PID    int // 0 when it isn't running
	Status int // what its last run ended with: an exit code, or a signal's number below 0
}

// LoadedJobs lists the jobs loaded in domain, none when witr may not ask.
func LoadedJobs(domain string) []LoadedJob {
	var jobs []LoadedJob
	for _, j := range printedDomain(domain) {
		jobs = append(jobs, LoadedJob{Label: j.label, PID: j.pid, Status: j.status})
	}
	return jobs
}

// InstancePIDs are the running processes of the job label that have labels of
// their own, in the domains of UserDomains.
func InstancePIDs(label string) []int {
	var pids []int
	for _, d := range UserDomains() {
		pids = append(pids, instancePIDs(printedDomain(d), label)...)
	}
	return pids
}

// IsDisabled reports whether the job label is disabled in domain, as
// `launchctl disable` leaves it.
func IsDisabled(domain, label string) bool {
	return disabledJobs.get(domain, func() map[string]bool {
		out, err := launchctlDisabled(domain)
		if err != nil {
			return nil
		}
		return parseDisabled(out)
	})[label]
}

var disabledJobs = newCache[map[string]bool]()

// launchctlDisabled is `launchctl print-disabled <domain>`. A variable for
// tests.
var launchctlDisabled = func(domain string) (string, error) {
	out, err := launchctl("print-disabled", domain)
	return string(out), err
}
