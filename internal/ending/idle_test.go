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
		list, late := Failed(tt.name, false)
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
	list, late := Failed("redis", true)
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
	if list, _ := Failed("redis", true); len(list) > 0 {
		t.Errorf("one that finished is said to have failed: %+v", list)
	}
}
