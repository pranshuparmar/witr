package proc

import (
	"runtime"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// A port with a listener reports it, however many of its connections have
// closed; without one, a closed connection still holding the port.
func TestPickSocketState(t *testing.T) {
	s := func(states ...string) []model.SocketInfo {
		var out []model.SocketInfo
		for _, st := range states {
			out = append(out, model.SocketInfo{State: st})
		}
		return out
	}
	tests := []struct {
		states []model.SocketInfo
		want   string
	}{
		{s("TIME_WAIT", "ESTABLISHED", "LISTEN", "CLOSE_WAIT"), "LISTEN"},
		{s("ESTABLISHED", "TIME_WAIT", "CLOSE_WAIT"), "TIME_WAIT"},
		{s("ESTABLISHED", "FIN_WAIT_2"), "FIN_WAIT_2"},
		{s("SYN_SENT", "ESTABLISHED"), "SYN_SENT"},
	}
	for _, tt := range tests {
		if got := PickSocketState(tt.states); got == nil || got.State != tt.want {
			t.Errorf("PickSocketState(%v) = %+v, want %s", tt.states, got, tt.want)
		}
	}
	if got := PickSocketState(nil); got != nil {
		t.Errorf("PickSocketState(nil) = %+v, want nil", got)
	}
}

// What a state means, never a guess at how long it lasts or what to do
// about a connection the other end finished sending on.
func TestExplainSocketState(t *testing.T) {
	for state, want := range map[string]string{
		"LISTEN":      "Listening for connections",
		"ESTABLISHED": "Active connection",
		"CLOSE_WAIT":  "The other end has finished sending; this process still has its side open",
		"SYN_RECV":    "Connection request received and answered, waiting for its acknowledgment",
		"SYN_RCVD":    "Connection request received and answered, waiting for its acknowledgment",
		"WEIRD":       "Socket in WEIRD state",
	} {
		info := &model.SocketInfo{State: state, Workaround: "stale"}
		ExplainSocketState(info)
		if info.Explanation != want || info.Workaround != "" {
			t.Errorf("%s: %q / %q, want %q and no workaround", state, info.Explanation, info.Workaround, want)
		}
	}
	tw := &model.SocketInfo{State: "TIME_WAIT"}
	ExplainSocketState(tw)
	for _, text := range []string{tw.Explanation, tw.Workaround} {
		if strings.ContainsAny(text, "0123456789") {
			t.Errorf("TIME_WAIT text %q names a duration, which differs by system", text)
		}
	}
	if (tw.Workaround != "") == (runtime.GOOS == "windows") {
		t.Errorf("TIME_WAIT workaround %q on %s", tw.Workaround, runtime.GOOS)
	}
}
