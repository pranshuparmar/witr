package model

type TargetType string

const (
	TargetName      TargetType = "name"
	TargetPID       TargetType = "pid"
	TargetPort      TargetType = "port"
	TargetFile      TargetType = "file"
	TargetContainer TargetType = "container"
)

// Target is what witr was asked about.
type Target struct {
	Type  TargetType // what it was looked up as
	Value string     // the name, PID, port, path or container that was looked up; in witr all, mostly the process's own PID
}
