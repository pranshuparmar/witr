//go:build darwin

package launchd

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"
)

func TestParsePlistXML(t *testing.T) {
	t.Parallel()

	const data = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>com.example.agent</string>
	<key>Comment</key>
	<string>Example agent</string>
	<key>Program</key>
	<string>/usr/local/bin/agent</string>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<true/>
	<key>StartInterval</key>
	<integer>300</integer>
	<key>ProgramArguments</key>
	<array>
		<string>/usr/local/bin/agent</string>
		<string>--serve</string>
	</array>
	<key>WatchPaths</key>
	<array>
		<string>/etc/agent.conf</string>
	</array>
	<key>QueueDirectories</key>
	<array>
		<string>/var/spool/agent</string>
	</array>
</dict>
</plist>`

	info := &LaunchdInfo{}
	if err := parsePlistXML([]byte(data), info); err != nil {
		t.Fatalf("parsePlistXML returned error: %v", err)
	}

	if info.Label != "com.example.agent" {
		t.Errorf("Label = %q, want %q", info.Label, "com.example.agent")
	}
	if info.Comment != "Example agent" {
		t.Errorf("Comment = %q, want %q", info.Comment, "Example agent")
	}
	if info.Program != "/usr/local/bin/agent" {
		t.Errorf("Program = %q, want %q", info.Program, "/usr/local/bin/agent")
	}
	if !info.RunAtLoad {
		t.Error("RunAtLoad = false, want true")
	}
	if info.StartInterval != 300 {
		t.Errorf("StartInterval = %d, want 300", info.StartInterval)
	}
	if want := []string{"/usr/local/bin/agent", "--serve"}; !reflect.DeepEqual(info.ProgramArguments, want) {
		t.Errorf("ProgramArguments = %v, want %v", info.ProgramArguments, want)
	}
	if want := []string{"/etc/agent.conf"}; !reflect.DeepEqual(info.WatchPaths, want) {
		t.Errorf("WatchPaths = %v, want %v", info.WatchPaths, want)
	}
	if want := []string{"/var/spool/agent"}; !reflect.DeepEqual(info.QueueDirectories, want) {
		t.Errorf("QueueDirectories = %v, want %v", info.QueueDirectories, want)
	}
}

func TestParsePlistXMLStartCalendarIntervalDict(t *testing.T) {
	t.Parallel()

	const data = `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>com.example.cron</string>
	<key>StartCalendarInterval</key>
	<dict>
		<key>Weekday</key>
		<integer>1</integer>
		<key>Hour</key>
		<integer>9</integer>
		<key>Minute</key>
		<integer>30</integer>
	</dict>
</dict>
</plist>`

	info := &LaunchdInfo{}
	if err := parsePlistXML([]byte(data), info); err != nil {
		t.Fatalf("parsePlistXML returned error: %v", err)
	}
	if info.Label != "com.example.cron" {
		t.Errorf("Label = %q, want %q", info.Label, "com.example.cron")
	}
	if want := "Mon at 09:30"; info.StartCalendarInterval != want {
		t.Errorf("StartCalendarInterval = %q, want %q", info.StartCalendarInterval, want)
	}
}

func TestParsePlistXMLStartCalendarIntervalArray(t *testing.T) {
	t.Parallel()

	const data = `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>com.example.multi</string>
	<key>StartCalendarInterval</key>
	<array>
		<dict>
			<key>Hour</key>
			<integer>8</integer>
		</dict>
		<dict>
			<key>Hour</key>
			<integer>20</integer>
		</dict>
	</array>
</dict>
</plist>`

	info := &LaunchdInfo{}
	if err := parsePlistXML([]byte(data), info); err != nil {
		t.Fatalf("parsePlistXML returned error: %v", err)
	}
	if want := "at 08:00; at 20:00"; info.StartCalendarInterval != want {
		t.Errorf("StartCalendarInterval = %q, want %q", info.StartCalendarInterval, want)
	}
}

func TestFormatCalendarInterval(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		cal  map[string]int
		want string
	}{
		{"empty runs every minute", map[string]int{}, "every minute"},
		{"hour and minute", map[string]int{"Hour": 9, "Minute": 30}, "at 09:30"},
		{"hour only", map[string]int{"Hour": 14}, "at 14:00"},
		{"minute only", map[string]int{"Minute": 5}, "at *:05"},
		{"weekday only", map[string]int{"Weekday": 1}, "Mon at 00:00"},
		{"day only", map[string]int{"Day": 1}, "day 1 at 00:00"},
		{"month only", map[string]int{"Month": 3}, "month 3, day 1 at 00:00"},
		{"month and weekday", map[string]int{"Month": 3, "Weekday": 0}, "Sun in month 3 at 00:00"},
		{"month and hour", map[string]int{"Month": 3, "Hour": 9}, "month 3 at 09:00"},
		{"weekday and minute", map[string]int{"Weekday": 0, "Minute": 15}, "Sun at *:15"},
		{"weekday with time", map[string]int{"Weekday": 0, "Hour": 8, "Minute": 0}, "Sun at 08:00"},
		{"weekday 7 is Sunday", map[string]int{"Weekday": 7, "Hour": 8, "Minute": 0}, "Sun at 08:00"},
		{"weekday out of range", map[string]int{"Weekday": 8, "Hour": 8}, "at 08:00"},
		{"only keys launchd doesn't know", map[string]int{"Weekday": 8}, ""},
		{"month and day", map[string]int{"Month": 6, "Day": 15}, "month 6, day 15 at 00:00"},
		{"weekday and day", map[string]int{"Weekday": 1, "Day": 15, "Hour": 6}, "Mon, day 15 at 06:00"},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := formatCalendarInterval(tc.cal); got != tc.want {
				t.Errorf("formatCalendarInterval(%v) = %q, want %q", tc.cal, got, tc.want)
			}
		})
	}
}

func TestFormatDuration(t *testing.T) {
	t.Parallel()

	tests := []struct {
		seconds int
		want    string
	}{
		{30, "30s"},
		{90, "1m 30s"},
		{300, "5m"},
		{3600, "1h"},
		{5400, "1h 30m"},
		{7200, "2h"},
		{86399, "23h 59m 59s"},
		{86400, "1d"},
		{129600, "1d 12h"},
		{0, "0s"},
	}

	for _, tc := range tests {
		if got := formatDuration(tc.seconds); got != tc.want {
			t.Errorf("formatDuration(%d) = %q, want %q", tc.seconds, got, tc.want)
		}
	}
}

func TestFormatTriggers(t *testing.T) {
	t.Parallel()

	info := &LaunchdInfo{
		RunAtLoad:             true,
		StartInterval:         300,
		StartCalendarInterval: "Mon at 09:30",
		WatchPaths:            []string{"/etc/foo"},
		QueueDirectories:      []string{"/var/q"},
	}
	want := []string{
		"RunAtLoad (starts when loaded)",
		"StartInterval (every 5m)",
		"StartCalendarInterval (Mon at 09:30)",
		"WatchPaths: /etc/foo",
		"QueueDirectories: /var/q",
	}
	if got := info.FormatTriggers(); !reflect.DeepEqual(got, want) {
		t.Errorf("FormatTriggers() = %v, want %v", got, want)
	}

	if got := (&LaunchdInfo{}).FormatTriggers(); len(got) != 0 {
		t.Errorf("FormatTriggers() on empty info = %v, want no triggers", got)
	}
}

func TestDomainDescription(t *testing.T) {
	t.Parallel()

	tests := []struct {
		domain string
		plist  string
		want   string
	}{
		{"system", "", "Launch Daemon"},
		{"gui/501", "", "Launch Agent"},
		{"user", "", "Launch Agent"},
		{"", "", "launchd service"},
		// The domain wins: it's where launchd runs the job.
		{"gui/501", "/System/Library/LaunchAgents/com.apple.Dock.plist", "Launch Agent"},
		{"system", "/Library/LaunchDaemons/com.example.d.plist", "Launch Daemon"},
		// Without one, the plist's folder says which it is.
		{"", "/Library/LaunchDaemons/com.example.d.plist", "Launch Daemon"},
		{"", "/Users/ann/Library/LaunchAgents/com.example.a.plist", "Launch Agent"},
		{"", "/tmp/com.example.plist", "launchd service"},
	}

	for _, tc := range tests {
		info := &LaunchdInfo{Domain: tc.domain, PlistPath: tc.plist}
		if got := info.DomainDescription(); got != tc.want {
			t.Errorf("DomainDescription(%q, %q) = %q, want %q", tc.domain, tc.plist, got, tc.want)
		}
	}

	// launchd's own type wins over the domain: apps (Terminal, VS Code) and
	// XPC services run in gui/ and user/ without being Launch Agents.
	for _, tc := range []struct {
		info LaunchdInfo
		want string
	}{
		{LaunchdInfo{Domain: "gui/501", JobType: "Submitted", App: true}, "App"},
		{LaunchdInfo{Domain: "gui/501", JobType: "Submitted"}, "Submitted job"},
		{LaunchdInfo{Domain: "user/501", JobType: "XPCService"}, "XPC service"},
		{LaunchdInfo{Domain: "system", JobType: "XPCService"}, "XPC service"},
		{LaunchdInfo{Domain: "gui/501", JobType: "LaunchAngel"}, "Launch Angel"},
		{LaunchdInfo{Domain: "gui/501", JobType: "LaunchAgent"}, "Launch Agent"},
		{LaunchdInfo{Domain: "system", JobType: "LaunchDaemon"}, "Launch Daemon"},
		{LaunchdInfo{Domain: "system", JobType: "SomethingNew"}, "SomethingNew"},
	} {
		if got := tc.info.DomainDescription(); got != tc.want {
			t.Errorf("DomainDescription(%+v) = %q, want %q", tc.info, got, tc.want)
		}
	}
}

// The job's type and spawn type, as launchctl print gives them for an app
// (Terminal, macOS 27.2).
func TestParseJobPrintType(t *testing.T) {
	t.Parallel()
	out := "gui/501/application.com.apple.Terminal.1152921500311915999.1152921500311916004 = {\n" +
		"\tpath = (submitted by runningboardd.462)\n" +
		"\ttype = Submitted\n" +
		"\tmanaged_by = com.apple.runningboard\n" +
		"\tspawn type = app (1)\n" +
		"\tproperties = dataless file mode | wait for debugger | app | abandon process group | disable pointer auth\n" +
		"}\n"
	if got := parseJobPrint(out); got.kind != "Submitted" || !got.app || got.keepAlive != "" {
		t.Errorf("parseJobPrint = %+v, want type Submitted, an app, no KeepAlive", got)
	}
	if got := parseJobPrint("x = {\n\ttype = LaunchAgent\n\tspawn type = daemon (3)\n}\n"); got.kind != "LaunchAgent" || got.app {
		t.Errorf("parseJobPrint = %+v, want a LaunchAgent, not an app", got)
	}
}

// launchd's path is the Plist File only when it's a file: an XPC service's is
// its bundle, a submitted job's a note.
func TestIsPlistFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	plist := filepath.Join(dir, "com.example.plist")
	if err := os.WriteFile(plist, []byte("<plist/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	bundle := filepath.Join(dir, "CursorUIViewService.xpc")
	if err := os.Mkdir(bundle, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]bool{plist: true, bundle: false, "(submitted by runningboardd.462)": false, "": false} {
		if got := isPlistFile(path); got != want {
			t.Errorf("isPlistFile(%q) = %v, want %v", path, got, want)
		}
	}
}

// launchctl list reads the caller's own domains, whatever the label: as root
// a third-party daemon is in the system domain, and as a user a job is in
// their GUI session or their background domain.
func TestListDomain(t *testing.T) {
	if got := listDomain(7, 0); got != "system" {
		t.Errorf("listDomain(7, 0) = %q, want system", got)
	}

	// A user's launchctl list holds the jobs of their GUI session and of
	// their background domain; the job is in whichever prints it.
	const uid = 2147483000
	gui, user := "gui/2147483000", "user/2147483000"
	domainJobs.mu.Lock()
	domainJobs.entries[gui] = cacheEntry[map[int]string]{map[int]string{100: "com.example.agent"}, time.Now()}
	domainJobs.entries[user] = cacheEntry[map[int]string]{map[int]string{200: "com.example.background"}, time.Now()}
	domainJobs.mu.Unlock()
	t.Cleanup(func() {
		domainJobs.mu.Lock()
		delete(domainJobs.entries, gui)
		delete(domainJobs.entries, user)
		domainJobs.mu.Unlock()
	})
	for _, c := range []struct {
		pid  int
		want string
	}{{100, gui}, {200, user}, {300, "user"}} {
		if got := listDomain(c.pid, uid); got != c.want {
			t.Errorf("listDomain(%d, %d) = %q, want %q", c.pid, uid, got, c.want)
		}
	}
}

func TestParsePlistXML_OutputPaths(t *testing.T) {
	data := []byte(`<plist version="1.0"><dict>
	<key>Label</key><string>com.example.backup</string>
	<key>StandardErrorPath</key><string>/var/log/backup.err</string>
	<key>StandardOutPath</key><string>/var/log/backup.log</string>
</dict></plist>`)

	info := &LaunchdInfo{}
	if err := parsePlistXML(data, info); err != nil {
		t.Fatalf("parsePlistXML: %v", err)
	}
	if info.StandardOutPath != "/var/log/backup.log" || info.StandardErrorPath != "/var/log/backup.err" {
		t.Errorf("output paths = %q, %q; want /var/log/backup.log and /var/log/backup.err", info.StandardOutPath, info.StandardErrorPath)
	}
}

// The running jobs of a domain, from the services block of launchctl print;
// jobs that don't run (pid 0 or "-") and nested blocks are left out.
func TestParseDomainJobs(t *testing.T) {
	t.Parallel()
	out := `gui/501 = {
	type = gui
	handle = 501
	services = {
		      1109      -     com.apple.Finder
		         0      -     com.apple.idle
		         -     78     com.apple.never
		     12668      0     application.com.microsoft.VSCode.1152921500311915999.1152921500311916004
		       735      0     witre2e label with spaces
	}
	endpoints = {
		"com.apple.x" = {
			port = 0x1
		}
	}
}
`
	got := parseDomainJobs(out)
	want := []domainJob{
		{pid: 1109, label: "com.apple.Finder"}, {label: "com.apple.idle"}, {label: "com.apple.never", status: 78},
		{pid: 12668, label: "application.com.microsoft.VSCode.1152921500311915999.1152921500311916004"}, {pid: 735, label: "witre2e label with spaces"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("parseDomainJobs = %v, want %v", got, want)
	}
}

// launchctl list separates its columns with tabs; a label keeps its spaces.
func TestListedJob(t *testing.T) {
	out := "PID\tStatus\tLabel\n" +
		"735\t0\twitre2e label with spaces\n" +
		"1109\t-\tcom.apple.Finder\n" +
		"-\t0\tcom.apple.idle\n"
	for pid, want := range map[int]string{735: "witre2e label with spaces", 1109: "com.apple.Finder", 999: ""} {
		if got := listedJob(out, pid); got != want {
			t.Errorf("listedJob(%d) = %q, want %q", pid, got, want)
		}
	}
}

// A job's own plist and output files; the paths of nested blocks (a socket's)
// aren't the job's.
func TestParseJobPrint(t *testing.T) {
	t.Parallel()
	out := "gui/501/com.witre2e.agent = {\n" +
		"\tactive count = 1\n" +
		"\tpath = /Users/me/witr-macos-e2e/launchd/com.witre2e.agent.plist\n" +
		"\tstdout path = /Users/me/witr-macos-e2e/logs/agent.out.log\n" +
		"\tstderr path = /Users/me/witr-macos-e2e/logs/agent.err.log\n" +
		"\tsockets = {\n" +
		"\t\tListener = {\n" +
		"\t\t\tpath = /tmp/not-the-plist.sock\n" +
		"\t\t}\n" +
		"\t}\n" +
		"}\n"
	want := jobFiles{
		plist:  "/Users/me/witr-macos-e2e/launchd/com.witre2e.agent.plist",
		stdout: "/Users/me/witr-macos-e2e/logs/agent.out.log",
		stderr: "/Users/me/witr-macos-e2e/logs/agent.err.log",
	}
	if got := parseJobPrint(out); got != want {
		t.Errorf("parseJobPrint = %+v, want %+v", got, want)
	}
}

// KeepAlive as launchctl print reports it: true in properties (a plist's
// <true/>, launchctl submit), conditions in semaphores, which launchd ORs.
func TestParseJobPrintKeepAlive(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ print, want string }{
		{"\tproperties = keepalive | runatload | inferred program\n", "true"},
		{"\tproperties = keepalive | inferred program\n", "true"},
		{"\tproperties = keepalive | runatload | launch only once | inferred program\n", "true, launch only once"},
		{"\tproperties = runatload | inferred program\n", ""},
		{"\tproperties = runatload | launch only once\n", ""},
		{"\tsemaphores = {\n\t\tafter crash => 1\n\t}\n\tproperties = runatload\n", "after a crash"},
		{"\tsemaphores = {\n\t\tsuccessful exit => 0\n\t}\n", "after an unsuccessful exit"},
		{"\tsemaphores = {\n\t\tsuccessful exit => 0\n\t\tafter crash => 1\n\t}\n", "after an unsuccessful exit or after a crash"},
		{"\tsemaphores = {\n\t\tother service enabled: com.example.db => 1\n\t}\n", "while com.example.db is loaded"},
		// Only the conditions witr knows; PublishesEvents restarts nothing.
		{"\tsemaphores = {\n\t\tsomething new => 1\n\t}\n", ""},
		{"\tsemaphores = {\n\t\tprovides events => 1\n\t}\n", ""},
		{"\tsemaphores = {\n\t\tprovides events => 1\n\t\tsuccessful exit => 0\n\t}\n", "after an unsuccessful exit"},
		// PathState is an event trigger; its paths say the condition, its
		// keepalive only whether it holds now.
		{"\tevent triggers = {\n\t\tcom.apple.launchd.PathState => {\n\t\t\tkeepalive = 0\n\t\t\tstream = com.apple.fsevents.matching\n\t\t\tdescriptor = {\n\t\t\t\t\"PathState\" => {\n\t\t\t\t\t\"/tmp/a b\" => true\n\t\t\t\t\t\"/tmp/c\" => false\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n", "while /tmp/a b exists or while /tmp/c doesn't exist"},
		{"\tsemaphores = {\n\t\tafter crash => 1\n\t}\n\tevent triggers = {\n\t\tcom.apple.launchd.PathState => {\n\t\t\tkeepalive = 1\n\t\t\tdescriptor = {\n\t\t\t\t\"PathState\" => {\n\t\t\t\t\t\"/tmp/up\" => true\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n", "after a crash or while /tmp/up exists"},
		// A path launchd gives with "~/" is shown as it is.
		{"\tevent triggers = {\n\t\tcom.apple.launchd.PathState => {\n\t\t\tkeepalive = 1\n\t\t\tdescriptor = {\n\t\t\t\t\"PathState\" => {\n\t\t\t\t\t\"~/Library/x\" => true\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n", "while ~/Library/x exists"},
		// Other event triggers (WatchPaths, LaunchEvents) aren't KeepAlive.
		{"\tevent triggers = {\n\t\tcom.apple.launchd.WatchPaths => {\n\t\t\tkeepalive = 0\n\t\t\tdescriptor = {\n\t\t\t\t\"WatchPaths\" => [\n\t\t\t\t\t0 = \"/tmp/w\"\n\t\t\t\t]\n\t\t\t}\n\t\t}\n\t\tsome.event => {\n\t\t\tdescriptor = {\n\t\t\t\t\"/tmp/x\" => true\n\t\t\t}\n\t\t}\n\t}\n", ""},
		// A nested block's "=>" lines aren't semaphores.
		{"\tenvironment = {\n\t\tafter crash => 1\n\t}\n", ""},
	} {
		if got := parseJobPrint("gui/501/x = {\n" + tt.print + "}\n").keepAlive; got != tt.want {
			t.Errorf("parseJobPrint(%q).keepAlive = %q, want %q", tt.print, got, tt.want)
		}
	}
}

func TestCleanLabel(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"application.com.apple.Terminal.1152921500311915999.1152921500311916004":              "com.apple.Terminal",
		"application.com.anthropic.claudefordesktop.1234":                                     "com.anthropic.claudefordesktop",
		"application.com.microsoft.VSCode.742761.742767.8B626215-8817-4D00-B9E7-0EB28D9A0536": "com.microsoft.VSCode",
		"application.com.example.App.8B626215-8817-4D00-B9E7":                                 "com.example.App.8B626215-8817-4D00-B9E7",
		"com.apple.Finder":     "com.apple.Finder",
		"com.apple.Dock.agent": "com.apple.Dock.agent",
		"application.123":      "123",
		"com.apple.mdworker.shared.0E000000-0700-0000-0000-000000000000": "com.apple.mdworker.shared",
		"com.example.job.2024": "com.example.job.2024",
	} {
		if got := CleanLabel(in); got != want {
			t.Errorf("CleanLabel(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGetServiceLabelSplitsEveryDomain(t *testing.T) {
	saved := blameCommand
	t.Cleanup(func() { blameCommand = saved })

	tests := []struct {
		blame, label, domain string
	}{
		{"system/com.example.daemon\n", "com.example.daemon", "system"},
		{"gui/501/com.example.agent\n", "com.example.agent", "gui/501"},
		{"user/501/com.example.agent\n", "com.example.agent", "user/501"},
		{"pid/812/com.example.helper\n", "com.example.helper", "pid/812"},
		{"login/100008/com.example.agent", "com.example.agent", "login/100008"},
		{"session/100008/com.example.agent\n", "com.example.agent", "session/100008"},
		{"system/com.example/odd", "com.example/odd", "system"},
	}
	for _, tt := range tests {
		blameCommand = func(int) ([]byte, error) { return []byte(tt.blame), nil }
		label, domain, err := GetServiceLabel(1234)
		if err != nil || label != tt.label || domain != tt.domain {
			t.Errorf("blame %q: got label %q, domain %q, err %v; want %q, %q", tt.blame, label, domain, err, tt.label, tt.domain)
		}
	}
}

// Apple ships some labels (com.apple.lsd, ctkd, cloudd) as both a per-user
// agent and a system daemon. For the system job, the plist is the one
// launchd says it loaded, not the agent found first in the search paths.
func TestGetLaunchdInfoPrefersLaunchdsPlist(t *testing.T) {
	const label = "com.example.shared"
	dir := t.TempDir()
	writePlist := func(sub, log string, keepAlive bool) string {
		if err := os.Mkdir(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, sub, label+".plist")
		data := `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
	<key>Label</key><string>` + label + `</string>
	<key>KeepAlive</key><` + strconv.FormatBool(keepAlive) + `/>
	<key>StandardOutPath</key><string>` + log + `</string>
</dict></plist>`
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	writePlist("LaunchAgents", "/var/log/agent.log", true)
	daemonPlist := writePlist("LaunchDaemons", "/var/log/daemon.log", false)

	savedPaths, savedBlame := plistSearchPaths, blameCommand
	plistSearchPaths = []string{filepath.Join(dir, "LaunchAgents"), filepath.Join(dir, "LaunchDaemons")}
	blameCommand = func(int) ([]byte, error) { return []byte("system/" + label + "\n"), nil }
	// What launchctl print system/com.example.shared says.
	printedJobs.mu.Lock()
	printedJobs.entries["system/"+label] = cacheEntry[jobFiles]{jobFiles{plist: daemonPlist}, time.Now()}
	printedJobs.mu.Unlock()
	t.Cleanup(func() {
		plistSearchPaths, blameCommand = savedPaths, savedBlame
		printedJobs.mu.Lock()
		delete(printedJobs.entries, "system/"+label)
		printedJobs.mu.Unlock()
	})

	info, err := GetLaunchdInfo(4242)
	if err != nil {
		t.Fatal(err)
	}
	if info.PlistPath != daemonPlist || info.StandardOutPath != "/var/log/daemon.log" {
		t.Errorf("got plist %q, stdout %q; want %q, /var/log/daemon.log", info.PlistPath, info.StandardOutPath, daemonPlist)
	}

	// A path that is no plist file (an XPC service's bundle, a deleted plist):
	// another job's plist of the same label isn't this one's.
	printedJobs.mu.Lock()
	printedJobs.entries["system/"+label] = cacheEntry[jobFiles]{jobFiles{plist: filepath.Join(dir, "gone.plist")}, time.Now()}
	printedJobs.mu.Unlock()
	if info, err = GetLaunchdInfo(4242); err != nil || info.PlistPath != "" || info.StandardOutPath != "" {
		t.Errorf("no plist file at launchd's path: plist %q, stdout %q, %v; want none", info.PlistPath, info.StandardOutPath, err)
	}
}

// A plist that can't be parsed still leaves the output files launchd knows.
func TestJobInfoKeepsOutputFilesOnParseError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "com.example.broken.plist")
	if err := os.WriteFile(path, []byte("not a plist"), 0o644); err != nil {
		t.Fatal(err)
	}
	files := jobFiles{plist: path, stdout: "/var/log/broken.out", stderr: "/var/log/broken.err"}
	info := jobInfo("com.example.broken", "system", path, files)
	if info.PlistPath != path || info.StandardOutPath != files.stdout || info.StandardErrorPath != files.stderr {
		t.Errorf("got plist %q, output %q, %q; want %q, %q, %q", info.PlistPath, info.StandardOutPath, info.StandardErrorPath, path, files.stdout, files.stderr)
	}
}

// What starts a loaded job, as launchd has it: RunAtLoad in properties, the
// run interval, and the calendar entries as event triggers, in the plist's
// order though launchd prints them last first (taken from macOS 27.2).
func TestParseJobPrintSchedule(t *testing.T) {
	t.Parallel()
	out := "gui/501/witraudit.trig = {\n" +
		"\tpath = /Users/me/plists/witraudit.trig.plist\n" +
		"\tevent triggers = {\n" +
		"\t\twitraudit.trig.268435482 => {\n" +
		"\t\t\tkeepalive = 0\n" +
		"\t\t\tservice = witraudit.trig\n" +
		"\t\t\tstream = com.apple.launchd.calendarinterval\n" +
		"\t\t\tmonitor = com.apple.UserEventAgent-Aqua\n" +
		"\t\t\tdescriptor = {\n" +
		"\t\t\t\t\"Minute\" => 45\n" +
		"\t\t\t\t\"Hour\" => 4\n" +
		"\t\t\t\t\"Day\" => 2\n" +
		"\t\t\t}\n" +
		"\t\t}\n" +
		"\t\twitraudit.trig.268435481 => {\n" +
		"\t\t\tkeepalive = 0\n" +
		"\t\t\tstream = com.apple.launchd.calendarinterval\n" +
		"\t\t\tdescriptor = {\n" +
		"\t\t\t\t\"Minute\" => 15\n" +
		"\t\t\t\t\"Hour\" => 3\n" +
		"\t\t\t\t\"Weekday\" => 1\n" +
		"\t\t\t}\n" +
		"\t\t}\n" +
		"\t\tcom.apple.notifyd.matching.x => {\n" +
		"\t\t\tstream = com.apple.notifyd.matching\n" +
		"\t\t\tdescriptor = {\n" +
		"\t\t\t\t\"Notification\" => \"x\"\n" +
		"\t\t\t}\n" +
		"\t\t}\n" +
		"\t}\n" +
		"\tevent channels = {\n" +
		"\t\t\"com.apple.launchd.calendarinterval\" = {\n" +
		"\t\t\tport = 0x10b87b\n" +
		"\t\t}\n" +
		"\t}\n" +
		"\trun interval = 5400 seconds\n" +
		"\tproperties = runatload | inferred program\n" +
		"}\n"
	got := parseJobPrint(out)
	if !got.loaded || !got.runAtLoad || got.runInterval != 5400 || got.calendar != "Mon at 03:15; day 2 at 04:45" {
		t.Errorf("parseJobPrint = %+v; want loaded, RunAtLoad, 5400 s, Mon at 03:15; day 2 at 04:45", got)
	}
	paths := parseJobPrint("gui/501/w = {\n\tevent triggers = {\n" +
		"\t\tcom.apple.launchd.WatchPaths => {\n\t\t\tkeepalive = 0\n\t\t\tdescriptor = {\n" +
		"\t\t\t\t\"WatchPaths\" => [\n\t\t\t\t\t0 = \"/etc/loaded.conf\"\n\t\t\t\t\t1 = \"/tmp/a = b\"\n\t\t\t\t]\n\t\t\t}\n\t\t}\n" +
		"\t\tcom.apple.launchd.QueueDirectories => {\n\t\t\tdescriptor = {\n" +
		"\t\t\t\t\"QueueDirectories\" => [\n\t\t\t\t\t0 = \"/var/spool/q\"\n\t\t\t\t]\n\t\t\t}\n\t\t}\n" +
		"\t}\n\tproperties = inferred program\n}\n")
	if paths.watchPaths != "/etc/loaded.conf\n/tmp/a = b" || paths.queueDirectories != "/var/spool/q" || paths.keepAlive != "" {
		t.Errorf("watched paths = %+v; want /etc/loaded.conf, /tmp/a = b and /var/spool/q", paths)
	}
	if got := parseJobPrint("gui/501/x = {\n\tpath = /x.plist\n}\n"); got.loaded || got.runAtLoad || got.runInterval != 0 || got.calendar != "" {
		t.Errorf("no properties: %+v, want nothing loaded", got)
	}
}

// A plist edited after the job was loaded: launchd's settings win, as they
// are what it runs the job with, and so do its output files. Without the
// properties line, launchd said nothing, and the plist's settings stay.
func TestJobInfoLoadedSettingsWin(t *testing.T) {
	path := filepath.Join(t.TempDir(), "witraudit.trig.plist")
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
	<key>Label</key><string>witraudit.trig</string>
	<key>StartInterval</key><integer>600</integer>
	<key>StartCalendarInterval</key><dict><key>Weekday</key><integer>5</integer><key>Hour</key><integer>21</integer><key>Minute</key><integer>30</integer></dict>
	<key>StandardOutPath</key><string>/tmp/plist.out</string>
</dict></plist>`
	if err := os.WriteFile(path, []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded := jobFiles{plist: path, stdout: "/tmp/launchd.out", loaded: true, runAtLoad: true, runInterval: 5400, calendar: "Mon at 03:15"}
	info := jobInfo("witraudit.trig", "gui/501", path, loaded)
	if !info.RunAtLoad || info.StartInterval != 5400 || info.StartCalendarInterval != "Mon at 03:15" || info.StandardOutPath != "/tmp/launchd.out" {
		t.Errorf("loaded job: %+v", info)
	}
	info = jobInfo("witraudit.trig", "gui/501", path, jobFiles{plist: path})
	if info.RunAtLoad || info.StartInterval != 600 || info.StartCalendarInterval != "Fri at 21:30" || info.StandardOutPath != "/tmp/plist.out" {
		t.Errorf("launchd said nothing: %+v", info)
	}
}

// The job's name is launchd's, not the Label its plist file has now: the
// file can have been edited since, and launchd adds a UUID to the label of
// each instance of a job it runs several times.
func TestJobInfoKeepsLoadedLabel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "com.example.job.plist")
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
	<key>Label</key><string>com.example.edited</string>
	<key>Comment</key><string>nightly</string>
