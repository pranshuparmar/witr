//go:build fixtures

package tui

import "github.com/pranshuparmar/witr/pkg/model"

// HelpEntry is one entry of the help as the playground's fixtures keep it.
type HelpEntry struct {
	Keys string `json:"keys"`
	Does string `json:"does"`
}

// HelpGroup is a group of them under its title.
type HelpGroup struct {
	Title string      `json:"title"`
	Keys  []HelpEntry `json:"keys"`
	Sorts []HelpEntry `json:"sorts,omitempty"`
}

// HelpScreens is the help of every screen: each tab's, the report's, the
// container view's and that of what isn't running.
func HelpScreens() map[string][]HelpGroup {
	screens := map[string]MainModel{
		"process":   {state: stateDetail},
		"container": {state: stateDetail, selectedContainer: &model.ContainerMatch{}},
		"ending":    {state: stateDetail, selectedEnding: &model.Ending{}},
	}
	for t, name := range tabNames {
		screens[name] = MainModel{activeTab: t}
	}
	entries := func(keys []helpKey) []HelpEntry {
		var out []HelpEntry
		for _, k := range keys {
			out = append(out, HelpEntry{k.keys, k.does})
		}
		return out
	}
	out := map[string][]HelpGroup{}
	for name, m := range screens {
		for _, s := range m.helpSections() {
			out[name] = append(out[name], HelpGroup{s.title, entries(s.keys), entries(s.sorts)})
		}
	}
	return out
}
