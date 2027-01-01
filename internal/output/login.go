package output

import (
	"fmt"

	"github.com/pranshuparmar/witr/pkg/model"
)

// loginText says who logged in, from where, and how where sshd's log tells.
func loginText(l *model.SSHLogin) string {
	s := "from " + l.Address
	if l.User != "" {
		s = l.User + " " + s
	}
	if l.Port != 0 {
		s += fmt.Sprintf(" port %d", l.Port)
	}
	switch {
	case l.CertificateID != "" || l.Authority != "":
		s += fmt.Sprintf(", with certificate %q, signed by %s", l.CertificateID, l.Authority)
	case l.Method == "publickey" && l.Fingerprint != "":
		s += fmt.Sprintf(", with key %s %s", l.KeyType, l.Fingerprint)
		if l.KeyComment != "" {
			s += " (" + l.KeyComment + ")"
		}
	case l.Method == "password":
		s += ", with a password"
	case l.Method != "":
		s += ", by " + l.Method
	}
	if l.Evidence == model.LoginEnvironment {
		s += " (only its environment says so)"
	}
	return s
}

// printLogin prints the SSH login a process comes from, when there is one.
func printLogin(p Printer, l *model.SSHLogin, colorEnabled bool) {
	if l == nil {
		return
	}
	line := SanitizeTerminalLine(loginText(l))
	if colorEnabled {
		p.Printf("%sLogin%s       : %s\n", ColorCyan, ColorReset, line)
	} else {
		p.Printf("Login       : %s\n", line)
	}
}
