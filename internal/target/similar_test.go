package target

import (
	"reflect"
	"slices"
	"testing"
)

func TestMisspelt(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		typed, word string
		distance    int
		ok          bool
	}{
		{"ngnix", "nginx", 1, true},
		{"nginxx", "nginx", 1, true},
		{"nodee", "node", 1, true},
		{"nde", "node", 0, false},
		{"node", "code", 0, false},
		{"mail", "main", 0, false},
		{"zhs", "zsh", 1, true},
		{"szh", "zsh", 1, true},
		{"zsk", "zsh", 0, false},
		{"docker", "locker", 0, false},
		{"dicker", "docker", 1, true},
		{"odcker", "docker", 1, true},
		{"postgers", "postgres", 1, true},
		{"psotgers", "postgres", 2, true},
		{"rabitmq", "rabbitmq", 1, true},
		{"redis", "redis", 0, false},
		{"8080", "8081", 0, false},
		{"ab", "abc", 0, false},
		{"münchen", "munchen", 1, true},
		// Part by part, when names have several.
		{"com.apple.sshd", "com.apple.sbd", 0, false},
		{"com.apple.findr", "com.apple.finder", 1, true},
		{"com.aplpe.findr", "com.apple.finder", 2, true},
		{"com.aplpe.fidr", "com.apple.finder", 0, false}, // three mistakes
		{"com.example.db1", "com.example.db2", 0, false},
		{"com.example.main", "com.example.mail", 0, false},
		{"com.example", "com.example.db", 0, false},
		{"server.sj", "server.js", 1, true},
		{"8.8.8.8", "8.8.4.4", 0, false},
	} {
		if d, ok := Misspelt(tc.typed, tc.word); ok != tc.ok || ok && d != tc.distance {
			t.Errorf("Misspelt(%q, %q) = %d, %v, want %d, %v", tc.typed, tc.word, d, ok, tc.distance, tc.ok)
		}
	}
	if d, ok := Near("prt", "port"); !ok || d != 1 {
		t.Errorf("Near(prt, port) = %d, %v", d, ok)
	}
	if _, ok := Near("pt", "port"); ok {
		t.Error("Near(pt, port) is true: two letters are the start of too much")
	}
}

// Every suggested name must be one that a lookup answers with the processes
// it stands for.
func TestSimilarNamesAreFound(t *testing.T) {
	t.Parallel()
	candidates := []Candidate{
		{PID: 10, Names: []string{"nginx"}, Cmdline: "nginx: master process"},
		{PID: 11, Names: []string{"-bash"}},
		{PID: 12, Names: []string{"python3.12"}, Cmdline: "python3.12 /srv/collector.py"},
		{PID: 13, Names: []string{"CodeSigningHelper"}},
		{PID: 14, Names: []string{"Google Chrome", "Google Chrome Beta"}},
		{PID: 15, Names: []string{"next-server (v14)"}},
		{PID: 16, Names: []string{"notepad.exe"}},
		{PID: 17, Names: []string{"postgres: walwriter"}},
		{PID: 18, Names: []string{"İstanbul"}},
		{PID: 19, Names: []string{"nginx"}},
		{PID: 20, Names: []string{"Claude Helper (Renderer)"}},
		{PID: 21, Names: []string{"Claude Helper"}},
	}
	for typed, want := range map[string]Like{
		"ngnix":                     {Name: "nginx", PIDs: []int{10}, Whole: true}, // 19 is left out
		"bsah":                      {Name: "bash", PIDs: []int{11}, Whole: true},
		"pyhton":                    {Name: "python", PIDs: []int{12}, Whole: true},
		"pyhton3.12":                {Name: "python3.12", PIDs: []int{12}, Whole: true},
		"colector.py":               {Name: "collector.py", PIDs: []int{12}, Whole: true},
		"signnig":                   {Name: "Signing", PIDs: []int{13}, Word: true},
		"chorme":                    {Name: "Chrome", PIDs: []int{14}, Word: true},
		"nxet-server":               {Name: "next-server", PIDs: []int{15}, Whole: true},
		"notpead":                   {Name: "notepad", PIDs: []int{16}, Whole: true},
		"postrges":                  {Name: "postgres", PIDs: []int{17}, Whole: true},
		"-bsah":                     {Name: "bash", PIDs: []int{11}, Whole: true},
		"claude helper (rendererr)": {Name: "Claude Helper (Renderer)", PIDs: []int{20}, Whole: true},
		"claude heper":              {Name: "Claude Helper", PIDs: []int{20, 21}, Whole: true},
	} {
		got := Similar(typed, candidates, map[int]bool{19: true}, nil, Way{})
		if len(got) != 1 {
			t.Errorf("Similar(%q) = %v, want %v", typed, got, want)
			continue
		}
		got[0].Distance = 0
		if !reflect.DeepEqual(got[0], want) {
			t.Errorf("Similar(%q) = %v, want %v", typed, got[0], want)
		}
		for _, pid := range got[0].PIDs {
			for _, c := range candidates {
				if fit := FitOf(got[0].Name, c); c.PID == pid && !fit.Explains() {
					t.Errorf("a lookup of %q, suggested for %q, doesn't find %v", got[0].Name, typed, c)
				}
			}
		}
	}
	if got := Similar("nothing", candidates, nil, nil, Way{}); len(got) != 0 {
		t.Errorf("Similar(nothing) = %v", got)
	}
}

