//go:build fixtures

package main

import (
	"slices"
	"testing"
)

// Names are matched first, command lines only when no process has the name,
// as witr and the playground do.
func TestMatchNames(t *testing.T) {
	w := world{Processes: []proc{
		{PID: 10, Command: "nginx", Cmdline: "nginx: master"},
		{PID: 11, Command: "tail", Cmdline: "tail -f /var/log/nginx/access.log"},
		{PID: 12, Command: "python3", Cmdline: "python3 /srv/app.py"},
	}}
	if got := matchNames(w, "nginx", false); !slices.Equal(got, []int{10}) {
		t.Errorf("nginx = %v, want [10] (name before command line)", got)
	}
	if got := matchNames(w, "app.py", false); !slices.Equal(got, []int{12}) {
		t.Errorf("app.py = %v, want [12] (command line when no name)", got)
	}
	if got := matchNames(w, "app.py", true); !slices.Equal(got, []int{12}) {
		t.Errorf("exact app.py = %v, want [12]", got)
	}
}
