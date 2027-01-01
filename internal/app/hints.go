package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/ending"
	"github.com/pranshuparmar/witr/internal/hint"
	"github.com/pranshuparmar/witr/internal/output"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// hintSystem is what hints check on this machine; a variable for tests.
var hintSystem = hint.System{
	Processes:  target.Candidates,
	Services:   target.Services,
	PortUse:    portUse,
	Idle:       ending.IdleNames,
	Containers: containers,
	PathKind: func(path string) string {
		if procpkg.OnSilentMount(path) || !procpkg.DiskAnswers(path, hintWait) {
			return ""
		}
		info, err := os.Stat(path)
		switch {
		case err != nil:
			return ""
		case info.IsDir():
			return "folder"
		}
		return "file"
	},
	PortOf: func(service string) int {
		return inTime(func() int {
			port, err := net.LookupPort("tcp", service)
			if err != nil {
				return 0
			}
			return port
		})
	},
	IsHere: isHere,
}

// suggestions are the command lines that t, a target of cmd that failed with
// code, may have been meant as.
func suggestions(cmd *cobra.Command, t model.Target, code int, several bool) []model.Suggestion {
	// Of a container witr can't tell only whether a runtime that refused it, or
	// didn't answer, has one of that name; the others' may be what was meant.
	unsure := t.Type == model.TargetContainer && (code == ExitPermission || code == ExitInternalError)
	if code != ExitNotFound && code != ExitInvalidInput && !unsure || !typed(cmd) {
		return nil // it exists, or witr can't tell
	}
	l := commandLine(cmd)
	l.Several = several
	return typable(hint.Failed(l, t, hintSystem))
}

// unclear are the command lines that t, a name that fits several programs, may
// have been meant as.
func unclear(cmd *cobra.Command, t model.Target, several bool) []model.Suggestion {
	return reread(cmd, t, several, hint.Unclear)
}

// notAName is unclear for a name that something only has as an argument.
func notAName(cmd *cobra.Command, t model.Target, several bool) []model.Suggestion {
	return reread(cmd, t, several, hint.NotAName)
}

func reread(cmd *cobra.Command, t model.Target, several bool, read func(hint.Line, model.Target, hint.System) []model.Suggestion) []model.Suggestion {
	if !typed(cmd) {
		return nil
	}
	l := commandLine(cmd)
	l.Several = several
	return typable(read(l, t, hintSystem))
}

// typed reports whether cmd runs a command line that somebody typed, or could
// have (standsFor).
func typed(cmd *cobra.Command) bool {
	_, ok := lineOf(cmd)
	return ok || cmd.Name() != ""
}

// lineKey is what a command's context has its line under (standsFor).
type lineKey struct{}

// standsFor sets the command line that asks the same as cmd, which nobody
// typed: witr mcp's questions run in a command of their own. command is ""
// for witr itself.
func standsFor(cmd *cobra.Command, command string, args []string) {
	line := hint.Line{Args: args, Command: command, Commands: HintCommands(rootCmd)}
	cmd.SetContext(context.WithValue(context.Background(), lineKey{}, line))
}

func lineOf(cmd *cobra.Command) (l hint.Line, ok bool) {
	if ctx := cmd.Context(); ctx != nil {
		l, ok = ctx.Value(lineKey{}).(hint.Line)
	}
	return l, ok
}

// typable are the hints that can be typed as they are shown. A name with a
// character that no quotes hold in Windows' shells can't, nor one with a tab or
// anything else that is shown as something it isn't.
func typable(hints []model.Suggestion) []model.Suggestion {
	return slices.DeleteFunc(hints, func(h model.Suggestion) bool {
		return slices.ContainsFunc(h.Args, func(a string) bool { return !output.CanQuote(a) || output.SanitizeTerminalLine(a) != a })
	})
}

// once leaves out the hints that this run has printed for another target:
// "port 80" is two names that were meant as one.
func (f appFlags) once(hints []model.Suggestion) []model.Suggestion {
	return slices.DeleteFunc(hints, func(h model.Suggestion) bool {
		return !f.first(strings.Join(h.Args, "\x00"))
	})
}

// first reports whether this run hasn't printed text for another target yet,
// and keeps that it does now. In JSON every target's entry has its own.
func (f appFlags) first(text string) bool {
	if f.json || f.given == nil {
		return true
	}
	seen := f.given[text]
	f.given[text] = true
	return !seen
}

// commandLine is the command line that ran cmd.
func commandLine(cmd *cobra.Command) hint.Line {
	if l, ok := lineOf(cmd); ok {
		return l
	}
	l := hint.Line{Args: os.Args[1:], Commands: HintCommands(cmd.Root())}
	if cmd != cmd.Root() {
		l.Command = cmd.Name()
	}
	return l
}

// HintCommands are witr itself, root, and its own commands, with their flags.
// Exported for the playground's fixtures.
func HintCommands(root *cobra.Command) []hint.Command {
	var out []hint.Command
	for _, c := range slices.Concat([]*cobra.Command{root}, root.Commands()) {
		if c.Name() == "help" || c.Name() == "completion" || c.Hidden {
			continue
		}
		// Asked with a stand-in for c: witr down's own check answers a name
		// given to it, with --json by printing the report.
		noNames := c.Args != nil && c.Args(&cobra.Command{Use: c.Use}, []string{"x"}) != nil
		known := hint.Command{Name: c.Name(), Short: c.Short, NoNames: noNames}
		if c == root {
			known.Name = ""
		}
		c.InitDefaultHelpFlag() // cobra adds these when the command runs
		c.InitDefaultVersionFlag()
		c.Flags().VisitAll(func(f *pflag.Flag) {
			known.Flags = append(known.Flags, hint.Flag{Name: f.Name, Shorthand: f.Shorthand, Bool: f.Value.Type() == "bool", List: f.Value.Type() == "stringSlice"})
		})
		out = append(out, known)
	}
	return out
}