// With --exact a name has to be one that --exact finds, and a word of a name
// isn't.
func TestSimilarExact(t *testing.T) {
	t.Parallel()
	candidates := []Candidate{
		{PID: 10, Names: []string{"python3.12", "Python App"}, App: "Python App"},
		{PID: 11, Names: []string{"Google Chrome"}},
		{PID: 12, Names: []string{"nginx"}},
		// The app's name is another process's own, which --exact goes by.
		{PID: 13, Names: []string{"browser", "Web Browser"}, App: "Web Browser"},
		{PID: 14, Names: []string{"Web Browser"}},
	}
	for typed, want := range map[string]string{
		"pyhton3.12": "python3.12", "pyhton": "", "pyhton app": "Python App", "web borwser": "Web Browser", "chrmoe": "", "google chrmoe": "Google Chrome", "ngnix": "nginx",
	} {
		got := ""
		for _, l := range Similar(typed, candidates, nil, nil, Way{Exact: true}) {
			got += l.Name
			if len(l.PIDs) != 1 {
				t.Errorf("Similar(%q) finds %v", typed, l.PIDs)
			}
		}
		if got != want {
			t.Errorf("Similar(%q) with --exact = %q, want %q", typed, got, want)
		}
	}
	if got, ok := Called("python", candidates, nil, nil, Way{Exact: true}); ok {
		t.Errorf("Called(python) with --exact = %v", got)
	}
	if got, _ := Called("web browser", candidates, nil, nil, Way{Exact: true}); !slices.Equal(got.PIDs, []int{14}) {
		t.Errorf("Called(web browser) with --exact = %v, want the process of that name alone", got)
	}
	if got, _ := Called("Python3.12", candidates, nil, nil, Way{Exact: true}); len(got.PIDs) != 1 {
		t.Errorf("Called(Python3.12) with --exact = %v, want one", got)
	}
}

