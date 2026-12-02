//go:build windows

package proc

import (
	"reflect"
	"testing"
)

// On Windows, command lines split as programs split their own
// (CommandLineToArgvW), backslashes before a quote included.
func TestSplitCommandLineWindows(t *testing.T) {
	tests := []struct {
		cmdline string
		want    []string
	}{
		{`"C:\Program Files\nodejs\node.exe" C:\Users\me\AppData\Roaming\npm\node_modules\pm2\lib\Daemon.js`,
			[]string{`C:\Program Files\nodejs\node.exe`, `C:\Users\me\AppData\Roaming\npm\node_modules\pm2\lib\Daemon.js`}},
		{`app.exe "a b" c`, []string{"app.exe", "a b", "c"}},
		{`app.exe a\"b`, []string{"app.exe", `a"b`}},
		{`app.exe "C:\dir\\" next`, []string{"app.exe", `C:\dir\`, "next"}},
		{`app.exe O'Brien`, []string{"app.exe", "O'Brien"}},
	}
	for _, tt := range tests {
		if got := SplitCommandLine(tt.cmdline); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("SplitCommandLine(%q) = %q, want %q", tt.cmdline, got, tt.want)
		}
	}
}
