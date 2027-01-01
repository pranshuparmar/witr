//go:build !windows && !darwin

package proc

import "github.com/pranshuparmar/witr/pkg/model"

// CallerAncestry is ResolveAncestry for witr's own callers, of which Windows and
// macOS read only what a name lookup needs.
func CallerAncestry(pid int) ([]model.Process, error) { return ResolveAncestry(pid) }
