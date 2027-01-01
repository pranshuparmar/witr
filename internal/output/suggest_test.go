package output

import "testing"

func TestQuoteWindows(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		word, want string
		can        bool
	}{
		{`nginx`, `nginx`, true},
		{`C:\app.log`, `C:\app.log`, true},
		{`--port`, `--port`, true},
		{`--port=80`, `--port=80`, true},
		{`-a.b`, `"-a.b"`, true},
		{`C:\My Apps\`, `"C:\My Apps\\"`, true},
		{`a & b`, `"a & b"`, true},
		{`1,2`, `"1,2"`, true},
		{`it's`, `"it's"`, true},
		{``, `""`, true},
		{`$(calc)`, `'$(calc)'`, false},
		{`%PATH%`, `'%PATH%'`, false},
		{`say "hi"`, `'say "hi"'`, false},
	} {
		if got := quoteWindows(tc.word); got != tc.want {
			t.Errorf("quoteWindows(%q) = %s, want %s", tc.word, got, tc.want)
		}
		if got := canQuoteWindows(tc.word); got != tc.can {
			t.Errorf("canQuoteWindows(%q) = %v", tc.word, got)
		}
	}
}
