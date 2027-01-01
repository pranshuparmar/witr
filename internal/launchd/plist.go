//go:build darwin

package launchd

import (
	"bytes"
	"cmp"
	"encoding/xml"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"golang.org/x/sys/unix"
)

// LaunchdInfo contains parsed information about a launchd service
type LaunchdInfo struct {
	Label     string
	Comment   string
	PlistPath string
	Domain    string // user, system, or gui/<uid>

	// JobType is the job's type as launchctl print gives it (LaunchAgent,
	// LaunchDaemon, LaunchAngel, XPCService, Submitted), "" when unknown;
	// App says launchd spawned it as an app (its spawn type).
	JobType string
	App     bool

	// Triggers
	RunAtLoad bool
	// KeepAlive is the loaded job's KeepAlive setting as launchctl print
	// reports it ("true", "after a crash", …), "" when it reports none.
	KeepAlive             string
	StartInterval         int    // seconds
	StartCalendarInterval string // human-readable schedule
	WatchPaths            []string
	QueueDirectories      []string

	// Program info
	Program          string
	ProgramArguments []string

	// Where launchd sends the job's output
	StandardOutPath   string
	StandardErrorPath string
}

// plistDict represents a plist dictionary for XML parsing
type plistDict struct {
	Keys   []string
	Values []plistValue
}

type plistValue struct {
	String  string
	Integer int
	Bool    *bool
	Array   []string
	Dict    *plistDict
}

// plist search paths in order of precedence
var plistSearchPaths = []string{
	"~/Library/LaunchAgents",
	"/Library/LaunchAgents",
	"/Library/LaunchDaemons",
	"/System/Library/LaunchAgents",
	"/System/Library/LaunchDaemons",
}

// errNotAJob is a process launchd didn't start itself.
var errNotAJob = errors.New("process is no launchd job of its own")

// GetServiceLabel returns the label and domain of the launchd job pid runs
// as. A batch run knows every job from the state it read first. Otherwise a
// process that launchd isn't the parent of, as it is of every job, is none,
// and for another launchctl's quicker commands are asked, which don't show
// the jobs of other users' and other processes' domains, and then launchd's
// whole state.
func GetServiceLabel(pid int) (string, string, error) {
	if job, isJob, known := preloadedState().jobFrom(pid); known {
		if !isJob {
			return "", "", errNotAJob
		}
		return job.label, job.domain, nil
	}
	if !launchdsChild(pid) {
		return "", "", errNotAJob
	}
	label, domain, err := serviceLabel(pid)
	if err != nil {
		if job, isJob, known := stateFor(pid, anyAge).jobFrom(pid); known && isJob {
			return job.label, job.domain, nil
		}
	}
	return label, domain, err
}

// launchdsChild reports whether launchd is pid's parent, or was until a
// debugger attached to pid and took its place. A variable for tests.
var launchdsChild = func(pid int) bool {
	kp := kernelRecord(pid)
	if kp == nil {
		return false
	}
	return kp.Eproc.Ppid == 1 || kp.Proc.P_flag&pTraced != 0 && kp.Proc.P_oppid == 1
}

const pTraced = 0x800 // P_TRACED (sys/proc.h)

// serviceLabel asks launchctl's blame, list and print about pid.
func serviceLabel(pid int) (string, string, error) {
	// launchctl blame <pid> returns the service that started the process
	out, err := Blame(pid)
	if err != nil {
		return "", "", fmt.Errorf("launchctl blame failed: %w", err)
	}

	// Output format varies:
	// - "system/com.apple.example" or "gui/501/com.example.app" (real service)
	// - "speculative", "non-ipc demand", "launch job demand", "ipc (mach)" (blame reasons)
	line := strings.TrimSpace(string(out))
	if line == "" {
		return "", "", fmt.Errorf("no service label found for pid %d", pid)
	}

	// Check if this is a real service path (contains "/" and starts with domain)
	if !strings.Contains(line, "/") {
		// This is a blame reason, not a service label
		// Try to find the service by querying launchctl list
		label, domain := findServiceByPID(pid)
		if label != "" {
			return label, domain, nil
		}
		if label, domain := jobByPID(pid); label != "" {
			return label, domain, nil
		}
		return "", "", fmt.Errorf("process not managed by a named launchd service: %s", line)
	}

	domain, label := splitServicePath(line)
	return label, domain, nil
}

// splitServicePath splits a launchd service path into its domain and label:
// system/<label>, or gui/<uid>/<label>, user/<uid>/<label>,
// login/<asid>/<label>, session/<asid>/<label> and pid/<pid>/<label>, whose
// domains carry an id too. launchctl(1) names the audit-session domain
// login/<asid>; `launchctl help` lists session/<asid> as well, though
// launchctl print doesn't take it (macOS 27.2), so it's split only so that
// its label never reads as "<asid>/<label>".
func splitServicePath(path string) (domain, label string) {
	domain, label, ok := strings.Cut(path, "/")
	if !ok {
		return "", path
	}
	switch domain {
	case "gui", "user", "login", "session", "pid":
		if id, rest, ok := strings.Cut(label, "/"); ok {
			return domain + "/" + id, rest
		}
	}
	return domain, label
}

