//go:build darwin

package launchd

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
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

// GetServiceLabel uses launchctl blame to get the service label for a PID
func GetServiceLabel(pid int) (string, string, error) {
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
	out, err := launchctlList.Get(struct{}{}, func() commandOutput {
		out, err := sysbin.Command("launchctl", "list").Output()
		return commandOutput{out, err}
	}).values()
	if err != nil {
		return "", ""
	}

	pidStr := strconv.Itoa(pid)
	for line := range strings.Lines(string(out)) {
		fields := strings.Fields(line)
		if len(fields) >= 3 && fields[0] == pidStr {
			return fields[2], listDomain(pid, os.Geteuid())
		}
	}

	return "", ""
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
	// Use plutil to convert to XML (handles binary plists)
	out, err := sysbin.Command("plutil", "-convert", "xml1", "-o", "-", path).Output()
	if err != nil {
		return nil, fmt.Errorf("failed to convert plist: %w", err)
	}

	info := &LaunchdInfo{
		PlistPath: path,
	}

	// Parse the XML plist
	if err := parsePlistXML(out, info); err != nil {
		return nil, err
	}

	return info, nil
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

// formatCalendarInterval converts a calendar dict into a human-readable string.
// Keys: Month, Day, Weekday (0=Sun), Hour, Minute
func formatCalendarInterval(cal map[string]int) string {
	if len(cal) == 0 {
		return ""
	}

	weekdays := []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}

	var parts []string
	// launchd counts both 0 and 7 as Sunday.
	if w, ok := cal["Weekday"]; ok && w >= 0 && w <= 7 {
		parts = append(parts, weekdays[w%7])
	}
	if m, ok := cal["Month"]; ok {
		parts = append(parts, fmt.Sprintf("month %d", m))
	}
	if d, ok := cal["Day"]; ok {
		parts = append(parts, fmt.Sprintf("day %d", d))
	}

	h, hasHour := cal["Hour"]
	min, hasMin := cal["Minute"]
	switch {
	case hasHour && hasMin:
		parts = append(parts, fmt.Sprintf("at %02d:%02d", h, min))
	case hasHour:
		parts = append(parts, fmt.Sprintf("at %02d:00", h))
	case hasMin:
		parts = append(parts, fmt.Sprintf("at *:%02d", min))
	}

	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, " ")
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
	// system daemon, and the search paths find the agent first.
	files := jobFilesFor(pid, label, domain)
	plistPath := ""
	if files.plist != "" {
		if _, err := os.Stat(files.plist); err == nil {
			plistPath = files.plist
		}
	}
	if plistPath == "" {
		plistPath = FindPlistPath(label)
	}
	return jobInfo(label, domain, plistPath, files), nil
}

// jobInfo is a job's information from its plist, when there is one, with
// the output files and KeepAlive setting launchd knows for it.
func jobInfo(label, domain, plistPath string, files jobFiles) *LaunchdInfo {
	if plistPath == "" {
		// Return basic info even if we can't find the plist
		return &LaunchdInfo{
			Label:             label,
			Domain:            domain,
			KeepAlive:         files.keepAlive,
			StandardOutPath:   files.stdout,
			StandardErrorPath: files.stderr,
		}
	}

	parsed := plists.Get(plistPath, func() parsedPlist {
		info, err := ParsePlist(plistPath)
		return parsedPlist{info, err}
	})
	if parsed.err != nil {
		// Return basic info on parse error
		return &LaunchdInfo{
			Label:             label,
			Domain:            domain,
			PlistPath:         plistPath,
			KeepAlive:         files.keepAlive,
			StandardOutPath:   files.stdout,
			StandardErrorPath: files.stderr,
		}
	}

	info := *parsed.info
	info.Domain = domain
	info.KeepAlive = files.keepAlive
	if info.StandardOutPath == "" {
		info.StandardOutPath = files.stdout
	}
	if info.StandardErrorPath == "" {
		info.StandardErrorPath = files.stderr
	}
	return &info
}

// domainJobs maps the PIDs of a launchd domain's running jobs to their
// labels, from `launchctl print <domain>`: system, gui/<uid> (apps and
// agents of a login session) or user/<uid>.
var domainJobs = newCache[map[int]string]()

func jobsIn(domain string) map[int]string {
	return domainJobs.get(domain, func() map[int]string {
		out, err := sysbin.Command("launchctl", "print", domain).Output()
		if err != nil {
			return nil
		}
		return parseDomainJobs(string(out))
	})
}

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
	kp, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil || int(kp.Proc.P_pid) != pid {
		return 0, false
	}
	return int(kp.Eproc.Ucred.Uid), true
}

