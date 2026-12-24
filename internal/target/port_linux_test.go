package target

import (
	"errors"
	"maps"
	"testing"
)

// A hidden owner is still named by the user its socket belongs to.
func TestOwnerUnknownError(t *testing.T) {
	if err := ownerUnknownError(map[string]uint32{"1": noUID}); err != ErrSocketOwnerUnknown {
		t.Errorf("no known owner: %v, want the plain error", err)
	}
	err := ownerUnknownError(map[string]uint32{"1": 0, "2": 0, "3": 987654321})
	if !errors.Is(err, ErrSocketOwnerUnknown) {
		t.Fatalf("%v doesn't wrap ErrSocketOwnerUnknown", err)
	}
	if want := "socket found but owning process not detected; it belongs to 987654321, root"; err.Error() != want {
		t.Errorf("error = %q, want %q", err, want)
	}
}

// Only sockets whose local end is the port count: a connection to the port
// on another machine (a browser's to :443) doesn't make its owner the port's.
func TestMatchProcNet(t *testing.T) {
	const tcp = `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 00000000:1F90 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 101 1 0000000000000000 100 0 0 10 0
   1: 0100007F:1F90 0100007F:C350 01 00000000:00000000 00:00000000 00000000  1000        0 102 1 0000000000000000 20 4 30 10 -1
   2: 0A00020F:C351 5DB8D822:01BB 01 00000000:00000000 00:00000000 00000000  1001        0 103 1 0000000000000000 20 4 30 10 -1
   3: 0100007F:B814 0100007F:95BE 05 00000000:00000000 00:00000000 00000000     0        0 0 2 0000000000000000 20 4 30 10 -1
`
	const udp = `   sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode ref pointer drops
  10: 00000000:14E9 00000000:0000 07 00000000:00000000 00:00000000 00000000   107        0 201 2 0000000000000000 0
  11: 0A00020F:C352 5DB8D822:01BB 01 00000000:00000000 00:00000000 00000000  1001        0 202 2 0000000000000000 0
`
	tests := []struct {
		name          string
		table         string
		isTCP         bool
		port          int
		listenersOnly bool
		want          map[string]uint32
	}{
		{"TCP listener", tcp, true, 8080, true, map[string]uint32{"101": 1000}},
		{"TCP sockets using the port", tcp, true, 8080, false, map[string]uint32{"101": 1000, "102": 1000}},
		{"a client of :443 elsewhere", tcp, true, 443, false, map[string]uint32{}},
		{"a connection's own local port", tcp, true, 0xC351, false, map[string]uint32{"103": 1001}},
		{"a closed connection no process holds", tcp, true, 0xB814, false, map[string]uint32{}},
		{"UDP bound", udp, false, 5353, true, map[string]uint32{"201": 107}},
		{"a QUIC client of :443 elsewhere", udp, false, 443, false, map[string]uint32{}},
	}
	for _, tc := range tests {
		got := map[string]uint32{}
		matchProcNet(tc.table, tc.isTCP, tc.port, tc.listenersOnly, got)
		if !maps.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}
