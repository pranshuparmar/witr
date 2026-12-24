//go:build windows

package source

import "github.com/pranshuparmar/witr/pkg/model"

// programLogs says which of a program's streams supervisord keeps a log of.
type programLogs struct{ stdout, stderr bool }

// keptLogs doesn't know: supervisord doesn't run on Windows.
var keptLogs = func(model.Process, string, string) (programLogs, bool) { return programLogs{}, false }
