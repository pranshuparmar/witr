//go:build !windows

package tui

import (
	"os"
	"os/signal"
	"syscall"

	tea "charm.land/bubbletea/v2"
)

// quitOnHangup ends p as q does when witr gets SIGHUP (its terminal window
// closed, an ssh session dropped, or kill -HUP), so the terminal is restored
// if it's still there. bubbletea handles SIGINT and SIGTERM but not SIGHUP,
// whose default action kills witr with the alternate screen, mouse reporting
// and raw mode still on. Until the returned stop is called, a second SIGHUP
// during the shutdown is ignored instead of killing witr halfway through.
func quitOnHangup(p *tea.Program) (stop func()) {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGHUP)
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-sig:
				// Send waits for the program to read it, or to end. Unlike
				// p.Quit, it isn't lost when the hangup comes before Run
				// has started.
				go p.Send(tea.Quit())
			case <-done:
				return
			}
		}
	}()
	return func() {
		signal.Stop(sig)
		close(done)
	}
}
