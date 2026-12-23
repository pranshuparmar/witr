package pipeline

import (
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// containerLogs is the runtime's command for the container's logs. Without the
// runtime's details (the TUI's ancestry pane skips them), it names the
// container by the ID read from the process.
func containerLogs(c *model.ContainerMatch, p model.Process) string {
	if c != nil {
		return c.LogsCommand()
	}
	return model.ContainerLogsCommand(p.ContainerRuntime, "", p.ContainerID)
}

// containerStreams is where the main process of c, src's container, writes:
// what the runtime keeps as the container's logs. It's read only when it
// decides the Logs line, for a process (whose own streams are s) that sends
// one stream to a file and the other elsewhere; zero otherwise, and when the
// main process isn't visible here.
func containerStreams(src model.Source, c *model.ContainerMatch, s procpkg.Streams) procpkg.Streams {
	oneFile := (s.Stdout.Kind == procpkg.StreamFile) != (s.Stderr.Kind == procpkg.StreamFile)
	if src.Type != model.SourceContainer || src.Logs == "" || c == nil || !oneFile {
		return procpkg.Streams{}
	}
	pid := procpkg.ResolveContainerHostPID(c.Runtime, c.ID)
	if pid <= 0 {
		return procpkg.Streams{}
	}
	return procpkg.ReadStreams(pid, nil)
}
