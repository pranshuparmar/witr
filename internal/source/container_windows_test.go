//go:build windows

package source

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
	"golang.org/x/sys/windows"
)

// Any user can make the folder \proc on a drive: a file there as Linux has it
// says nothing about a process.
func TestContainerNotFromProcFolder(t *testing.T) {
	used, err := windows.GetLogicalDrives()
	if err != nil {
		t.Skip(err)
	}
	drive := ""
	for l := 'Z'; l > 'D' && drive == ""; l-- {
		if used&(1<<(l-'A')) == 0 {
			drive = string(l) + ":"
		}
	}
	if drive == "" {
		t.Skip("no free drive letter")
	}
	// A drive of the test's own, whose root it may write to.
	root := t.TempDir()
	name, _ := windows.UTF16PtrFromString(drive)
	folder, _ := windows.UTF16PtrFromString(root)
	if err := windows.DefineDosDevice(0, name, folder); err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() {
		if err := windows.DefineDosDevice(windows.DDD_REMOVE_DEFINITION, name, folder); err != nil {
			t.Errorf("%s stays: %v", drive, err)
		}
	})

	pid := os.Getpid()
	cgroup := filepath.Join(root, "proc", strconv.Itoa(pid), "cgroup")
	if err := os.MkdirAll(filepath.Dir(cgroup), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cgroup, fmt.Appendf(nil, "0::/docker/%064x\n", 1), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(drive + `\`)
	if _, err := os.Stat("/proc/" + strconv.Itoa(pid) + "/cgroup"); err != nil {
		t.Skip(err)
	}
	if src := detectContainer([]model.Process{{PID: pid, Command: "web.exe"}}); src != nil {
		t.Errorf("the process is said to be in a container: %+v", src)
	}
}
