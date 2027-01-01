package tui

import "time"

// Timing constants for the interactive TUI.
const (
	// refreshInterval is the auto-refresh cadence for the process/port/
	// container/lock tabs. 3s mirrors top's default.
	refreshInterval = 3 * time.Second

	// downEvery is how often the Down tab looks again: what it shows comes
	// from the system's logs, which cost more to read than a list of
	// processes and change less.
	downEvery = 15 * time.Second

	// scanRest is how many times as long as a scan of a tab's list took the
	// next one waits, so that refreshes take a tenth of the time at most.
	scanRest = 10

	// treeEvery is how often the tree beside the process list is read again
	// when nothing in the list says that it changed.
	treeEvery = 30 * time.Second

	// selectionDebounce delays the detail/tree fetch after the selection
	// moves, so holding a cursor key down doesn't spawn a fetch per row.
	selectionDebounce = 500 * time.Millisecond

	// doubleClickThreshold is the maximum gap between two clicks for them to
	// count as a double-click.
	doubleClickThreshold = 500 * time.Millisecond

	// inputFrame is how long wheel turns and arrow presses are added up
	// before the view moves by all of them at once: a wheel or touchpad can
	// turn faster than the screen can be drawn for each turn, and some
	// terminals (MobaXterm) send the wheel as thousands of arrow keys a second.
	inputFrame = 30 * time.Millisecond

	// maxArrowRows caps how far the arrow presses counted in one frame move.
	// A keyboard repeats a held key once or twice a frame; MobaXterm sends
	// three arrows for every wheel notch, so a turned wheel would jump many
	// rows a frame.
	maxArrowRows = 2
)

// Pane split ratios — the fraction of the available width given to the primary
// pane. These are shared by the resize math, the mouse hit-testing, and the
// view renderer; keeping them in one place stops those three from drifting
// apart (which would make clicks land on the wrong pane).
const (
	listPaneRatio   = 0.7 // process list vs. ancestry tree
	detailPaneRatio = 0.7 // detail view vs. environment view
	portPaneRatio   = 0.5 // port list vs. port detail
)

// Adaptive auto-refresh. The background-refresh cadence starts at
// refreshInterval and adapts to the measured refresh cost: after backoffStreak
// consecutive refreshes over slowFraction of the interval it grows by
// refreshStep (up to maxRefreshInterval); after backoffStreak under
// fastFraction it shrinks by refreshStep (back down to refreshInterval). The
// band between is stable, so it can't oscillate. All internal — no config.
const (
	maxRefreshInterval = 30 * time.Second // ceiling
	refreshStep        = 3 * time.Second  // grow/shrink increment
	backoffStreak      = 2                // consecutive samples before adjusting
	slowFraction       = 0.6              // refresh over this fraction of interval => slow
	fastFraction       = 0.3              // refresh under this fraction => fast
)

// clickNow reads the clock that times double clicks. The tests stop it, so
// two clicks they send back to back are a double click on a busy machine too.
var clickNow = time.Now
