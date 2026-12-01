package app

import (
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/pranshuparmar/witr/internal/output"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// registerTargetCompletions offers running PIDs for the PID flags and
// listening ports for --port, instead of the shell's file names.
func registerTargetCompletions(cmd *cobra.Command, pidFlags ...string) {
	for _, name := range pidFlags {
		_ = cmd.RegisterFlagCompletionFunc(name, completePIDs)
	}
	_ = cmd.RegisterFlagCompletionFunc("port", completePorts)
}

// completePIDs offers the running processes' PIDs, each described by its
// command.
func completePIDs(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	done, prefix := splitListValue(toComplete)
	procs, _ := procpkg.ListProcessSnapshot()
	var out []string
	for _, p := range procs {
		pid := strconv.Itoa(p.PID)
		if p.PID > 0 && strings.HasPrefix(pid, prefix) {
			out = append(out, done+pid+"\t"+output.SanitizeTerminalLine(p.Command))
		}
	}
	return out, cobra.ShellCompDirectiveNoFileComp
}

// completePorts offers the ports something listens on, each described by
// what holds it.
func completePorts(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	done, prefix := splitListValue(toComplete)
	ports, _ := procpkg.ListOpenPorts()
	return portCompletions(ports, done, prefix), cobra.ShellCompDirectiveNoFileComp
}

// portCompletions lists each listening port once, in order, described by its
// holders' PIDs.
func portCompletions(ports []model.OpenPort, done, prefix string) []string {
	holders := map[int][]string{}
	var order []int
	for _, p := range ports {
		s := model.Socket{Port: p.Port, State: p.State, RemotePort: p.RemotePort}
		port := strconv.Itoa(p.Port)
		if !s.Listening() || !strings.HasPrefix(port, prefix) {
			continue
		}
		if _, ok := holders[p.Port]; !ok {
			order = append(order, p.Port)
			holders[p.Port] = nil
		}
		if pid := strconv.Itoa(p.PID); p.PID > 0 && !slices.Contains(holders[p.Port], pid) {
			holders[p.Port] = append(holders[p.Port], pid)
		}
	}
	slices.Sort(order)
	out := make([]string, len(order))
	for i, port := range order {
		desc := "owner not visible"
		if pids := holders[port]; len(pids) > 0 {
			desc = "pid " + strings.Join(pids, ", ")
		}
		out[i] = done + strconv.Itoa(port) + "\t" + desc
	}
	return out
}

// splitListValue splits a comma-separated flag value being completed into the
// values already given (with their trailing comma) and the one being typed.
func splitListValue(s string) (done, typing string) {
	i := strings.LastIndex(s, ",")
	return s[:i+1], s[i+1:]
}
