//go:build freebsd

package proc

import "testing"

// B2: jls prints its boolean dying parameter as false or true.
func TestJailDying(t *testing.T) {
	for v, want := range map[string]bool{"false": false, "true": true, "0": false, "1": true, "": false} {
		if jailDying(v) != want {
			t.Errorf("jailDying(%q) = %v", v, !want)
		}
	}
}
