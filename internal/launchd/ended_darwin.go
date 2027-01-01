//go:build darwin

package launchd

import (
	"bytes"
	"cmp"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/safefile"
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

// HistoriesOf is AllHistories of the jobs whose label has label in it. Most of
// the log is about others, and finding the lines that aren't takes far less time
// than reading them all.
func HistoriesOf(label string) map[string]*JobHistory {
	return Histories(readLog(time.Time{}, func(data []byte) []byte { return linesWith(data, []byte(label)) }))
}

// linesWith is the lines of data that word is in.
func linesWith(data, word []byte) []byte {
	var out []byte
	for len(data) > 0 {
		i := bytes.Index(data, word)
		if i < 0 {
			break
		}
		start, end := bytes.LastIndexByte(data[:i], '\n')+1, len(data)
		if n := bytes.IndexByte(data[i:], '\n'); n >= 0 {
			end = i + n + 1
		}
		out = append(out, data[start:end]...)
		data = data[end:]
	}
	return out
}

// ReadLog reads launchd's log, the rotated files included, oldest first.
// since bounds how far back: a file last written before it is left out.
func ReadLog(since time.Time) []LogEntry {
	return readLog(since, func(data []byte) []byte { return data })
}

// readLog is ReadLog of what part takes from each file.
func readLog(since time.Time, part func(data []byte) []byte) []LogEntry {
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
			entries = append(entries, ParseLog(part(data))...)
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

// OwnLabel is the label that the plist itself gives its job, which launchd goes
// by: ssh.plist's is com.openssh.sshd. The file's name when that can't be read.
func (p JobPlist) OwnLabel() string {
	data, err := safefile.Read(p.Path, 1<<20)
	if err != nil {
		return p.Label
	}
	return cmp.Or(xmlLabel(data), binaryLabel(data), plistLabel(p.Path), p.Label)
}

var (
	labelKey   = []byte("<key>Label</key>")
	labelValue = regexp.MustCompile(`^\s*<string>([^<&]+)</string>`)
)

// xmlLabel is the Label of a plist in XML, "" when that takes a real reader of
// XML. A lookup can go by hundreds of plists, so plutil isn't started for each.
func xmlLabel(plist []byte) string {
	_, after, ok := bytes.Cut(plist, labelKey)
	if !ok || bytes.Contains(after, labelKey) || bytes.Contains(plist, []byte("<!--")) {
		return ""
	}
	if m := labelValue.FindSubmatch(after); m != nil {
		return string(m[1])
	}
	return ""
}

// binaryLabel is the Label of a binary plist, "" for another file: the last 32
// bytes say where the offsets of its objects are, and which one is the dict
// that has it.
func binaryLabel(plist []byte) string {
	if !bytes.HasPrefix(plist, []byte("bplist00")) || len(plist) < 40 {
		return ""
	}
	number := func(at, size int) int { // -1 outside the file
		if size < 1 || size > 8 || at < 0 || at > len(plist)-size {
			return -1
		}
		n := 0
		for _, b := range plist[at : at+size] {
			n = n<<8 | int(b)
		}
		return max(n, -1)
	}
	end := len(plist) - 32
	offsetSize, refSize, top, table := number(end+6, 1), number(end+7, 1), number(end+16, 8), number(end+24, 8)
	// object is the kind of an object, how much it holds, and where.
	object := func(ref int) (kind, count, at int) {
		if ref < 0 || ref > len(plist) || table < 0 || table > len(plist) {
			return -1, 0, 0
		}
		at = number(table+ref*offsetSize, offsetSize)
		mark := number(at, 1)
		if at++; mark < 0 {
			return -1, 0, 0
		}
		if count = mark & 0xf; count == 0xf {
			size := 1 << (max(number(at, 1), 0) & 0xf)
			count = number(at+1, size)
			at += 1 + size
		}
		return mark >> 4, count, at
	}
	text := func(ref int) string {
		kind, count, at := object(ref)
		if kind != 5 || count < 0 || at > len(plist)-count { // ASCII
			return ""
		}
		return string(plist[at : at+count])
	}
	kind, count, at := object(top)
	if kind != 0xd || count > len(plist) {
		return ""
	}
	for i := range count {
		if text(number(at+i*refSize, refSize)) == "Label" {
			return text(number(at+(count+i)*refSize, refSize))
		}
	}
	return ""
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

// Signal is the signal that ended its last run, "" for none.
func (j LoadedJob) Signal() string {
	if j.Status >= 0 {
		return ""
	}
	return signalNumber(-j.Status)
}

// LoadedJobs lists the jobs loaded in domain, none when witr may not ask.
func LoadedJobs(domain string) []LoadedJob {
	var jobs []LoadedJob
	for _, j := range printedDomain(domain) {
		jobs = append(jobs, LoadedJob{Label: j.label, PID: j.pid, Status: j.status})
	}
	return jobs
}

// Loaded reports whether the job label is loaded in domain, and its PID, 0 when
// it isn't running. launchd's list of a domain's jobs answers for any number of
// them, in the time that asking about one takes.
func Loaded(domain, label string) (pid int, loaded bool) {
	for _, j := range printedDomain(domain) {
		if j.label == label {
			return j.pid, true
		}
	}
	return 0, false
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
