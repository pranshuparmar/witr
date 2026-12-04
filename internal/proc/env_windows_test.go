//go:build windows

package proc

import (
	"os"
	"reflect"
	"strings"
	"testing"
	"unicode/utf16"

	"golang.org/x/sys/windows"
)

func TestParseEnvBlock(t *testing.T) {
	var block []uint16
	for _, e := range []string{"A=1", `PATH=C:\Windows`} {
		block = append(block, utf16.Encode([]rune(e))...)
		block = append(block, 0)
	}
	block = append(block, 0) // terminating empty entry

	if envBlockEnd(block) < 0 {
		t.Error("envBlockEnd should find the terminator")
	}
	got := parseEnvBlock(block)
	want := []string{"A=1", `PATH=C:\Windows`}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseEnvBlock = %v, want %v", got, want)
	}
}

// TestReadProcessEnvSelf confirms the PEB environment read returns this
// process's environment (PATH is always set).
func TestReadProcessEnvSelf(t *testing.T) {
	p, err := ReadProcess(os.Getpid())
	if err != nil {
		t.Fatalf("ReadProcess(self): %v", err)
	}
	if len(p.Env) == 0 {
		t.Fatal("expected a non-empty environment for self")
	}
	for _, e := range p.Env {
		if strings.HasPrefix(strings.ToUpper(e), "PATH=") {
			return
		}
	}
	t.Errorf("PATH not found among %d env entries", len(p.Env))
}

// A minimal process (System, Registry, Memory Compression) has no environment,
// which is not an unreadable one; a protected or isolated (LsaIso) process's
// is kept even from administrators, and says so. Which of them a test can open
// depends on its rights: as administrator all of them, as any user some
// protected ones.
func TestEnvOfMinimalAndProtectedProcesses(t *testing.T) {
	if withoutPEB(windows.CurrentProcess()) || memoryProtected(windows.CurrentProcess()) {
		t.Fatal("the test's own process has a PEB and isn't protected")
	}
	procs, err := ListAll()
	if err != nil {
		t.Fatal(err)
	}
	var minimal, protected int
	for _, p := range procs {
		h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(p.PID))
		if err != nil {
			continue
		}
		noPEB, prot := withoutPEB(h), memoryProtected(h)
		_ = windows.CloseHandle(h)
		if !noPEB && !prot {
			continue
		}
		got, err := ReadProcess(p.PID)
		if err != nil {
			continue // exited
		}
		switch {
		case noPEB:
			minimal++
			if got.EnvUnreadable || got.EnvHidden != "" || len(got.Env) != 0 {
				t.Errorf("%s (%d) has no PEB: EnvUnreadable %v, EnvHidden %q, %d variables; want an empty, read environment",
					p.Command, p.PID, got.EnvUnreadable, got.EnvHidden, len(got.Env))
			}
		default:
			protected++
			if got.EnvUnreadable || got.EnvHidden != envProtectedReason {
				t.Errorf("%s (%d) is protected: EnvUnreadable %v, EnvHidden %q; want the protected reason",
					p.Command, p.PID, got.EnvUnreadable, got.EnvHidden)
			}
		}
	}
	if minimal+protected == 0 {
		t.Skip("no minimal or protected process this user can open")
	}
	t.Logf("%d minimal and %d protected processes checked", minimal, protected)
}
