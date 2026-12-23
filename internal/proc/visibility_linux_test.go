//go:build linux

package proc

import "testing"

func TestProcHidden(t *testing.T) {
	line := func(opts string) string {
		return "22 1 0:21 / /proc rw,nosuid,nodev,noexec,relatime shared:12 - proc proc " + opts + "\n"
	}
	other := "26 1 0:5 / /dev rw - devtmpfs udev rw,size=10k\n"
	for _, tc := range []struct {
		mountinfo string
		groups    []int
		want      bool
	}{
		{other + line("rw"), nil, false},
		{line("rw,hidepid=2"), nil, true},
		{line("rw,hidepid=invisible"), nil, true},
		{line("rw,hidepid=noaccess"), nil, true},
		{line("rw,hidepid=ptraceable"), nil, true},
		{line("rw,hidepid=0"), nil, false},
		{line("rw,hidepid=off"), nil, false},
		{line("rw,hidepid=2,gid=27"), []int{1000, 27}, false}, // exempt group
		{line("rw,hidepid=2,gid=27"), []int{1000}, true},
		{line("rw,hidepid=2"), []int{1000, 0}, false}, // without gid=, group 0
		{line("rw,hidepid=2,gid=27"), []int{1000, 0}, true},
		{line("rw,hidepid=2"), []int{1000}, true},
		{line("rw,hidepid=ptraceable"), []int{0}, true},
		{line("rw,gid=27,hidepid=ptraceable"), []int{27}, true}, // which exempts no group
		// A container's /proc elsewhere doesn't count.
		{"30 1 0:40 / /var/lib/x/proc rw - proc proc rw,hidepid=2\n" + line("rw"), nil, false},
		// A proc mounted over /proc is the one in view.
		{line("rw") + line("rw,hidepid=2"), nil, true},
		{line("rw,hidepid=2") + line("rw"), nil, false},
	} {
		if got := procHidden(tc.mountinfo, tc.groups); got != tc.want {
			t.Errorf("procHidden(%q, %v) = %v, want %v", tc.mountinfo, tc.groups, got, tc.want)
		}
	}
}
