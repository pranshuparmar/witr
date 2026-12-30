package model

import "time"

// LoginEvidence says what ties an SSH login to its connection.
type LoginEvidence string

const (
	// LoginSocket: sshd's own process holds the connection.
	LoginSocket LoginEvidence = "socket"
	// LoginConnection: the environment of what sshd started names the
	// connection, and the system has one between these two ends. Without root,
	// Linux hides which process holds it.
	LoginConnection LoginEvidence = "connection"
	// LoginLog: sshd's own log names it, for its process.
	LoginLog LoginEvidence = "log"
	// LoginEnvironment: only the environment names it.
	LoginEnvironment LoginEvidence = "environment"
)

// SSHLogin is the SSH login a process comes from, as this machine knows it.
type SSHLogin struct {
	PID  int // sshd's process for the connection
	User string
	// The client's end of the connection, as this machine sees it, and this
	// machine's.
	Address      string
	Port         int    `json:",omitempty"`
	LocalAddress string `json:",omitempty"`
	LocalPort    int    `json:",omitempty"`
	// ConnectedAt is when sshd's process for the connection started.
	ConnectedAt time.Time `json:",omitzero"`
	Evidence    LoginEvidence

	// How the user logged in, from sshd's own log, where witr can read it:
	// sshd's name for the method (publickey, password, ...), and the key.
	Method      string `json:",omitempty"`
	KeyType     string `json:",omitempty"`
	Fingerprint string `json:",omitempty"`
	// KeyComment is the comment of the key's line in the user's
	// authorized_keys: whatever the user wrote there.
	KeyComment string `json:",omitempty"`
	// For a certificate, the name its authority gave it, and the authority's
	// key.
	CertificateID string `json:",omitempty"`
	Authority     string `json:",omitempty"`
}
