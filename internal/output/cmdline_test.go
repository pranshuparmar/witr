package output

import (
	"strings"
	"testing"
)

// A command line longer than the text views show is cut at a character
// boundary, saying how much is left out.
func TestCommandLine(t *testing.T) {
	short := "java -jar app.jar"
	if got := CommandLine(short); got != short {
		t.Errorf("short: %q", got)
	}
	exact := strings.Repeat("a", maxCommandLine)
	if got := CommandLine(exact); got != exact {
		t.Error("a line of exactly the limit should be kept whole")
	}
	long := strings.Repeat("日", maxCommandLine) + strings.Repeat("x", 2345)
	want := strings.Repeat("日", maxCommandLine) + " … (2345 more characters)"
	if got := CommandLine(long); got != want {
		t.Errorf("long: got %d bytes ending %q", len(got), got[len(got)-40:])
	}
}
