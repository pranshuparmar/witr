package app

import (
	"slices"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// --port completes each listening port once, with what holds it; a list keeps
// what was typed before its last comma.
func TestPortCompletions(t *testing.T) {
	ports := []model.OpenPort{
		{PID: 20, Port: 8080, Protocol: "TCP", State: "LISTEN"},
		{PID: 20, Port: 8080, Protocol: "TCP", State: "LISTEN"},
		{PID: 21, Port: 8080, Protocol: "TCP", State: "LISTEN"},
		{PID: 30, Port: 53, Protocol: "UDP", State: "OPEN"},
		{Port: 22, Protocol: "TCP", State: "LISTEN"},
		{PID: 40, Port: 51000, Protocol: "TCP", State: "ESTABLISHED", RemotePort: 443},
		{PID: 50, Port: 8443, Protocol: "UDP", State: "OPEN", RemotePort: 443},
	}
	if got, want := portCompletions(ports, "", ""), []string{"22\towner not visible", "53\tpid 30", "8080\tpid 20, 21"}; !slices.Equal(got, want) {
		t.Errorf("all: %q, want %q", got, want)
	}
	if got, want := portCompletions(ports, "53,", "80"), []string{"53,8080\tpid 20, 21"}; !slices.Equal(got, want) {
		t.Errorf("after a comma: %q, want %q", got, want)
	}
}

func TestSplitListValue(t *testing.T) {
	for in, want := range map[string][2]string{"": {"", ""}, "12": {"", "12"}, "1,2": {"1,", "2"}, "1,": {"1,", ""}} {
		if done, typing := splitListValue(in); done != want[0] || typing != want[1] {
			t.Errorf("splitListValue(%q) = %q, %q; want %q", in, done, typing, want)
		}
	}
}