// findServiceByPID queries launchctl list to find a service matching the given PID
func findServiceByPID(pid int) (string, string) {
	// launchctl list shows: PID Status Label
	out, err := launchctlList.get("", func() commandOutput {
		out, err := sysbin.Command("launchctl", "list").Output()
		return commandOutput{out, err}
	}).values()
	if err != nil {
		return "", ""
	}

	if label := listedJob(string(out), pid); label != "" {
		return label, listDomain(pid, os.Geteuid())
	}
	return "", ""
}

// listedJob returns the label `launchctl list` gives pid. Its columns, PID,
// status and label, are separated by tabs, and a label may hold spaces.
func listedJob(out string, pid int) string {
	pidStr := strconv.Itoa(pid)
	for line := range strings.Lines(out) {
		fields := strings.SplitN(strings.TrimRight(line, "\r\n"), "\t", 3)
		if len(fields) == 3 && strings.TrimSpace(fields[0]) == pidStr {
			return strings.TrimSpace(fields[2])
		}
	}
	return ""
}

// listDomain is the domain of pid's job, found by `launchctl list` run as
// euid. Root's list is the system domain's. Anyone else's has the jobs of
// their background domain (user/<uid>), and also those of their GUI session
// (gui/<uid>) when witr runs in one rather than over SSH or from cron, so the
// job is looked up in both. The label says nothing about it: Dock and Finder
// are com.apple.* agents. "user" means neither had it, and has jobFilesFor
// try every domain.
func listDomain(pid, euid int) string {
	if euid == 0 {
		return "system"
	}
	u := strconv.Itoa(euid)
	for _, d := range []string{"gui/" + u, "user/" + u} {
		if jobsIn(d)[pid] != "" {
			return d
		}
	}
	return "user"
}

// FindPlistPath searches for the plist file for a given service label
func FindPlistPath(label string) string {
	homeDir, _ := os.UserHomeDir()

	for _, searchPath := range plistSearchPaths {
		path := searchPath
		if strings.HasPrefix(path, "~") {
			path = filepath.Join(homeDir, path[1:])
		}

		plistPath := filepath.Join(path, label+".plist")
		if _, err := os.Stat(plistPath); err == nil {
			return plistPath
		}
	}

	return ""
}

// ParsePlist reads and parses a launchd plist file
func ParsePlist(path string) (*LaunchdInfo, error) {
	out, err := plistXML(path)
	if err != nil {
		return nil, fmt.Errorf("failed to convert plist: %w", err)
	}
	return parsePlistFile(path, out)
}

func parsePlistFile(path string, xml []byte) (*LaunchdInfo, error) {
	info := &LaunchdInfo{PlistPath: path}
	if err := parsePlistXML(xml, info); err != nil {
		return nil, err
	}
	return info, nil
}

// plistXML is the plist files at paths as XML, whichever format they are in,
// one after the other. It fails when one of them can't be read. A variable for
// tests.
var plistXML = func(paths ...string) ([]byte, error) {
	return sysbin.Command("plutil", append([]string{"-convert", "xml1", "-o", "-"}, paths...)...).Output()
}

// readPlists parses the plists at paths for a run about to look them all up:
// starting plutil takes far longer than what it does. Where it can't read one
// of them, each half is asked for, so that the others are still read together.
func readPlists(paths []string) {
	if len(paths) < 2 {
		return // read when asked for
	}
	out, err := plistXML(paths...)
	if docs := strings.SplitAfter(string(out), "</plist>\n"); err == nil && len(docs) == len(paths)+1 {
		for i, path := range paths {
			info, err := parsePlistFile(path, []byte(docs[i]))
			plists.put(path, parsedPlist{info, err})
		}
		return
	}
	readPlists(paths[:len(paths)/2])
	readPlists(paths[len(paths)/2:])
}

