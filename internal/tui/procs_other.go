//go:build !freebsd

package tui

// limitProcs leaves the Go processors alone: only FreeBSD's TUI needs a cap.
func limitProcs() {}
