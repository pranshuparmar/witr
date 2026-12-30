package model

type SourceType string

const (
	SourceContainer      SourceType = "container"
	SourceSystemd        SourceType = "systemd"
	SourceLaunchd        SourceType = "launchd"
	SourceBsdRc          SourceType = "bsdrc"
	SourceSupervisor     SourceType = "supervisor"
	SourceCron           SourceType = "cron"
	SourceSSH            SourceType = "ssh"
	SourceShell          SourceType = "shell"
	SourceWindowsService SourceType = "windows_service"
	SourceInit           SourceType = "init"
	SourceUnknown        SourceType = "unknown"
)

// Source is what started a process, as witr traced it.
type Source struct {
	Type        SourceType // what kind of thing it is; unknown when witr couldn't trace it
	Name        string     // the unit, job, service, container runtime or program
	Description string     // what the unit, job or service says about itself, or how witr explains the source
	UnitFile    string     // the file that defines it: a systemd unit, a launchd plist, an rc.d script or a registry key
	Logs        string     // where to read its logs, such as a journalctl command
	// Details are further facts by name, which depend on Type: a systemd
	// unit's Restart setting, a launchd job's keepalive, a timer's schedule, a
	// Windows service's recovery actions.
	Details map[string]string

	// Label says what Name is when the type doesn't: a shell source started
	// from an interpreter or editor reads "python3 (script)", "code
	// (editor)", while its Type stays shell. Text only.
	Label string `json:"-"`

	// StdoutTo and StderrTo are where the managing system sends the
	// process's output, in its own words (systemd's StandardOutput and
	// StandardError: journal, inherit, file, append, ...), when it says.
	StdoutTo string `json:"-"`
	StderrTo string `json:"-"`
	// StderrLogs is the manager's command for the process's stderr when it
	// keeps stderr apart from stdout (supervisord's stderr log), and the two
	// go to it separately; "" when it keeps no log of stderr.
	StderrLogs string `json:"-"`
	// OtherLogs is the line for a process that writes to neither of the
	// files Logs names: a launchd job that sent its own output elsewhere.
	OtherLogs string `json:"-"`
}