// parsePlistXML parses XML plist data into LaunchdInfo
func parsePlistXML(data []byte, info *LaunchdInfo) error {
	decoder := xml.NewDecoder(bytes.NewReader(data))

	var currentKey string
	var dictDepth int // Track dict nesting depth (1 = root dict)

	for {
		token, err := decoder.Token()
		if err != nil {
			break
		}

		switch t := token.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "dict":
				dictDepth++
				if dictDepth == 2 && currentKey == "StartCalendarInterval" {
					cal := parseCalendarDict(decoder)
					info.StartCalendarInterval = formatCalendarInterval(cal)
					currentKey = ""
					// parseCalendarDict consumes the nested </dict> that we
					// just counted above; balance the depth here so the rest
					// of the root dictionary is still parsed.
					dictDepth--
					continue
				}
				// Skip other nested dicts by clearing currentKey
				if dictDepth > 1 {
					currentKey = ""
				}
			case "key":
				// Only capture keys at root dict level
				if dictDepth == 1 {
					var key string
					decoder.DecodeElement(&key, &t)
					currentKey = key
				}
			case "string":
				if dictDepth == 1 && currentKey != "" {
					var val string
					decoder.DecodeElement(&val, &t)
					handleStringValue(info, currentKey, val)
					currentKey = ""
				}
			case "integer":
				if dictDepth == 1 && currentKey != "" {
					var val string
					decoder.DecodeElement(&val, &t)
					if i, err := strconv.Atoi(val); err == nil {
						handleIntValue(info, currentKey, i)
					}
					currentKey = ""
				}
			case "true":
				if dictDepth == 1 && currentKey != "" {
					handleBoolValue(info, currentKey, true)
					currentKey = ""
				}
			case "false":
				if dictDepth == 1 && currentKey != "" {
					handleBoolValue(info, currentKey, false)
					currentKey = ""
				}
			case "array":
				if dictDepth == 1 && currentKey == "StartCalendarInterval" {
					intervals := parseCalendarArray(decoder)
					info.StartCalendarInterval = intervals
					currentKey = ""
				} else if dictDepth == 1 && currentKey != "" {
					arr := parseArray(decoder)
					handleArrayValue(info, currentKey, arr)
					currentKey = ""
				}
			}
		case xml.EndElement:
			if t.Name.Local == "dict" {
				dictDepth--
			}
		}
	}

	return nil
}

func parseArray(decoder *xml.Decoder) []string {
	var result []string
	depth := 1

	for depth > 0 {
		token, err := decoder.Token()
		if err != nil {
			break
		}

		switch t := token.(type) {
		case xml.StartElement:
			if t.Name.Local == "array" {
				depth++
			} else if t.Name.Local == "string" {
				var val string
				decoder.DecodeElement(&val, &t)
				result = append(result, val)
			}
		case xml.EndElement:
			if t.Name.Local == "array" {
				depth--
			}
		}
	}

	return result
}

// parseCalendarDict parses a single StartCalendarInterval dict into key-value pairs.
func parseCalendarDict(decoder *xml.Decoder) map[string]int {
	result := make(map[string]int)
	var currentKey string

	for {
		token, err := decoder.Token()
		if err != nil {
			break
		}
		switch t := token.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "key":
				var key string
				decoder.DecodeElement(&key, &t)
				currentKey = key
			case "integer":
				var val string
				decoder.DecodeElement(&val, &t)
				if currentKey != "" {
					if i, err := strconv.Atoi(val); err == nil {
						result[currentKey] = i
					}
					currentKey = ""
				}
			}
		case xml.EndElement:
			if t.Name.Local == "dict" {
				return result
			}
		}
	}
	return result
}

// parseCalendarArray parses an array of StartCalendarInterval dicts.
func parseCalendarArray(decoder *xml.Decoder) string {
	var intervals []string
	depth := 1

	for depth > 0 {
		token, err := decoder.Token()
		if err != nil {
			break
		}
		switch t := token.(type) {
		case xml.StartElement:
			if t.Name.Local == "array" {
				depth++
			} else if t.Name.Local == "dict" {
				cal := parseCalendarDict(decoder)
				if s := formatCalendarInterval(cal); s != "" {
					intervals = append(intervals, s)
				}
			}
		case xml.EndElement:
			if t.Name.Local == "array" {
				depth--
			}
		}
	}

	if len(intervals) == 0 {
		return ""
	}
	return strings.Join(intervals, "; ")
}

// formatCalendarInterval converts a calendar dict into a human-readable
// string, by launchd's rule: a key missing below the smallest one given is
// 0 (the 1st, for a day), and one missing above it matches any value. So
// Weekday-only fires at 00:00 that day, Month-only on its 1st at 00:00,
// Minute-only every hour, and an empty dict every minute.
func formatCalendarInterval(cal map[string]int) string {
	if len(cal) == 0 {
		return "every minute"
	}
	weekdays := []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	w, hasWeekday := cal["Weekday"]
	hasWeekday = hasWeekday && w >= 0 && w <= 7 // launchd counts 0 and 7 as Sunday
	month, hasMonth := cal["Month"]
	day, hasDay := cal["Day"]
	h, hasHour := cal["Hour"]
	min, hasMin := cal["Minute"]
	if !hasWeekday && !hasMonth && !hasDay && !hasHour && !hasMin {
		return ""
	}

	var date string
	switch {
	case hasMonth && hasDay:
		date = fmt.Sprintf("month %d, day %d", month, day)
	case hasMonth && !hasWeekday && !hasHour && !hasMin:
		date = fmt.Sprintf("month %d, day 1", month)
	case hasMonth:
		date = fmt.Sprintf("month %d", month)
	case hasDay:
		date = fmt.Sprintf("day %d", day)
	}
	if hasWeekday {
		switch {
		case date == "":
			date = weekdays[w%7]
		case hasDay:
			date = weekdays[w%7] + ", " + date
		default:
			date = weekdays[w%7] + " in " + date
		}
	}

	var at string
	switch {
	case hasHour && hasMin:
		at = fmt.Sprintf("at %02d:%02d", h, min)
	case hasHour:
		at = fmt.Sprintf("at %02d:00", h)
	case hasMin:
		at = fmt.Sprintf("at *:%02d", min)
	default:
		at = "at 00:00"
	}
	if date == "" {
		return at
	}
	return date + " " + at
}

