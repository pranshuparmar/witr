//go:build !windows

package tui

import "image/color"

// consoleBackground is nil: outside Windows only the terminal itself can say
// what its background is.
func consoleBackground() color.Color { return nil }
