//go:build darwin

package proc

import (
	"maps"
	"slices"
	"testing"
)

// The layout of `pmset -g assertions` on macOS 27, with made-up processes.
const samplePmsetAssertions = `2026-12-02 11:55:21 +0530
Assertion status system-wide:
   BackgroundTask                 0
   UserIsActive                   1
   PreventUserIdleDisplaySleep    1
   PreventSystemSleep             0
   PreventUserIdleSystemSleep     1
Listed by owning process:
   pid 59103(Some App): [0x00016ce400019523] 00:48:39 NoIdleSleepAssertion named: "Electron"
   pid 638(coreaudiod): [0x000155040001935a] 02:30:31 PreventUserIdleSystemSleep named: "com.apple.audio.AudioTap-7D52"
	Created for PID: 58299.
	Resources: audio-in 5302BF45-74AD-4358-8727-9DB8FB82C67B
   pid 85295(caffeinate): [0x0001784a0001961c] 00:00:01 PreventUserIdleSystemSleep named: "caffeinate command-line tool"
	Details: caffeinate asserting on behalf of Process ID 85294
	Created for PID: 85294.
	Localized=THE CAFFEINATE TOOL IS PREVENTING SLEEP.
   pid 427(powerd): [0x0001534b000192e2] 02:37:51 PreventUserIdleSystemSleep named: "Powerd - Prevent sleep while display is on"
   pid 484(WindowServer): [0x0001534b000992e0] 00:00:03 UserIsActive named: "com.apple.iohideventsystem.queue.tickle service:IOHIDSystem pid:12"
	Created for PID: 7777.
	Timeout will fire in 10797 secs Action=TimeoutActionRelease
   pid 85279(caffeinate): [0x000178490001961b] 00:00:01 PreventUserIdleSystemSleep named: "caffeinate command-line tool"
	Details: caffeinate asserting on behalf of '/bin/sleep' (pid 85277)
	Localized=THE CAFFEINATE TOOL IS PREVENTING SLEEP.
   pid 85279(caffeinate): [0x000178490001961d] 00:00:01 PreventSystemSleep named: "caffeinate command-line tool"
	Details: caffeinate asserting on behalf of '/bin/sleep' (pid 85277)
   pid 86000(caffeinate): [0x000178490001961e] 00:00:01 PreventUserIdleDisplaySleep named: "caffeinate command-line tool"
Kernel Assertions: 0x104=USB,MAGICWAKE
   id=593  level=255 0x4=USB creat= description=com.apple.usb.externaldevice.10320000 owner=Barcode Reader
   pid 9999(fake): [0x0000000000000001] 00:00:01 PreventSystemSleep named: "after the section"
`

// The holders of sleep assertions and the processes they're held for keep
// the Mac awake. caffeinate holds its assertion for the command it runs
// (-i <cmd>, from the "on behalf of '…' (pid N)" line) or the process it
// waits for (-w); coreaudiod for the app using audio. Numbers elsewhere (the
// counts, the times, an assertion's name) and a UserIsActive assertion's
// requester don't count.
func TestSleepPreventers(t *testing.T) {
	got := slices.Sorted(maps.Keys(sleepPreventers(samplePmsetAssertions)))
	want := []int{427, 638, 58299, 59103, 85277, 85279, 85294, 85295, 86000}
	if !slices.Equal(got, want) {
		t.Errorf("sleepPreventers = %v, want %v", got, want)
	}
	for _, pid := range []int{0, 1, 12, 30, 37, 51, 484, 7777, 9999} {
		if sleepPreventers(samplePmsetAssertions)[pid] != 0 {
			t.Errorf("pid %d counted as preventing sleep", pid)
		}
	}
	// What each holds off: caffeinate -i is idle sleep only, -s adds system
	// sleep on AC power, -d the display.
	for pid, want := range map[int]string{
		85295: "idle sleep", 85294: "idle sleep", 59103: "idle sleep",
		85279: "idle sleep, system sleep on AC power", 85277: "idle sleep, system sleep on AC power",
		86000: "display and idle sleep",
	} {
		if got := sleepPreventers(samplePmsetAssertions)[pid].String(); got != want {
			t.Errorf("pid %d holds off %q, want %q", pid, got, want)
		}
	}
	if len(sleepPreventers("")) != 0 || len(sleepPreventers("Assertion status system-wide:\n   PreventSystemSleep 1\n")) != 0 {
		t.Error("no owning-process section should give no process")
	}
}

func TestSleepAssertion(t *testing.T) {
	for kind, want := range map[string]sleepHold{
		"PreventUserIdleSystemSleep": holdIdle, "PreventUserIdleDisplaySleep": holdDisplay, "PreventSystemSleep": holdSystemOnAC,
		"NoIdleSleepAssertion": holdIdle, "NoDisplaySleepAssertion": holdDisplay, "InternalPreventSleep": holdIdle,
		"UserIsActive": 0, "BackgroundTask": 0, "ApplePushServiceTask": 0,
	} {
		if got := sleepAssertion(kind); got != want {
			t.Errorf("sleepAssertion(%q) = %v, want %v", kind, got, want)
		}
	}
}
