package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestRenderContainerFallback(t *testing.T) {
	match := &model.ContainerMatch{
		Runtime: "docker",
		ID:      "abc123",
		Name:    "my-container",
		Image:   "nginx:latest",
		Ports:   "0.0.0.0:8080->80/tcp",
	}

	var buf bytes.Buffer
	RenderContainerFallback(&buf, "port 8080", match, nil, nil, false, false)
	out := buf.String()

	expected := []string{
		"Target      : port 8080",
		"Container   : my-container (id abc123)",
		"Image       : nginx:latest",
		"Sockets     : 0.0.0.0:8080->80/tcp",
		"Why It Exists",
		"Source      : docker",
		"Note",
	}
	for _, want := range expected {
		if !strings.Contains(out, want) {
			t.Errorf("RenderContainerFallback output missing %q\nGot:\n%s", want, out)
		}
	}
}

func TestRenderProxiedContainer(t *testing.T) {
	match := &model.ContainerMatch{
		Runtime:           "docker",
		ID:                "c67b85f01c07",
		Name:              "rustfs",
		Image:             "rustfs/rustfs:latest",
		ComposeConfigFile: "/root/app/rustfs/compose.yml",
	}

	var buf bytes.Buffer
	RenderProxiedContainer(&buf, "port 3120", match, nil, nil, false, false, PublishedNote([]string{"docker-proxy", "docker-proxy"}, []int{5196, 5197}))
	out := buf.String()

	for _, want := range []string{
		"Target      : port 3120",
		"Compose File: /root/app/rustfs/compose.yml",
		"Published on the host by docker-proxy (pids 5196, 5197); the container's own processes are not visible from here.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("RenderProxiedContainer output missing %q\nGot:\n%s", want, out)
		}
	}
	if strings.Contains(out, "owning process is not visible") {
		t.Errorf("the proxied view should name the proxy, not use the generic note; got:\n%s", out)
	}
}

// Docker Desktop publishes through its backend and, on Windows, the WSL
// relay; the note names each.
func TestPublishedNoteGroupsByProcess(t *testing.T) {
	got := PublishedNote([]string{"com.docker.backend.exe", "wslrelay.exe"}, []int{17276, 19984})
	want := "Published on the host by com.docker.backend.exe (pid 17276), wslrelay.exe (pid 19984); the container's own processes are not visible from here."
	if got != want {
		t.Errorf("PublishedNote = %q\nwant %q", got, want)
	}
}

func TestProxiedContainerJSONNote(t *testing.T) {
	match := &model.ContainerMatch{Runtime: "docker", ID: "c67b85f01c07", Name: "rustfs"}
	out, err := ContainerFallbackToJSON("port 3120", match, nil, nil, PublishedNote([]string{"docker-proxy"}, []int{5196}))
	if err != nil {
		t.Fatalf("ContainerFallbackToJSON: %v", err)
	}
	if !strings.Contains(out, "docker-proxy (pid 5196)") || strings.Contains(out, "owning process is not visible") {
		t.Errorf("a proxied container's JSON should name the proxy:\n%s", out)
	}
}

func TestRenderStandardContainerDetails(t *testing.T) {
	proc := model.Process{PID: 8089, Command: "rustfs", Container: "docker: rustfs/rustfs (rustfs)"}
	r := model.Result{
		Process:  proc,
		Ancestry: []model.Process{{PID: 1, Command: "systemd"}, proc},
		Container: &model.ContainerMatch{
			Image:             "rustfs/rustfs:latest",
			Ports:             "0.0.0.0:3120->9000/tcp",
			ComposeConfigFile: "/root/app/rustfs/compose.yml",
			ComposeWorkingDir: "/root/app/rustfs",
		},
	}

	var buf bytes.Buffer
	RenderStandard(&buf, r, false, false)
	out := buf.String()
	for _, want := range []string{
		"Image       : rustfs/rustfs:latest",
		"Published   : 0.0.0.0:3120->9000/tcp",
		"Compose File: /root/app/rustfs/compose.yml",
		"Compose Dir : /root/app/rustfs",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("standard output missing %q\nGot:\n%s", want, out)
		}
	}

	buf.Reset()
	r.Container = nil
	RenderStandard(&buf, r, false, false)
	if strings.Contains(buf.String(), "Image") {
		t.Errorf("no container details should mean no Image line, got:\n%s", buf.String())
	}
}

func TestRenderContainerFallbackWithCompose(t *testing.T) {
	match := &model.ContainerMatch{
		Runtime:        "docker",
		ID:             "abc123",
		Name:           "myapp-db-1",
		Image:          "postgres:16",
		Ports:          "0.0.0.0:5432->5432/tcp",
		ComposeProject: "myapp",
		ComposeService: "db",
	}

	var buf bytes.Buffer
	RenderContainerFallback(&buf, "port 5432", match, nil, nil, false, false)
	out := buf.String()

	if !strings.Contains(out, "docker-compose: myapp/db") {
		t.Errorf("expected compose source label, got:\n%s", out)
	}
}