// A lookup explains the processes a name fits closest, so those are the ones
// a suggestion counts, and one spelling is always the same.
func TestSimilarCountsAnswers(t *testing.T) {
	t.Parallel()
	candidates := []Candidate{
		{PID: 1, Names: []string{"dock helper"}},
		{PID: 2, Names: []string{"com.apple.dock.extra"}},
		{PID: 3, Names: []string{"Dock"}},
		{PID: 4, Names: []string{"apple.two"}},
		{PID: 5, Names: []string{"Apple One"}},
	}
	for _, backwards := range []bool{false, true} {
		if backwards {
			slices.Reverse(candidates)
		}
		for typed, want := range map[string]struct {
			name  string
			pids  int
			whole bool
		}{"dokc": {"Dock", 1, true}, "aplpe": {"Apple", 3, false}} {
			got := Similar(typed, candidates, nil, nil, Way{})
			if len(got) != 1 || got[0].Name != want.name || len(got[0].PIDs) != want.pids || got[0].Whole != want.whole {
				t.Errorf("Similar(%q) = %+v, want %+v", typed, got, want)
			}
		}
	}
}

// witr all lists every process that has the name in its own, so that is what
// its suggestions count.
func TestSimilarForAList(t *testing.T) {
	t.Parallel()
	candidates := []Candidate{
		{PID: 1, Names: []string{"checkout"}},
		{PID: 2, Names: []string{"checkout"}},
		{PID: 3, Names: []string{"checkout-helper"}},
		{PID: 4, Names: []string{"java"}, Cmdline: "java -jar checkout.jar"},
	}
	for _, tc := range []struct {
		way   Way
		pids  []int
		whole bool
	}{{Way{}, []int{1, 2}, true}, {Way{List: true}, []int{1, 2, 3}, false}, {Way{List: true, Exact: true}, []int{1, 2}, true}} {
		got := Similar("chekcout", candidates, nil, nil, tc.way)
		if len(got) != 1 || !slices.Equal(got[0].PIDs, tc.pids) || got[0].Whole != tc.whole {
			t.Errorf("Similar(chekcout) for %+v = %+v, want %v", tc.way, got, tc.pids)
		}
		called, ok := Called("checkout", candidates, nil, nil, tc.way)
		if !ok || !slices.Equal(called.PIDs, tc.pids) || called.Whole != tc.whole {
			t.Errorf("Called(checkout) for %+v = %+v, want %v", tc.way, called, tc.pids)
		}
	}
}

// A running service is found by its name too, when no process is called that.
func TestSimilarServices(t *testing.T) {
	t.Parallel()
	candidates := []Candidate{
		{PID: 1, Names: []string{"systemd"}},
		{PID: 10, Names: []string{"node"}, Cmdline: "node /srv/server.js"},
		{PID: 11, Names: []string{"nginx"}},
		{PID: 12, Names: []string{"nginx"}},
		{PID: 13, Names: []string{"shop-helper"}},
	}
	services := func(alike func(string) bool) []Service {
		return slices.DeleteFunc([]Service{{"Shop", []int{10}}, {"nginx", []int{11}}, {"main", []int{13}}}, func(s Service) bool { return !alike(s.Name) })
	}
	for _, tc := range []struct {
		typed string
		way   Way
		want  *Like
	}{
		{"shpo", Way{}, &Like{Name: "Shop", PIDs: []int{10}, Whole: true, Service: true}},
		{"shpo.service", Way{}, &Like{Name: "Shop", PIDs: []int{10}, Whole: true, Service: true}},
		{"shpo", Way{Exact: true}, &Like{Name: "Shop", PIDs: []int{10}, Whole: true, Service: true}},
		{"shpo", Way{List: true}, &Like{Name: "Shop", PIDs: []int{10, 13}, Service: true}},
		{"ngnix", Way{}, &Like{Name: "nginx", PIDs: []int{11, 12}, Whole: true}}, // as the lookup, by the processes
		{"mail.service", Way{}, nil}, // .service doesn't make the name long
		{"mail", Way{}, nil},
	} {
		got := Similar(tc.typed, candidates, nil, services, tc.way)
		if tc.want == nil {
			if len(got) > 0 {
				t.Errorf("Similar(%q) = %+v, want nothing", tc.typed, got)
			}
			continue
		}
		if len(got) == 1 {
			got[0].Distance = 0
		}
		if !reflect.DeepEqual(got, []Like{*tc.want}) {
			t.Errorf("Similar(%q) for %+v = %+v, want %+v", tc.typed, tc.way, got, *tc.want)
		}
	}
	if got, ok := Called("shop", candidates, nil, services, Way{}); !ok || !got.Service || !slices.Equal(got.PIDs, []int{10}) {
		t.Errorf("Called(shop) = %+v, %v", got, ok)
	}
	if got, ok := Called("nginx", candidates, nil, services, Way{}); !ok || got.Service || !slices.Equal(got.PIDs, []int{11, 12}) {
		t.Errorf("Called(nginx) = %+v, %v", got, ok)
	}
	if got, ok := Called("mail", candidates, nil, services, Way{}); ok {
		t.Errorf("Called(mail) = %+v", got)
	}
}