</dict></plist>`
	if err := os.WriteFile(path, []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"com.example.job", "com.example.job.0E000000-0700-0000-0000-000000000000"} {
		info := jobInfo(label, "gui/501", path, jobFiles{plist: path})
		if info.Label != label || info.Comment != "nightly" {
			t.Errorf("jobInfo(%q) = label %q, comment %q, want launchd's label and the plist's comment", label, info.Label, info.Comment)
		}
	}
}

// Remote Login has a process for each connection, with labels of their own.
func TestInstancePIDs(t *testing.T) {
	jobs := []domainJob{
		{label: "com.openssh.sshd"},
		{label: "com.openssh.sshd.E85B4AA5-57B6-4F6E-9D0A-3C1B2A4D5E6F", pid: 100},
		{label: "com.openssh.sshd.F85B4AA5-57B6-4F6E-9D0A-3C1B2A4D5E6F", pid: 101},
		{label: "com.openssh.sshd.A85B4AA5-57B6-4F6E-9D0A-3C1B2A4D5E6F"},
		{label: "com.openssh.sshd-keygen", pid: 102},
		{label: "application.com.apple.Terminal.1152921500311915999.1152921500311916004", pid: 103},
		{label: "com.example.web", pid: 104},
	}
	for label, want := range map[string][]int{"com.openssh.sshd": {100, 101}, "com.apple.Terminal": {103}, "com.example.web": nil, "com.openssh": nil} {
		if got := instancePIDs(jobs, label); !slices.Equal(got, want) {
			t.Errorf("instancePIDs(%s) = %v, want %v", label, got, want)
		}
	}
}