func TestRenderContainerFallbackRuntimeLabel(t *testing.T) {
	match := &model.ContainerMatch{
		Runtime: "podman",
		ID:      "def456",
		Name:    "rootless",
		Image:   "alpine:3",
	}

	var buf bytes.Buffer
	RenderContainerFallback(&buf, "container rootless", match, nil, nil, false, false)
	out := buf.String()

	if !strings.Contains(out, "Source      : podman") {
		t.Errorf("expected podman source label, got:\n%s", out)
	}
}

func TestRenderContainerFallbackShort(t *testing.T) {
	match := &model.ContainerMatch{
		Runtime: "docker",
		ID:      "abc123",
		Name:    "my-container",
		Image:   "nginx:latest",
		Ports:   "0.0.0.0:8080->80/tcp",
	}

	var buf bytes.Buffer
	RenderContainerFallbackShort(&buf, "port 8080", match, false)
	out := buf.String()

	want := "docker → my-container"
	if !strings.Contains(out, want) {
		t.Errorf("short output missing %q, got: %s", want, out)
	}
	if strings.Count(out, "\n") != 1 {
		t.Errorf("short output should be single line, got: %s", out)
	}
}

func TestRenderContainerFallbackShortWithCompose(t *testing.T) {
	match := &model.ContainerMatch{
		Runtime:        "docker",
		ID:             "abc123",
		Name:           "redis",
		Image:          "redis:7-alpine",
		ComposeProject: "myapp",
		ComposeService: "redis",
	}

	var buf bytes.Buffer
	RenderContainerFallbackShort(&buf, "container redis", match, false)
	out := buf.String()

	want := "docker → myapp (docker-compose) → redis"
	if !strings.Contains(out, want) {
		t.Errorf("short output missing chain %q, got: %s", want, out)
	}
}

func TestRenderContainerFallbackTree(t *testing.T) {
	match := &model.ContainerMatch{
		Runtime:        "docker",
		ID:             "abc123",
		Name:           "redis",
		Image:          "redis:7-alpine",
		ComposeProject: "myapp",
		ComposeService: "redis",
	}

	var buf bytes.Buffer
	RenderContainerFallbackTree(&buf, match, false)
	out := buf.String()

	for _, want := range []string{"docker\n", "└─ myapp (docker-compose)", "└─ redis"} {
		if !strings.Contains(out, want) {
			t.Errorf("tree output missing %q, got:\n%s", want, out)
		}
	}
}

func TestRenderContainerFallbackWarnings(t *testing.T) {
	match := &model.ContainerMatch{
		Runtime: "docker",
		ID:      "abc123",
		Name:    "redis",
		Image:   "redis:7-alpine",
	}

	var buf bytes.Buffer
	RenderContainerFallbackWarnings(&buf, match, nil, nil, false)
	out := buf.String()

	for _, want := range []string{"Container   : redis", "No warnings"} {
		if !strings.Contains(out, want) {
			t.Errorf("warnings output missing %q, got: %s", want, out)
		}
	}
}