func handleStringValue(info *LaunchdInfo, key, val string) {
	switch key {
	case "Label":
		info.Label = val
	case "Comment":
		info.Comment = val
	case "Program":
		info.Program = val
	case "StandardOutPath":
		info.StandardOutPath = val
	case "StandardErrorPath":
		info.StandardErrorPath = val
	}
}

func handleIntValue(info *LaunchdInfo, key string, val int) {
	switch key {
	case "StartInterval":
		info.StartInterval = val
	}
}

func handleBoolValue(info *LaunchdInfo, key string, val bool) {
	switch key {
	case "RunAtLoad":
		info.RunAtLoad = val
	}
}

func handleArrayValue(info *LaunchdInfo, key string, val []string) {
	switch key {
	case "ProgramArguments":
		info.ProgramArguments = val
	case "WatchPaths":
		info.WatchPaths = val
	case "QueueDirectories":
		info.QueueDirectories = val
	}
}

// GetLaunchdInfo retrieves full launchd information for a process
func GetLaunchdInfo(pid int) (*LaunchdInfo, error) {
	label, domain, err := GetServiceLabel(pid)
	if err != nil {
		return nil, err
	}

	// launchd's own path wins: some labels are both a per-user agent and a
	// system daemon, and the search paths find the agent first. They are
	// searched only when launchd gave no path: beside one that is no plist
	// file (an XPC service's bundle, a plist deleted since), a plist of the
	// same label would be another job's.
	files := jobFilesFor(pid, label, domain)
	return jobInfo(label, domain, jobPlist(label, files), files), nil
}

// jobPlist is the plist of the job label, or "" when it has none.
func jobPlist(label string, files jobFiles) string {
	switch {
	case isPlistFile(files.plist):
		return files.plist
	case files.plist == "":
		return FindPlistPath(label)
	}
	return ""
}

// isPlistFile reports whether launchd's path for a job is a plist file: an
// XPC service's is its bundle, a submitted job's a note ("(submitted by
// runningboardd.462)").
func isPlistFile(path string) bool {
	if path == "" {
		return false
	}
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular()
}

// jobInfo is a job's information from its plist, when there is one, with
// the output files, KeepAlive setting and type launchd knows for it.
func jobInfo(label, domain, plistPath string, files jobFiles) *LaunchdInfo {
	info := LaunchdInfo{Label: label}
	if plistPath != "" {
		parsed := plists.get(plistPath, func() parsedPlist {
			info, err := ParsePlist(plistPath)
			return parsedPlist{info, err}
		})
		if parsed.err == nil {
			info = *parsed.info
			// The loaded job's name: launchd adds a UUID to each instance's,
			// and the plist's can have been edited since.
			info.Label = label
		}
		info.PlistPath = plistPath
	}
	info.Domain = domain
	applyLoaded(&info, files)
	return &info
}

// applyLoaded puts what launchd knows of the loaded job over its plist's
// settings, which can have been edited, or the file deleted, since it was
// loaded: its type, KeepAlive, output files, and, when launchd printed the
// job's properties, RunAtLoad, its run interval, its calendar entries and
// the paths it watches.
func applyLoaded(info *LaunchdInfo, files jobFiles) {
	info.JobType, info.App = files.kind, files.app
	info.KeepAlive = files.keepAlive
	if files.stdout != "" {
		info.StandardOutPath = files.stdout
	}
	if files.stderr != "" {
		info.StandardErrorPath = files.stderr
	}
	if files.loaded {
		info.RunAtLoad = files.runAtLoad
		info.StartInterval = files.runInterval
		info.StartCalendarInterval = files.calendar
		info.WatchPaths = splitLines(files.watchPaths)
		info.QueueDirectories = splitLines(files.queueDirectories)
	}
}

// splitLines is s's lines, none for "".
func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// domainJobs maps the PIDs of a launchd domain's running jobs to their
// labels, from `launchctl print <domain>`: system, gui/<uid> (apps and
// agents of a login session) or user/<uid>.
var domainJobs = newCache[map[int]string]()

