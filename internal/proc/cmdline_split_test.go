package proc

import (
	"reflect"
	"runtime"
	"testing"
)

// splitQuoted is the fallback for Windows command lines: double quotes group
// an argument, and an apostrophe is literal data.
func TestSplitQuoted(t *testing.T) {
	tests := []struct {
		name    string
		cmdline string
		want    []string
	}{
		{"quoted path with spaces", `python.exe "C:\Program Files\My App\main.py" --flag`, []string{"python.exe", `C:\Program Files\My App\main.py`, "--flag"}},
		{"apostrophe in an earlier argument is literal", `cmd.exe /c "C:\Users\O'Brien\app.exe" --arg`, []string{"cmd.exe", "/c", `C:\Users\O'Brien\app.exe`, "--arg"}},
		{"tabs separate too", "a\tb", []string{"a", "b"}},
		{"empty", "", nil},
		// An empty quoted argument is one, as CommandLineToArgvW reads it.
		{"empty quoted argument", `cmd.exe "" /c`, []string{"cmd.exe", "", "/c"}},
		{"empty quoted last", `app.exe --name ""`, []string{"app.exe", "--name", ""}},
		{"quotes inside a word", `a"b c"d e`, []string{"ab cd", "e"}},
	}
	for _, tt := range tests {
		if got := splitQuoted(tt.cmdline); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: splitQuoted(%q) = %q, want %q", tt.name, tt.cmdline, got, tt.want)
		}
	}
}

func TestSplitCommandLine(t *testing.T) {
	if got := SplitCommandLine("   "); got != nil {
		t.Errorf("SplitCommandLine of blanks = %q, want nil", got)
	}
	if runtime.GOOS == "windows" {
		return // cmdline_split_windows_test.go
	}
	if got, want := SplitCommandLine(`node /usr/lib/node_modules/pm2/lib/Daemon.js`), []string{"node", "/usr/lib/node_modules/pm2/lib/Daemon.js"}; !reflect.DeepEqual(got, want) {
		t.Errorf("SplitCommandLine = %q, want %q", got, want)
	}
}
