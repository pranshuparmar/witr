package proc

import "testing"

func TestSleepHoldString(t *testing.T) {
	for h, want := range map[sleepHold]string{
		0:                                       "",
		holdIdle:                                "idle sleep",
		holdDisplay:                             "display and idle sleep",
		holdIdle | holdDisplay:                  "display and idle sleep",
		holdSystem:                              "system sleep",
		holdSystem | holdIdle:                   "system sleep",
		holdSystemOnAC:                          "system sleep on AC power",
		holdIdle | holdSystemOnAC:               "idle sleep, system sleep on AC power",
		holdDisplay | holdIdle | holdSystemOnAC: "display and idle sleep, system sleep on AC power",
	} {
		if got := h.String(); got != want {
			t.Errorf("sleepHold(%b) = %q, want %q", h, got, want)
		}
	}
}
