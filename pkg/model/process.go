package model

import "time"

type Process struct {
	PID       int
	PPID      int
	Command   string
	Cmdline   string
	Exe       string
	StartedAt time.Time `json:",omitzero"` // unknown when witr can't read it, as a container's times
	User      string
	// LoginUser is the user whose login the process comes from, when the
	// system says (Linux and FreeBSD): sudo and su change User, not this.
	// Empty for what no login started, such as a service.
	LoginUser     string `json:",omitempty"`
	CPUPercent    float64
	MemoryRSS     uint64 // In bytes
	MemoryPercent float64

	WorkingDir string
	GitRepo    string
	GitBranch  string
	// GitCommit is the commit checked out when no branch is (a detached
	// HEAD).
	GitCommit string `json:",omitempty"`
	Container string
	Service   string

	// Container runtime identity (from Linux cgroup detection) and the runtime's
	// healthcheck verdict for the target: "", "present", or "absent".
	ContainerID          string `json:",omitempty"`
	ContainerRuntime     string `json:",omitempty"`
	ContainerHealthcheck string `json:",omitempty"`

	// Network context — every socket the process owns (LISTEN, ESTABLISHED,
	// CLOSE_WAIT, etc.). Each entry carries protocol and state.
	Sockets []Socket

	// Health status ("healthy", "zombie", "stopped", "high-cpu", "high-mem")
	Health string

	// Forked is "forked" when the parent isn't PID 1, "not-forked" when it
	// is or the process is the init system itself (systemd, launchd, init),
	// and "unknown" on Windows. It doesn't say whether the process forked
	// itself into the background: a service systemd started reads
	// "not-forked". Not shown in text.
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

	// What confines the process. On Linux, the security module (AppArmor or
	// SELinux) and its label: a profile such as "/usr/sbin/cupsd (enforce)",
	// or a context such as "system_u:system_r:httpd_t:s0". On macOS
	// (SecurityModule empty), "App Sandbox" and "hardened runtime" from its
	// code signing; on FreeBSD, "Capsicum capability mode" and "MAC <label>"
	// when a MAC policy labels processes, joined with "; ".
	SecurityModule string `json:",omitempty"`
	SecurityLabel  string `json:",omitempty"`

	// Windows integrity level: Untrusted, Low, Medium, High (elevated),
	// System or Protected.
	IntegrityLevel string `json:",omitempty"`

	// Extended information for verbose output. Memory and IO are nil when
	// they weren't read, so JSON leaves them out rather than printing 0.
	Memory    *MemoryInfo `json:",omitempty"`
	IO        *IOStats    `json:",omitempty"`
	FileDescs []string    `json:",omitempty"`
	FDCount   int         `json:",omitempty"`
	FDLimit   uint64      `json:",omitempty"`
	// FDLimitUnknown is set where witr can't read the process's own limit
	// (macOS): FDLimit is then 0 without meaning unlimited.
	FDLimitUnknown bool  `json:"-"`
	Children       []int `json:",omitempty"`
	ThreadCount    int   `json:",omitempty"`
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
	Shared *uint64 `json:",omitempty"` // Shared memory size in bytes
	Text   *uint64 `json:",omitempty"` // Code size in bytes
	Data   *uint64 `json:",omitempty"` // Data + stack size in bytes

	// Linux gives 0 for these since 2.6, whatever the process uses
	Lib   uint64 `json:",omitempty"` // Library size in bytes
	Dirty uint64 `json:",omitempty"` // Dirty pages size in bytes
}

// IOStats contains I/O statistics
type IOStats struct {
	ReadBytes  uint64 // Bytes read from storage
	WriteBytes uint64 // Bytes written to storage

	// Operations; nil on macOS, which doesn't count them
	ReadOps  *uint64 `json:",omitempty"` // Number of read operations
	WriteOps *uint64 `json:",omitempty"` // Number of write operations
}
