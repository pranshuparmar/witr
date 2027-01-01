package pipeline

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/source"
	"github.com/pranshuparmar/witr/pkg/model"
)

// socketsUnread is procpkg.SocketsUnread; a variable for tests.
var socketsUnread = procpkg.SocketsUnread

type AnalyzeConfig struct {
	PID     int
	Verbose bool
	Tree    bool
	Target  model.Target
	// Children are PID's DirectChildren where the caller has just listed every
	// process, sparing a second listing; nil has them looked for.
	Children []model.Process
	// Container, when already known, is the container the process runs in,
	// sparing the runtime a second query.
	Container *model.ContainerMatch
	// SkipContainerDetails leaves out the container query for callers that
	// don't show it, such as the TUI's frequently refreshed ancestry pane.
	SkipContainerDetails bool
	// SkipLogin leaves out the SSH login for such callers.
	SkipLogin bool
	// LoginLog reads how the user logged in from sshd's log even where that
	// takes a noticeable time, as on macOS.
	LoginLog bool
}

func AnalyzePID(cfg AnalyzeConfig) (model.Result, error) {
	ancestry, err := procpkg.ResolveAncestry(cfg.PID)
	if err != nil {
		return model.Result{}, err
	}

	src := source.Detect(ancestry)

	// ReadProcess labels lxc.payload cgroups generically as "lxc-based:" since
	// it can't see the ancestry. source.Detect knows the actual runtime via the
	// ancestor binary (incusd/lxd/lxc-start) — rewrite the per-process label so
	// the Container line matches the Source line.
	if src.Type == model.SourceContainer {
		switch src.Name {
		case "incus", "lxd", "lxc":
			for i := range ancestry {
				switch {
				case strings.HasPrefix(ancestry[i].Container, "lxc-based:"):
					ancestry[i].Container = src.Name + ":" + strings.TrimPrefix(ancestry[i].Container, "lxc-based:")
				case ancestry[i].Container == "lxc-based":
					ancestry[i].Container = src.Name
				}
			}
		}
	}

	var proc model.Process
	resolvedTarget := "unknown"
	if len(ancestry) > 0 {
		proc = ancestry[len(ancestry)-1]
		resolvedTarget = proc.Command
	}

	// A port launchd holds is a socket-activated job's until a connection
	// starts the job: the job explains it, as a socket unit's service does
	// on Linux. launchd holds other jobs' sockets too, and runs as root for
	// all of them, so only the port's own sockets describe it.
	heldForJob := false
	if cfg.Target.Type == model.TargetPort && cfg.PID == 1 {
		if port, err := strconv.Atoi(cfg.Target.Value); err == nil {
			if job, label := source.SocketJobSource(port); job != nil {
				src, resolvedTarget = *job, label
				proc.Sockets = socketsOnPort(proc.Sockets, port)
				if len(ancestry) > 0 {
					ancestry[len(ancestry)-1].Sockets = proc.Sockets
				}
				heldForJob = true
			}
		}
	}

	// Resolve the target container's details and healthcheck; the note only
	// fires when the runtime confirms none is configured.
	var container *model.ContainerMatch
	if proc.ContainerID != "" && !cfg.SkipContainerDetails {
		var hc string
		container, hc = procpkg.ContainerDetails(proc.ContainerID, proc.ContainerRuntime, cfg.Container)
		proc.ContainerHealthcheck = hc
		if len(ancestry) > 0 {
			ancestry[len(ancestry)-1].ContainerHealthcheck = hc
		}
	}

	// Collect child PIDs once and reuse for both extended info and tree output
	var childPIDs []int
	var childProcesses []model.Process
	if (cfg.Verbose || cfg.Tree) && proc.PID > 0 {
		childProcesses = cfg.Children
		if childProcesses == nil {
			if snapshot, err := procpkg.SharedProcessSnapshot(); err == nil {
				childProcesses = DirectChildren(snapshot, proc)
			}
		}
		for _, p := range childProcesses {
			childPIDs = append(childPIDs, p.PID)
		}
	}

	if cfg.Verbose && len(ancestry) > 0 {
		memInfo, ioStats, fileDescs, fdCount, fdLimit, threadCount, err := procpkg.ReadExtendedInfo(cfg.PID)
		if err == nil {
			proc.Memory = memInfo
			proc.IO = ioStats
			proc.FileDescs = fileDescs
			proc.FDCount = fdCount
			proc.FDLimit = fdLimit
			proc.FDLimitUnknown = !procpkg.FDLimitKnown
			proc.Children = childPIDs
			proc.ThreadCount = threadCount
			ancestry[len(ancestry)-1] = proc
		}
	}

	var resCtx *model.ResourceContext
	var fileCtx *model.FileContext
	if cfg.Verbose {
		resCtx = procpkg.GetResourceContext(proc)
		fileCtx = procpkg.GetFileContext(cfg.PID)
	}

	if src.Type == model.SourceContainer {
		src.Logs = containerLogs(container, proc)
	}
	streams := procpkg.ReadStreams(proc.PID, proc.Env)
	src.Logs = source.OutputLogs(src, streams, containerStreams(src, container, streams))

	// Restarts by the managing system: a systemd unit's NRestarts, or the
	// container runtime's restart count.
	restartCount := 0
	switch {
	case src.Type == model.SourceSystemd:
		if v, ok := src.Details["NRestarts"]; ok {
			if count, err := strconv.Atoi(v); err == nil {
				restartCount = count
			}
		}
	case src.Type == model.SourceContainer && container != nil:
		restartCount = container.RestartCount
	}

	warnings, notes := source.Warnings(ancestry, restartCount, src.Type), source.Notes(ancestry, src.Type)
	clues := source.Clues(ancestry, src)
	if heldForJob {
		warnings, notes, clues = nil, socketNotes(notes), nil
	}
	if err := socketsUnread(cfg.PID); err != nil {
		notes = append(notes, fmt.Sprintf("sockets may be missing (%v)", err))
	}
	var login *model.SSHLogin
	if !cfg.SkipLogin {
		login = source.Login(ancestry, source.LoginLogFast || cfg.LoginLog)
	}

	res := model.Result{
		Target:          cfg.Target,
		ResolvedTarget:  resolvedTarget,
		Process:         proc,
		RestartCount:    restartCount,
		Ancestry:        ancestry,
		Source:          src,
		Warnings:        warnings,
		Notes:           notes,
		Clues:           clues,
		Login:           login,
		Container:       container,
		ResourceContext: resCtx,
		FileContext:     fileCtx,
		Children:        childProcesses,
	}

	return res, nil
}

// DirectChildren lists, by PID, the processes in snapshot that proc started,
// never nil.
// One older than proc that names its PID as parent was started by an earlier
// process with that PID: Windows keeps an exited parent's PID.
func DirectChildren(snapshot []model.Process, proc model.Process) []model.Process {
	out := []model.Process{}
	for _, p := range snapshot {
		if p.PPID == proc.PID && !procpkg.ReusedParent(p, proc) {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PID < out[j].PID })
	return out
}

// socketsOnPort keeps the sockets on port.
func socketsOnPort(socks []model.Socket, port int) []model.Socket {
	var on []model.Socket
	for _, s := range socks {
		if s.Port == port {
			on = append(on, s)
		}
	}
	return on
}

// socketNotes keeps, for a port launchd holds for a job that isn't running,
// only the note about the job's socket. The rest, and any warning, are about
// launchd itself (root for every job, its CPU time, how long it has run), not
// the job.
func socketNotes(n []string) []string {
	return slices.DeleteFunc(n, func(s string) bool { return s != source.AllInterfacesNote })
}
