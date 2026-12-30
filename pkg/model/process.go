package model

import "time"

// Process is one process. What the system doesn't have, or doesn't let witr
// read, is empty or left out. On Windows CPU and memory are then 0.
type Process struct {
	PID       int
	PPID      int       // its parent's PID. ParentExited says when that isn't what started it; on Windows it is then still the PID of the one that exited, which another process may have by now
	Command   string    // its name
	Cmdline   string    // its command line, the arguments joined by spaces; on Windows as the process got it
	Exe       string    // the path of its executable; on Windows only the file name when witr may not see the path
	StartedAt time.Time `json:",omitzero"` // when it started; left out when witr can't read it
	User      string    // the user it runs as; "unknown" when witr can't tell
	// LoginUser is the user whose login the process comes from, when the
	// system says (Linux and FreeBSD): sudo and su change User, not this.
	// Empty for what no login started, such as a service.
	LoginUser string `json:",omitempty"`
	// CPUPercent is its CPU use, where 100 is one core in full use: the
	// average over its life on Linux and Windows, the recent one that ps
	// gives on macOS and FreeBSD.
	CPUPercent    float64
	MemoryRSS     uint64  // resident memory, in bytes
	MemoryPercent float64 // MemoryRSS as a percentage of the machine's memory

	// WorkingDir is its working folder: "unknown" when witr can't read it, and
	// with " (deleted)" at its end when it is no longer there.
	WorkingDir string
	GitRepo    string // the name of the Git repository that WorkingDir is in
	GitBranch  string // the branch checked out there
	// GitCommit is the commit checked out when no branch is (a detached
	// HEAD).
	GitCommit string `json:",omitempty"`
	// Container is the container or sandbox it runs in, after its runtime:
	// "docker: web", "snap: firefox".
	Container string
	Service   string // the service it belongs to: a systemd unit, a launchd job, a Windows service or an rc.d script

	// ContainerID is the ID that the runtime gave that container; a jail's is
	// its number.
	ContainerID      string `json:",omitempty"`
	ContainerRuntime string `json:",omitempty"` // the tool that ContainerID is for: docker, podman, nerdctl, crictl, lxc or jail
	// ContainerHealthcheck says whether that container has a healthcheck:
	// "present" or "absent". Only on the process that was looked up, when the
	// runtime says.
	ContainerHealthcheck string `json:",omitempty"`

	// Sockets are the network sockets the process has open, connections
	// included.
	Sockets []Socket

	// Health is "healthy", "zombie", "stopped" (suspended), "high-cpu" (over
	// 2 hours of CPU time used) or "high-mem" (over 1 GB of memory in use).
	Health string

	// Forked is "forked" when the parent isn't PID 1, "not-forked" when it
	// is or the process is the init system itself (systemd, launchd, init),
	// and "unknown" on Windows. It doesn't say whether the process forked
	// itself into the background: a service systemd started reads
	// "not-forked".
	Forked string

	// Session is the process's session ID, or 0 when unknown.
	Session int `json:"-"`

	// NoTerminal is set when the process is known to have no controlling
	// terminal, so nobody types into it (on Windows, when it runs in the
	// services' session); unset when witr can't tell.
	NoTerminal bool `json:"-"`

	// Kernel is set for the kernel's own processes, which no program started:
	// Linux's kernel threads, FreeBSD's kernel processes.
	Kernel bool `json:"-"`

	// ParentExited is set when the process that started this one has exited.
	// Either it was adopted by the process above it in the chain, or, at the
	// top of a chain, its parent PID now names nothing or a newer process.
	ParentExited bool `json:",omitempty"`

	// SessionLeader is set with ParentExited when the process above this one
	// in the chain didn't adopt it but leads its session, and holds that
	// one's PID. A process gets into a session only by being forked in it, so
	// the leader did start this one, through others that have exited.
	SessionLeader int `json:",omitempty"`

	// LeftWorkers is how many other processes that exited parent left behind
	// holding a listening socket this one holds too: a server's workers.
	LeftWorkers int `json:"-"`

	// Environment variables (key=value). Kept out of the full --json report,
	// which would otherwise print the environment of every process in the
	// chain; --env --json prints the target's own through ToEnvJSON.
	Env []string `json:"-"`

	// EnvUnreadable is set when the environment exists but couldn't be read,
	// such as another user's process without root.
	EnvUnreadable bool `json:"-"`

	// EnvHidden says why the system keeps the environment from witr even
	// with the rights to read it: macOS does for its own programs (/bin/zsh),
	// Windows for protected and isolated processes. Empty when it doesn't.
	EnvHidden string `json:"-"`

	// True if the executable was deleted after the process started
	ExeDeleted bool

	// Linux capabilities (e.g., CAP_NET_BIND_SERVICE, CAP_SYS_ADMIN)
	Capabilities []string `json:",omitempty"`

	// SecurityModule is what confines the process on Linux: AppArmor or
	// SELinux.
	SecurityModule string `json:",omitempty"`
	// SecurityLabel is how it is confined. On Linux, a profile such as
	// "/usr/sbin/cupsd (enforce)", or a context such as
	// "system_u:system_r:httpd_t:s0". On macOS, "App Sandbox" and "hardened
	// runtime" from its code signing; on FreeBSD, "Capsicum capability mode"
	// and "MAC <label>" when a MAC policy labels processes, joined with "; ".
	SecurityLabel string `json:",omitempty"`

	// Windows integrity level: Untrusted, Low, Medium, High (elevated),
	// System or Protected.
	IntegrityLevel string `json:",omitempty"`

	// Memory is, with --verbose, its memory in detail. As with everything that
	// --verbose adds, only the process that was looked up has it, and what
	// witr couldn't read is left out rather than 0.
	Memory    *MemoryInfo `json:",omitempty"`
	IO        *IOStats    `json:",omitempty"` // with --verbose, what it read and wrote
	FileDescs []string    `json:",omitempty"` // with --verbose, its open file descriptors, such as "3 -> /var/log/app.log"
	FDCount   int         `json:",omitempty"` // with --verbose, how many file descriptors it has open; on Windows, handles of every kind
	FDLimit   uint64      `json:",omitempty"` // with --verbose, how many it may have open; left out when there is no limit or witr can't read it
	// FDLimitUnknown is set where witr can't read the process's own limit
	// (macOS): FDLimit is then 0 without meaning unlimited.
	FDLimitUnknown bool  `json:"-"`
	Children       []int `json:",omitempty"` // with --verbose, the PIDs of the processes whose parent it is now, adopted ones included
	ThreadCount    int   `json:",omitempty"` // with --verbose, how many threads it has
}

