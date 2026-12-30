package model

// ClueType says what kind of thing a Clue names.
type ClueType string

const (
	ClueScript      ClueType = "script"      // a package manager's script (npm run)
	ClueAgent       ClueType = "agent"       // an AI coding agent
	ClueCI          ClueType = "ci"          // a CI job
	ClueManager     ClueType = "manager"     // a process manager's program
	ClueJob         ClueType = "job"         // a launchd job
	ClueSudo        ClueType = "sudo"        // a command run as another user
	ClueMultiplexer ClueType = "multiplexer" // a tmux or screen session
	ClueTerminal    ClueType = "terminal"
	ClueSSH         ClueType = "ssh"
	ClueApp         ClueType = "app"
)

// Clue is one thing that a process's environment says about where it was
// started. A process inherits its environment from what started it, and keeps
// it when that exits.
type Clue struct {
	Type ClueType // what kind of thing it names
	Name string   // what the variable names: `npm script "dev" of my-app`
	// Variable is the environment variable that says so.
	Variable string
	// PID is the process whose environment has it: the result's own, or one
	// above it, up to the one whose starter exited.
	PID int
}
