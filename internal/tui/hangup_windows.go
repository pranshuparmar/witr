//go:build windows

package tui

import tea "charm.land/bubbletea/v2"

// quitOnHangup has nothing to do on Windows, which has no SIGHUP: closing the
// console window reaches bubbletea as SIGTERM.
func quitOnHangup(*tea.Program) (stop func()) { return func() {} }
