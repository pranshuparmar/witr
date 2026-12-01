//go:build freebsd

package proc

import (
	"os"
	"slices"
	"testing"
)

// The kernel's environment keeps values whole: spaces, and arguments that
// merely look like variables, don't split or add entries.
func TestParseProcEnv(t *testing.T) {
	buf := []byte("PATH=/usr/bin:/bin\x00WITRE2E_SP=hello world FAKEVAR=injected\x00EMPTY=\x00\x00")
	want := []string{"PATH=/usr/bin:/bin", "WITRE2E_SP=hello world FAKEVAR=injected", "EMPTY="}
	if got := parseProcEnv(buf); !slices.Equal(got, want) {
		t.Errorf("parseProcEnv = %q, want %q", got, want)
	}
}

func TestGetEnvironmentSelf(t *testing.T) {
	env, err := getEnvironment(os.Getpid())
	if err != nil || !slices.ContainsFunc(env, func(s string) bool { return len(s) > 5 && s[:5] == "PATH=" }) {
		t.Errorf("own environment: %d variables, %v", len(env), err)
	}
}