// parseDomainJobs reads the services block of `launchctl print <domain>`,
// lines of "pid status label", keeping the jobs that run (pid above 0).
func parseDomainJobs(out string) map[int]string {
	jobs := map[int]string{}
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
		if pid, err := strconv.Atoi(f[0]); err == nil && pid > 0 {
			jobs[pid] = f[len(f)-1]
		}
	}
	return jobs
}

// jobFiles are where a job's plist and output are, and its KeepAlive
// setting, as launchd knows them.
type jobFiles struct{ plist, stdout, stderr, keepAlive string }

var printedJobs = newCache[jobFiles]()

// jobFilesFor asks launchd where label's plist and output files are, which
// finds jobs loaded from outside the usual LaunchAgents/LaunchDaemons
// folders, and a user's agents when witr runs as root.
func jobFilesFor(pid int, label, domain string) jobFiles {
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
	for line := range strings.Lines(out) {
		if strings.HasPrefix(line, "\t\t") {
			text := strings.TrimSpace(line)
			var c string
			switch {
			case block == "semaphores":
				if k, v, ok := strings.Cut(text, " => "); ok {
					c = keepAliveCondition(k, v)
				}
			case block != "event triggers":
			case !strings.HasPrefix(line, "\t\t\t"):
				trigger, _, _ = strings.Cut(text, " => ")
			case trigger == "com.apple.launchd.PathState":
				c = pathStateCondition(text)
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
		case "path":
			f.plist = v
		case "stdout path":
			f.stdout = v
		case "stderr path":
			f.stderr = v
		case "properties": // "keepalive | runatload | launch only once | inferred program"
			for _, p := range strings.Split(v, "|") {
				switch strings.TrimSpace(p) {
				case "keepalive":
					always = true
				case "launch only once":
					once = true
				}
			}
		}
	}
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

// CleanLabel is how a job's label reads to a person: an app's launchd label
// ("application.com.apple.Terminal.1152921500311915999.1152921500311916004")
// loses its "application." prefix and instance parts, numbers and a UUID.
func CleanLabel(label string) string {
	rest, ok := strings.CutPrefix(label, "application.")
	if !ok {
		return label
	}
	parts := strings.Split(rest, ".")
	for len(parts) > 1 && isInstancePart(parts[len(parts)-1]) {
		parts = parts[:len(parts)-1]
	}
	return strings.Join(parts, ".")
}

// isInstancePart reports whether part of an app's label names one launch of
// it: a number, or a UUID ("8B626215-8817-4D00-B9E7-0EB28D9A0536").
func isInstancePart(part string) bool {
	if _, err := strconv.ParseUint(part, 10, 64); err == nil {
		return true
	}
	if len(part) != 36 {
		return false
	}
	for i, c := range part {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !strings.ContainsRune("0123456789abcdefABCDEF", c) {
				return false
			}
		}
	}
	return true
}

// A batch run lists launchd jobs, parses each plist and asks launchctl about
// each process once.
var (
	launchctlList batch.Memo[struct{}, commandOutput]
	plists        batch.Memo[string, parsedPlist]
	blames        batch.Memo[int, commandOutput]
)

// Blame returns what `launchctl blame` says started pid: a job such as
// "gui/501/com.example.app", or a reason such as "speculative".
func Blame(pid int) ([]byte, error) {
	return blames.Get(pid, func() commandOutput {
		out, err := blameCommand(pid)
		return commandOutput{out, err}
	}).values()
}

// blameCommand runs `launchctl blame`; tests replace it.
var blameCommand = func(pid int) ([]byte, error) {
	return sysbin.Command("launchctl", "blame", strconv.Itoa(pid)).Output()
}

// blameWorkers is how many launchctl calls PrefetchBlame runs at once.
const blameWorkers = 8

// PrefetchBlame asks launchctl about each of pids, a few at a time, for a
// batch run about to look them all up; one call takes a few milliseconds,
// which adds up over every process on the machine.
func PrefetchBlame(pids []int) {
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
		triggers = append(triggers, "RunAtLoad (starts at login/boot)")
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

func formatDuration(seconds int) string {
	if seconds < 60 {
		return fmt.Sprintf("%ds", seconds)
	}
	if seconds < 3600 {
		return fmt.Sprintf("%dm", seconds/60)
	}
	if seconds < 86400 {
		return fmt.Sprintf("%dh", seconds/3600)
	}
	return fmt.Sprintf("%dd", seconds/86400)
}

// DomainDescription returns a human-readable description of the domain,
// or, when the domain isn't known, of the folder the job's plist is in.
func (info *LaunchdInfo) DomainDescription() string {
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
	if ok && batch.Fresh(time.Since(e.at), cacheTTL) {
		return e.v
	}
	v := f()
	c.mu.Lock()
	c.entries[key] = cacheEntry[V]{v, time.Now()}
	c.mu.Unlock()
	return v
}
