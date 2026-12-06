//go:build !windows

package tui

import (
	"bytes"
	"syscall"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

type idleModel struct{}

func (idleModel) Init() tea.Cmd                       { return nil }
func (idleModel) Update(tea.Msg) (tea.Model, tea.Cmd) { return idleModel{}, nil }
func (idleModel) View() tea.View                      { return tea.NewView("") }

// SIGHUP ends the program as q does, so Run returns and restores the
// terminal instead of the process being killed. One that comes before Run
// has started still counts.
func TestHangupBeforeRunQuitsTheProgram(t *testing.T) {
	p := tea.NewProgram(idleModel{}, tea.WithInput(nil), tea.WithOutput(&bytes.Buffer{}))
	stop := quitOnHangup(p)
	defer stop()
	if err := syscall.Kill(syscall.Getpid(), syscall.SIGHUP); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond) // the handler has the signal before Run
	ran := make(chan error, 1)
	go func() {
		_, err := p.Run()
		ran <- err
	}()
	select {
	case err := <-ran:
		if err != nil {
			t.Errorf("Run after an early SIGHUP returned %v, want nil (a normal quit)", err)
		}
	case <-time.After(5 * time.Second):
		p.Kill()
		t.Fatal("the program was still running 5 s after a SIGHUP that came before Run")
	}
}

func TestHangupQuitsTheProgram(t *testing.T) {
	p := tea.NewProgram(idleModel{}, tea.WithInput(nil), tea.WithOutput(&bytes.Buffer{}))
	stop := quitOnHangup(p)
	defer stop()
	ran := make(chan error, 1)
	go func() {
		_, err := p.Run()
		ran <- err
	}()
	time.Sleep(100 * time.Millisecond)
	if err := syscall.Kill(syscall.Getpid(), syscall.SIGHUP); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-ran:
		if err != nil {
			t.Errorf("Run after SIGHUP returned %v, want nil (a normal quit)", err)
		}
	case <-time.After(5 * time.Second):
		p.Kill()
		t.Fatal("the program was still running 5 s after SIGHUP")
	}
}
