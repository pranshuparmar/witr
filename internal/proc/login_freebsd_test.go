package proc

import (
	"os"
	"os/user"
	"testing"

	"golang.org/x/sys/unix"
)

func TestLoginFromRecord(t *testing.T) {
	defer func(f func(string) bool) { userExists = f }(userExists)
	userExists = func(name string) bool { return name == "exactly-17-chars-" }
	for _, tt := range []struct{ name, owner, want string }{
		{"alice", "root", "alice"},
		{"", "root", ""},
		{"exactly-17-chars-", "root", "exactly-17-chars-"},
		{"longer-than-17-ch", "longer-than-17-characters", "longer-than-17-characters"},
		{"longer-than-17-ch", "root", "longer-than-17-ch…"},
	} {
		record := make([]byte, kiProcSize)
		copy(record[kiLoginOff:kiLoginOff+kiLoginLen], tt.name)
		if got := loginFromRecord(record, tt.owner); got != tt.want {
			t.Errorf("login %q, owner %q: %q, want %q", tt.name, tt.owner, got, tt.want)
		}
	}
	if got := loginFromRecord(nil, "root"); got != "" {
		t.Errorf("no record: %q", got)
	}
}

// The kernel's record has the name getlogin(2) gives this process.
func TestLoginUserOwn(t *testing.T) {
	name := loginUser(os.Getpid(), "")
	if name == "" {
		t.Skip("not started from a login")
	}
	if _, err := user.Lookup(name); err != nil {
		t.Errorf("loginUser = %q: %v", name, err)
	}
	if buf, err := unix.SysctlRaw("kern.proc.pid", os.Getpid()); err != nil || len(buf) != kiProcSize {
		t.Errorf("kern.proc.pid: %d bytes, %v", len(buf), err)
	}
}
