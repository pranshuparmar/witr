//go:build windows

package tui

import (
	"image/color"
	"testing"
	"unsafe"
)

func TestConsoleColor(t *testing.T) {
	if got, want := unsafe.Sizeof(consoleScreenBufferInfoEx{}), uintptr(96); got != want {
		t.Errorf("CONSOLE_SCREEN_BUFFER_INFOEX has %d bytes, want %d", got, want)
	}
	if got, want := consoleColor(0x00563412), (color.RGBA{0x12, 0x34, 0x56, 255}); got != want {
		t.Errorf("consoleColor = %v, want %v", got, want)
	}
}
