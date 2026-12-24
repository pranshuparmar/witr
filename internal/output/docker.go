package output

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

func containerSourceLabel(match *model.ContainerMatch) string {
	if match.Runtime == "docker" && match.ComposeProject != "" && match.ComposeService != "" {
		return fmt.Sprintf("docker-compose: %s/%s", match.ComposeProject, match.ComposeService)
	}
	if match.Runtime != "" {
		return match.Runtime
	}
	return "container"
}

// containerChain returns the conceptual ancestry segments for a container:
// runtime → [compose project] → container.
func containerChain(match *model.ContainerMatch) []string {
	runtime := match.Runtime
	if runtime == "" {
		runtime = "container"
	}
	segs := []string{runtime}
	if match.ComposeProject != "" {
		segs = append(segs, match.ComposeProject+" (docker-compose)")
	}
	segs = append(segs, match.Name)
	return segs
}

// containerStateTag returns the bracketed suffix for the Container line —
// mirrors the [zombie] / [stopped] convention used for processes. Returns ""
// when the container is running with no health to report. An unhealthy
// container says so whatever its state; otherwise a state other than running
// (paused, restarting, exited) comes first, since the health inspect keeps
// for such a container is its last one, not a current "healthy".
func containerStateTag(match *model.ContainerMatch) string {
	state := strings.ToLower(match.State)
	health := strings.ToLower(match.Health)

	if health == "unhealthy" {
		return health
	}
	if state != "" && state != "running" {
		return state
	}
	return health
}

// ShortContainerID is model.ShortContainerID.
func ShortContainerID(id string) string {
	return model.ShortContainerID(id)
}

// FormatContainerLine produces the value rendered after "Container   : ", in
// the same shape used by both the fallback render and the standard process
// render for `-c` targets: "<runtime>: <name> (id <short>) [state-or-health]".
// Empty tags are omitted.
func FormatContainerLine(match *model.ContainerMatch) string {
	if match == nil {
		return ""
	}
	parts := match.Name
	if match.Runtime != "" {
		parts = match.Runtime + ": " + parts
	}
	if id := ShortContainerID(match.ID); id != "" {
		parts += " (id " + id + ")"
	}
	if tag := containerStateTag(match); tag != "" {
		parts += " [" + tag + "]"
	}
	return parts
}

// containerLine is a process's Container line: its container's name with the
// ID, as FormatContainerLine shows it, unless the name already holds it. LXC,
// LXD and Incus have no ID but the name.
func containerLine(p model.Process) string {
	id := ShortContainerID(p.ContainerID)
	words := strings.FieldsFunc(p.Container, func(r rune) bool { return strings.ContainsRune(" (),", r) })
	if p.Container == "" || id == "" || p.ContainerRuntime == "lxc" || slices.Contains(words, id) {
		return p.Container
	}
	// A Compose service's line ends with the container's name in brackets.
	if name, ok := strings.CutSuffix(p.Container, ")"); ok {
		return name + ", id " + id + ")"
	}
	return p.Container + " (id " + id + ")"
}

// RenderContainerFallback renders a container whose owning process witr
// can't see from here.
func RenderContainerFallback(w io.Writer, targetLabel string, match *model.ContainerMatch, warnings, notes []string, colorEnabled bool, verbose bool) {
	renderContainerView(w, targetLabel, match, warnings, notes, colorEnabled, verbose, "The owning process is not visible in this environment.")
}

// RenderProxiedContainer renders the container behind a port that host
// processes publish for it, with note (from PublishedNote) naming them.
func RenderProxiedContainer(w io.Writer, targetLabel string, match *model.ContainerMatch, warnings, notes []string, colorEnabled bool, verbose bool, note string) {
	renderContainerView(w, targetLabel, match, warnings, notes, colorEnabled, verbose, note)
}

// PublishedNote explains a container view reached through the host processes
// that publish its port (docker-proxy, Docker Desktop): they are visible, the
// container's own processes are not. names[i] is the name of pids[i].
func PublishedNote(names []string, pids []int) string {
	type group struct {
		name string
		pids []string
	}
	var groups []*group
	byName := map[string]*group{}
	for i, pid := range pids {
		g := byName[names[i]]
		if g == nil {
			g = &group{name: names[i]}
			byName[names[i]] = g
			groups = append(groups, g)
		}
		g.pids = append(g.pids, strconv.Itoa(pid))
	}
	parts := make([]string, len(groups))
	for i, g := range groups {
		label := "pid"
		if len(g.pids) > 1 {
			label = "pids"
		}
		parts[i] = fmt.Sprintf("%s (%s %s)", SanitizeTerminalLine(g.name), label, strings.Join(g.pids, ", "))
	}
	return fmt.Sprintf("Published on the host by %s; the container's own processes are not visible from here.", strings.Join(parts, ", "))
}