func jobsIn(domain string) map[int]string {
	return domainJobs.get(domain, func() map[int]string {
		jobs := map[int]string{}
		for _, j := range printedDomain(domain) {
			if j.pid > 0 {
				jobs[j.pid] = j.label
			}
		}
		return jobs
	})
}

// printedDomain lists the jobs loaded in a launchd domain, running or not.
func printedDomain(domain string) []domainJob {
	return printedDomains.get(domain, func() []domainJob {
		out, err := launchctlPrint(domain)
		if err != nil {
			return nil
		}
		return parseDomainJobs(out)
	})
}

// instancePIDs are the running processes that launchd started for the job
// label, or the app of that name, under labels of their own, which begin with
// it: one for each connection to Remote Login.
func instancePIDs(jobs []domainJob, label string) []int {
	var pids []int
	for _, j := range jobs {
		if j.pid > 0 && j.label != label && CleanLabel(j.label) == label {
			pids = append(pids, j.pid)
		}
	}
	return pids
}

var printedDomains = newCache[[]domainJob]()

// launchctlPrint is `launchctl print <target>`, for a domain or a job. A
// variable for tests.
var launchctlPrint = func(target string) (string, error) {
	out, err := launchctl("print", target)
	return string(out), err
}

func launchctl(args ...string) ([]byte, error) { return sysbin.Command("launchctl", args...).Output() }

// jobByPID finds the job pid runs as in the launchd domains it can belong to:
// its owner's login session and background domains, then the system's.
// launchctl blame only names a job for some processes, and launchctl list
// only covers the caller's own domain, which for root is the system's.
func jobByPID(pid int) (label, domain string) {
	for _, d := range jobDomains(pid) {
		if l := jobsIn(d)[pid]; l != "" {
			return l, d
		}
	}
	return "", ""
}

// jobDomains lists the launchd domains pid's job can be in: its owner's,
// when witr may read them (its own, or anyone's as root), then the system's.
func jobDomains(pid int) []string {
	uid, ok := processUID(pid)
	if !ok || uid == 0 || (os.Geteuid() != 0 && uid != os.Geteuid()) {
		return []string{"system"}
	}
	u := strconv.Itoa(uid)
	return []string{"gui/" + u, "user/" + u, "system"}
}

// processUID returns the effective uid pid runs as.
func processUID(pid int) (int, bool) {
	kp := kernelRecord(pid)
	if kp == nil {
		return 0, false
	}
	return int(kp.Eproc.Ucred.Uid), true
}

// kernelRecord is what the kernel has on pid, nil when there is no such
// process. A run, which asks several times about each, reads it once.
func kernelRecord(pid int) *unix.KinfoProc {
	return kernelRecords.Get(pid, func() *unix.KinfoProc {
		kp, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
		if err != nil || int(kp.Proc.P_pid) != pid {
			return nil
		}
		return kp
	})
}

var kernelRecords batch.Memo[int, *unix.KinfoProc]

// domainJob is a job loaded in a domain, with its process's PID, 0 when it
// isn't running, and the status its last run ended with: an exit code, or a
// signal's number below 0.
type domainJob struct {
	pid    int
	label  string
	status int
}

// parseDomainJobs reads the services block of `launchctl print <domain>`,
// lines of "pid status label", where pid is 0 or - for a job that isn't
// running.
func parseDomainJobs(out string) []domainJob {
	var jobs []domainJob
	depth := 0
	for line := range strings.Lines(out) {
		t := strings.TrimSpace(line)
		switch {
		case depth == 0:
			if strings.HasPrefix(t, "services = {") {
				depth = 1
			}
			continue
		case strings.HasSuffix(t, "{"):
			depth++
			continue
		case t == "}":
			if depth--; depth == 0 {
				return jobs
			}
			continue
		}
		f := strings.Fields(t)
		if depth != 1 || len(f) < 3 {
			continue
		}
		if pid, err := strconv.Atoi(f[0]); err == nil || f[0] == "-" {
			status, _ := strconv.Atoi(f[1]) // "-" and "(pe)" are none
			jobs = append(jobs, domainJob{max(pid, 0), afterFields(t, 2), status})
		}
	}
	return jobs
}

// afterFields returns what follows the first n blank-separated fields of s,
// so a last field that holds blanks (a launchd label) stays whole.
func afterFields(s string, n int) string {
	for range n {
		s = strings.TrimLeft(s, " \t")
		if i := strings.IndexAny(s, " \t"); i >= 0 {
			s = s[i:]
		} else {
			return ""
		}
	}
	return strings.TrimSpace(s)
}

