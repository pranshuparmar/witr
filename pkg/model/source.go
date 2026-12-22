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

type Source struct {
	Type        SourceType
	Name        string
	Description string
	UnitFile    string
	Logs        string // where to read its logs, e.g. a journalctl command
	Details     map[string]string

	// Label says what Name is when the type doesn't: a shell source started
	// from an interpreter or editor reads "python3 (script)", "code
	// (editor)", while its Type stays shell. Text only.
	Label string `json:"-"`

	// Starts is the command line the managing system started the process
	// with, the program's path first: a systemd unit's ExecStart, when the
	// process is the one ExecStart started and still runs as. Left empty for
	// a script, which may run any program. Only for the warnings.
	Starts []string `json:"-"`
}
