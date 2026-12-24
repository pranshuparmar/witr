package proc

import "strings"

// sleepHold is what a process keeps the machine from doing: the kinds of
// sleep its locks or assertions hold off.
type sleepHold uint8

const (
	// holdIdle: sleep after a time without input (macOS's idle-sleep
	// assertions, systemd's idle inhibitor). A closed lid, the menu or a low
	// battery still sleep the machine.
	holdIdle sleepHold = 1 << iota
	// holdDisplay: the display's idle sleep, and with it the machine's.
	holdDisplay
	// holdSystem: sleep for any reason (systemd's sleep inhibitor in block
	// mode).
	holdSystem
	// holdSystemOnAC: macOS's PreventSystemSleep, which holds only on AC
	// power.
	holdSystemOnAC
)

// String names what is held, as the Energy line reads after "Preventing":
// the widest kind of sleep held, then macOS's AC-only hold.
func (h sleepHold) String() string {
	var parts []string
	switch {
	case h&holdSystem != 0:
		parts = append(parts, "system sleep")
	case h&holdDisplay != 0:
		parts = append(parts, "display and idle sleep")
	case h&holdIdle != 0:
		parts = append(parts, "idle sleep")
	}
	if h&holdSystemOnAC != 0 && h&holdSystem == 0 {
		parts = append(parts, "system sleep on AC power")
	}
	return strings.Join(parts, ", ")
}
