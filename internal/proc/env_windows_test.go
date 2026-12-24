//go:build windows

package proc

import (
	"errors"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode/utf16"
	"unsafe"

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

// A block that ends close to the end of its memory region is read whole: a
// 4 KiB read from its start would run past the region and fail.
func TestReadEnvironmentBlockAtRegionEnd(t *testing.T) {
	const page = 4096
	base, err := windows.VirtualAlloc(0, page, windows.MEM_COMMIT|windows.MEM_RESERVE, windows.PAGE_READWRITE)
	if err != nil {
		t.Skip(err)
	}
	defer func() { _ = windows.VirtualFree(base, 0, windows.MEM_RELEASE) }()
	var block []uint16
	for _, e := range []string{"A=1", "WITR=region end"} {
		block = append(block, utf16.Encode([]rune(e))...)
		block = append(block, 0)
	}
	block = append(block, 0)
	at := base + page - uintptr(len(block)*2)
	if err := windows.WriteProcessMemory(windows.CurrentProcess(), at, (*byte)(unsafe.Pointer(&block[0])), uintptr(len(block)*2), nil); err != nil {
		t.Fatal(err)
	}

	env, ok := readEnvironmentBlock(syscall.Handle(windows.CurrentProcess()), at)
	if want := []string{"A=1", "WITR=region end"}; !ok || !reflect.DeepEqual(env, want) {
		t.Errorf("readEnvironmentBlock = %v, %v; want %v", env, ok, want)
	}
}

// A 32-bit program keeps its working folder and environment in its own PEB:
// what it changed after starting shows, not what it started with.
func TestWoW64ProcessCwdAndEnv(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("witr runs as a 32-bit program")
	}
	cmd32 := os.ExpandEnv(`${SystemRoot}\SysWOW64\cmd.exe`)
	temp := os.ExpandEnv(`${SystemRoot}\Temp`)
	if _, err := os.Stat(cmd32); err != nil {
		t.Skip("no 32-bit cmd.exe here")
	}
	c := exec.Command(cmd32)
	c.SysProcAttr = &syscall.SysProcAttr{CmdLine: `cmd.exe /d /c cd /d ` + temp + `&& set WITR_WOW64_PROBE=yes&& set /p x=`}
	c.Dir = os.Getenv("SystemDrive") + `\`
	stdin, err := c.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Start(); err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { _ = c.Process.Kill(); _ = stdin.Close(); _ = c.Wait() })

	var info Win32ProcessInfo
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if info, err = GetProcessDetailedInfo(c.Process.Pid); err == nil && slices.Contains(info.Env, "WITR_WOW64_PROBE=yes") {
			break
		}
	}
	if !slices.Contains(info.Env, "WITR_WOW64_PROBE=yes") {
		t.Errorf("environment of the 32-bit cmd lacks the variable it set: %d entries", len(info.Env))
	}
	if !strings.EqualFold(strings.TrimRight(info.Cwd, `\`), temp) {
		t.Errorf("working folder = %q, want %s, where the 32-bit cmd went", info.Cwd, temp)
	}
}

// A program that has just started is read until its environment holds still:
// for a moment it can be missing, empty, cut short or unreadable.
func TestSettledInfo(t *testing.T) {
	failed := errors.New("failed to read ProcessParameters struct")
	type read struct {
		env []string
		err error
	}
	full, part := []string{"A=1", "B=2", "C=3"}, []string{"A=1"}
	for name, tt := range map[string]struct {
		reads   []read // the last one repeats
		want    []string
		wantErr error
		count   int
	}{
		"still from the start": {[]read{{env: full}}, full, nil, 2},
		"empty, then whole":    {[]read{{}, {env: full}}, full, nil, 3},
		"cut short":            {[]read{{env: part}, {env: full}}, full, nil, 3},
		"unreadable":           {[]read{{err: failed}, {}, {env: part}, {env: full}}, full, nil, 5},
		"lost for one read":    {[]read{{env: full}, {err: failed}, {}, {env: full}}, full, nil, 4},
		"exits after a read":   {[]read{{env: full}, {err: failed}}, full, nil, 1 + startReads},
		"no variables at all":  {[]read{{}}, nil, nil, 1 + startReads},
		"never readable":       {[]read{{err: failed}}, nil, failed, 1 + startReads},
	} {
		count := 0
		next := func() (Win32ProcessInfo, error) {
			r := tt.reads[min(count, len(tt.reads)-1)]
			count++
			return Win32ProcessInfo{Env: r.env, EnvRead: r.err == nil}, r.err
		}
		info, err := next()
		info, err = settledInfo(info, err, next)
		if !slices.Equal(info.Env, tt.want) || !errors.Is(err, tt.wantErr) || count != tt.count {
			t.Errorf("%s: %q, %v after %d reads; want %q, %v after %d", name, info.Env, err, count, tt.want, tt.wantErr, tt.count)
		}
	}
}
