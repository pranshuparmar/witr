//go:build freebsd

package proc

import (
	"os"
	"testing"
)

func TestParseJailOf(t *testing.T) {
	for _, c := range []struct {
		in, jid, name string
		ok            bool
	}{
		{"  3 witre2e-jail\n", "3", "witre2e-jail", true},
		{"0 -", "0", "-", true},
		{"12 my jail", "12", "my jail", true},
		{"", "", "", false},
		{"x y", "", "", false},
		{"1 a\n2 b", "", "", false},
	} {
		jid, name, ok := parseJailOf(c.in)
		if jid != c.jid || name != c.name || ok != c.ok {
			t.Errorf("parseJailOf(%q) = %q, %q, %v; want %q, %q, %v", c.in, jid, name, ok, c.jid, c.name, c.ok)
		}
	}
}

func TestPIDBelongsToContainerHost(t *testing.T) {
	// witr's own process runs on the host (jid 0), which belongs to no jail.
	if PIDBelongsToContainer(os.Getpid(), "0") {
		t.Error("a host process belongs to jail 0")
	}
}