// hintedError is an error about the command line with what may have been meant
// instead. Its message has both; JSON keeps them apart.
type hintedError struct {
	err   error
	hints []model.Suggestion
}

func (e *hintedError) Error() string { return e.err.Error() + "\n\n" + output.DidYouMean(e.hints, "") }
func (e *hintedError) Unwrap() error { return e.err }

func withHints(err error, hints []model.Suggestion) error {
	if len(hints) == 0 {
		return err
	}
	return &hintedError{err, hints}
}

// hintFlag adds to err, about a command line that can't be parsed, what an
// unknown flag may have been meant as.
func hintFlag(cmd *cobra.Command, err error) error {
	var unknown *pflag.NotExistError
	if !errors.As(err, &unknown) {
		return err
	}
	return withHints(err, typable(hint.BadFlag(commandLine(cmd), unknown.GetSpecifiedName())))
}

// hintFilter adds to err, about a filter of witr all, what a bad target value
// may have been meant as.
func hintFilter(cmd *cobra.Command, err error) error {
	var bad *filterError
	if !errors.As(err, &bad) || bad.target == nil {
		return err
	}
	return withHints(err, suggestions(cmd, *bad.target, ExitInvalidInput, false))
}

// portUse says who uses port, as witr --port finds it.
func portUse(port int) string {
	t := model.Target{Type: model.TargetPort, Value: fmt.Sprint(port)}
	pids, err := resolveTarget(t, false)
	switch {
	case err == nil && len(pids) > 0:
		// From the list of processes: reading one asks its container's
		// runtime for a name, for as long as that takes.
		list, _ := target.Candidates()
		i := slices.IndexFunc(list, func(c target.Candidate) bool { return c.PID == pids[0] && len(c.Names) > 0 })
		if i < 0 {
			return fmt.Sprintf("port %d is in use", port)
		}
		return fmt.Sprintf("%s (pid %d) uses port %d", list[i].Names[0], pids[0], port)
	case errors.Is(err, target.ErrSocketOwnerUnknown):
		return fmt.Sprintf("port %d is in use", port)
	}
	var c *model.ContainerMatch
	askRuntimes(func() { c, _ = containerByPort(port, "") })
	if c != nil {
		return fmt.Sprintf("container %s (%s) publishes port %d", c.Name, c.Runtime, port)
	}
	return ""
}

var containersListed batch.Cached[[]hint.Container]

// knownContainers and listedContainers are procpkg's; variables for tests.
var (
	knownContainers  = procpkg.KnownContainers
	listedContainers = procpkg.ListedContainers
)

// containers are the containers of every runtime, those that aren't up last,
// listed once a run, or once a question (newQuestion).
func containers() []hint.Container {
	return containersListed.Get(time.Hour, func() []hint.Container {
		var up, ended []*model.ContainerMatch
		if !askRuntimes(func() { up, ended = knownContainers() }) {
			up, ended = listedContainers() // of the runtimes that did answer the lookup
		}
		var out []hint.Container
		for i, c := range slices.Concat(up, ended) {
			if c.Name != "" {
				out = append(out, hint.Container{Name: c.Name, Runtime: c.Runtime, State: c.State, Down: i >= len(up)})
			}
		}
		return out
	})
}

// newQuestion starts over for a witr that answers one question after another
// (witr mcp): nothing that an earlier answer read is used again, and its hints
// may wait as long as those of a run. ctx ends the question when the app cancels
// it, done when it is answered.
func newQuestion(ctx context.Context) (done func()) {
	batch.Expire()
	runtimesWaited = 0
	answered, end := batch.Answering(ctx), procpkg.Question()
	return func() {
		end()
		answered()
	}
}

// hintWait is how long a hint is worth waiting for.
const hintWait = time.Second

// runtimesWaited is how long hints have waited for container runtimes.
var runtimesWaited time.Duration

// askRuntimes runs f, which lists containers. All of a run's hints together
// wait hintWait for that: a runtime that doesn't answer has ten seconds to do
// so in a lookup. When that time is up, f doesn't run, and askRuntimes is false.
func askRuntimes(f func()) bool {
	left := hintWait - runtimesWaited
	if left <= 0 {
		return false
	}
	start := time.Now()
	procpkg.ListingsWithin(left, f)
	runtimesWaited += time.Since(start)
	return true
}

// inTime is what f returns, or nothing when it takes longer than hintWait, as the
// name of a service can where a network service is asked for it.
func inTime[T any](f func() T) T {
	done := make(chan T, 1)
	go func() { done <- f() }()
	select {
	case v := <-done:
		return v
	case <-time.After(hintWait):
		var none T
		return none
	}
}

// isHere reports whether host is a name or an address of this machine.
func isHere(host string) bool {
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	if host == "" {
		return false
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	if own, err := os.Hostname(); err == nil {
		own = strings.ToLower(own)
		if short, _, _ := strings.Cut(own, "."); host == own || host == short {
			return true
		}
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	if addr.IsLoopback() || addr.IsUnspecified() {
		return true
	}
	own, _ := net.InterfaceAddrs()
	return slices.ContainsFunc(own, func(a net.Addr) bool {
		p, err := netip.ParsePrefix(a.String())
		return err == nil && p.Addr().Unmap() == addr.Unmap().WithZone("")
	})
}
