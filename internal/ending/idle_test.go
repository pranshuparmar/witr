package ending

import (
	"slices"
	"strings"
	"testing"
	"time"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

func stubIdle(t *testing.T, list ...idleService) {
	old, oldSearch, oldContainers := listIdle, searchSystem, endedContainers
	t.Cleanup(func() { listIdle, searchSystem, endedContainers = old, oldSearch, oldContainers })
	listIdle = func(string) []idleService { return list }
	searchSystem = func(search) results { t.Error("the logs were read"); return results{} }
	endedContainers = func(string, bool) ([]procpkg.EndedContainer, error) {
		t.Error("the container runtimes were asked")
		return nil, nil
	}
}

func TestIdleNames(t *testing.T) {
	up := func() bool { return false }
	stubIdle(t, idleService{name: "orders"}, idleService{name: "orders-api", idle: up}, idleService{name: "orders", failed: true}, idleService{name: "billing"})
	if got := IdleNames(func(n string) bool { return strings.HasPrefix(n, "orders") }); !slices.Equal(got, []string{"orders"}) {
		t.Errorf("IdleNames = %q", got)
	}
	// Homebrew's nginx, by what people call it; Apple's jobs only by the label.
	stubIdle(t, idleService{name: "sh.brew.nginx", also: []string{"nginx"}, short: []string{"nginx"}}, idleService{name: "com.apple.nginy", also: []string{"nginy"}})
	if got := IdleNames(func(n string) bool { return strings.HasPrefix(n, "ngin") }); !slices.Equal(got, []string{"nginx"}) {
		t.Errorf("IdleNames, by the short name: %q", got)
	}
	if got := IdleNames(func(n string) bool { return strings.HasSuffix(n, "nginx") }); !slices.Equal(got, []string{"sh.brew.nginx"}) {
		t.Errorf("IdleNames, one service twice: %q", got)
	}
}

// The logs are read, and the runtimes asked, only for what may have failed
// under the very name.
func TestFailed(t *testing.T) {
	at := time.Now().Add(-time.Minute)
	ended := func(name string, state model.EndState) results {
		return results{found: []found{{Ending: model.Ending{Type: model.SourceSystemd, Name: name, State: state, EndedAt: at}, match: matchExact}}}
	}
	failed := idleService{name: "shop", also: []string{"shop.service"}, failed: true}
	for _, tt := range []struct {
		name string
		idle idleService
		ends results
		read bool
		want []string
	}{
		{"shop", failed, ended("shop.service", model.EndFailed), true, []string{"shop.service"}},
		{"Shop.service", failed, ended("shop.service", model.EndKilled), true, []string{"shop.service"}},
		{"shop", failed, ended("shop.service", model.EndStopped), true, nil}, // the logs tell of a request
		{"sho", failed, results{}, false, nil},
		{"shop-web", failed, results{}, false, nil},
		{"shop", idleService{name: "shop"}, results{}, false, nil},
		{"shop", idleService{name: "shop", failed: true, idle: func() bool { return false }}, results{}, false, nil},
	} {
		stubIdle(t, tt.idle)
		read := false
		if tt.read {
			searchSystem = func(s search) results {
				if read = true; !s.exact || !s.soon {
					t.Errorf("searched for %+v", s)
				}
				return tt.ends
			}
		}
		list, late := Failed(tt.name, false, false)
		var got []string
		for _, e := range list {
			got = append(got, e.Name)
		}
		if !slices.Equal(got, tt.want) || late != "" || read != tt.read {
			t.Errorf("Failed(%q) = %q, %q, logs read: %v; want %q, %v", tt.name, got, late, read, tt.want, tt.read)
		}
	}
}

func TestFailedContainers(t *testing.T) {
	stubIdle(t)
	exit := func(code int) func(*procpkg.EndedContainer) {
		return func(c *procpkg.EndedContainer) { c.ExitCode = code }
	}
	named := func(name string, code int) procpkg.EndedContainer {
		c := dead(name, exit(code))
		c.ID = name + c.ID[len(name):]
		return c
	}
	service := named("shop-redis-1", 1)
	service.ComposeService = "redis"
	project := named("redis-web-1", 1)
	project.ComposeProject = "redis"
	endedContainers = func(string, bool) ([]procpkg.EndedContainer, error) {
		return []procpkg.EndedContainer{named("redis", 3), named("cache", 3), named("redis-old", 3), service, project},
			&procpkg.RuntimeTimeoutError{Runtimes: []string{"podman"}, Within: besideWait}
	}
	list, late := Failed("redis", false, true)
	var got []string
	for _, e := range list {
		got = append(got, e.Name)
	}
	slices.Sort(got)
	// All of them run the image redis, which is no name, nor is a project's.
	if !slices.Equal(got, []string{"redis", "shop-redis-1"}) || late == "" {
		t.Errorf("Failed(redis) = %q, late %q", got, late)
	}
	endedContainers = func(string, bool) ([]procpkg.EndedContainer, error) {
		return []procpkg.EndedContainer{named("redis", 0)}, nil
	}
	if list, _ := Failed("redis", false, true); len(list) > 0 {
		t.Errorf("one that finished is said to have failed: %+v", list)
	}
}

// Without a service of the very name, those that have it as a word are named,
// unless they're macOS's own or were for one connection.
func TestFailedByAWord(t *testing.T) {
	at := time.Now().Add(-time.Minute)
	end := func(name string, match int) found {
		return found{Ending: model.Ending{Type: model.SourceSystemd, Name: name, State: model.EndFailed, EndedAt: at}, match: match}
	}
	renew, backup := idleService{name: "certbot-renew", also: []string{"certbot-renew.service"}, failed: true}, idleService{name: "backup-certbot", also: []string{"backup-certbot.service"}, failed: true}
	for _, tt := range []struct {
		what  string
		list  []idleService
		exact bool
		only  []string // the services whose logs are read
		want  []string
	}{
		{"two", []idleService{renew, backup}, false, []string{"certbot-renew", "backup-certbot"}, []string{"certbot-renew.service"}},
		{"with --exact", []idleService{renew}, true, nil, nil},
		{"part of a word", []idleService{{name: "certbots", failed: true}, {name: "certbotd-x", failed: true}}, false, nil, nil},
		{"one connection's, and macOS's", []idleService{{name: "certbot@7-10.0.0.5:22-10.0.0.7:5022", failed: true}, {name: "com.apple.certbot", failed: true}}, false, nil, nil},
		{"stopped", []idleService{{name: "certbot-renew"}}, false, nil, nil},
	} {
		stubIdle(t, tt.list...)
		var only []string
		if tt.only != nil {
			searchSystem = func(s search) results {
				if only = s.only; s.exact || !s.soon || !s.called {
					t.Errorf("%s: searched for %+v", tt.what, s)
				}
				// A crash of something else with the word isn't a service's.
				return results{found: []found{end("certbot-renew.service", matchWord), end("certbot-old.service", matchWord)}}
			}
		}
		list, _ := Failed("certbot", tt.exact, false)
		var got []string
		for _, e := range list {
			got = append(got, e.Name)
		}
		if !slices.Equal(got, tt.want) || !slices.Equal(only, tt.only) {
			t.Errorf("%s: %q, logs of %q read; want %q, %q", tt.what, got, only, tt.want, tt.only)
		}
	}
}

// With names everything that isn't running is explained, what ended badly
// first, each once, though something else of the name runs.
func TestDownNamed(t *testing.T) {
	stubIdle(t)
	endedContainers = func(string, bool) ([]procpkg.EndedContainer, error) { return nil, nil }
	asked := map[string]bool{}
	ago := func(name string, state model.EndState, hours int, match int) found {
		e := model.Ending{Type: model.SourceSystemd, Name: name, State: state}
		if hours > 0 {
			e.EndedAt = time.Now().Add(-time.Duration(hours) * time.Hour)
		}
		f := found{Ending: e, match: match}
		f.more = func(e *model.Ending) {
			if e.Cmdline = "full"; name == "asked.service" {
				e.State = model.EndStopped
			}
		}
		return f
	}
	every := []found{ago("web.service", model.EndStopped, 1, matchExact), ago("web-job.service", model.EndFailed, 30, matchWord), ago("web-api.service", model.EndKilled, 3, matchWord),
		ago("asked.service", model.EndFailed, 2, matchPart), ago("web-new.service", model.EndNotStarted, 0, matchWord)}
	searchSystem = func(s search) results {
		if asked[s.name] = true; !s.beside || s.soon || s.exact {
			t.Errorf("searched for %+v", s)
		}
		switch s.name {
		case "web":
			return results{found: slices.Clone(every), notes: []string{"sudo shows more"}}
		case "api":
			return results{found: []found{ago("web-api.service", model.EndKilled, 3, matchWord)}, notes: []string{"sudo shows more"}}
		}
		return results{}
	}
	look := func(since time.Time, all bool, names ...string) (got []string, full int, r Report, known []bool) {
		r, known = DownNamed(names, false, all, since)
		for _, e := range r.Endings {
			got = append(got, e.Name)
			if e.Cmdline != "" {
				full++
			}
		}
		return got, full, r, known
	}
	got, _, r, known := look(time.Time{}, false, "web", " api ", "gone")
	want := []string{"web-api.service", "web-job.service", "web.service", "web-new.service", "asked.service"}
	if !slices.Equal(got, want) || !slices.Equal(known, []bool{true, true, false}) || !slices.Equal(r.Notes, []string{"sudo shows more"}) || !asked["api"] {
		t.Errorf("DownNamed = %q, known %v, notes %q; want %q", got, known, r.Notes, want)
	}
	// With a time, what has none or an earlier one is left out, but is known.
	since := time.Now().Add(-90 * time.Minute)
	want = []string{"web.service"}
	if !since.After(BootTime()) { // the whole time the system has been up
		want = append(want, "web-new.service")
	}
	if got, _, _, known = look(since, false, "web"); !slices.Equal(got, want) || !known[0] {
		t.Errorf("since 90 minutes ago: %q, known %v; want %q", got, known, want)
	}
	// Many: the first have their details.
	every = nil
	for i := range MaxFull + 3 {
		every = append(every, ago("web-"+string(rune('a'+i))+".service", model.EndFailed, 1, matchWord))
	}
	if got, full, r, _ := look(time.Time{}, false, "web"); len(got) != MaxFull+3 || full != MaxFull || len(r.Notes) != 2 {
		t.Errorf("%d found, %d in full, notes %q", len(got), full, r.Notes)
	}
	if _, full, r, _ := look(time.Time{}, true, "web"); full != MaxFull+3 || len(r.Notes) != 1 {
		t.Errorf("with all: %d in full, notes %q", full, r.Notes)
	}
}
