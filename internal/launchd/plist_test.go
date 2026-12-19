//go:build darwin

package launchd

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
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
		{"empty", map[string]int{}, ""},
		{"hour and minute", map[string]int{"Hour": 9, "Minute": 30}, "at 09:30"},
		{"hour only", map[string]int{"Hour": 14}, "at 14:00"},
		{"minute only", map[string]int{"Minute": 5}, "at *:05"},
		{"weekday only", map[string]int{"Weekday": 1}, "Mon"},
		{"weekday with time", map[string]int{"Weekday": 0, "Hour": 8, "Minute": 0}, "Sun at 08:00"},
		{"weekday 7 is Sunday", map[string]int{"Weekday": 7, "Hour": 8, "Minute": 0}, "Sun at 08:00"},
		{"weekday out of range", map[string]int{"Weekday": 8, "Hour": 8}, "at 08:00"},
		{"month and day", map[string]int{"Month": 6, "Day": 15}, "month 6 day 15"},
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
		{90, "1m"},
		{300, "5m"},
		{3600, "1h"},
		{7200, "2h"},
		{86400, "1d"},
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
		"RunAtLoad (starts at login/boot)",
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
	}
	endpoints = {
		"com.apple.x" = {
			port = 0x1
		}
	}
}
`
	got := parseDomainJobs(out)
	want := map[int]string{1109: "com.apple.Finder", 12668: "application.com.microsoft.VSCode.1152921500311915999.1152921500311916004"}
	if !maps.Equal(got, want) {
		t.Errorf("parseDomainJobs = %v, want %v", got, want)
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
