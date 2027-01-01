package proc

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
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

// inIndia makes the local time zone one that isn't UTC.
func inIndia(t *testing.T) {
	t.Helper()
	old := time.Local
	t.Cleanup(func() { time.Local = old })
	time.Local = time.FixedZone("IST", 5*3600+1800)
}

// Runtimes give most times in UTC; witr's are all local, in JSON too.
func TestRuntimeTimesAreLocal(t *testing.T) {
	inIndia(t)
	const utc, local = "2026-12-24T18:06:15.25Z", "2026-12-24T23:36:15.25+05:30"
	for in, want := range map[string]string{
		utc: local, "2026-12-24T19:06:15.25+01:00": local, "": "", "garbage": "",
		"0001-01-01T00:00:00Z": "", "1970-01-01T00:00:00Z": "", // crictl's and docker's for never
	} {
		got := runtimeTime(in)
		if want == "" && !got.IsZero() || want != "" && got.Format(time.RFC3339Nano) != want {
			t.Errorf("runtimeTime(%q) = %v, want %q", in, got, want)
		}
	}

	ended := EndedContainer{ContainerMatch: &model.ContainerMatch{}}
	var d endedInspect
	doc := []byte(`{"State":{"StartedAt":"` + utc + `","FinishedAt":"` + utc + `"}}`)
	if err := errors.Join(json.Unmarshal(doc, &d), json.Unmarshal(doc, &d.containerInspect)); err != nil {
		t.Fatal(err)
	}
	ended.apply(d)
	var running model.ContainerMatch
	applyDockerInspect(&running, d.containerInspect)
	lxd := parseLXDLikeList([]byte(`[{"name":"db","status":"Stopped","created_at":"`+utc+`"}]`), "lxd")
	if len(lxd) != 1 {
		t.Fatalf("LXD's: %v", lxd)
	}
	for what, got := range map[string]time.Time{
		"a stopped container's start": ended.StartedAt, "a stopped container's end": ended.FinishedAt, "a running container's start": running.StartedAt,
		"docker's list": parseDockerTime("2026-12-24 18:06:15.25 +0000 UTC"), "LXD's list": lxd[0].CreatedAt,
		"podman's events": parseContainerEvents([]byte(`{"Status":"died","Time":"` + utc + `"}`))[0].At,
	} {
		if got.Format(time.RFC3339Nano) != local {
			t.Errorf("%s: %v, want %s", what, got, local)
		}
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

// What a failed lookup suggests goes by the listing the lookup made, instead of
// asking the runtime again.
func TestListingUsedAgain(t *testing.T) {
	var r recentListings
	if _, ok := r.running("podman"); ok {
		t.Error("containers without a listing")
	}
	r.keep("podman", []*model.ContainerMatch{{Name: "web", State: "running"}, {Name: "old", State: "exited"}, {Name: "held", State: "paused"}})
	up, ok := r.running("podman")
	if !ok || len(up) != 2 || up[0].Name != "web" || up[1].Name != "held" {
		t.Errorf("running: %v, %v", up, ok)
	}
	if _, ok := r.running("docker"); ok {
		t.Error("another runtime's containers")
	}
	r.by["podman"] = recentListing{up, time.Now().Add(-time.Minute)}
	if _, ok := r.running("podman"); ok {
		t.Error("an old listing was used")
	}
}

// The names of one command line have ListingsWithin's time together: what the
// first one's lookup listed, or waited for in vain, stands for the others.
func TestEndedContainersInTime(t *testing.T) {
	old, oldRuntimes := listWithStopped, registeredRuntimes
	t.Cleanup(func() { listWithStopped, registeredRuntimes = old, oldRuntimes; batch.Expire() })
	registeredRuntimes = nil
	batch.Expire()
	var asked atomic.Int32
	listWithStopped = func(bin string) ([]*model.ContainerMatch, error) {
		asked.Add(1)
		switch bin {
		case "docker":
			return []*model.ContainerMatch{{Runtime: "docker", Name: "web", State: "exited"}, {Runtime: "docker", Name: "db", State: "exited"}, {Runtime: "docker", Name: "up", State: "running"}}, nil
		case "podman":
			return nil, listingTimeout("podman")
		}
		return nil, nil
	}
	for _, name := range []string{"web", "db", "up", "web"} {
		ListingsWithin(2*time.Second, func() {
			list, err := EndedContainers(name, false)
			if want := name != "up"; len(list) == 1 != want || want && list[0].Name != name {
				t.Errorf("EndedContainers(%s) = %v", name, list)
			}
			if err == nil || err.Error() != "podman didn't answer within 2s" {
				t.Errorf("EndedContainers(%s): %v", name, err)
			}
		})
	}
	if n := asked.Load(); n != 3 {
		t.Errorf("the runtimes were asked %d times, want once each", n)
	}
	// A lookup with all the time there is asks the one that didn't answer again;
	// the others' listings are of this moment.
	if list, err := EndedContainers("web", false); err == nil || len(list) != 1 || asked.Load() != 4 {
		t.Errorf("without a limit: %v, %v, asked %d times", list, err, asked.Load())
	}
}

// Suggestions know the stopped containers too, from the listing that the
// lookup before them has just made.
func TestKnownContainers(t *testing.T) {
	old, oldRuntimes := listWithStopped, registeredRuntimes
	t.Cleanup(func() { listWithStopped, registeredRuntimes = old, oldRuntimes; batch.Expire() })
	registeredRuntimes = nil
	batch.Expire()
	var asked atomic.Int32
	listWithStopped = func(bin string) ([]*model.ContainerMatch, error) {
		asked.Add(1)
		if bin != "docker" {
			return nil, nil
		}
		all := []*model.ContainerMatch{{Runtime: "docker", Name: "up", State: "running"}, {Runtime: "docker", Name: "orders-db", State: "exited"}, {Runtime: "docker", Name: "held", State: "paused"}}
		fullListings.keep(bin, all)
		return all, nil
	}
	if _, err := listWithStopped("docker"); err != nil {
		t.Fatal(err)
	}
	ListingsWithin(2*time.Second, func() {
		if _, down := KnownContainers(); len(down) != 1 || down[0].Name != "orders-db" {
			t.Errorf("not up: %v, want orders-db alone", down)
		}
	})
	if n := asked.Load(); n != 3 { // docker once above, podman and nerdctl once each
		t.Errorf("the runtimes were asked %d times, want 3", n)
	}
	// Nor is any asked for what is listed already, however long the others take.
	up, down := ListedContainers()
	if len(up) != 2 || len(down) != 1 || down[0].Name != "orders-db" || asked.Load() != 3 {
		t.Errorf("ListedContainers = %v, %v, runtimes asked %d times", up, down, asked.Load())
	}
}

// So are those of the other runtimes that have answered: what is up goes by
// each one's own words.
func TestListedContainersOfEveryRuntime(t *testing.T) {
	batch.Expire()
	t.Cleanup(batch.Expire)
	fullListings.keep("incus", []*model.ContainerMatch{{Runtime: "incus", ID: "shop", Name: "shop", State: "Running"}, {Runtime: "incus", ID: "bill", Name: "bill", State: "Stopped"}, {Runtime: "incus", ID: "ice", Name: "ice", State: "Frozen"}})
	fullListings.keep("container", []*model.ContainerMatch{{Runtime: "container", ID: "going", Name: "going", State: "stopping"}, {Runtime: "container", ID: "gone", Name: "gone", State: "stopped"}})
	fullListings.keep("docker", []*model.ContainerMatch{{Runtime: "docker", ID: strings.Repeat("a", 64), Name: "web", State: "running"}, {Runtime: "docker", ID: strings.Repeat("b", 64), Name: "db", State: "exited"}})
	names := func(list []*model.ContainerMatch) string {
		var out []string
		for _, c := range list {
			out = append(out, c.Name)
		}
		slices.Sort(out)
		return strings.Join(out, " ")
	}
	up, ended := ListedContainers()
	if names(up) != "going ice shop web" || names(ended) != "bill db gone" {
		t.Errorf("up: %s; not up: %s", names(up), names(ended))
	}
	for id, want := range map[string]string{strings.Repeat("b", 64): "db", "bill": "bill", strings.Repeat("c", 64): ""} {
		got := ""
		if c := ListedContainer(id); c != nil {
			got = c.Name
		}
		if got != want {
			t.Errorf("ListedContainer(%s) = %q, want %q", id, got, want)
		}
	}
}

// Apple's listing is kept whole, and its caller takes out those that aren't
// up, or those that are, which clears the end of the list.
func TestKeptListingIsItsOwn(t *testing.T) {
	batch.Expire()
	t.Cleanup(batch.Expire)
	list := []*model.ContainerMatch{{Runtime: "container", ID: "going", Name: "going", State: "running"}, {Runtime: "container", ID: "gone", Name: "gone", State: "stopped"}}
	fullListings.keep("container", list)
	_ = slices.DeleteFunc(list, func(c *model.ContainerMatch) bool { return c.State == "running" })
	up, ended := ListedContainers()
	if len(up) != 1 || up[0].Name != "going" || len(ended) != 1 || ended[0].Name != "gone" {
		t.Errorf("up: %v; not up: %v", up, ended)
	}
}

func TestCgroupContainer(t *testing.T) {
	id, inner := strings.Repeat("0a1b2c3d", 8), strings.Repeat("9f", 32)
	for group, want := range map[string]string{
		"/system.slice/docker-" + id + ".scope":                               id,
		"docker-" + id + ".scope":                                             id,
		"/docker/" + id:                                                       id,
		"/docker/" + id + "/init":                                             id,
		"/docker/" + id + "/system.slice/docker-" + inner + ".scope":          id,
		"/user.slice/user-1000.slice/libpod-" + id + ".scope/container":       id,
		"/machine.slice/libpod-conmon-" + id + ".scope":                       "",
		"/system.slice/web.service/libpod-payload-" + id:                      id,
		"/kubepods.slice/kubepods-pod1.slice/cri-containerd-" + id + ".scope": id,
		"/lxc.payload.shop/system.slice/nginx.service":                        "shop",
		"/system.slice/nginx.service":                                         "",
		"/user.slice/user-1000.slice/session-3.scope":                         "",
		"/system.slice/build-" + id + "00.scope":                              "",
	} {
		if got := CgroupContainer(group); got != want {
			t.Errorf("CgroupContainer(%s) = %q, want %q", group, got, want)
		}
	}
}

func TestSpokenTime(t *testing.T) {
	for s, want := range map[string]time.Duration{"5 minutes": 5 * time.Minute, "About an hour": time.Hour, "About a minute": time.Minute,
		"Less than a second": time.Second, "3 weeks": 21 * 24 * time.Hour, "2 hours": 90 * time.Minute, "": -1, "soon": -1, "2 moons": -1} {
		if got, ok := spokenTime(s); ok != (want >= 0) || ok && got != want {
			t.Errorf("spokenTime(%q) = %v, %v", s, got, ok)
		}
	}
}

// During a run that shares its lookups, as witr down is one, no runtime counts
// as one that took too long before it was asked.
func TestInVainDuringARun(t *testing.T) {
	askedInVain.Lock()
	old := askedInVain.at
	askedInVain.at = nil
	askedInVain.Unlock()
	t.Cleanup(func() { askedInVain.Lock(); askedInVain.at = old; askedInVain.Unlock() })
	defer batch.Begin()()
	if inVain("docker", false) {
		t.Error("docker took too long before it was asked")
	}
	inVain("docker", true)
	if !inVain("docker", false) || inVain("podman", false) {
		t.Error("only docker took too long")
	}
}
