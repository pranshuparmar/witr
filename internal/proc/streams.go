package proc

// StreamKind is what one of a process's standard streams writes to.
type StreamKind int

const (
	StreamUnknown  StreamKind = iota // its descriptor can't be read
	StreamFile                       // a regular file open for writing
	StreamJournal                    // systemd's journal (JOURNAL_STREAM)
	StreamPipe                       // a pipe, to whatever reads it
	StreamTerminal                   // a pseudo-terminal, as docker run -t gives (known on Linux only)
	StreamOther                      // another terminal, a socket, /dev/null
)

// Stream is where a process's stdout or stderr goes.
type Stream struct {
	Kind StreamKind
	// Path is a file's path, as the process names it; "" for a deleted file
	// whose name FreeBSD's kernel no longer has.
	Path string
	// Via is where the file can be read from here when Path doesn't name it
	// here: deleted (a rotated log), or in another mount namespace (a
	// service's private /tmp, a container). It's /proc/<pid>/fd/<n>.
	Via     string
	Deleted bool
	// ID is the open file's device and inode, or on macOS and FreeBSD a
	// pipe's address: stdout and stderr share one when they write to the same
	// file or pipe.
	ID string
}

// Streams is where a process's stdout and stderr go.
type Streams struct{ Stdout, Stderr Stream }

// ReadStreams tells where pid's stdout and stderr go. env is its environment,
// where systemd names the journal stream it connected them to. A variable for
// tests.
var ReadStreams = readStreams
