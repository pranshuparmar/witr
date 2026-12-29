package proc

import (
	"slices"
	"testing"
	"time"
)

func TestParseContainerEvents(t *testing.T) {
	// Docker's, then Podman's, as Docker 28 and Podman 4.9 write them.
	es := parseContainerEvents([]byte(`{"status":"kill","id":"d21c","from":"alpine","Type":"container","Action":"kill","Actor":{"ID":"d21c","Attributes":{"image":"alpine","name":"web","signal":"15"}},"scope":"local","time":1798135574,"timeNano":1798135574795924000}
{"Type":"container","Action":"die","Actor":{"Attributes":{"exitCode":"137","name":"web"}},"time":1798135575,"timeNano":1798135575000000000}
not json
{"ContainerExitCode":3,"ID":"ab12","Image":"alpine","Name":"job","Status":"died","Time":"2026-12-24T18:06:15.251000000Z","Type":"container","Attributes":null}
{"ID":"ab12","Name":"job","Status":"stop","Time":"2026-12-24T18:06:16Z","Type":"container"}
{}
`))
	if len(es) != 4 {
		t.Fatalf("%d events, want 4: %+v", len(es), es)
	}
	if e := es[0]; e.Action != "kill" || e.Signal != "15" || e.At.UnixNano() != 1798135574795924000 || e.ExitCode != nil {
		t.Errorf("docker's kill: %+v", e)
	}
	if e := es[1]; e.Action != "die" || e.ExitCode == nil || *e.ExitCode != 137 {
		t.Errorf("docker's die: %+v", e)
	}
	if e := es[2]; e.Action != "die" || e.ExitCode == nil || *e.ExitCode != 3 || !e.At.Equal(time.Date(2026, 12, 24, 18, 6, 15, 251e6, time.UTC)) {
		t.Errorf("podman's die: %+v", e)
	}
	if e := es[3]; e.Action != "stop" {
		t.Errorf("podman's stop: %+v", e)
	}
}

func TestEndedContainerInspect(t *testing.T) {
	if binOf("docker") != "docker" || binOf("lxc") != "" {
		t.Errorf("binOf: %q, %q", binOf("docker"), binOf("lxc"))
	}
}

func TestLinesBetween(t *testing.T) {
	at := func(s string) time.Time { v, _ := time.Parse(time.RFC3339Nano, s); return v }
	lines := []string{
		"2026-12-24T18:25:36.000000001Z an earlier run",
		"2026-12-24T18:25:40.067353000Z cannot reach db",
		"2026-12-24T18:25:41+00:00  indented",
		"no time",
		"2026-12-24T18:25:44.136653000Z this run",
		"",
	}
	got := linesBetween(lines, at("2026-12-24T18:25:39Z"), at("2026-12-24T18:25:44.136445349Z"))
	if want := []string{"cannot reach db", " indented"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