// jobFiles are where a job's plist and output are, and its KeepAlive
// setting, as launchd knows them; for a job whose properties launchd
// printed (loaded), also what starts it: RunAtLoad, its run interval, its
// calendar entries and the paths it watches, which can differ from a plist
// edited after it was loaded.
type jobFiles struct {
	plist, stdout, stderr, keepAlive string
	kind                             string // launchd's type for the job
	app                              bool   // its spawn type is app
	loaded                           bool   // launchd printed its properties
	runAtLoad                        bool
	runInterval                      int    // seconds
	calendar                         string // formatCalendarInterval's entries, "; "-joined
	watchPaths, queueDirectories     string // the folders and files it waits on, a line each

	pid           int    // its running process, 0 when it has none
	coalition     uint64 // the ID of its resource coalition
	coalitionName string // the label of the job that coalition was made for
}

var printedJobs = newCache[jobFiles]()

// jobFilesFor asks launchd where label's plist and output files are, which
// finds jobs loaded from outside the usual LaunchAgents/LaunchDaemons
// folders, and a user's agents when witr runs as root.
func jobFilesFor(pid int, label, domain string) jobFiles {
	if f, ok := stateFiles(pid, label, domain); ok {
		return f
	}
	var targets []string
	switch {
	case domain == "system" || strings.Contains(domain, "/"): // gui/, user/, login/, session/ or pid/<id>
		targets = []string{domain + "/" + label}
	default:
		// launchctl list doesn't say which of the caller's domains a job is in.
		for _, d := range jobDomains(pid) {
			targets = append(targets, d+"/"+label)
		}
	}
	for _, target := range targets {
		f := printedJobs.get(target, func() jobFiles {
			out, err := sysbin.Command("launchctl", "print", target).Output()
			if err != nil {
				return jobFiles{}
			}
			return parseJobPrint(string(out))
		})
		if f != (jobFiles{}) {
			return f
		}
	}
	return jobFiles{}
}

// parseJobPrint reads a job's own path, stdout path, stderr path and
// KeepAlive setting from `launchctl print <domain>/<label>`; nested blocks
// (sockets, endpoints) have paths of their own, so only the top level counts.
func parseJobPrint(out string) jobFiles {
	var f jobFiles
	var always, once bool
	var conditions []string
	var block, trigger string // the top-level block, and its event trigger
	var cals calendarTriggers
	var watch, queue []string
	coalitions := 0
	for line := range strings.Lines(out) {
		if strings.HasPrefix(line, "\t\t") {
			text := strings.TrimSpace(line)
			var c string
			switch {
			case block == "semaphores":
				if k, v, ok := strings.Cut(text, " => "); ok {
					c = keepAliveCondition(k, v)
				}
			case block == "resource coalition":
				switch k, v, _ := strings.Cut(text, " = "); k {
				case "ID":
					f.coalition, _ = strconv.ParseUint(v, 10, 64)
				case "name":
					f.coalitionName = v
				}
			case block != "event triggers":
			case !strings.HasPrefix(line, "\t\t\t"):
				trigger, _, _ = strings.Cut(text, " => ")
			case trigger == "com.apple.launchd.PathState":
				c = pathStateCondition(text)
			case trigger == "com.apple.launchd.WatchPaths":
				watch = append(watch, listedPath(text)...)
			case trigger == "com.apple.launchd.QueueDirectories":
				queue = append(queue, listedPath(text)...)
			default:
				cals.add(trigger, text)
			}
			if c != "" {
				conditions = append(conditions, c)
			}
			continue
		}
		if !strings.HasPrefix(line, "\t") {
			continue
		}
		block = ""
		k, v, ok := strings.Cut(strings.TrimSpace(line), " = ")
		if !ok {
			continue
		}
		if v == "{" {
			block = k
		}
		switch k {
		case "resource coalition":
			coalitions++
		case "path":
			f.plist = v
		case "pid":
			f.pid, _ = strconv.Atoi(v)
		case "type":
			f.kind = v
		case "spawn type": // "app (1)"
			f.app = strings.HasPrefix(v, "app ") || v == "app"
		case "stdout path":
			f.stdout = v
		case "stderr path":
			f.stderr = v
		case "run interval": // "5400 seconds"
			if n, unit, ok := strings.Cut(v, " "); ok && unit == "seconds" {
				f.runInterval, _ = strconv.Atoi(n)
			}
		case "properties": // "keepalive | runatload | launch only once | inferred program"
			f.loaded = true
			for _, p := range strings.Split(v, "|") {
				switch strings.TrimSpace(p) {
				case "keepalive":
					always = true
				case "runatload":
					f.runAtLoad = true
				case "launch only once":
					once = true
				}
			}
		}
	}
	if coalitions > 1 { // one is text in its environment
		f.coalition, f.coalitionName = 0, ""
	}
	f.calendar = cals.schedule()
	f.watchPaths, f.queueDirectories = strings.Join(watch, "\n"), strings.Join(queue, "\n")
	if always {
		conditions = []string{"true"}
	}
	// launchd keeps the job alive when any of its conditions holds.
	f.keepAlive = strings.Join(conditions, " or ")
	if f.keepAlive != "" && once {
		f.keepAlive += ", launch only once"
	}
	return f
}

