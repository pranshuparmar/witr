package proc

import (
	"os"
	"strings"
	"testing"
)

func TestLoginUserOwn(t *testing.T) {
	data, err := os.ReadFile("/proc/self/loginuid")
	if err != nil {
		t.Skip("this kernel keeps no login uid")
	}
	want := ""
	if uid, err := ParseUID(strings.TrimSpace(string(data))); err == nil && uid != 1<<32-1 {
		want = UserName(uid)
	}
	if got := loginUser(os.Getpid(), ""); got != want {
		t.Errorf("loginUser = %q, want %q (loginuid %s)", got, want, data)
	}
	if got := loginUser(1<<30, ""); got != "" {
		t.Errorf("loginUser of no process = %q", got)
	}
}
