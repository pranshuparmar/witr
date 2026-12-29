package ending

import (
	"slices"
	"strings"
	"testing"
)

func TestTakenPort(t *testing.T) {
	for line, want := range map[string]int{
		`2026/12/24 17:40:42 [emerg] 1162#1162: bind() to 0.0.0.0:80 failed (98: Address already in use)`:                           80,
		`nginx: [emerg] bind() to [::]:443 failed (48: Address already in use)`:                                                     443,
		`Error: listen EADDRINUSE: address already in use :::3000`:                                                                  3000,
		`listen tcp :8080: bind: address already in use`:                                                                            8080,
		`2026-12-24T17:40:42Z listen tcp 127.0.0.1:9090: bind: address already in use`:                                              9090,
		`Warning: Could not create server TCP listening socket *:6379: bind: Address already in use`:                                6379,
		`HINT:  Is another postmaster already running on port 5432? If not, wait a few seconds and retry.`:                          5432,
		`Web server failed to start. Port 8081 was already in use.`:                                                                 8081,
		`Bind for 0.0.0.0:5433 failed: port is already allocated`:                                                                   5433,
		`listen tcp :80: bind: Only one usage of each socket address (protocol/network address/port) is normally permitted.`:        80,
		`Could not bind TCP port 80 because it is already in use by another process on this system (such as a web server).`:         80,
		`Port 5000 is in use by another program. Either identify and stop that program, or start the server with a different port.`: 5000,
		`[ERROR] [MY-010262] [Server] Do you already have another mysqld server running on port: 3306 ?`:                            3306,
		`OSError: [Errno 98] Address already in use`:                                                                                0,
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
	out := lastOutput([]string{"", "a \r\n", "  ", long})
	if len(out) != 2 || out[0] != "a" || len(out[1]) > outputWidth+3 || !strings.HasSuffix(out[1], "é…") {
		t.Errorf("%d lines: %q", len(out), out)
	}
}
