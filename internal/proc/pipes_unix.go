//go:build linux || darwin || freebsd

package proc

// PipeEnd is a descriptor open on one end of a pipe.
type PipeEnd struct {
	FD int
	// ID is the same for both ends.
	ID    string
	Write bool // the end that is written to
}

// PipeEnds are the pipes pid has open. The error says that its descriptors
// can't be read. A variable for tests.
var PipeEnds = pipeEnds
