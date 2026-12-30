package model

// ProcessMatch is a process a target matched.
type ProcessMatch struct {
	PID     int
	Command string
	Cmdline string

	// SharesSocket is set on a port's match that holds the same socket as the
	// process it is listed with, instead of having been started by it: a
	// server's workers whose master exited.
	SharesSocket bool `json:",omitempty"`
}

// NearMatch is a process a name fits less closely than the one explained, or
// in a failed lookup, not closely enough to explain it.
type NearMatch struct {
	PID     int
	Command string
	Cmdline string

	// MatchedBy says how the name fits it, as in Result, or "command-line"
	// when it is only somewhere on its command line.
	MatchedBy string
}

type Result struct {
	Target         Target
	ResolvedTarget string
	Process        Process
	RestartCount   int
	// LastExit is how the run before this one ended, when what manages the
	// process started it again after that.
	LastExit *Ending `json:",omitempty"`
	Ancestry []Process
	Children []Process `json:",omitempty"`
	Source   Source
	Warnings []string

	// Notes are facts worth knowing that are normal for many processes
	// (running as root, listening on all interfaces). Unlike Warnings, they
	// don't affect the exit code.
	Notes []string `json:",omitempty"`

	// Clues are what the environment says about where the process was
	// started, when what started it, or one of its ancestors, is gone. They
	// don't decide the source.
	Clues []Clue `json:",omitempty"`

	// Login is the SSH login the process comes from, when there is one.
	Login *SSHLogin `json:",omitempty"`

	// AlsoMatched lists the other processes the target matched that belong to
	// the same program: this process started them, directly or through one
	// another, or for a port they share its socket (SharesSocket).
	AlsoMatched []ProcessMatch `json:",omitempty"`

	// MatchedBy says how a name that was looked up fits the process, the
	// closest first: "name" (the process, its program or service, the script it
	// runs, or the macOS app whose main program it is, is called that),
	// "name-word" (a whole word of its name: code in Code Helper),
	// "name-start" (postgr in postgres), "name-part" (gres in postgres), "app"
	// (it's another program inside a macOS app of that name), "container" (its
	// container's name has it) or "argument" (MatchedArgument).
	MatchedBy       string `json:",omitempty"`
	MatchedArgument string `json:",omitempty"`

	// NearMatches lists the programs the name fits less closely.
	NearMatches []NearMatch `json:",omitempty"`

	// NotRunning are the services and containers that are called exactly what
	// was looked up and failed, when the process shown isn't called that.
	NotRunning []Ending `json:",omitempty"`

	// Suggestions are what else the name may have been meant as, when it is
	// only an argument of the process: a port, a PID.
	Suggestions []Suggestion `json:",omitempty"`

	// Container describes the container the process runs in (image, Compose
	// project and files), when the runtime can be queried.
	Container *ContainerMatch `json:",omitempty"`

	// SocketInfo holds socket state details (for port queries)
	SocketInfo *SocketInfo

	// ResourceContext holds resource usage context (macOS)
	ResourceContext *ResourceContext

	// FileContext holds file descriptor and lock info
	FileContext *FileContext
}
