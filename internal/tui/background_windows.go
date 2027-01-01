//go:build windows

package tui

import (
	"image/color"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

var procGetConsoleScreenBufferInfoEx = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetConsoleScreenBufferInfoEx")

// consoleScreenBufferInfoEx is CONSOLE_SCREEN_BUFFER_INFOEX.
type consoleScreenBufferInfoEx struct {
	size              uint32
	bufferSize        windows.Coord
	cursorPosition    windows.Coord
	attributes        uint16
	window            windows.SmallRect
	maximumWindowSize windows.Coord
	popupAttributes   uint16
	fullscreen        int32
	colorTable        [16]uint32
}

// consoleBackground returns the background of the console witr runs in, or nil
// without one. The classic console says its colors only here: it doesn't
// answer the question terminals are asked. Windows Terminal and others show
// colors of their own, but they do answer, and their answer replaces this one.
func consoleBackground() color.Color {
	var info consoleScreenBufferInfoEx
	info.size = uint32(unsafe.Sizeof(info))
	if ok, _, _ := procGetConsoleScreenBufferInfoEx.Call(os.Stdout.Fd(), uintptr(unsafe.Pointer(&info))); ok == 0 {
		return nil
	}
	return consoleColor(info.colorTable[info.attributes>>4&0xf])
}

// consoleColor is a COLORREF, 0x00BBGGRR, as a color.
func consoleColor(ref uint32) color.Color {
	return color.RGBA{uint8(ref), uint8(ref >> 8), uint8(ref >> 16), 255}
}
