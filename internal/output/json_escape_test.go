package output

import (
	"encoding/json"
	"strings"
	"testing"
)

// JSON often goes to a terminal: what the text views escape is written as \u
// escapes, and reads back as the same text.
func TestMarshalJSONEscapesTerminalText(t *testing.T) {
	name := "a\u009b31mb\x7fc\u202egpj\U000e0041<&>"
	out, err := MarshalJSON(map[string]string{"Name": name})
	if err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{"\u009b", "\x7f", "\u202e", "\U000e0041"} {
		if strings.Contains(out, raw) {
			t.Errorf("JSON holds %q raw: %s", raw, out)
		}
	}
	for _, esc := range []string{`\u009b`, `\u007f`, `\u202e`, `\udb40\udc41`, "<&>"} {
		if !strings.Contains(out, esc) {
			t.Errorf("JSON lacks %s: %s", esc, out)
		}
	}
	var back map[string]string
	if err := json.Unmarshal([]byte(out), &back); err != nil || back["Name"] != name {
		t.Errorf("round trip = %q, %v; want %q", back["Name"], err, name)
	}
}
