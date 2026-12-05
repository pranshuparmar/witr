package pipeline

import "github.com/pranshuparmar/witr/pkg/model"

// containerLogs is the runtime's command for the container's logs. Without the
// runtime's details (the TUI's ancestry pane skips them), it names the
// container by the ID read from the process.
func containerLogs(c *model.ContainerMatch, p model.Process) string {
	if c != nil {
		return model.ContainerLogsCommand(c.Runtime, c.Name, c.ID)
	}
	return model.ContainerLogsCommand(p.ContainerRuntime, "", p.ContainerID)
}
