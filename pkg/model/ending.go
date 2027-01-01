package model

import "time"

// Ending is what the system still knows of a service, job, container or
// process that isn't running: how its last run ended, what led to that, and
// what would start it again.
type Ending struct {
	// Type is what manages it, in a Source's words (systemd, launchd,
	// container, …), or unknown for a process of which only the end is on
	// record.
	Type SourceType
	// Manager names the manager where the type doesn't: a container's
	// runtime, a supervisor.
	Manager     string `json:",omitempty"`
	Name        string
	Description string   `json:",omitempty"` // what its manager says it is, or a container's image and Compose service
	File        string   `json:",omitempty"` // its unit file, plist or script
	State       EndState // how its last run ended, or why there was none

	// Under is what the last run belonged to, for a process that wasn't a
	// service of its own: what started it, its session, its job or its
	// container.
	Under string `json:",omitempty"`

	// Chain is why it isn't running, from what came first to the end itself.
	Chain []EndStep

	// What follows is about the last run, as far as it's known.

	PID         int       `json:",omitempty"` // the PID its last run had
	Command     string    `json:",omitempty"` // the name of the program that ran
	Cmdline     string    `json:",omitempty"` // its command line
	User        string    `json:",omitempty"` // the user it ran as
	StartedAt   time.Time `json:",omitzero"`  // when the last run started
	EndedAt     time.Time `json:",omitzero"`  // when it ended
	ExitCode    *int      `json:",omitempty"` // the code it exited with, 0 included; left out when witr doesn't know it
	Signal      string    `json:",omitempty"` // the signal that ended it, such as SIGKILL
	OutOfMemory bool      `json:",omitempty"` // it was ended because memory ran out

	// LastOutput holds the last lines it wrote, where the system keeps them. An
	// earlier line that says what went wrong can come before them.
	LastOutput []string `json:",omitempty"`
	// OutputMixed says that earlier runs wrote to the same file, so that
	// some of those lines may be theirs.
	OutputMixed bool `json:",omitempty"`
	// OutputGap says that the first of them is an earlier line, and that others
	// between it and the rest were left out.
	OutputGap bool `json:"-"`
	// Restarts counts the automatic restarts before the end.
	Restarts      int    `json:",omitempty"`
	RestartPolicy string `json:",omitempty"` // the setting that restarts it, in its manager's words, such as on-failure
	// Starts says what starts it: "at boot", "when something connects to
	// port 80", a schedule.
	Starts   []string `json:",omitempty"`
	Disabled bool     `json:",omitempty"` // what starts it is turned off

	Logs   string   `json:",omitempty"` // where to read its logs
	Report string   `json:",omitempty"` // the crash report: its file, or the command that shows it
	Notes  []string `json:",omitempty"` // what is uncertain about this, or witr couldn't read. Their wording isn't part of the JSON contract
}

// EndState is the state of something that isn't running.
type EndState string

const (
	EndFailed     EndState = "failed"      // exited with an error, or couldn't start
	EndCrashed    EndState = "crashed"     // by a signal of its own making: SIGSEGV, SIGABRT, …
	EndKilled     EndState = "killed"      // by a signal somebody, or the kernel, sent
	EndStopped    EndState = "stopped"     // because somebody, or something, stopped it
	EndExited     EndState = "exited"      // by itself, without an error
	EndNotStarted EndState = "not started" // nothing on record has started it
	EndDisabled   EndState = "disabled"    // it may not start
	EndRestarting EndState = "restarting"  // between two runs
	EndEnded      EndState = "ended"       // it's gone, and nothing on record says how
)

// Bad reports whether the state is one that nobody is on record as asking
// for: `witr down` lists those.
func (s EndState) Bad() bool {
	switch s {
	case EndFailed, EndCrashed, EndKilled, EndRestarting, EndEnded:
		return true
	}
	return false
}

// EndStep is one link of an Ending's chain: a program (with its PID), what it
// did, or just what happened.
type EndStep struct {
	Program string `json:",omitempty"` // the program that did it; left out when no program did, or none is known
	PID     int    `json:",omitempty"`
	What    string `json:",omitempty"` // what it did, or what happened. The wording isn't part of the JSON contract
}

// DownReport is everything that ended since a time without anyone asking for
// it and isn't running now (`witr down`), or with names, everything called that
// which isn't running, whatever the reason (`witr down nginx`).
type DownReport struct {
	CapturedAt time.Time // when witr looked
	Hostname   string
	Version    string    // the version of witr
	BootedAt   time.Time `json:",omitzero"`
	// Since is the time that the report goes back to: --since, else BootedAt.
	// Left out with Names and no --since, which has no such limit.
	Since time.Time `json:",omitzero"`
	Names []string  `json:",omitempty"` // the names asked for
	// Down is what is down, the last to end first. With Names, what ended badly
	// comes first; of more than ten, only the first ten have all their details
	// unless --verbose is given.
	Down []Ending
	// Running are the processes called what Names asks for that do run.
	Running []NearMatch `json:",omitempty"`
	// RunningNames are those of Names that Running goes by.
	RunningNames []string `json:"-"`
	// Errors are the names that nothing goes by, running or not.
	Errors []SnapshotError `json:",omitempty"`
	// Error is why witr couldn't look, such as a --since it can't read: Down
	// is then empty without meaning that nothing is down.
	Error       string       `json:",omitempty"`
	Suggestions []Suggestion `json:",omitempty"` // with Error, the command lines that may have been meant
	// Notes say what the report may be missing. Their wording isn't part of
	// the JSON contract.
	Notes []string `json:",omitempty"`
}
