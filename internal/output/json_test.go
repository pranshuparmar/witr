package output

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

func jsonFixture() model.Result {
	target := model.Process{
		PID:     1234,
		Command: "nginx",
		Cmdline: "/usr/sbin/nginx -g daemon off;",
		Env:     []string{"FOO=bar", "PATH=/usr/bin"},
	}
	return model.Result{
		Target:   model.Target{Type: model.TargetName, Value: "nginx"},
		Process:  target,
		Ancestry: []model.Process{{PID: 1, Command: "systemd"}, target},
		Children: []model.Process{{PID: 5678, Command: "worker"}},
		Source:   model.Source{Type: model.SourceSystemd, Name: "nginx.service"},
		Warnings: []string{"Process is listening on all interfaces"},
	}
}

// TestToJSONIsValidAndIncludesKeyFields verifies the full result serializes
// cleanly and includes the top-level fields downstream consumers depend on.
func TestToJSONIsValidAndIncludesKeyFields(t *testing.T) {
	t.Parallel()

	s, err := ToJSON(jsonFixture())
	if err != nil {
		t.Fatalf("ToJSON returned error: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal([]byte(s), &decoded); err != nil {
		t.Fatalf("ToJSON output is not valid JSON: %v\n%s", err, s)
	}

	for _, key := range []string{"Target", "Process", "Ancestry", "Source", "Warnings"} {
		if _, ok := decoded[key]; !ok {
			t.Errorf("ToJSON output missing top-level field %q", key)
		}
	}
}

// TestToJSONOmitsEnv keeps environment variables, which often hold secrets,
// out of the full report: only --env --json prints them.
func TestToJSONOmitsEnv(t *testing.T) {
	t.Parallel()

	s, err := ToJSON(jsonFixture())
	if err != nil {
		t.Fatalf("ToJSON returned error: %v", err)
	}
	if strings.Contains(s, `"Env"`) || strings.Contains(s, "FOO=bar") {
		t.Errorf("ToJSON should not include environment variables; got:\n%s", s)
	}
}

func TestToShortJSON(t *testing.T) {
	t.Parallel()

	s, err := ToShortJSON(jsonFixture())
	if err != nil {
		t.Fatalf("ToShortJSON: %v", err)
	}

	var got []struct {
		PID     int
		Command string
	}
	if err := json.Unmarshal([]byte(s), &got); err != nil {
		t.Fatalf("ToShortJSON not parseable as []shortProcess: %v\n%s", err, s)
	}
	if len(got) != 2 {
		t.Fatalf("ToShortJSON length = %d, want 2", len(got))
	}
	if got[0].Command != "systemd" || got[1].Command != "nginx" {
		t.Errorf("ToShortJSON unexpected ancestry: %+v", got)
	}
}

func TestToTreeJSONIncludesChildren(t *testing.T) {
	t.Parallel()

	s, err := ToTreeJSON(jsonFixture())
	if err != nil {
		t.Fatalf("ToTreeJSON: %v", err)
	}

	var got struct {
		Ancestry []struct{ PID int }
		Children []struct {
			PID     int
			Command string
		}
	}
	if err := json.Unmarshal([]byte(s), &got); err != nil {
		t.Fatalf("ToTreeJSON not parseable: %v\n%s", err, s)
	}
	if len(got.Children) != 1 || got.Children[0].PID != 5678 || got.Children[0].Command != "worker" {
		t.Errorf("ToTreeJSON children = %+v, want one worker pid 5678", got.Children)
	}
}

// TestToTreeJSONOmitsEmptyChildren pins the `omitempty` contract — callers
// scripting against the JSON shouldn't need to special-case "Children":[].
func TestToTreeJSONOmitsEmptyChildren(t *testing.T) {
	t.Parallel()

	fx := jsonFixture()
	fx.Children = nil

	s, err := ToTreeJSON(fx)
	if err != nil {
		t.Fatalf("ToTreeJSON: %v", err)
	}
	if strings.Contains(s, `"Children"`) {
		t.Errorf("ToTreeJSON should omit Children when empty; got:\n%s", s)
	}
}

func TestToWarningsJSON(t *testing.T) {
	t.Parallel()

	s, err := ToWarningsJSON(jsonFixture())
	if err != nil {
		t.Fatalf("ToWarningsJSON: %v", err)
	}

	var got struct {
		PID      int
		Process  string
		Command  string
		Warnings []string
	}
	if err := json.Unmarshal([]byte(s), &got); err != nil {
		t.Fatalf("ToWarningsJSON not parseable: %v\n%s", err, s)
	}
	if got.PID != 1234 || got.Process != "nginx" {
		t.Errorf("ToWarningsJSON identity wrong: %+v", got)
	}
	if len(got.Warnings) != 1 || !strings.Contains(got.Warnings[0], "all interfaces") {
		t.Errorf("ToWarningsJSON warnings = %v", got.Warnings)
	}
}

// TestToWarningsJSONNilWarningsBecomesEmptyArray ensures downstream
// consumers always see [] and never null — important for jq scripts that do
// `.Warnings | length`.
func TestToWarningsJSONNilWarningsBecomesEmptyArray(t *testing.T) {
	t.Parallel()

	fx := jsonFixture()
	fx.Warnings = nil

	s, err := ToWarningsJSON(fx)
	if err != nil {
		t.Fatalf("ToWarningsJSON: %v", err)
	}
	if !strings.Contains(s, `"Warnings": []`) {
		t.Errorf("ToWarningsJSON should emit Warnings:[] when nil; got:\n%s", s)
	}
}

func TestToEnvJSON(t *testing.T) {
	t.Parallel()

	s, err := ToEnvJSON(jsonFixture())
	if err != nil {
		t.Fatalf("ToEnvJSON: %v", err)
	}

	var got struct {
		PID     int
		Process string
		Command string
		Env     []string
	}
	if err := json.Unmarshal([]byte(s), &got); err != nil {
		t.Fatalf("ToEnvJSON not parseable: %v\n%s", err, s)
	}
	if got.PID != 1234 {
		t.Errorf("ToEnvJSON PID = %d, want 1234", got.PID)
	}
	if len(got.Env) != 2 || got.Env[0] != "FOO=bar" {
		t.Errorf("ToEnvJSON env = %v", got.Env)
	}
}

// Each view of the main command names the target it answers (on --short,
// the process itself), so one entry of several targets' list stands on its
// own. witr all's entries don't: their PID says which process each is.
func TestViewJSONNamesTarget(t *testing.T) {
	t.Parallel()
	r := jsonFixture()
	want := `"Target": {
    "Type": "name",
    "Value": "nginx"
  }`
	for name, render := range map[string]func(model.Result) (string, error){
		"tree": ToTreeJSON, "warnings": ToWarningsJSON, "env": ToEnvJSON,
	} {
		s, err := render(r)
		if err != nil || !strings.HasPrefix(s, "{\n  "+want) {
			t.Errorf("%s: Target should come first:\n%s", name, s)
		}
	}

	s, err := ToShortJSON(r)
	var short []struct {
		PID    int
		Target *model.Target
	}
	if err != nil || json.Unmarshal([]byte(s), &short) != nil || len(short) != 2 {
		t.Fatalf("short: %v\n%s", err, s)
	}
	if short[0].Target != nil || short[1].Target == nil || *short[1].Target != r.Target {
		t.Errorf("short: only the process itself should name the target: %+v", short)
	}

	for _, view := range []AllView{AllShort, AllTree, AllWarnings, AllEnv} {
		js, err := AllToJSON(model.Snapshot{Results: []model.Result{r}}, view)
		if err != nil || strings.Contains(js, `"Target"`) {
			t.Errorf("witr all view %v shouldn't carry Target (%v):\n%s", view, err, js)
		}
	}
}

// A start time witr couldn't read is left out, as a container's is, rather
// than printed as 0001-01-01T00:00:00Z; a known one stays.
func TestToJSONLeavesOutUnknownStartTimes(t *testing.T) {
	r := jsonFixture()
	started := time.Date(2026, 12, 5, 6, 0, 0, 0, time.UTC)
	r.Ancestry[0].StartedAt = started
	out, err := ToJSON(r)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Process  map[string]any
		Ancestry []map[string]any
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if v, ok := got.Process["StartedAt"]; ok {
		t.Errorf("Process.StartedAt = %v for an unknown start time, want it left out", v)
	}
	if v, ok := got.Ancestry[1]["StartedAt"]; ok {
		t.Errorf("Ancestry[1].StartedAt = %v for an unknown start time, want it left out", v)
	}
	if v := got.Ancestry[0]["StartedAt"]; v != started.Format(time.RFC3339) {
		t.Errorf("Ancestry[0].StartedAt = %v, want %s", v, started.Format(time.RFC3339))
	}
	if strings.Contains(out, "0001-01-01") {
		t.Errorf("the zero time is printed:\n%s", out)
	}
}

// What wasn't read is left out, never 0: a report without --verbose has no
// memory breakdown, and only Linux gives some of its fields. A 0 that was
// read is printed.
func TestJSONLeavesOutUnreadMemory(t *testing.T) {
	t.Parallel()

	r := jsonFixture()
	r.Process.Memory, r.Process.IO = nil, nil
	r.Process.MemoryRSS = 4096
	r.ResourceContext = &model.ResourceContext{CPUUsage: 1}
	process := func() map[string]any {
		s, err := ToJSON(r)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(s, "MemoryUsage") {
			t.Errorf("private memory the system doesn't give is in the JSON:\n%s", s)
		}
		var d struct{ Process map[string]any }
		if err := json.Unmarshal([]byte(s), &d); err != nil {
			t.Fatal(err)
		}
		return d.Process
	}
	p := process()
	if p["Memory"] != nil || p["IO"] != nil || p["MemoryRSS"] != 4096.0 {
		t.Errorf("without --verbose: Memory = %v, IO = %v, MemoryRSS = %v", p["Memory"], p["IO"], p["MemoryRSS"])
	}
	r.Process.Memory = &model.MemoryInfo{VMS: 8192, RSS: 4096}
	r.Process.IO = &model.IOStats{}
	p = process()
	mem, _ := p["Memory"].(map[string]any)
	io, _ := p["IO"].(map[string]any)
	if _, shared := mem["Shared"]; shared || mem["RSS"] != 4096.0 || mem["VMS"] != 8192.0 {
		t.Errorf("Memory = %v, want what was read alone", mem)
	}
	if _, ops := io["ReadOps"]; ops || io["ReadBytes"] != 0.0 || io["WriteBytes"] != 0.0 {
		t.Errorf("IO = %v, want 0 bytes, without operations", io)
	}
	r.Process.Memory = &model.MemoryInfo{Shared: new(uint64), Text: new(uint64), Data: new(uint64)}
	r.Process.IO = &model.IOStats{ReadOps: new(uint64), WriteOps: new(uint64)}
	p = process()
	mem, _ = p["Memory"].(map[string]any)
	io, _ = p["IO"].(map[string]any)
	if mem["RSS"] != 0.0 || mem["Shared"] != 0.0 || mem["Text"] != 0.0 || mem["Data"] != 0.0 || io["ReadOps"] != 0.0 || io["WriteOps"] != 0.0 {
		t.Errorf("Memory = %v, IO = %v, want the zeros that were read", mem, io)
	}
}
