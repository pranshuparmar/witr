package proc

import (
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestParseLabelString(t *testing.T) {
	got := parseLabelString("com.docker.compose.project=web, com.docker.compose.service=api")
	if got["com.docker.compose.project"] != "web" {
		t.Errorf("project = %q, want web", got["com.docker.compose.project"])
	}
	if got["com.docker.compose.service"] != "api" {
		t.Errorf("service = %q, want api", got["com.docker.compose.service"])
	}
	if len(parseLabelString("")) != 0 {
		t.Error("empty input should yield an empty map")
	}
}

func TestHealthFromStatus(t *testing.T) {
	tests := map[string]string{
		"Up 4 minutes (healthy)":         "healthy",
		"Up 2 seconds (unhealthy)":       "unhealthy",
		"Up 1 second (health: starting)": "starting",
		"Up 5 minutes":                   "", // no health check wired
		"Exited (0) 3 minutes ago":       "", // parens not at end of status
	}
	for in, want := range tests {
		if got := healthFromStatus(in); got != want {
			t.Errorf("healthFromStatus(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseDockerTime(t *testing.T) {
	if !parseDockerTime("").IsZero() {
		t.Error("empty input should yield the zero time")
	}
	if !parseDockerTime("not a timestamp").IsZero() {
		t.Error("garbage input should yield the zero time")
	}
	got := parseDockerTime("2024-01-02T15:04:05Z")
	if got.IsZero() || got.Year() != 2024 {
		t.Errorf("parseDockerTime(RFC3339) = %v, want a 2024 time", got)
	}
}

// Docker and Podman inspect documents carry the start time, restart count and
// policy; nerdctl may leave the policy out without losing the rest.
func TestApplyDockerInspect(t *testing.T) {
	tests := []struct {
		name, doc   string
		wantCount   int
		wantPolicy  string
		wantStarted bool
	}{
		{"docker", `{"State":{"StartedAt":"2026-10-04T09:04:31.123456789Z"},"RestartCount":3,"HostConfig":{"RestartPolicy":{"Name":"unless-stopped","MaximumRetryCount":0}}}`, 3, "unless-stopped", true},
		{"on-failure limit", `{"State":{"StartedAt":"2026-10-04T09:04:31Z"},"RestartCount":2,"HostConfig":{"RestartPolicy":{"Name":"on-failure","MaximumRetryCount":5}}}`, 2, "on-failure:5", true},
		{"no policy field", `{"State":{"StartedAt":"2026-10-04T09:04:31Z"},"RestartCount":1}`, 1, "", true},
		{"never started", `{"State":{"StartedAt":"0001-01-01T00:00:00Z"},"RestartCount":0,"HostConfig":{"RestartPolicy":{"Name":"no"}}}`, 0, "no", false},
	}
	for _, tt := range tests {
		m := &model.ContainerMatch{}
		d, ok := parseContainerInspect([]byte(tt.doc))
		if !ok {
			t.Fatalf("%s: parseContainerInspect failed", tt.name)
		}
		applyDockerInspect(m, d)
		if m.RestartCount != tt.wantCount || m.RestartPolicy != tt.wantPolicy || m.StartedAt.IsZero() == tt.wantStarted {
			t.Errorf("%s: got count=%d policy=%q started=%v", tt.name, m.RestartCount, m.RestartPolicy, m.StartedAt)
		}
	}
	if _, ok := parseContainerInspect([]byte("not json")); ok {
		t.Error("an unreadable document parsed")
	}

	// Compose's labels come whole from the document, where the listing's
	// "k=v,k=v" string cut a file list at its first comma.
	listed := parseLabelString("com.docker.compose.project.config_files=/srv/app/compose.yml,/srv/app/compose.override.yml,com.docker.compose.project.working_dir=/srv/app")
	m := &model.ContainerMatch{ComposeConfigFile: listed["com.docker.compose.project.config_files"], ComposeWorkingDir: listed["com.docker.compose.project.working_dir"]}
	d, _ := parseContainerInspect([]byte(`{"Config":{"Labels":{"com.docker.compose.project.config_files":"/srv/app/compose.yml,/srv/app/compose.override.yml","com.docker.compose.project.working_dir":"/srv/app"}}}`))
	applyDockerInspect(m, d)
	if m.ComposeConfigFile != "/srv/app/compose.yml,/srv/app/compose.override.yml" || m.ComposeWorkingDir != "/srv/app" {
		t.Errorf("compose labels: file %q, dir %q", m.ComposeConfigFile, m.ComposeWorkingDir)
	}
	// A document without them keeps what the listing gave.
	m = &model.ContainerMatch{ComposeConfigFile: "/srv/a.yml"}
	d, _ = parseContainerInspect([]byte(`{"Config":{"Labels":{}}}`))
	if applyDockerInspect(m, d); m.ComposeConfigFile != "/srv/a.yml" {
		t.Errorf("no labels: file %q", m.ComposeConfigFile)
	}
}

// A paused or restarting container's `ps` status has no health, so its
// healthcheck comes from inspect, which keeps the last state (Podman before 4
// calls it Healthcheck); one without a healthcheck still has none, and a
// health `ps` showed is kept.
func TestApplyDockerInspectHealth(t *testing.T) {
	for _, tt := range []struct {
		name, listed, doc, want string
	}{
		{"docker paused", "", `{"State":{"Health":{"Status":"healthy"}}}`, "healthy"},
		{"podman 3", "", `{"State":{"Healthcheck":{"Status":"unhealthy"}}}`, "unhealthy"},
		{"podman without one", "", `{"State":{"Health":{"Status":"","Log":null}}}`, ""},
		{"no healthcheck", "", `{"State":{}}`, ""},
		{"ps showed one", "starting", `{"State":{"Health":{"Status":"healthy"}}}`, "starting"},
	} {
		d, ok := parseContainerInspect([]byte(tt.doc))
		if !ok {
			t.Fatalf("%s: parseContainerInspect failed", tt.name)
		}
		m := &model.ContainerMatch{State: "paused", Health: tt.listed}
		applyDockerInspect(m, d)
		if m.Health != tt.want {
			t.Errorf("%s: health %q, want %q", tt.name, m.Health, tt.want)
		}
	}
}

// A command may contain "|" (sh -c 'a | b'); the fields after it must not
// shift, or the state, ports and Compose labels come out wrong.
func TestParseDockerLikeList(t *testing.T) {
	line := func(fields ...string) string { return strings.Join(fields, listFieldSep) }
	out := line("5d9581a8eafb", "web-1", "nginx:stable-alpine", `"/docker-entrypoint.sh sh -c 'nginx -g \"daemon off;\" | cat'"`,
		"running", "Up 4 minutes (healthy)", "2026-10-04 13:54:18 +0000 UTC", "app_default", "/data", "0.0.0.0:18095->80/tcp, [::]:18095->80/tcp",
		"com.docker.compose.project=app,com.docker.compose.service=web,com.docker.compose.project.config_files=/srv/app/compose.yml,com.docker.compose.project.working_dir=/srv/app,note=a|b") +
		"\n\n" + line("abc", "short line") + "\n" +
		line("61c2dcb0795f", "witr-pd-slirp", "docker.io/library/nginx:latest", "nginx -g daemon off;", "running", "Up 2 minutes", "2026-10-04 13:34:30.1 +0000 UTC", "", "", "0.0.0.0:18200->80/tcp", "")

	got := parseDockerLikeList(out, "docker")
	if len(got) != 2 {
		t.Fatalf("parsed %d containers, want 2 (the short line skipped)", len(got))
	}
	want := model.ContainerMatch{
		Runtime: "docker", ID: "5d9581a8eafb", Name: "web-1", Image: "nginx:stable-alpine",
		Command: `/docker-entrypoint.sh sh -c 'nginx -g "daemon off;" | cat'`,
		State:   "running", Status: "Up 4 minutes (healthy)", Health: "healthy",
		CreatedAt: got[0].CreatedAt, Networks: "app_default", Mounts: "/data",
		Ports:          "0.0.0.0:18095->80/tcp, [::]:18095->80/tcp",
		ComposeProject: "app", ComposeService: "web",
		ComposeConfigFile: "/srv/app/compose.yml", ComposeWorkingDir: "/srv/app",
	}
	if *got[0] != want {
		t.Errorf("container with | in its command:\n got %+v\nwant %+v", *got[0], want)
	}
	if got[0].CreatedAt.IsZero() {
		t.Error("CreatedAt not parsed")
	}
	if m := got[1]; m.Name != "witr-pd-slirp" || m.Ports != "0.0.0.0:18200->80/tcp" || m.Health != "" || m.ComposeProject != "" {
		t.Errorf("second container = %+v", *m)
	}
}

// A newline in a field splits a container's line: Podman prints a command as
// it is, such as a compose file's multi-line script. The lines are joined
// back, the newline kept. The last field, the labels' JSON, has none, so a
// stray line after a whole row stays out of its labels.
func TestParseDockerLikeListMultilineFields(t *testing.T) {
	line := func(fields ...string) string { return strings.Join(fields, listFieldSep) }
	out := line("a1", "web", "alpine", "sh -c echo start\nexec httpd -f -p 80", "running", "Up 2 minutes", "", "", "", "0.0.0.0:8080->80/tcp", `{"com.docker.compose.project":"demo"}`) + "\n" +
		line("b2", "api", "alpine", "sleep 1000", "running", "Up 1 minute", "", "", "", "", `{"com.docker.compose.project":"demo","com.docker.compose.service":"api"}`) + "\n" +
		"a stray line\n" +
		line("c3", "db", "postgres", "postgres", "running", "Up 3 minutes", "", "", "", "5432/tcp", "null") + "\n"

	got := parseDockerLikeList(out, "podman")
	if len(got) != 3 {
		t.Fatalf("parsed %d containers, want 3", len(got))
	}
	if m := got[0]; m.ID != "a1" || m.Command != "sh -c echo start\nexec httpd -f -p 80" || m.State != "running" ||
		m.Ports != "0.0.0.0:8080->80/tcp" || m.ComposeProject != "demo" {
		t.Errorf("container with a newline in its command = %+v", *m)
	}
	if m := got[1]; m.ID != "b2" || m.ComposeProject != "demo" || m.ComposeService != "api" {
		t.Errorf("container before a stray line = %+v", *m)
	}
	if m := got[2]; m.ID != "c3" || m.Name != "db" || m.Ports != "5432/tcp" {
		t.Errorf("container after them = %+v", *m)
	}
}

// Podman prints mounts as a Go list; they read as Docker's: comma-separated,
// none for "[]".
func TestGoList(t *testing.T) {
	for in, want := range map[string]string{
		"[/data /data2]": "/data,/data2",
		"[]":             "",
		"[/data]":        "/data",
		"/data,/srv":     "/data,/srv",
		"":               "",
	} {
		if got := goList(in); got != want {
			t.Errorf("goList(%q) = %q, want %q", in, got, want)
		}
	}
}

// Podman 3 lists a sentence where later releases print the state's word;
// the state then comes from the status.
func TestPodman3State(t *testing.T) {
	row := func(state, status string) string {
		return strings.Join([]string{"a1", "web", "alpine", "sleep 1", state, status, "", "", "[]", "", "null"}, listFieldSep)
	}
	for _, tt := range []struct{ state, status, want string }{
		{"Up 3 minutes ago", "Up 3 minutes ago", "running"},
		{"Exited (0) 2 seconds ago", "Exited (0) 2 seconds ago", "exited"},
		{"running", "Up 3 minutes", "running"},
		{"paused", "Up 3 minutes (Paused)", "paused"},
		{"configured", "", "configured"},
	} {
		got := parseDockerLikeList(row(tt.state, tt.status), "podman")
		if len(got) != 1 || got[0].State != tt.want {
			t.Errorf("state %q, status %q: parsed %+v, want state %q", tt.state, tt.status, got, tt.want)
		}
	}
}

// Labels come as listFormat asks for them, JSON, in each runtime's shape, or
// in the plain forms a runtime prints without it (Podman 4's Go map).
func TestParseLabels(t *testing.T) {
	const project, dir = "com.docker.compose.project", "com.docker.compose.project.working_dir"
	tests := []struct {
		name, in      string
		wantProj, dir string
	}{
		{"podman/nerdctl JSON map", `{"com.docker.compose.project":"app","com.docker.compose.project.working_dir":"/srv/my app"}`, "app", "/srv/my app"},
		{"docker JSON string", `"com.docker.compose.project=app,com.docker.compose.project.working_dir=/srv/app"`, "app", "/srv/app"},
		{"plain k=v", "com.docker.compose.project=app", "app", ""},
		{"Go map with a space in a value", "map[com.docker.compose.project:app com.docker.compose.project.working_dir:/srv/my app io.podman.compose.version:1.0.6]", "app", "/srv/my app"},
		{"no labels", "null", "", ""},
		{"empty map", "map[]", "", ""},
	}
	for _, tt := range tests {
		got := parseLabels(tt.in)
		if got[project] != tt.wantProj || got[dir] != tt.dir {
			t.Errorf("%s: project %q, dir %q; want %q, %q", tt.name, got[project], got[dir], tt.wantProj, tt.dir)
		}
	}
}

// nerdctl lists no state, so it's read from the status; its template leaves
// out the fields nerdctl doesn't have.
func TestNerdctlListing(t *testing.T) {
	format := listFormat("nerdctl")
	for _, missing := range []string{".State", ".Networks", ".Mounts"} {
		if strings.Contains(format, missing) {
			t.Errorf("nerdctl's template asks for %s, which nerdctl's ps fails on", missing)
		}
	}
	if !strings.Contains(listFormat("podman"), "{{.State}}") {
		t.Error("podman's template should ask for the state")
	}
	for status, want := range map[string]string{
		"Up 2 minutes":            "running",
		"Up 5 seconds (Paused)":   "paused",
		"Exited (0) 1 hour ago":   "exited",
		"Created":                 "created",
		"Restarting (1) 1 second": "restarting",
		"":                        "",
	} {
		if got := stateFromStatus(status); got != want {
			t.Errorf("stateFromStatus(%q) = %q, want %q", status, got, want)
		}
	}
	line := strings.Join([]string{strings.Repeat("c", 64), "witre2e-nerd", "nginx:alpine", "nginx", "", "Up 3 minutes", "2026-12-02 11:43:11.5 +0000 UTC", "", "", "0.0.0.0:18104->80/tcp", `{"nerdctl/name":"witre2e-nerd"}`}, listFieldSep)
	got := parseDockerLikeList(line, "containerd")
	if len(got) != 1 || got[0].State != "running" || got[0].Ports != "0.0.0.0:18104->80/tcp" || got[0].CreatedAt.IsZero() {
		t.Errorf("nerdctl row parsed as %+v", got)
	}
}