func renderContainerView(w io.Writer, targetLabel string, match *model.ContainerMatch, warnings, notes []string, colorEnabled bool, verbose bool, note string) {
	out := NewPrinter(w)

	name := SanitizeTerminalLine(match.Name)
	image := SanitizeTerminalLine(match.Image)
	command := SanitizeTerminal(CommandLine(match.Command))
	id := SanitizeTerminal(ShortContainerID(match.ID))
	stateTag := SanitizeTerminal(containerStateTag(match))
	networks := SanitizeTerminal(match.Networks)
	ports := SanitizeTerminal(match.Ports)

	if colorEnabled {
		out.Printf("%sTarget%s      : %s\n\n", ColorBlue, ColorReset, targetLabel)
	} else {
		out.Printf("Target      : %s\n\n", targetLabel)
	}

	// Container line: name (id <short>) [state-or-health]
	if colorEnabled {
		out.Printf("%sContainer%s   : %s%s%s (%sid %s%s)",
			ColorBlue, ColorReset, ColorGreen, ansiString(name), ColorReset,
			ColorDim, id, ColorReset)
	} else {
		out.Printf("Container   : %s (id %s)", name, id)
	}
	if stateTag != "" {
		color := ColorRed
		if stateTag == "healthy" {
			color = ColorGreen
		}
		if colorEnabled {
			out.Printf(" %s[%s]%s", color, stateTag, ColorReset)
		} else {
			out.Printf(" [%s]", stateTag)
		}
	}
	out.Println("")

	if image != "" {
		if colorEnabled {
			out.Printf("%sImage%s       : %s\n", ColorBlue, ColorReset, ansiString(image))
		} else {
			out.Printf("Image       : %s\n", image)
		}
	}
	printComposeOrigin(out, match, colorEnabled)

	if command != "" {
		if colorEnabled {
			out.Printf("%sCommand%s     : %s\n", ColorBlue, ColorReset, command)
		} else {
			out.Printf("Command     : %s\n", command)
		}
	}

	if !match.StartedAt.IsZero() {
		rel, dtStr := FormatStartedAt(match.StartedAt)
		if colorEnabled {
			out.Printf("%sStarted%s     : %s (%s)\n", ColorMagenta, ColorReset, rel, dtStr)
		} else {
			out.Printf("Started     : %s (%s)\n", rel, dtStr)
		}
	}
	if !match.CreatedAt.IsZero() && (match.StartedAt.IsZero() || !match.CreatedAt.Equal(match.StartedAt)) {
		_, dtStr := FormatStartedAt(match.CreatedAt)
		if colorEnabled {
			out.Printf("%sCreated%s     : %s\n", ColorBlue, ColorReset, dtStr)
		} else {
			out.Printf("Created     : %s\n", dtStr)
		}
	}
	if v := restartsValue(match.RestartCount, match.RestartPolicy); v != "" {
		if colorEnabled {
			out.Printf("%sRestarts%s    : %s\n", ColorMagenta, ColorReset, v)
		} else {
			out.Printf("Restarts    : %s\n", v)
		}
	}

	if networks != "" {
		if colorEnabled {
			out.Printf("%sNetwork%s     : %s\n", ColorBlue, ColorReset, networks)
		} else {
			out.Printf("Network     : %s\n", networks)
		}
	}

	if colorEnabled {
		out.Printf("\n%sWhy It Exists%s :\n  ", ColorMagenta, ColorReset)
	} else {
		out.Printf("\nWhy It Exists :\n  ")
	}
	writeContainerChainInline(out, containerChain(match), colorEnabled)
	out.Println("")

	sourceLabel := containerSourceLabel(match)
	if colorEnabled {
		out.Printf("\n%sSource%s      : %s\n", ColorCyan, ColorReset, sourceLabel)
	} else {
		out.Printf("\nSource      : %s\n", sourceLabel)
	}
	printLogs(out, match.LogsCommand(), colorEnabled)

	if ports != "" {
		printContainerSockets(out, match.Ports, colorEnabled)
	}

	if len(notes) > 0 {
		out.Println()
		printNotes(out, notes, colorEnabled)
	}

	if len(warnings) > 0 {
		if colorEnabled {
			out.Printf("\n%sWarnings%s    :\n", ColorRed, ColorReset)
		} else {
			out.Printf("\nWarnings    :\n")
		}
		for _, w := range warnings {
			out.Printf("  • %s\n", SanitizeTerminal(w))
		}
	}

	if verbose {
		mounts := SanitizeTerminal(match.Mounts)
		if mounts != "" {
			if colorEnabled {
				out.Printf("\n%sMounts%s      : %s\n", ColorBlue, ColorReset, mounts)
			} else {
				out.Printf("\nMounts      : %s\n", mounts)
			}
		}
	}

	if colorEnabled {
		out.Printf("\n%sNote%s        : %s\n", ColorDimYellow, ColorReset, note)
	} else {
		out.Printf("\nNote        : %s\n", note)
	}
}