// listedPath is the path of a line of a list `launchctl print` writes
// (`0 = "/path"`), or none for any other line.
func listedPath(text string) []string {
	n, v, ok := strings.Cut(text, " = ")
	if _, err := strconv.Atoi(n); !ok || err != nil || len(v) < 2 || v[0] != '"' || v[len(v)-1] != '"' {
		return nil
	}
	return []string{v[1 : len(v)-1]}
}

// calendarTriggers collects the StartCalendarInterval entries of `launchctl
// print`'s event triggers: each is a trigger on the
// com.apple.launchd.calendarinterval stream, its descriptor the entry's keys
// ("Minute" => 45).
type calendarTriggers struct {
	order  []string
	stream map[string]string
	keys   map[string]map[string]int
}

func (c *calendarTriggers) add(trigger, text string) {
	if c.stream == nil {
		c.stream, c.keys = map[string]string{}, map[string]map[string]int{}
	}
	if _, seen := c.keys[trigger]; !seen {
		c.order = append(c.order, trigger)
		c.keys[trigger] = map[string]int{}
	}
	if s, ok := strings.CutPrefix(text, "stream = "); ok {
		c.stream[trigger] = s
		return
	}
	k, v, ok := strings.Cut(text, " => ")
	if !ok || len(k) < 2 || k[0] != '"' || k[len(k)-1] != '"' {
		return
	}
	if n, err := strconv.Atoi(v); err == nil {
		c.keys[trigger][k[1:len(k)-1]] = n
	}
}

// schedule writes the entries as formatCalendarInterval does, in the order
// the plist gives them: launchd numbers its triggers in that order
// (label.268435481, label.268435482), and prints them last first.
func (c *calendarTriggers) schedule() string {
	var ids []string
	for _, t := range c.order {
		if c.stream[t] == "com.apple.launchd.calendarinterval" {
			ids = append(ids, t)
		}
	}
	slices.SortStableFunc(ids, func(a, b string) int { return cmp.Compare(triggerNumber(a), triggerNumber(b)) })
	var entries []string
	for _, t := range ids {
		if s := formatCalendarInterval(c.keys[t]); s != "" {
			entries = append(entries, s)
		}
	}
	return strings.Join(entries, "; ")
}

// triggerNumber is the number launchd ends an event trigger's name with.
func triggerNumber(name string) int {
	n, _ := strconv.Atoi(name[strings.LastIndex(name, ".")+1:])
	return n
}

// keepAliveCondition is how a KeepAlive condition of `launchctl print`'s
// semaphores block ("successful exit => 0") reads, or "" for any other
// entry there, such as "provides events" (the plist's PublishesEvents), which
// restarts nothing.
func keepAliveCondition(name, value string) string {
	set := value == "1"
	switch {
	case name == "successful exit" && set:
		return "after a successful exit"
	case name == "successful exit":
		return "after an unsuccessful exit"
	case name == "after crash" && set:
		return "after a crash"
	case name == "after crash":
		return "after an exit that isn't a crash"
	}
	if job, ok := strings.CutPrefix(name, "other service enabled: "); ok {
		if set {
			return "while " + job + " is loaded"
		}
		return "while " + job + " isn't loaded"
	}
	return ""
}

// pathStateCondition is how a KeepAlive PathState entry of `launchctl
// print`'s com.apple.launchd.PathState event trigger (`"/path" => true`)
// reads, or "" for any other line there. The path is shown as launchd gives
// it, which may start with "~/" (launchd reads that as the home folder). The
// trigger's own "keepalive = 0/1" only says whether a condition holds right
// now, so it isn't used.
func pathStateCondition(text string) string {
	path, state, ok := strings.Cut(text, `" => `)
	path, isPath := strings.CutPrefix(path, `"`)
	if !ok || !isPath {
		return ""
	}
	switch state {
	case "true":
		return "while " + path + " exists"
	case "false":
		return "while " + path + " doesn't exist"
	}
	return ""
}

// What launchctl list prints, each plist, and what launchctl says about each
// process.
var (
	launchctlList = newCache[commandOutput]()
	plists        = newCache[parsedPlist]()
	blames        = newCache[commandOutput]()
)

// Blame returns what `launchctl blame` says started pid: a job such as
// "gui/501/com.example.app", or a reason such as "speculative".
func Blame(pid int) ([]byte, error) {
	return blames.get(strconv.Itoa(pid), func() commandOutput {
		out, err := blameCommand(pid)
		return commandOutput{out, err}
	}).values()
}

// blameCommand runs `launchctl blame`; tests replace it.
var blameCommand = func(pid int) ([]byte, error) {
	return sysbin.Command("launchctl", "blame", strconv.Itoa(pid)).Output()
}

// blameWorkers is how many launchctl calls prefetchBlame runs at once.
const blameWorkers = 8

