package model

import "time"

// Ending is what the system still knows of a service, job, container or
// process that isn't running: how its last run ended, what led to that, and
// what would start it again.
type Ending struct {
	// Type is what manages it, in a Source's words (systemd, launchd,
	// container, …); SourceUnknown is a process of which only the end is on
	// record.
	Type SourceType
	// Manager names the manager where the type doesn't: a container's
	// runtime, a supervisor.
	Manager     string `json:",omitempty"`
	Name        string
	Description string `json:",omitempty"`
	File        string `json:",omitempty"` // its unit file, plist or script
	State       EndState

	// Under is what the last run belonged to, for a process that wasn't a
	// service of its own: what started it, its session or its job.
	Under string `json:",omitempty"`

	// Chain is why it isn't running, from what came first to the end itself.
	Chain []EndStep

	// The last run, as far as it's known.
	PID         int       `json:",omitempty"`
	Command     string    `json:",omitempty"`
	Cmdline     string    `json:",omitempty"`
	User        string    `json:",omitempty"`
	StartedAt   time.Time `json:",omitzero"`
	EndedAt     time.Time `json:",omitzero"`
	ExitCode    *int      `json:",omitempty"`
	Signal      string    `json:",omitempty"` // SIGKILL, …
	OutOfMemory bool      `json:",omitempty"`

	// LastOutput holds the last lines it wrote, where the system keeps them.
	LastOutput []string `json:",omitempty"`
	// OutputMixed says that earlier runs wrote to the same file, so that
	// some of those lines may be theirs.
	OutputMixed bool `json:",omitempty"`
	// Restarts counts the automatic restarts before the end, with the
	// setting they came from.
	Restarts      int    `json:",omitempty"`
	RestartPolicy string `json:",omitempty"`
	// Starts says what starts it: "at boot", "when something connects to
	// port 80", a schedule. Disabled says that this is turned off.
	Starts   []string `json:",omitempty"`
	Disabled bool     `json:",omitempty"`

	Logs   string   `json:",omitempty"` // where to read its logs
	Report string   `json:",omitempty"` // the crash report's file
	Notes  []string `json:",omitempty"`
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
	Program string `json:",omitempty"`
	PID     int    `json:",omitempty"`
	What    string `json:",omitempty"`
}

// DownReport is everything that ended since a time without anyone asking for
// it and isn't running now (`witr down`).
type DownReport struct {
	CapturedAt time.Time
	Hostname   string
	Version    string
	BootedAt   time.Time `json:",omitzero"`
	Since      time.Time `json:",omitzero"`
	Down       []Ending
	// Notes say what the report may be missing. Their wording isn't part of
	// the JSON contract.
	Notes []string `json:",omitempty"`
}