// restartsValue renders a restart count, with a container's restart policy
// when it has one, or "" when there is nothing to say.
func restartsValue(count int, policy string) string {
	if policy == "no" {
		policy = ""
	}
	switch {
	case policy != "":
		return fmt.Sprintf("%d (policy: %s)", count, SanitizeTerminalLine(policy))
	case count > 0:
		return strconv.Itoa(count)
	}
	return ""
}

// printComposeOrigin prints where a Compose-managed container was defined on
// the host: its Compose file and project directory.
func printComposeOrigin(out Printer, match *model.ContainerMatch, colorEnabled bool) {
	if match.ComposeConfigFile != "" {
		if colorEnabled {
			out.Printf("%sCompose File%s: %s\n", ColorBlue, ColorReset, SanitizeTerminal(match.ComposeConfigFile))
		} else {
			out.Printf("Compose File: %s\n", SanitizeTerminal(match.ComposeConfigFile))
		}
	}
	if match.ComposeWorkingDir != "" {
		if colorEnabled {
			out.Printf("%sCompose Dir%s : %s\n", ColorBlue, ColorReset, SanitizeTerminal(match.ComposeWorkingDir))
		} else {
			out.Printf("Compose Dir : %s\n", SanitizeTerminal(match.ComposeWorkingDir))
		}
	}
}

// printContainerSockets parses the comma-separated docker port mapping string
// into per-row entries under the standard Sockets label.
func printContainerSockets(out Printer, ports string, colorEnabled bool) {
	entries := strings.Split(ports, ", ")
	for i, e := range entries {
		safe := SanitizeTerminal(strings.TrimSpace(e))
		switch {
		case i == 0 && colorEnabled:
			out.Printf("%sSockets%s     : %s\n", ColorGreen, ColorReset, safe)
		case i == 0:
			out.Printf("Sockets     : %s\n", safe)
		default:
			out.Printf("              %s\n", safe)
		}
	}
}

func RenderContainerFallbackShort(w io.Writer, _ string, match *model.ContainerMatch, colorEnabled bool) {
	out := NewPrinter(w)
	writeContainerChainInline(out, containerChain(match), colorEnabled)
	out.Println("")
}

func RenderContainerFallbackTree(w io.Writer, match *model.ContainerMatch, colorEnabled bool) {
	out := NewPrinter(w)
	segs := containerChain(match)
	for i, s := range segs {
		s = SanitizeTerminal(s)
		indent := strings.Repeat("  ", i)
		switch {
		case i == 0 && colorEnabled && len(segs) == 1:
			out.Printf("%s%s%s\n", ColorGreen, s, ColorReset)
		case i == 0:
			out.Printf("%s\n", s)
		case i == len(segs)-1 && colorEnabled:
			out.Printf("%s%s└─ %s%s%s\n", indent, ColorMagenta, ColorGreen, s, ColorReset)
		case colorEnabled:
			out.Printf("%s%s└─ %s%s\n", indent, ColorMagenta, ColorReset, s)
		default:
			out.Printf("%s└─ %s\n", indent, s)
		}
	}
}

