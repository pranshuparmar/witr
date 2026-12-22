package target

import (
	"testing"
)

// On Unix the command line is argv joined with spaces. An apostrophe in an
// earlier argument is just another character and must not hide later tokens.
func TestMatchesExactTokenUnixApostrophe(t *testing.T) {
	cmdline := `sh -c 'echo it works' /usr/bin/python3`
	if !MatchesExactToken(cmdline, "python3") {
		t.Errorf("MatchesExactToken(%q, %q) = false, want true", cmdline, "python3")
	}
	if MatchesExactToken(cmdline, "works") {
		t.Errorf("MatchesExactToken(%q, %q) = true, want false (quoted prose is not a token)", cmdline, "works")
	}
}
