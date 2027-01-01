package target

import (
	"runtime"
	"slices"
	"testing"
)

type serviceFitCase struct {
	service, name string
	want          Fit
}

// A service is found by the names that find it when it isn't running, also when
// its program is called something else.
func TestServiceFit(t *testing.T) {
	// More often a PID, a port or a user's number.
	numbers := []serviceFitCase{
		{"user@1000", "1000", NoFit},
		{"sshd@3-10.0.0.1:22-10.0.0.2:5123", "22", NoFit},
		{"example.org.1000", "1000", NoFit},
		{"1000", "1000", IsName},
		{"user@1000", "user@1000", IsName},
	}
	if runtime.GOOS != "darwin" {
		checkServiceFit(t, append(numbers, []serviceFitCase{
			{"w2-quokka-sync", "w2-quokka-sync", IsName},
			{"w2-quokka-sync", "W2-Quokka-Sync.service", IsName},
			{"w2-quokka-sync", "quokka", NameWord},
			{"w2-quokka-sync", "quokka-sync", NameWord},
			{"w2-quokka-sync", "quok", NameStart},
			{"w2-quokka-sync", "okka", NoFit},
			{"w2-quokka-sync", "", NoFit},
			{"w2-quokka-sync", ".service", NoFit},
		}...))
	}
	old := serviceCalled
	t.Cleanup(func() { serviceCalled = old })
	serviceCalled = jobCalled
	checkServiceFit(t, append(numbers, []serviceFitCase{
		{"com.example.Zebra-server", "com.example.zebra-server", IsName},
		{"com.example.Zebra-server", "zebra-server", IsName},
		{"com.example.Zebra-server", "zebra", NameWord},
		{"com.example.Zebra-server", "example", NameWord},
		{"com.example.Zebra-server", "com", NoFit},
		{"com.example.Zebra-server", "ebra", NoFit},
		{"example.zebra", "example", NameWord},
		{"sh.brew.mysql@8.4", "mysql@8.4", IsName},
		{"sh.brew.mysql@8.4", "mysql", NameWord},
		{"com.apple.Finder", "com.apple.finder", IsName},
		{"com.apple.Finder", "finder", NoFit},
		{"com.apple.Finder", "apple", NoFit},
	}...))
}

func checkServiceFit(t *testing.T, tests []serviceFitCase) {
	t.Helper()
	for _, tt := range tests {
		if got := serviceFit(tt.service, tt.name); got != tt.want {
			t.Errorf("%s for %q: %v, want %v", tt.service, tt.name, got, tt.want)
		}
	}
}

func TestWithServices(t *testing.T) {
	old := runningServices
	t.Cleanup(func() { runningServices = old })
	asked := 0
	runningServices = func(alike func(string) bool) []Service {
		asked++
		var out []Service
		for _, s := range []Service{{"example.org.quokka-sync", []int{70}}, {"example.org.quokka", []int{80, 81}}, {"example.org.other", []int{90}}} {
			if alike(s.Name) {
				out = append(out, s)
			}
		}
		return out
	}
	both := []Found{{70, NameWord}, {80, NameWord}, {81, NameWord}}
	exact := "example.org.quokka"
	if runtime.GOOS == "darwin" {
		both, exact = []Found{{80, IsName}, {81, IsName}, {70, NameWord}}, "Quokka"
	}
	for _, tt := range []struct {
		name  string
		found []Found
		want  []Found
		asked int
	}{
		{"nothing else", nil, both, 1},
		{"a process called that", []Found{{5, NamePart}}, []Found{{5, NamePart}}, 0},
		{"one with it on its command line", []Found{{5, Argument}}, append(slices.Clone(both), Found{5, Argument}), 1},
		{"the service's own process, by its command line", []Found{{70, Argument}}, both, 1},
	} {
		asked = 0
		if got := withServices("quokka", tt.found); !slices.Equal(got, tt.want) || asked != tt.asked {
			t.Errorf("%s: %v, want %v; asked %d times", tt.name, got, tt.want, asked)
		}
	}
	if got := calledExactly(exact); !slices.Equal(got, []int{80, 81}) {
		t.Errorf("exactly %s: %v", exact, got)
	}
	if got := calledExactly("quok"); len(got) != 0 {
		t.Errorf("exactly a part: %v", got)
	}
}