// RenderContainerFallbackWarnings renders a container's own warnings and
// notes, for one whose processes aren't visible: theirs can't be checked.
func RenderContainerFallbackWarnings(w io.Writer, match *model.ContainerMatch, warnings, notes []string, colorEnabled bool) {
	out := NewPrinter(w)
	name := SanitizeTerminalLine(match.Name)
	if colorEnabled {
		out.Printf("%sContainer%s   : %s%s%s\n", ColorBlue, ColorReset, ColorGreen, ansiString(name), ColorReset)
	} else {
		out.Printf("Container   : %s\n", name)
	}
	switch {
	case len(warnings) == 0 && colorEnabled:
		out.Printf("%sWarnings%s    : %sNo warnings (workload process not visible).%s\n", ColorRed, ColorReset, ColorGreen, ColorReset)
	case len(warnings) == 0:
		out.Println("Warnings    : No warnings (workload process not visible).")
	default:
		if colorEnabled {
			out.Printf("%sWarnings%s    :\n", ColorRed, ColorReset)
		} else {
			out.Println("Warnings    :")
		}
		for _, w := range warnings {
			out.Printf("  • %s\n", SanitizeTerminal(w))
		}
	}
	printNotes(out, notes, colorEnabled)
}

func writeContainerChainInline(out Printer, segs []string, colorEnabled bool) {
	for i, s := range segs {
		s = SanitizeTerminal(s)
		if i > 0 {
			if colorEnabled {
				out.Printf(" %s→%s ", ColorMagenta, ColorReset)
			} else {
				out.Print(" → ")
			}
		}
		if i == len(segs)-1 && colorEnabled {
			out.Printf("%s%s%s", ColorGreen, s, ColorReset)
		} else {
			out.Print(s)
		}
	}
}

// ContainerFallbackToJSON renders the container view as JSON. note, when
// set, names the processes that publish the target port; it's the Note, which
// says why the view is limited, and notes are facts about the container.
func ContainerFallbackToJSON(targetLabel string, match *model.ContainerMatch, warnings, notes []string, note string) (string, error) {
	type containerResult struct {
		Target            string
		Runtime           string
		ContainerID       string
		ContainerName     string
		Image             string
		Command           string `json:",omitempty"`
		State             string `json:",omitempty"`
		Status            string `json:",omitempty"`
		Health            string `json:",omitempty"`
		RestartCount      int    `json:",omitempty"`
		RestartPolicy     string `json:",omitempty"`
		CreatedAt         string `json:",omitempty"`
		StartedAt         string `json:",omitempty"`
		Networks          string `json:",omitempty"`
		Mounts            string `json:",omitempty"`
		Ports             string `json:",omitempty"`
		ComposeProject    string `json:",omitempty"`
		ComposeService    string `json:",omitempty"`
		ComposeConfigFile string `json:",omitempty"`
		ComposeWorkingDir string `json:",omitempty"`
		Source            string
		Logs              string
		Chain             []string
		Warnings          []string
		Notes             []string `json:",omitempty"`
		Note              string
	}

	// RFC 3339, as every other time in witr's JSON.
	created := ""
	if !match.CreatedAt.IsZero() {
		created = match.CreatedAt.Local().Format(time.RFC3339Nano)
	}
	started := ""
	if !match.StartedAt.IsZero() {
		started = match.StartedAt.Local().Format(time.RFC3339Nano)
	}

	res := containerResult{
		Target:            targetLabel,
		Runtime:           match.Runtime,
		ContainerID:       match.ID,
		ContainerName:     match.Name,
		Image:             match.Image,
		Command:           match.Command,
		State:             match.State,
		Status:            match.Status,
		Health:            match.Health,
		RestartCount:      match.RestartCount,
		RestartPolicy:     match.RestartPolicy,
		CreatedAt:         created,
		StartedAt:         started,
		Networks:          match.Networks,
		Mounts:            match.Mounts,
		Ports:             match.Ports,
		ComposeProject:    match.ComposeProject,
		ComposeService:    match.ComposeService,
		ComposeConfigFile: match.ComposeConfigFile,
		ComposeWorkingDir: match.ComposeWorkingDir,
		Source:            containerSourceLabel(match),
		Logs:              match.LogsCommand(),
		Chain:             containerChain(match),
		Warnings:          warnings,
		Notes:             notes,
		Note:              "The owning process is not visible in this environment. This is common when the runtime runs in a separate namespace (e.g., Docker Desktop, WSL2 distro, macOS VM).",
	}
	if note != "" {
		res.Note = note
	}

	return MarshalJSON(res)
}
