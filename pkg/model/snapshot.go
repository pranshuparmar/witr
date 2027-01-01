package model

import "time"

// Snapshot is every matching process explained at one moment (`witr all`).
type Snapshot struct {
	CapturedAt time.Time
	Hostname   string
	Version    string
	BootedAt   time.Time
	// Total counts the processes running at CapturedAt that witr explains,
	// before any filter.
	Total   int
	Filters *SnapshotFilters
	Results []Result
	// HiddenPorts are the ports whose process witr can't see, when the
	// snapshot is of everything that listens.
	HiddenPorts []ListeningPort
	Errors      []SnapshotError
	// Notes say what the results may be missing, such as processes whose
	// owner couldn't be read. Their wording isn't part of the JSON contract.
	Notes []string
}

// ListeningPort is a port something listens on, whatever the number of sockets:
// a program often has one for IPv4 and one for IPv6.
type ListeningPort struct {
	Port       int
	Protocol   string   // TCP or UDP
	Addresses  []string // the local addresses it is open on; 0.0.0.0 and :: are all addresses
	OwnNetwork bool     `json:",omitempty"` // it's in a network apart from this machine's, such as a container's
	User       string   `json:",omitempty"` // the user who has it open, when the process can't be seen
}

// SnapshotFilters records the filters a snapshot was taken with; only those
// given are set.
type SnapshotFilters struct {
	Names      []string  `json:",omitempty"`
	Exact      bool      `json:",omitempty"` // --exact: names match only what is called exactly that
	PIDs       []int     `json:",omitempty"` // --pid
	Ports      []int     `json:",omitempty"` // --port
	Files      []string  `json:",omitempty"` // --file
	Containers []string  `json:",omitempty"` // --container
	Users      []string  `json:",omitempty"` // --user
	Sources    []string  `json:",omitempty"` // --source: types of source
	Since      time.Time `json:",omitzero"`  // --since, as the moment it meant
	Listening  bool      `json:",omitempty"` // --listening
	Parents    []int     `json:",omitempty"` // --parent: the processes whose descendants were asked for
	Warnings   bool      `json:",omitempty"` // --warnings: only processes that have some
}

// SnapshotError is a process a snapshot couldn't explain (PID and Command),
// or a filter that found nothing (Target).
type SnapshotError struct {
	PID     int     `json:",omitempty"`
	Command string  `json:",omitempty"`
	Target  *Target `json:",omitempty"` // the filter that found nothing, or couldn't be used
	Error   string  // what went wrong, in words
	// Suggestions are the command lines that Target may have been meant as.
	Suggestions []Suggestion `json:",omitempty"`
}
