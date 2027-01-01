package ending

import (
	"regexp/syntax"
	"slices"
	"strings"
	"testing"
)

// matches are texts that a pattern matches, each of its alternatives in turn.
func matches(re *syntax.Regexp) []string {
	switch re.Op {
	case syntax.OpLiteral:
		return []string{string(re.Rune)}
	case syntax.OpCharClass:
		return []string{string(re.Rune[:1])}
	case syntax.OpAnyChar, syntax.OpAnyCharNotNL:
		return []string{"x"}
	case syntax.OpStar, syntax.OpQuest, syntax.OpRepeat:
		return append([]string{""}, matches(re.Sub[0])...)
	case syntax.OpPlus, syntax.OpCapture:
		return matches(re.Sub[0])
	case syntax.OpAlternate:
		var all []string
		for _, sub := range re.Sub {
			all = append(all, matches(sub)...)
		}
		return all
	case syntax.OpConcat:
		all := []string{""}
		for _, sub := range re.Sub {
			var longer []string
			for _, head := range all {
				for _, tail := range matches(sub) {
					longer = append(longer, head+tail)
				}
			}
			all = longer
		}
		return all
	}
	return []string{""} // an end or a border of a word
}

// The quick look leaves out no line that a pattern matches: whoever adds a word
// to one adds it to troubles too.
func TestTroublesHasEveryWord(t *testing.T) {
	for name, pattern := range map[string]trouble{"complaint": complaint, "gist": gist, "inUse": inUse} {
		re, err := syntax.Parse(pattern.String(), syntax.Perl)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, l := range matches(re) {
			if !pattern.Regexp.MatchString(l) {
				continue // such as a word without the letter before it
			}
			n++
			if !mayComplain(l) || !mayComplain(strings.ToUpper(l)) {
				t.Errorf("%s matches %q, which has no word of troubles", name, l)
			}
		}
		if n < 5 {
			t.Errorf("%s: only %d texts tried", name, n)
		}
	}
	for _, l := range []string{"addreſs in uſe", "FAILED", "listening on :8080", "GET /health 200 in 3 ms"} {
		if want := complaint.Regexp.MatchString(l) || inUse.Regexp.MatchString(l); want && !mayComplain(l) {
			t.Errorf("%q is left out", l)
		}
	}
	if mayComplain("GET /health 200 in 3 ms") {
		t.Error("an ordinary line goes through every pattern")
	}
}

// BenchmarkComplaintInCleanOutput is what an ending's output costs when nothing
// in it went wrong.
func BenchmarkComplaintInCleanOutput(b *testing.B) {
	lines := make([]string, outputRead)
	for i := range lines {
		lines[i] = "2026-12-24T10:00:00Z INFO request served " + strings.Repeat("path=/api/v1/items status=200 took=3ms ", 10)
	}
	for b.Loop() {
		lastOutput(lines)
		takenPort(lines)
		Complaint(lines)
	}
}

func TestTakenPort(t *testing.T) {
	for line, want := range map[string]int{
		`2026/12/24 17:40:42 [emerg] 1162#1162: bind() to 0.0.0.0:80 failed (98: Address already in use)`:                                             80,
		`nginx: [emerg] bind() to [::]:443 failed (48: Address already in use)`:                                                                       443,
		`Error: listen EADDRINUSE: address already in use :::3000`:                                                                                    3000,
		`listen tcp :8080: bind: address already in use`:                                                                                              8080,
		`2026-12-24T17:40:42Z listen tcp 127.0.0.1:9090: bind: address already in use`:                                                                9090,
		`Warning: Could not create server TCP listening socket *:6379: bind: Address already in use`:                                                  6379,
		`HINT:  Is another postmaster already running on port 5432? If not, wait a few seconds and retry.`:                                            5432,
		`Web server failed to start. Port 8081 was already in use.`:                                                                                   8081,
		`Bind for 0.0.0.0:5433 failed: port is already allocated`:                                                                                     5433,
		`listen tcp :80: bind: Only one usage of each socket address (protocol/network address/port) is normally permitted.`:                          80,
		`Could not bind TCP port 80 because it is already in use by another process on this system (such as a web server).`:                           80,
		`Port 5000 is in use by another program. Either identify and stop that program, or start the server with a different port.`:                   5000,
		`[ERROR] [MY-010262] [Server] Do you already have another mysqld server running on port: 3306 ?`:                                              3306,
		`OSError: [Errno 98] Address already in use`:                                                                                                  0,
		`main.go:23: listen tcp :8080: bind: address already in use`:                                                                                  8080,
		`server.js:12:9 Error: listen EADDRINUSE: address already in use :::3000`:                                                                     3000,
		`/srv/app/app.py:45: [Errno 48] Address already in use`:                                                                                       0,
		`at Server.java(1123) Address already in use`:                                                                                                 0,
		`connect to pay.example.com:8443: address already in use`:                                                                                     8443,
		`Error: listen EADDRINUSE: address already in use ::1:3000`:                                                                                   3000,
		`Error: listen EADDRINUSE: address already in use 2001:db8::25:3000`:                                                                          3000,
		`listen tcp [::1]:8080: bind: address already in use`:                                                                                         8080,
		`listen tcp [2001:db8::25]:8080: bind: address already in use`:                                                                                8080,
		`listen tcp [fe80::1%eth0]:8080: bind: address already in use`:                                                                                8080,
		`time="2026-12-24T10:00:00+05:30" level=fatal msg="listen tcp :8080: bind: address already in use"`:                                           8080,
		`{"level":"fatal","caller":"etcdmain/etcd.go:204","error":"listen tcp 127.0.0.1:2379: bind: address already in use","addr":"127.0.0.1:2380"}`: 2379,
		"\x1b[90m10:05AM\x1b[0m \x1b[1mmain.go:23\x1b[0m\x1b[36m >\x1b[0m listen tcp :8080: bind: address already in use":                             8080,
		`2026-12-24 10:00:00.123 | ERROR    | app.server:run:45 - [Errno 98] Address already in use`:                                                  0,
		`[Errno 98] error while attempting to bind on address ('127.0.0.1', 8000): address already in use`:                                            8000,
		`listen tcp shop.example.pl:8080: bind: address already in use`:                                                                               8080,
		`Address already in use - bind(2) for "127.0.0.1" port 3000 (Errno::EADDRINUSE)`:                                                              3000,
		`{"level":50,"err":{"code":"EADDRINUSE","address":"::","port":3000},"msg":"listen EADDRINUSE: address already in use :::3000"}`:               3000,
		`{"level":50,"msg":"address already in use"}`:                                                                                                 0,
		`proxy of 10.0.0.1:9000: bind() to 0.0.0.0:80 failed (98: Address already in use), then 10.0.0.2:9000`:                                        80,
		`listen tcp web:8080: bind: address already in use`:                                                                                           8080,
		`worker:12 address already in use`:                                                                                                            0,
		`listening on ":9090": address already in use`:                                                                                                9090,
		`port 8080 will be used`:                                          0,
		`17:40:42 connection to 10.0.0.1:5432 refused`:                    0,
		`could not bind IPv4 address "127.0.0.1": Address already in use`: 0,
	} {
		if got, _ := takenPort([]string{"starting", line}); got != want {
			t.Errorf("%s: port %d, want %d", line, got, want)
		}
	}
}

