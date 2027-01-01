//go:build !darwin

package proc

import "github.com/pranshuparmar/witr/pkg/model"

// ReadBrief is ReadProcess. On macOS it leaves out what is slow to find out.
func ReadBrief(pid int) (model.Process, error) { return ReadProcess(pid) }
