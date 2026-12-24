//go:build linux

package proc

import (
	"os"
	"slices"
	"strconv"
	"strings"
)

// OthersHiddenSetting names what hides other users' processes from witr:
// "hidepid" when /proc is mounted with hidepid (1 or noaccess, 2 or
// invisible, 4 or ptraceable) and witr is neither root nor in the mount's
// exempt group (gid=, else group 0). "" otherwise.
func OthersHiddenSetting() string {
	if os.Geteuid() == 0 {
		return ""
	}
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return ""
	}
	groups, _ := os.Getgroups()
	if procHidden(string(data), append(groups, os.Getegid())) {
		return "hidepid"
	}
	return ""
}

// procHidden reports whether mountinfo's /proc mount hides other users'
// processes from a member of groups. The last /proc mount is the one in
// view: a proc mounted over another (mount -t proc -o hidepid=2, systemd's
// ProtectProc=) comes after it.
func procHidden(mountinfo string, groups []int) bool {
	hides := false
	for line := range strings.Lines(mountinfo) {
		fields := strings.Fields(line)
		sep := slices.Index(fields, "-")
		if len(fields) < 5 || fields[4] != "/proc" || sep < 0 || len(fields) < sep+4 || fields[sep+1] != "proc" {
			continue
		}
		// Without gid= the exempt group is 0, which mountinfo doesn't show.
		hidden, exempt, ptrace := false, 0, false
		for _, opt := range strings.Split(fields[sep+3], ",") {
			key, val, _ := strings.Cut(opt, "=")
			switch key {
			case "hidepid":
				hidden = val != "0" && val != "off"
				ptrace = val == "4" || val == "ptraceable" // the kernel ignores gid= then
			case "gid":
				if g, err := strconv.Atoi(val); err == nil {
					exempt = g
				}
			}
		}
		hides = hidden && (ptrace || !slices.Contains(groups, exempt))
	}
	return hides
}