// prefetchBlame asks launchctl about each of pids, a few at a time, for a
// batch run about to look them all up; one call takes a few milliseconds,
// which adds up over every process on the machine.
func prefetchBlame(pids []int) {
	if !batch.Active() {
		return
	}
	work := make(chan int)
	var wg sync.WaitGroup
	for range blameWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for pid := range work {
				_, _ = Blame(pid)
			}
		}()
	}
	for _, pid := range pids {
		work <- pid
	}
	close(work)
	wg.Wait()
}

type commandOutput struct {
	out []byte
	err error
}

func (c commandOutput) values() ([]byte, error) { return c.out, c.err }

type parsedPlist struct {
	info *LaunchdInfo
	err  error
}

// FormatTriggers returns a human-readable description of what triggers the service
func (info *LaunchdInfo) FormatTriggers() []string {
	var triggers []string

	if info.RunAtLoad {
		triggers = append(triggers, "RunAtLoad (starts when loaded)")
	}

	if info.StartInterval > 0 {
		triggers = append(triggers, fmt.Sprintf("StartInterval (every %s)", formatDuration(info.StartInterval)))
	}

	if info.StartCalendarInterval != "" {
		triggers = append(triggers, fmt.Sprintf("StartCalendarInterval (%s)", info.StartCalendarInterval))
	}

	if len(info.WatchPaths) > 0 {
		for _, p := range info.WatchPaths {
			triggers = append(triggers, fmt.Sprintf("WatchPaths: %s", p))
		}
	}

	if len(info.QueueDirectories) > 0 {
		for _, p := range info.QueueDirectories {
			triggers = append(triggers, fmt.Sprintf("QueueDirectories: %s", p))
		}
	}

	return triggers
}

// formatDuration writes an interval exactly, in days, hours, minutes and
// seconds: 5400 is "1h 30m", never rounded down to "1h".
func formatDuration(seconds int) string {
	if seconds <= 0 {
		return fmt.Sprintf("%ds", seconds)
	}
	var parts []string
	for _, u := range []struct {
		size int
		name string
	}{{86400, "d"}, {3600, "h"}, {60, "m"}, {1, "s"}} {
		if n := seconds / u.size; n > 0 {
			parts = append(parts, fmt.Sprintf("%d%s", n, u.name))
			seconds %= u.size
		}
	}
	return strings.Join(parts, " ")
}

// DomainDescription says what kind of job it is: an app, or launchd's own
// type for it; when launchd didn't say, its domain, or the folder its plist
// is in. An app or a service another process submitted runs in the gui/ or
// system domain without being an agent or a daemon.
func (info *LaunchdInfo) DomainDescription() string {
	// An XPC service or an extension can have an app's spawn type (Safari's
	// WebContent) without being one.
	if info.App && info.Owner() == 0 {
		return "App"
	}
	switch info.JobType {
	case "":
	case "LaunchAgent":
		return "Launch Agent"
	case "LaunchDaemon":
		return "Launch Daemon"
	case "LaunchAngel":
		return "Launch Angel"
	case "XPCService":
		return "XPC service"
	case "Extension":
		return "App extension"
	case "Submitted":
		return "Submitted job"
	default:
		return info.JobType
	}
	switch {
	case info.Domain == "system":
		return "Launch Daemon"
	case strings.HasPrefix(info.Domain, "gui/"):
		return "Launch Agent"
	case info.Domain == "user", strings.HasPrefix(info.Domain, "user/"):
		return "Launch Agent"
	}
	switch filepath.Base(filepath.Dir(info.PlistPath)) {
	case "LaunchDaemons":
		return "Launch Daemon"
	case "LaunchAgents":
		return "Launch Agent"
	}
	return "launchd service"
}

// cache keeps launchctl's answers for a whole batch run, or for a few seconds
// otherwise, so one witr --pid, which looks up a process and its ancestors,
// asks launchctl once per domain or job.
type cache[V any] struct {
	mu      sync.Mutex
	entries map[string]cacheEntry[V]
}

type cacheEntry[V any] struct {
	v  V
	at time.Time
}

const cacheTTL = 5 * time.Second

func newCache[V any]() *cache[V] {
	return &cache[V]{entries: map[string]cacheEntry[V]{}}
}

func (c *cache[V]) get(key string, f func() V) V {
	c.mu.Lock()
	e, ok := c.entries[key]
	c.mu.Unlock()
	if ok && batch.Fresh(e.at, cacheTTL) {
		return e.v
	}
	v := f()
	c.put(key, v)
	return v
}

func (c *cache[V]) put(key string, v V) {
	c.mu.Lock()
	maps.DeleteFunc(c.entries, func(_ string, e cacheEntry[V]) bool { return !batch.Fresh(e.at, cacheTTL) })
	c.entries[key] = cacheEntry[V]{v, time.Now()}
	c.mu.Unlock()
}
