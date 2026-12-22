//go:build !linux && !darwin && !freebsd

package proc

// readStreams doesn't know: Windows has no descriptors to read.
func readStreams(int, []string) Streams { return Streams{} }