// A launchd job goes by the last part of its label too, unless it's one of
// Apple's: that is what people type.
func TestSimilarJobs(t *testing.T) {
	old := serviceCalled
	t.Cleanup(func() { serviceCalled = old })
	serviceCalled = jobCalled
	candidates := []Candidate{
		{PID: 1, Names: []string{"launchd"}},
		{PID: 10, Names: []string{"python3"}, Cmdline: "python3 /srv/bill.py"},
		{PID: 11, Names: []string{"ssh-agent"}},
		{PID: 12, Names: []string{"python3"}},
		{PID: 13, Names: []string{"quokkad"}},
		{PID: 14, Names: []string{"beam.smp"}},
		{PID: 15, Names: []string{"python3"}},
		{PID: 16, Names: []string{"python3"}},
	}
	services := func(alike func(string) bool) []Service {
		return slices.DeleteFunc([]Service{
			{"com.example.billrunner", []int{10}}, {"com.example.agent", []int{12}}, {"com.apple.quokkad", []int{13}},
			{"sh.brew.rabbitmq@4.1", []int{14}}, {"com.example.importer", []int{15}}, {"org.example.importer", []int{16}}, {"com.example.1000", []int{16}},
		}, func(s Service) bool { return !alike(s.Name) })
	}
	job := func(name string, pids ...int) *Like { return &Like{Name: name, PIDs: pids, Whole: true, Service: true} }
	for _, tc := range []struct {
		typed string
		way   Way
		want  *Like
	}{
		{"billruner", Way{}, job("billrunner", 10)},
		{"BillRuner", Way{Exact: true}, job("billrunner", 10)},
		{"billruner", Way{List: true}, job("billrunner", 10)},
		{"com.example.billruner", Way{}, job("com.example.billrunner", 10)},
		{"rabbitmq@4.2", Way{}, job("rabbitmq@4.1", 14)},
		{"improter", Way{}, job("importer", 15, 16)},
		{"qoukkad", Way{}, &Like{Name: "quokkad", PIDs: []int{13}, Whole: true}}, // the process
		{"com.apple.qoukkad", Way{}, job("com.apple.quokkad", 13)},
		// A lookup finds the process with that word in its name, not the job.
		{"agnet", Way{}, &Like{Name: "agent", PIDs: []int{11}, Word: false}},
	} {
		got := Similar(tc.typed, candidates, nil, services, tc.way)
		if len(got) == 1 {
			got[0].Distance = 0
		}
		if !reflect.DeepEqual(got, []Like{*tc.want}) {
			t.Errorf("Similar(%q) for %+v = %+v, want %+v", tc.typed, tc.way, got, *tc.want)
		}
	}
	for name, want := range map[string][]int{
		"billrunner": {10}, "com.example.billrunner": {10}, "Importer": {15, 16}, "ssh-agent": {11},
		"agent": nil, // the process found isn't called that
		"1000":  nil, // more often a PID or a port
	} {
		if got, ok := Called(name, candidates, nil, services, Way{}); ok != (want != nil) || !slices.Equal(got.PIDs, want) {
			t.Errorf("Called(%s) = %+v, %v, want %v", name, got, ok, want)
		}
	}
}
