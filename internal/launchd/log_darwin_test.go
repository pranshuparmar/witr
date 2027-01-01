package launchd

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// A job's history read from its own lines of the log is the one that reading
// all of it gives.
func TestHistoriesOf(t *testing.T) {
	saved := logDir
	t.Cleanup(func() { logDir = saved })
	logDir = t.TempDir()
	line := func(sec, subject, text string) string {
		return "2026-12-24 23:10:" + sec + ".504281 (gui/501" + subject + ") <Notice>: " + text + "\n"
	}
	for name, text := range map[string]string{
		"launchd.log.1": line("10", "/com.example.web [70]", "Successfully spawned web[70] because speculative") +
			line("11", "/com.example.db [71]", "Successfully spawned db[71] because speculative") +
			line("12", "/application.com.example.App.1152.1153 [80]", "Successfully spawned App[80] because speculative") + "no entry, about com.example.web\n",
		"launchd.log": line("20", "/com.example.web [70]", "exited due to SIGKILL | sent by zsh[60905], ran for 10000ms") +
			line("21", "/com.example.db [71]", "exited due to exit(1), ran for 10000ms") +
			line("22", "", "Setting service com.example.db to disabled (initiated by launchctl[1]<-zsh[2])") +
			line("30", "/com.example.web [72]", "Successfully spawned web[72] because semaphore")[:90], // still being written
	} {
		if err := os.WriteFile(filepath.Join(logDir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	all := Histories(ReadLog(time.Time{}))
	if len(all) != 3 || len(all["gui/501/com.example.web"].Runs) == 0 || all["gui/501/com.example.db"].Disable == nil {
		t.Fatalf("the whole log: %+v", all)
	}
	for label, want := range map[string]int{"com.example.web": 1, "com.example.db": 1, "com.example.App": 1, "com.example": 3, "": 3, "org.example": 0} {
		got := HistoriesOf(label)
		if len(got) != want {
			t.Errorf("%q: %d jobs, want %d", label, len(got), want)
		}
		for key, h := range all {
			if strings.Contains(key, label) && !reflect.DeepEqual(got[key], h) {
				t.Errorf("%q: %s is %+v, want %+v", label, key, got[key], h)
			}
		}
	}
}
