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
	Errors  []SnapshotError
	// Notes say what the results may be missing, such as processes whose
	// owner couldn't be read. Their wording isn't part of the JSON contract.
	Notes []string
}

// SnapshotFilters records the filters a snapshot was taken with; only those
// given are set.
type SnapshotFilters struct {
	Names      []string  `json:",omitempty"`
	Exact      bool      `json:",omitempty"`
	PIDs       []int     `json:",omitempty"`
	Ports      []int     `json:",omitempty"`
	Files      []string  `json:",omitempty"`
	Containers []string  `json:",omitempty"`
	Users      []string  `json:",omitempty"`
	Sources    []string  `json:",omitempty"`
	Since      time.Time `json:",omitzero"`
	Listening  bool      `json:",omitempty"`
	Parents    []int     `json:",omitempty"`
	Warnings   bool      `json:",omitempty"`
}

// SnapshotError is a process a snapshot couldn't explain (PID and Command),
// or a filter that found nothing (Target).
type SnapshotError struct {
	PID     int     `json:",omitempty"`
	Command string  `json:",omitempty"`
	Target  *Target `json:",omitempty"`
	Error   string
	// Suggestions are the command lines that Target may have been meant as.
	Suggestions []Suggestion `json:",omitempty"`
}
