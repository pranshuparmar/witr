package target

import "testing"

// Restart Manager is given a path without the \\?\ prefix, and a long one is
// shortened through it; a UNC path keeps its two leading backslashes.
func TestWin32AndExtendedPaths(t *testing.T) {
	for _, c := range []struct{ extended, plain string }{
		{`\\?\C:\dir\f.txt`, `C:\dir\f.txt`},
		{`\\?\UNC\srv\share\f.txt`, `\\srv\share\f.txt`},
	} {
		if got := win32Path(c.extended); got != c.plain {
			t.Errorf("win32Path(%q) = %q, want %q", c.extended, got, c.plain)
		}
		if got := win32Path(c.plain); got != c.plain {
			t.Errorf("win32Path(%q) = %q, want it unchanged", c.plain, got)
		}
		if got := extendedPath(c.plain); got != c.extended {
			t.Errorf("extendedPath(%q) = %q, want %q", c.plain, got, c.extended)
		}
	}
	if got := win32Path(`\\?\unc\srv\share\f.txt`); got != `\\srv\share\f.txt` {
		t.Errorf(`win32Path of a lower-case \\?\unc\ path = %q, want \\srv\share\f.txt`, got)
	}
}
