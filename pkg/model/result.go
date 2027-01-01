package model

// ProcessMatch is a process a target matched.
type ProcessMatch struct {
	PID     int
	Command string // its name; "unknown" when witr can't read it
	Cmdline string // its command line; "(unknown)" when witr can't read it

	// SharesSocket is set on a port's match that holds the same socket as the
	// process it is listed with, instead of having been started by it: a
	// server's workers whose master exited.
	SharesSocket bool `json:",omitempty"`
}

// NearMatch is a process a name fits less closely than the one explained, in a
// failed lookup not closely enough to explain it, or in witr down one that runs
// under the name asked for.
type NearMatch struct {
	PID     int
	Command string // its name; "unknown" when witr can't read it
	Cmdline string // its command line; "(unknown)" when witr can't read it

	// MatchedBy says how the name fits it, in the full report's words, or
	// "command-line" when it is only somewhere on its command line.
	MatchedBy string
}

// Result is why one process is running.
type Result struct {
	Target         Target  // what was looked up
	ResolvedTarget string  // the name of what it led to: the process's, or the service's or job's that holds a port for it
	Process        Process // the process itself
	RestartCount   int     // how often the service manager or container runtime restarted it, when it says; else 0
	// LastExit is how the run before this one ended, when what manages the
	// process started it again after that.
	LastExit *Ending   `json:",omitempty"`
	Ancestry []Process // the chain that led to the process, from the top; the process itself is last
	// Children are, with --verbose, the processes whose parent it is now: the
	// ones it started, and the ones that it adopted, as PID 1 does. Only PID,
	// PPID and Command are filled in, on Windows also StartedAt: look one up
	// for the rest.
	Children []Process `json:",omitempty"`
	Source   Source    // what started it
	Warnings []string  // what stands out about it; with any, witr <target> doesn't exit 0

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
	MatchedArgument string `json:",omitempty"` // the argument on its command line that the name fits

	// NearMatches lists the programs the name fits less closely.
	NearMatches []NearMatch `json:",omitempty"`

	// NotRunning are the services that go by the name looked up and failed,
	// though the process shown runs, and the containers when the name is only
	// an argument of that process.
	NotRunning []Ending `json:",omitempty"`

	// Suggestions are what else the name may have been meant as, when it is
	// only an argument of the process: a port, a PID.
	Suggestions []Suggestion `json:",omitempty"`

	// Container describes the container the process runs in (image, Compose
	// project and files), when the runtime can be queried.
	Container *ContainerMatch `json:",omitempty"`

	// SocketInfo is the state of the port, when a port was looked up.
	SocketInfo *SocketInfo

	// ResourceContext is, with --verbose, how busy the process keeps the
	// machine, and whether it keeps it awake.
	ResourceContext *ResourceContext

	// FileContext is, with --verbose, how many files it has open and which
	// ones it holds locks on, when there is something to say.
	FileContext *FileContext
}
