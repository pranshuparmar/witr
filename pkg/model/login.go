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
	PID  int    // the PID of sshd's process for the connection
	User string // the user who logged in

	Address      string // the client's address, as this machine sees it
	Port         int    `json:",omitempty"` // the client's port
	LocalAddress string `json:",omitempty"` // this machine's end of the connection
	LocalPort    int    `json:",omitempty"` // the port that the client connected to
	// ConnectedAt is when sshd's process for the connection started.
	ConnectedAt time.Time `json:",omitzero"`
	// Evidence is what ties the login to the connection: "socket" (sshd's
	// process holds it), "connection" (the environment names it, and the
	// system has it), "log" (sshd's log names it) or "environment" (nothing
	// else says so).
	Evidence LoginEvidence

	// Method is how the user logged in, in sshd's words (publickey, password,
	// ...). This and what follows come from sshd's own log, where witr can
	// read it.
	Method      string `json:",omitempty"`
	KeyType     string `json:",omitempty"` // the kind of key, such as ED25519
	Fingerprint string `json:",omitempty"` // the key's fingerprint, such as SHA256:...
	// KeyComment is the comment of the key's line in the user's
	// authorized_keys: whatever the user wrote there.
	KeyComment    string `json:",omitempty"`
	CertificateID string `json:",omitempty"` // for a certificate, the name that its authority gave it
	Authority     string `json:",omitempty"` // for a certificate, the authority's key
}