func TestKeyLines(t *testing.T) {
	trace := []string{"Traceback (most recent call last):", "  File a", "  File b", "OSError: [Errno 98] Address already in use"}
	if got, skipped := KeyLines(trace, 3); skipped || !slices.Equal(got, trace[1:]) {
		t.Errorf("a trace's end is what counts: %q", got)
	}
	golang := []string{"listening", "panic: runtime error: nil map", "", "goroutine 1 [running]:", "main.main()", "\t/src/main.go:7", "exit status 2"}
	got, skipped := KeyLines(golang, 3)
	if !skipped || got[0] != golang[1] || len(got) != 3 {
		t.Errorf("the panic is what counts: %q %v", got, skipped)
	}
	plain := []string{"a", "b", "c", "d"}
	if got, skipped := KeyLines(plain, 2); skipped || !slices.Equal(got, plain[2:]) {
		t.Errorf("without a complaint, the last lines: %q", got)
	}
	certbot := []string{"Could not bind TCP port 80 because it is already in use by another process", "All renewals failed:", "  shop (failure)", "1 renew failure(s)"}
	if got, skipped := KeyLines(certbot, 3); !skipped || got[0] != certbot[0] || Complaint(got) != 0 {
		t.Errorf("a port in use says more than what follows from it: %q %v", got, skipped)
	}
	early := []string{"ERROR: config missing", "cleaning up", "done", "bye"}
	if got, _ := KeyLines(early, 2); got[0] != early[0] || got[1] != "bye" {
		t.Errorf("an earlier complaint comes first: %q", got)
	}
}

func TestLastOutput(t *testing.T) {
	long := strings.Repeat("é", 400)
	out, _ := lastOutput([]string{"", "a \r\n", "  ", long})
	if len(out) != 2 || out[0] != "a" || len(out[1]) > outputWidth+3 || !strings.HasSuffix(out[1], "é…") {
		t.Errorf("%d lines: %q", len(out), out)
	}
}

// What says the most is kept, however long the trace below it is.
func TestLastOutputOfALongTrace(t *testing.T) {
	lines := []string{"listening", "Exception in thread \"main\" java.net.BindException: Address already in use"}
	for i := range 60 {
		lines = append(lines, "\tat com.example.Server.handleError(Server.java:"+itoa(i)+")")
	}
	out, gap := lastOutput(lines)
	if len(out) != outputLines || out[0] != lines[1] || out[len(out)-1] != lines[len(lines)-1] || !gap {
		t.Errorf("%d lines, from %q to %q", len(out), out[0], out[len(out)-1])
	}
	if out, gap := lastOutput(append(lines, "fatal: lost the database")); gap || out[len(out)-1] != "fatal: lost the database" {
		t.Errorf("a program that went on and said why it ended: from %q, gap %v", out[0], gap)
	}
	if out, gap := lastOutput(append([]string{lines[1]}, slices.Repeat([]string{"served a page"}, 60)...)); !gap || out[0] != lines[1] {
		t.Errorf("one that didn't say: from %q, gap %v", out[0], gap)
	}
}

// Lines of a trace say less than what it is about, whatever names are in them.
func TestTraceLines(t *testing.T) {
	for l, want := range map[string]bool{
		"\tat com.example.ErrorHandler.fail(ErrorHandler.java:12)": true, `  File "/srv/app/error.py", line 3, in fail`: true,
		"main.(*Server).handleError(0xc0000b2000, {0x1, 0x2})": true, "goroutine 7 [running]:": true, "created by net/http.(*Server).Serve in goroutine 1": true,
		"Emitted 'error' event on Server instance at:": true, "Caused by: java.net.ConnectException: Connection refused": false,
		"ERROR: could not connect (timeout)": false, "exit status 2": false,
	} {
		if got := traced.MatchString(l); got != want {
			t.Errorf("%q: %v", l, got)
		}
	}
}
