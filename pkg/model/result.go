package model

// ProcessMatch is a process a target matched.
type ProcessMatch struct {
	PID     int
	Command string
	Cmdline string
}

type Result struct {
	Target         Target
	ResolvedTarget string
	Process        Process
	RestartCount   int
	Ancestry       []Process
	Children       []Process `json:",omitempty"`
	Source         Source
	Warnings       []string

	// Notes are facts worth knowing that are normal for many processes
	// (running as root, listening on all interfaces). Unlike Warnings, they
	// don't affect the exit code.
	Notes []string `json:",omitempty"`

	// AlsoMatched lists the other processes the target matched that belong to
	// the same program: this process started them, directly or through one
	// another.
	AlsoMatched []ProcessMatch `json:",omitempty"`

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