// Orphaned reports whether what started p can't be told: its parent has
// exited, and what's above it in the chain only adopted it.
func (p Process) Orphaned() bool { return p.ParentExited && p.SessionLeader == 0 }

// MemoryInfo contains detailed memory information
type MemoryInfo struct {
	VMS   uint64  // Virtual memory size in bytes
	RSS   uint64  // Resident set size in bytes
	VMSMB float64 // Virtual memory in MB
	RSSMB float64 // Resident memory in MB

	// Only on Linux; nil elsewhere

	Shared *uint64 `json:",omitempty"` // Shared memory size in bytes (Linux)
	Text   *uint64 `json:",omitempty"` // Code size in bytes (Linux)
	Data   *uint64 `json:",omitempty"` // Data + stack size in bytes (Linux)

	// Linux gives 0 for these since 2.6, whatever the process uses

	Lib   uint64 `json:",omitempty"` // Library size in bytes; Linux no longer gives it
	Dirty uint64 `json:",omitempty"` // Dirty pages size in bytes; Linux no longer gives it
}

// IOStats contains I/O statistics
type IOStats struct {
	ReadBytes  uint64 // Bytes read from storage; on Windows, everything it read, pipes and network included
	WriteBytes uint64 // Bytes written to storage; on Windows, everything it wrote

	ReadOps  *uint64 `json:",omitempty"` // Number of read operations; left out on macOS, which doesn't count them
	WriteOps *uint64 `json:",omitempty"` // Number of write operations; left out on macOS too
}
