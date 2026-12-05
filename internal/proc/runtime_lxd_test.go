package proc

import (
	"encoding/json"
	"strings"
	"testing"
)

const lxdListJSON = `[
  {"name": "web", "status": "Running", "created_at": "2026-09-01T10:00:00.5Z",
   "config": {"image.description": "Ubuntu 24.04 LTS amd64"},
   "state": {"pid": 4242}},
  {"name": "db", "status": "Stopped", "created_at": "bad",
   "config": {"image.os": "Debian", "image.release": "bookworm"}}
]`

func TestParseLXDLikeList(t *testing.T) {
	got := parseLXDLikeList([]byte(lxdListJSON), "incus")
	if len(got) != 2 {
		t.Fatalf("parsed %d instances, want 2", len(got))
	}
	if m := got[0]; m.Runtime != "incus" || m.ID != "web" || m.Name != "web" || m.Image != "Ubuntu 24.04 LTS amd64" ||
		m.State != "running" || m.Status != "Running" || m.CreatedAt.IsZero() {
		t.Errorf("first instance = %+v", *m)
	}
	if m := got[1]; m.Image != "Debian bookworm" || m.State != "stopped" || !m.CreatedAt.IsZero() {
		t.Errorf("second instance = %+v", *m)
	}
	if parseLXDLikeList([]byte("not json"), "lxd") != nil {
		t.Error("unreadable output parsed")
	}
}

// An instance listed in a project other than the default one is remembered
// with it: its processes run under lxc.payload.<project>_<name>.
func TestParseLXDLikeListRemembersProjects(t *testing.T) {
	lxdProjectsMu.Lock()
	saved := lxdProjects
	lxdProjects = map[string]map[string]bool{}
	lxdProjectsMu.Unlock()
	t.Cleanup(func() { lxdProjectsMu.Lock(); lxdProjects = saved; lxdProjectsMu.Unlock() })
	parseLXDLikeList([]byte(`[{"name": "web", "project": "dev", "status": "Running"},
		{"name": "db", "project": "default", "status": "Running"}, {"name": "cache", "status": "Running"}]`), "lxd")
	lxdProjectsMu.Lock()
	defer lxdProjectsMu.Unlock()
	if len(lxdProjects) != 1 || !lxdProjects["web"]["dev"] {
		t.Errorf("projects remembered = %v, want web in dev only", lxdProjects)
	}
}

// Instances list interfaces and devices as JSON objects, which Go iterates in
// random order; the lines must still read the same on every run.
func TestFormatLXDLikeNetworksAndMounts(t *testing.T) {
	var networks map[string]lxdLikeNetworkEntry
	if err := json.Unmarshal([]byte(`{
		"lo":   {"addresses": [{"family": "inet", "address": "127.0.0.1", "scope": "local"}]},
		"eth1": {"addresses": [{"family": "inet", "address": "10.1.0.5", "scope": "global"}]},
		"eth0": {"addresses": [
			{"family": "inet", "address": "10.0.0.5", "scope": "global"},
			{"family": "inet6", "address": "fe80::1", "scope": "link"},
			{"family": "inet6", "address": "fd00::5", "scope": "global"}]}
	}`), &networks); err != nil {
		t.Fatal(err)
	}
	devices := map[string]map[string]string{
		"root":  {"type": "disk", "path": "/", "pool": "default"},
		"data":  {"type": "disk", "source": "/srv/data", "path": "/data"},
		"certs": {"type": "disk", "source": "/etc/ssl", "path": "/ssl", "readonly": "true"},
		"eth0":  {"type": "nic", "network": "incusbr0"},
	}
	for i := 0; i < 20; i++ {
		if got, want := formatLXDLikeNetworks(networks), "eth0: 10.0.0.5, eth0: fd00::5, eth1: 10.1.0.5"; got != want {
			t.Fatalf("networks = %q, want %q", got, want)
		}
		if got, want := formatLXDLikeMounts(devices), "certs: /etc/ssl → /ssl (ro), data: /srv/data → /data"; got != want {
			t.Fatalf("mounts = %q, want %q", got, want)
		}
	}
}

func TestParseLXCList(t *testing.T) {
	// lxc-ls 5.0.3's tables, as printed: every line ends with a space, "-" is
	// no value, and a container's addresses are joined with ", ".
	cases := []struct {
		name, out string
		want      [][3]string // name, state, networks
	}{
		{"running and stopped", "" +
			"NAME            STATE   PID   IPV4                   IPV6    \n" +
			"witre2e-bb      RUNNING 11671 10.0.3.229, 10.0.3.250 fd42::5 \n" +
			"witre2e-stopped STOPPED -     -                      -       \n",
			[][3]string{{"witre2e-bb", "running", "10.0.3.229, 10.0.3.250, fd42::5"}, {"witre2e-stopped", "stopped", ""}}},
		{"more columns", "" +
			"NAME       STATE   PID   IPV4                   IPV6    GROUPS AUTOSTART UNPRIVILEGED \n" +
			"witre2e-bb RUNNING 11671 10.0.3.229, 10.0.3.250 fd42::5 -      0         false        \n",
			[][3]string{{"witre2e-bb", "running", "10.0.3.229, 10.0.3.250, fd42::5"}}},
		{"no IPv6", "" +
			"NAME       STATE   PID   IPV4       IPV6 GROUPS AUTOSTART UNPRIVILEGED \n" +
			"witre2e-bb RUNNING 11671 10.0.3.229 -    -      0         false        \n",
			[][3]string{{"witre2e-bb", "running", "10.0.3.229"}}},
		{"no containers", "NAME STATE IPV4 IPV6 \n", nil},
		{"no output", "", nil},
	}
	for _, c := range cases {
		got := parseLXCList([]byte(c.out))
		if len(got) != len(c.want) {
			t.Errorf("%s: parsed %d containers, want %d", c.name, len(got), len(c.want))
			continue
		}
		for i, w := range c.want {
			m := got[i]
			if m.Runtime != "lxc" || m.ID != w[0] || m.Name != w[0] || m.State != w[1] || m.Status != strings.ToUpper(w[1]) || m.Networks != w[2] {
				t.Errorf("%s: container %d = %+v, want %v", c.name, i, *m, w)
			}
		}
	}
}