func TestContainerFallbackToJSON(t *testing.T) {
	match := &model.ContainerMatch{
		Runtime: "docker",
		ID:      "abc123",
		Name:    "sql-proxy",
		Image:   "gcr.io/cloud-sql-connectors/cloud-sql-proxy:2.13.0",
		Ports:   "127.0.0.1:5432->5432/tcp",
	}

	jsonStr, err := ContainerFallbackToJSON("port 5432", match, nil, nil, "")
	if err != nil {
		t.Fatalf("ContainerFallbackToJSON() error: %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}

	if result["Target"] != "port 5432" {
		t.Errorf("Target = %v, want %q", result["Target"], "port 5432")
	}
	if result["ContainerName"] != "sql-proxy" {
		t.Errorf("ContainerName = %v, want %q", result["ContainerName"], "sql-proxy")
	}
	if result["Runtime"] != "docker" {
		t.Errorf("Runtime = %v, want %q", result["Runtime"], "docker")
	}
	if result["Source"] != "docker" {
		t.Errorf("Source = %v, want %q", result["Source"], "docker")
	}
	if _, ok := result["CreatedAt"]; ok {
		t.Errorf("CreatedAt = %v for a container without one, want it left out", result["CreatedAt"])
	}
}

// The container view's times are RFC 3339, as every other time in the JSON.
func TestContainerFallbackToJSONTimes(t *testing.T) {
	created := time.Date(2026, 11, 30, 9, 15, 0, 0, time.UTC)
	started := created.Add(90*time.Second + 250*time.Millisecond)
	match := &model.ContainerMatch{Runtime: "podman", ID: "abc123", Name: "web", CreatedAt: created, StartedAt: started}
	jsonStr, err := ContainerFallbackToJSON("container web", match, nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	var result struct{ CreatedAt, StartedAt string }
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string]string{"CreatedAt": result.CreatedAt, "StartedAt": result.StartedAt} {
		want := created
		if name == "StartedAt" {
			want = started
		}
		if parsed, err := time.Parse(time.RFC3339Nano, got); err != nil || !parsed.Equal(want) {
			t.Errorf("%s = %q, want %v in RFC 3339", name, got, want)
		}
	}
}

func TestContainerFallbackToJSONCompose(t *testing.T) {
	match := &model.ContainerMatch{
		Runtime:        "docker",
		ID:             "def456",
		Name:           "myapp-db-1",
		Image:          "postgres:16",
		Ports:          "0.0.0.0:5432->5432/tcp",
		ComposeProject: "myapp",
		ComposeService: "db",
	}

	jsonStr, err := ContainerFallbackToJSON("port 5432", match, nil, nil, "")
	if err != nil {
		t.Fatalf("ContainerFallbackToJSON() error: %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}

	if result["Source"] != "docker-compose: myapp/db" {
		t.Errorf("Source = %v, want %q", result["Source"], "docker-compose: myapp/db")
	}
}

func TestRenderContainerFallbackSanitizesOutput(t *testing.T) {
	match := &model.ContainerMatch{
		Runtime: "docker",
		ID:      "abc123",
		Name:    "evil\x1b[31mcontainer",
		Image:   "evil\x1b[0mimage",
		Ports:   "0.0.0.0:80->80/tcp",
	}

	var buf bytes.Buffer
	RenderContainerFallback(&buf, "port 80", match, nil, nil, false, false)
	out := buf.String()

	if strings.Contains(out, "\x1b") {
		t.Errorf("output contains raw ANSI escape sequences, sanitization failed:\n%s", out)
	}
}

// The Restarts line shows the count with the restart policy; the default
// "no" policy and a zero count say nothing.
func TestRestartsValue(t *testing.T) {
	tests := []struct {
		count  int
		policy string
		want   string
	}{
		{0, "", ""},
		{0, "no", ""},
		{3, "", "3"},
		{0, "always", "0 (policy: always)"},
		{12, "on-failure:5", "12 (policy: on-failure:5)"},
	}
	for _, tt := range tests {
		if got := restartsValue(tt.count, tt.policy); got != tt.want {
			t.Errorf("restartsValue(%d, %q) = %q, want %q", tt.count, tt.policy, got, tt.want)
		}
	}
	var b bytes.Buffer
	RenderContainerFallback(&b, "container web", &model.ContainerMatch{Runtime: "docker", ID: "abc", Name: "web", RestartCount: 4, RestartPolicy: "unless-stopped"}, nil, nil, false, false)
	if !strings.Contains(b.String(), "Restarts    : 4 (policy: unless-stopped)") {
		t.Errorf("container view missing the Restarts line:\n%s", b.String())
	}
}

// A container whose processes aren't visible still shows its own warnings
// and notes, in the full view, the warnings view and JSON.
func TestContainerFallbackWarnings(t *testing.T) {
	match := &model.ContainerMatch{Runtime: "docker", ID: "abc123", Name: "worker", Image: "app:1"}
	warnings, notes := []string{"Container has restarted 7 times", "Container is a test"}, []string{"no container healthcheck"}

	var full bytes.Buffer
	RenderContainerFallback(&full, "container worker", match, warnings, notes, false, false)
	if !strings.Contains(full.String(), "\nNotes       : no container healthcheck\n\nWarnings    :\n  • Container has restarted 7 times\n  • Container is a test\n") {
		t.Errorf("full view lacks the warnings:\n%s", full.String())
	}

	var only bytes.Buffer
	RenderContainerFallbackWarnings(&only, match, warnings, notes, false)
	if want := "Container   : worker\nWarnings    :\n  • Container has restarted 7 times\n  • Container is a test\nNotes       : no container healthcheck\n"; only.String() != want {
		t.Errorf("warnings view = %q, want %q", only.String(), want)
	}

	js, err := ContainerFallbackToJSON("container worker", match, warnings, notes, "")
	if err != nil || !strings.Contains(js, `"Warnings": [
    "Container has restarted 7 times",`) || !strings.Contains(js, `"Notes": [
    "no container healthcheck"
  ],
  "Note": "`) {
		t.Errorf("JSON lacks the warnings (%v):\n%s", err, js)
	}
}
