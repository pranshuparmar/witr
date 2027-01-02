//go:build readmeimages

package tui

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/pranshuparmar/witr/pkg/model"
)

// TestReadmeDashboard draws the dashboard of the playground's webbox for the
// README's pictures. draw.mjs runs it as a test of internal/tui.
func TestReadmeDashboard(t *testing.T) {
	ms, err := strconv.ParseInt(os.Getenv("README_NOW"), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	now := time.UnixMilli(ms).UTC()
	time.Local = time.UTC
	raw, err := os.ReadFile("../../docs/worlds/webbox.json")
	if err != nil {
		t.Fatal(err)
	}
	raw = bytes.ReplaceAll(raw, []byte("deploy"), []byte("pranshu")) // its user, as in draw.mjs
	var w struct {
		MemTotalBytes uint64
		Processes     []struct {
			PID, PPID              int
			Command, Cmdline, User string
			CPUPercent             float64
			StartedAgo             float64
			Memory                 struct{ RSS uint64 }
		}
	}
	if err := json.Unmarshal(raw, &w); err != nil {
		t.Fatal(err)
	}
	var ps []model.Process
	by := map[int]model.Process{}
	for _, p := range w.Processes {
		q := model.Process{PID: p.PID, PPID: p.PPID, Command: p.Command, Cmdline: p.Cmdline, User: p.User, CPUPercent: p.CPUPercent,
			MemoryRSS: p.Memory.RSS, MemoryPercent: float64(p.Memory.RSS) / float64(w.MemTotalBytes) * 100, StartedAt: now.Add(-time.Duration(p.StartedAgo * float64(time.Second)))}
		ps = append(ps, q)
		by[p.PID] = q
	}
	for _, theme := range []struct{ name, bg string }{{"dark", os.Getenv("README_DARK")}, {"light", os.Getenv("README_LIGHT")}} {
		onTerminal(t, colorprofile.TrueColor)
		setTheme(lipgloss.Color(theme.bg))
		m, _ := step(t, InitialModel(""), tea.WindowSizeMsg{Width: 132, Height: 27})
		m, _ = step(t, m, ps)
		m, _ = step(t, m, treeMsg{id: m.tree.id, Result: model.Result{
			Process:  by[14233],
			Ancestry: []model.Process{by[1], by[5034], by[14233]},
			Source:   model.Source{Type: model.SourceSupervisor, Name: "pm2"},
		}})
		if err := os.WriteFile(filepath.Join(os.Getenv("README_OUT"), theme.name+".ansi"), []byte(m.render()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
