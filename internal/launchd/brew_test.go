package launchd

import (
	"slices"
	"testing"
)

func TestLabels(t *testing.T) {
	for label, want := range map[string][]string{
		"sh.brew.redis@8.2":       {"sh.brew.redis@8.2", "homebrew.mxcl.redis@8.2"},
		"homebrew.mxcl.redis@8.2": {"homebrew.mxcl.redis@8.2", "sh.brew.redis@8.2"},
		"com.example.sh.brew.db":  {"com.example.sh.brew.db"},
		"redis":                   {"redis"},
		"sh.brew.":                {"sh.brew."},
		"":                        {""},
	} {
		if got := Labels(label); !slices.Equal(got, want) {
			t.Errorf("Labels(%q) = %q, want %q", label, got, want)
		}
	}
}
