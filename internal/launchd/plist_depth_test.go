//go:build darwin

package launchd

import (
	"strings"
	"testing"
)

// A StartCalendarInterval dict is parsed by a helper that consumes its own
// closing tag. The caller must balance the depth it counted on entry or every
// root key after the schedule is silently dropped.
func TestParsePlistXML_KeysAfterCalendarInterval(t *testing.T) {
	data := []byte(`<plist version="1.0"><dict>
	<key>Label</key><string>com.example.test</string>
	<key>StartCalendarInterval</key>
	<dict><key>Hour</key><integer>9</integer></dict>
	<key>Comment</key><string>after-schedule</string>
	<key>KeepAlive</key><true/>
	<key>ProgramArguments</key>
	<array><string>/usr/bin/test</string></array>
</dict></plist>`)

	info := &LaunchdInfo{}
	if err := parsePlistXML(data, info); err != nil {
		t.Fatalf("parsePlistXML: %v", err)
	}

	if info.Label != "com.example.test" {
		t.Errorf("Label = %q, want %q", info.Label, "com.example.test")
	}
	if info.Comment != "after-schedule" {
		t.Errorf("Comment after StartCalendarInterval = %q, want %q", info.Comment, "after-schedule")
	}
	if !info.KeepAlive {
		t.Error("KeepAlive after StartCalendarInterval was dropped")
	}
	if len(info.ProgramArguments) != 1 || info.ProgramArguments[0] != "/usr/bin/test" {
		t.Errorf("ProgramArguments after StartCalendarInterval = %q, want [/usr/bin/test]", info.ProgramArguments)
	}
	if info.StartCalendarInterval == "" {
		t.Error("StartCalendarInterval was not parsed")
	}
}

// witr parses `plutil -convert xml1` output, which writes dictionary keys
// sorted, so the keys that went missing in practice were the ones sorting after
// StartCalendarInterval.
func TestParsePlistXML_SortedKeysAfterCalendarInterval(t *testing.T) {
	data := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>KeepAlive</key>
	<true/>
	<key>Label</key>
	<string>com.example.backup</string>
	<key>ProgramArguments</key>
	<array>
		<string>/usr/local/bin/backup</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>StartCalendarInterval</key>
	<dict>
		<key>Hour</key>
		<integer>3</integer>
	</dict>
	<key>StartInterval</key>
	<integer>3600</integer>
	<key>WatchPaths</key>
	<array>
		<string>/etc/backup.conf</string>
	</array>
</dict>
</plist>
`)

	info := &LaunchdInfo{}
	if err := parsePlistXML(data, info); err != nil {
		t.Fatalf("parsePlistXML: %v", err)
	}
	if info.StartInterval != 3600 {
		t.Errorf("StartInterval after StartCalendarInterval = %d, want 3600", info.StartInterval)
	}
	if len(info.WatchPaths) != 1 || info.WatchPaths[0] != "/etc/backup.conf" {
		t.Errorf("WatchPaths after StartCalendarInterval = %q, want [/etc/backup.conf]", info.WatchPaths)
	}
	triggers := strings.Join(info.FormatTriggers(), "\n")
	for _, want := range []string{"StartInterval (every", "WatchPaths: /etc/backup.conf"} {
		if !strings.Contains(triggers, want) {
			t.Errorf("FormatTriggers() = %q, want it to include %q", triggers, want)
		}
	}
}
