// Package hint finds the command line that a user may have meant, when the
// one they gave names nothing: a number or an address given as a name, a
// mistyped name or flag, a flag of another command.
//
// A suggestion rests on something: a process that runs, a port that is in use,
// a file that exists, a flag that witr has, or a word that says what the next
// one is ("port 22"). When there is no such thing, there is no suggestion.
package hint

import (
	"fmt"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/target"
	"github.com/pranshuparmar/witr/pkg/model"
)

// maxHints is how many suggestions are worth reading.
const maxHints = 3

// System is what a hint can check on the machine. Each is asked only when it
// matters, and only after a lookup failed.
type System struct {
	// Processes are the running processes a name can mean, and the PIDs among
	// them that it never does (witr and what launched it).
	Processes func() ([]target.Candidate, map[int]bool)
	// Services are the running services whose name alike accepts, nil when
	// there is no service manager to ask.
	Services func(alike func(name string) bool) []target.Service
	// Idle are the names, among those that alike accepts, of the services that
	// aren't running.
	Idle func(alike func(name string) bool) []string
	// PortUse says that a port is in use, and by what if that is known
	// ("postgres (pid 813) uses port 5432"); "" when it isn't.
	PortUse func(port int) string
	// Containers are the containers of every runtime, stopped ones too.
	Containers func() []Container
	// PathKind is what is at a path, "file" or "folder"; "" for nothing.
	PathKind func(path string) string
	// PortOf is the port the system knows a service by (http), 0 for none.
	PortOf func(service string) int
	// IsHere reports whether a host name or address is this machine.
	IsHere func(host string) bool
}

// Container is a container; State is its runtime's word for it, such as
// running or exited, and Down whether that isn't up.
type Container struct {
	Name, Runtime, State string
	Down                 bool
}

func (c Container) String() string {
	if c.State == "" {
		return "container " + c.Name + " (" + c.Runtime + ")"
	}
	return "container " + c.Name + " (" + c.Runtime + ", " + strings.ToLower(c.State) + ")"
}

// Line is the command line that failed.
type Line struct {
	Args []string // without the program
	// Several is whether witr was asked about more than one target, each
	// answered on its own.
	Several bool
	// Command is the command it ran, "" for witr itself.
	Command string
	// Commands are witr itself (with the name "") and its commands.
	Commands []Command
}

// Command is a command and the flags it has.
type Command struct {
	Name, Short string
	Flags       []Flag
	// NoNames is whether it takes nothing but options (skill, mcp).
	NoNames bool
}

// Flag is a flag of a command.
type Flag struct {
	Name, Shorthand string
	Bool            bool
	// List is whether it takes several values, with commas between them.
	List bool
}

// apart reports whether c isn't about what runs, as witr itself and witr all
// are.
func (c Command) apart() bool { return c.Name != "" && c.Name != "all" }

// itself is l asked of witr rather than of the command it starts with, if witr
// takes all of it, but for the word at skip.
func (l Line) itself(skip int) (Line, bool) {
	root, _ := l.command("")
	own := Line{Args: l.with(0, 1), Commands: l.Commands, Several: l.Several}
	return own, own.valid(root, skip)
}

// target reports whether f says what to explain, not how.
func (f Flag) target() bool {
	switch model.TargetType(f.Name) {
	case model.TargetPID, model.TargetPort, model.TargetFile, model.TargetContainer:
		return true
	}
	return false
}

// takes reports whether value can be f's: a port and a PID are numbers. What
// follows a flag that takes no value is something else, so anything can.
func (f Flag) takes(value string) bool {
	ok := func(n int) bool { return n > 0 }
	switch model.TargetType(f.Name) {
	case model.TargetPort:
		ok = isPort
	case model.TargetPID:
	default:
		return true
	}
	return !slices.ContainsFunc(strings.Split(value, ","), func(v string) bool {
		n, err := strconv.Atoi(strings.TrimSpace(v))
		return err != nil || !ok(n)
	})
}

// flag is c's flag of that name or letter.
func (c Command) flag(name string) (Flag, bool) {
	i := slices.IndexFunc(c.Flags, func(f Flag) bool {
		return f.Name == name || len(name) == 1 && f.Shorthand == name
	})
	if i < 0 {
		return Flag{}, false
	}
	return c.Flags[i], true
}

// option is an argument that starts with a dash: a long flag, or one or more
// letters.
type option struct {
	flags    []Flag
	before   string // the letters before the last, as an option: -s in -sp1
	value    string
	attached bool // the value is part of the argument
}

func (o option) last() Flag { return o.flags[len(o.flags)-1] }

// takesNext reports whether the argument after o is its value.
func (o option) takesNext() bool { return !o.last().Bool && !o.attached }

func isOption(arg string) bool { return strings.HasPrefix(arg, "-") && arg != "-" }

// option reads arg as pflag does; ok is false when c has no such option.
func (c Command) option(arg string) (o option, ok bool) {
	if long, isLong := strings.CutPrefix(arg, "--"); isLong {
		name, value, attached := strings.Cut(long, "=")
		i := slices.IndexFunc(c.Flags, func(f Flag) bool { return f.Name == name })
		if i < 0 {
			return option{}, false
		}
		return option{flags: c.Flags[i : i+1], value: value, attached: attached}, true
	}
	for i := 1; i < len(arg); i++ {
		at := slices.IndexFunc(c.Flags, func(f Flag) bool { return f.Shorthand == arg[i:i+1] })
		if at < 0 {
			return option{}, false
		}
		o.flags = append(o.flags, c.Flags[at])
		if i > 1 {
			o.before = arg[:i]
		}
		if rest := arg[i+1:]; rest != "" && (!o.last().Bool || rest[0] == '=') {
			o.value, o.attached = strings.TrimPrefix(rest, "="), true
			break
		}
	}
	return o, len(o.flags) > 0
}

func (l Line) command(name string) (Command, bool) {
	i := slices.IndexFunc(l.Commands, func(c Command) bool { return c.Name == name })
	if i < 0 {
		return Command{}, false
	}
	return l.Commands[i], true
}

// options is where l's options end: at "--", or at its end.
func (l Line) options() int {
	if i := slices.Index(l.Args, "--"); i >= 0 {
		return i
	}
	return len(l.Args)
}

// with is l's arguments with the n from i replaced.
func (l Line) with(i, n int, words ...string) []string {
	return slices.Concat(l.Args[:i], words, l.Args[i+n:])
}

// commandAt is the place of the word that cobra takes for a command: the first
// that is neither an option nor the value of one, -1 for none. It looks before
// it knows the command and reads options more simply than pflag does: the word
// after a group of letters (-sp 80) is no value to it, and the one after an
// option it doesn't know is.
func (l Line) commandAt() int {
	root, _ := l.command("")
	for i := 0; i < len(l.Args); i++ {
		arg := l.Args[i]
		if arg == "--" {
			break
		}
		if arg == "" || arg == "-" || strings.HasPrefix(arg, "-") && strings.Contains(arg, "=") {
			continue
		}
		if arg[0] != '-' {
			return i
		}
		long := strings.HasPrefix(arg, "--")
		if !long && len(arg) != 2 {
			continue
		}
		known := slices.ContainsFunc(root.Flags, func(f Flag) bool {
			if f.Name == "help" || f.Name == "version" { // cobra adds them later
				return false
			}
			return f.Bool && (long && f.Name == arg[2:] || !long && f.Shorthand == arg[1:])
		})
		if !known {
			i++
		}
	}
	return -1
}

// commandFirst is l with its command as the first word, where nothing put
// before it can hide it.
func (l Line) commandFirst() Line {
	if i := l.commandAt(); l.Command != "" && i > 0 && l.Args[i] == l.Command {
		l.Args = slices.Concat([]string{l.Command}, l.Args[:i], l.Args[i+1:])
	}
	return l
}

// own is args, a line for witr itself, with the names after -- when cobra
// would take one of them for a command, as in --pid 900 all, and with the
// letters of a group apart when it would take their value for one.
func (l Line) own(args []string) []string {
	own := Line{Args: args, Commands: l.Commands}
	if i := own.commandAt(); l.Command != "" || i < 0 || !own.isCommand(args[i]) {
		return args
	}
	cmd, _ := own.command("")
	end := own.options()
	var options, names []string
	for i := 0; i < end; i++ {
		if !isOption(args[i]) {
			names = append(names, args[i])
			continue
		}
		o, ok := cmd.option(args[i])
		if !ok || !o.takesNext() || i+1 == end {
			options = append(options, args[i])
			continue
		}
		if o.before != "" && own.isCommand(args[i+1]) {
			options = append(options, o.before, "-"+o.last().Shorthand, args[i+1])
		} else {
			options = append(options, args[i:i+2]...)
		}
		i++
	}
	if names = append(names, args[min(end+1, len(args)):]...); len(names) == 0 {
		return options
	}
	return slices.Concat(options, []string{"--"}, names)
}

// exact reports whether names have to fit whole (--exact).
func (l Line) exact() bool { return l.on("exact") }

// explainsEnded reports whether what l runs says why something isn't running:
// witr all is about what runs, and so are the views of a process.
func (l Line) explainsEnded() bool {
	return l.Command == "down" || l.Command == "" && !slices.ContainsFunc([]string{"tree", "env", "warnings", "interactive"}, l.on)
}

// containers are the ones that l can explain.
func (l Line) containers(sys System) []Container {
	list := sys.Containers()
	if l.Command == "down" {
		return slices.DeleteFunc(slices.Clone(list), func(c Container) bool { return !c.Down })
	}
	if l.explainsEnded() {
		return list
	}
	return slices.DeleteFunc(slices.Clone(list), func(c Container) bool { return c.Down })
}

// idle are the services that aren't running that alike accepts, if l can
// explain them.
func (l Line) idle(sys System, alike func(name string) bool) []string {
	if sys.Idle == nil || !l.explainsEnded() {
		return nil
	}
	return sys.Idle(alike)
}

// on reports whether l has the flag called name, which takes no value.
func (l Line) on(name string) bool {
	cmd, _ := l.command(l.Command)
	on := false
	for i := 0; i < l.options(); i++ {
		if !isOption(l.Args[i]) {
			continue
		}
		o, ok := cmd.option(l.Args[i])
		switch {
		case !ok:
		case o.last().Name == name && o.attached:
			on, _ = strconv.ParseBool(o.value)
		case slices.ContainsFunc(o.flags, func(f Flag) bool { return f.Name == name }):
			on = true
		}
		if ok && o.takesNext() {
			i++
		}
	}
	return on
}

// way is how l's command looks names up.
func (l Line) way() target.Way { return target.Way{Exact: l.exact(), List: l.Command == "all"} }

// spread is l with value, given to the flag typ, in words of its own: -spx as
// -s -p x, and --pid 1,x as --pid 1 --pid x.
func (l Line) spread(typ model.TargetType, value string) Line {
	cmd, _ := l.command(l.Command)
	for i := 0; i < l.options(); i++ {
		if !isOption(l.Args[i]) {
			continue
		}
		o, ok := cmd.option(l.Args[i])
		if !ok || o.last().Bool {
			continue
		}
		given, n := o.value, 1
		if o.takesNext() {
			if i+1 == len(l.Args) {
				break
			}
			given, n = l.Args[i+1], 2
		}
		values := []string{given}
		if o.last().List {
			values = strings.Split(given, ",")
		}
		for i := range values {
			values[i] = strings.TrimSpace(values[i]) // "1, x"
		}
		at := slices.Index(values, strings.TrimSpace(value))
		if o.last().Name != string(typ) || at < 0 {
			i += n - 1
			continue
		}
		flag := "--" + o.last().Name
		if !strings.HasPrefix(l.Args[i], "--") {
			flag = "-" + o.last().Shorthand
		}
		var words []string
		if o.before != "" {
			words = append(words, o.before)
		}
		if others := slices.Delete(values, at, at+1); len(others) > 0 {
			words = append(words, flag, strings.Join(others, ","))
		}
		l.Args = l.with(i, n, append(words, flag, value)...)
		return l
	}
	return l
}

// value finds the word that gives value to the flag typ, or as a name: the
// words to replace to say it another way are Args[i:i+n].
func (l Line) value(typ model.TargetType, value string) (i, n int, ok bool) {
	cmd, _ := l.command(l.Command)
	given := func(arg string) bool { return strings.TrimSpace(arg) == strings.TrimSpace(value) }
	end := l.options()
	command := -1
	if l.Command != "" {
		command = slices.Index(l.Args, l.Command)
	}
	for i := 0; i < len(l.Args); i++ {
		arg := l.Args[i]
		if i >= end || !isOption(arg) {
			if typ == model.TargetName && given(arg) && i != end && i != command {
				return i, 1, true
			}
			continue
		}
		o, known := cmd.option(arg)
		if !known || o.last().Bool {
			continue
		}
		mine := o.last().Name == string(typ)
		switch {
		case o.attached && mine && given(o.value):
			return i, 1, true
		case o.attached:
		case i+1 < len(l.Args) && mine && given(l.Args[i+1]):
			return i, 2, true
		default:
			i++
		}
	}
	return 0, 0, false
}

// only is l about nothing but the target t, for a line with several.
func (l Line) only(t model.TargetType, value string) Line {
	if !l.Several {
		return l
	}
	cmd, _ := l.command(l.Command)
	var args []string
	if l.Command != "" {
		args = append(args, l.Command)
	}
	for i := 0; i < l.options(); i++ {
		arg := l.Args[i]
		if !isOption(arg) {
			continue
		}
		o, ok := cmd.option(arg)
		if !ok {
			continue
		}
		words := l.Args[i : i+1]
		if o.takesNext() {
			if i++; i == len(l.Args) {
				break // it has no value
			}
			words = l.Args[i-1 : i+1]
		}
		switch {
		case !o.last().target():
			args = append(args, words...)
		case o.before != "":
			args = append(args, o.before)
		}
	}
	if t == model.TargetName {
		args = append(args, l.asName(value)...)
	} else {
		args = append(args, "--"+string(t), value)
	}
	return Line{Args: args, Command: l.Command, Commands: l.Commands}
}

// say is l with words, an option with its value or a name (asName), in place
// of value given as typ.
func (l Line) say(typ model.TargetType, value string, words ...string) []string {
	i, n, ok := l.value(typ, value)
	if !ok { // it isn't on the line as it was read: leave the other targets out
		l.Several = true
		l = l.only(typ, value)
		if i, n, ok = l.value(typ, value); !ok {
			return words
		}
	}
	end := l.options()
	options := slices.Clone(l.Args[:end])
	names := slices.Clone(l.Args[min(end+1, len(l.Args)):])
	word := words[len(words)-1]
	switch first := words[0]; {
	case i > end && first != "--" && strings.HasPrefix(first, "--"):
		names = slices.Delete(names, i-end-1, i-end)
		options = append(options, words...)
	case i > end:
		names[i-end-1] = word
	case first == "--":
		options = slices.Delete(options, i, i+n)
		names = append(names, word)
	default:
		options = slices.Replace(options, i, i+n, words...)
	}
	if len(names) > 0 {
		options = slices.Concat(options, []string{"--"}, names)
	}
	return l.own(options)
}

// asName is a name as arguments. One that looks like an option goes after --,
// and so does one that witr takes for a command.
func (l Line) asName(name string) []string {
	if strings.HasPrefix(name, "-") || l.Command == "" && l.isCommand(name) {
		return []string{"--", name}
	}
	return []string{name}
}

func (l Line) isCommand(name string) bool {
	if name == "help" || name == "completion" {
		return true
	}
	_, ok := l.command(name)
	return ok && name != ""
}

// typeWords are the words that say what the next one is, as in "port 22".
var typeWords = map[string]string{
	"pid": "pid", "port": "port", "file": "file", "container": "container",
	"process": "", "name": "", "service": "",
}

// Failed finds what else t, which witr found nothing for, may have meant.
func Failed(l Line, t model.Target, sys System) []model.Suggestion {
	value := strings.TrimSpace(t.Value)
	if value == "" {
		return nil
	}
	l = l.commandFirst()
	if t.Type != model.TargetName {
		if out := oneDash(l, value); out != nil {
			return out
		}
		l = l.spread(t.Type, t.Value).only(t.Type, t.Value)
	}
	var out []model.Suggestion
	switch t.Type {
	case model.TargetName:
		out = failedName(l, t.Value, value, sys)
	case model.TargetPort:
		out = failedPort(l, t.Value, value, sys)
	case model.TargetPID:
		out = failedPID(l, t.Value, value, sys)
	case model.TargetContainer:
		out = failedContainer(l, t.Value, value, sys)
	}
	return out[:min(len(out), maxHints)]
}

// Unclear finds what else the name t, which fits several programs equally
// well, may have meant: a port or a PID, given as a bare number or as in
// "port 22".
func Unclear(l Line, t model.Target, sys System) []model.Suggestion {
	return reread(l, t, sys, false)
}

// NotAName is Unclear for a name that something only has as an argument, so
// that a port or a PID is likelier. That "process" says what nginx is in
// "process nginx" is nothing new then: nginx is looked up too.
func NotAName(l Line, t model.Target, sys System) []model.Suggestion {
	return reread(l, t, sys, true)
}

func reread(l Line, t model.Target, sys System, asFlag bool) []model.Suggestion {
	if t.Type != model.TargetName {
		return nil
	}
	l = l.commandFirst()
	if at, _, ok := l.value(t.Type, t.Value); ok && at < l.options() {
		if asFlag && isTypeWord(l, at) && typeWords[strings.ToLower(l.Args[at])] == "" {
			return nil
		}
		if out, ok := typeWord(l, at, sys); ok {
			return out
		}
		if out, ok := afterTypeWord(l, at, sys); ok {
			return out
		}
	}
	n, err := strconv.Atoi(strings.TrimSpace(t.Value))
	if err != nil {
		return nil
	}
	return number(l.only(t.Type, t.Value), t.Value, n, sys)
}

// SaysType reports whether the name t only says what the next word is, as port
// does in "port 22".
func SaysType(l Line, t model.Target, sys System) bool {
	if t.Type != model.TargetName {
		return false
	}
	l = l.commandFirst()
	at, _, ok := l.value(t.Type, t.Value)
	if !ok || at >= l.options() {
		return false
	}
	out, ok := typeWord(l, at, sys)
	return ok && len(out) > 0
}

func failedName(l Line, given, value string, sys System) []model.Suggestion {
	var out []model.Suggestion
	if at, _, ok := l.value(model.TargetName, given); ok && at < l.options() {
		if out, ok := typeWord(l, at, sys); ok {
			return out
		}
		if out, ok := afterTypeWord(l, at, sys); ok {
			return out
		}
		if l.Command == "" && at == firstName(l) {
			out = commandHint(l, at)
		}
	}
	l = l.only(model.TargetName, given)
	if l.Command == "down" { // which takes nothing but names
		own, ok := l.itself(-1)
		_, isPort := address(value, sys)
		if _, err := strconv.Atoi(value); err == nil || isPort {
			if ok {
				return failedName(own, given, value, sys)
			}
			return nil
		}
		for _, c := range sys.Containers() {
			if ok && !c.Down && strings.EqualFold(c.Name, value) { // it isn't down
				return []model.Suggestion{{Args: own.say(model.TargetName, given, "--container", c.Name), Reason: c.String()}}
			}
		}
		return similarNames(l, model.TargetName, given, value, sys, l.containers(sys))
	}
	if n, err := strconv.Atoi(value); err == nil {
		return number(l, given, n, sys)
	}
	if port, ok := address(value, sys); ok {
		return portHint(l, model.TargetName, given, port, sys)
	}
	if kind := sys.PathKind(value); kind == "file" || kind != "" && strings.ContainsAny(value, `/\`) {
		return []model.Suggestion{{Args: l.say(model.TargetName, given, "--file", value), Reason: "that " + kind + " exists"}}
	}
	containers := l.containers(sys)
	for _, c := range containers {
		if strings.EqualFold(c.Name, value) {
			out = append(out, model.Suggestion{Args: l.say(model.TargetName, given, "--container", c.Name), Reason: c.String()})
			containers = nil // so it's no misspelling of another's
			break
		}
	}
	return append(out, similarNames(l, model.TargetName, given, value, sys, containers)...)
}

// firstName is the place of the first word that is neither an option nor the
// value of one, or -1.
func firstName(l Line) int {
	cmd, _ := l.command(l.Command)
	for i := 0; i < l.options(); i++ {
		if !isOption(l.Args[i]) {
			return i
		}
		if o, ok := cmd.option(l.Args[i]); ok && o.takesNext() {
			i++
		}
	}
	return -1
}

func isTypeWord(l Line, i int) bool {
	_, ok := typeWords[strings.ToLower(l.Args[i])]
	return ok && i+1 < l.options() && !strings.HasPrefix(l.Args[i+1], "-")
}

// typeWord reads "port 22" as --port 22. ok is whether the word at i is one
// that says what the next is.
func typeWord(l Line, i int, sys System) (out []model.Suggestion, ok bool) {
	if !isTypeWord(l, i) {
		return nil, false
	}
	value := l.Args[i+1]
	flag := typeWords[strings.ToLower(l.Args[i])]
	if l.Command == "down" && flag != "" { // which has no such option
		own, ok := l.itself(i - 1)
		if !ok {
			return nil, true
		}
		return typeWord(own, i-1, sys)
	}
	switch flag {
	case "":
		l.Args = l.with(i, 1)
		return []model.Suggestion{{Args: l.say(model.TargetName, value, l.asName(value)...)}}, true
	case "port":
		n, err := strconv.Atoi(value)
		if err != nil || !isPort(n) {
			return nil, true
		}
		return []model.Suggestion{{Args: l.own(l.with(i, 1, "--port")), Reason: sys.PortUse(n)}}, true
	case "pid":
		n, err := strconv.Atoi(value)
		if err != nil || n <= 0 {
			return nil, true
		}
		return []model.Suggestion{{Args: l.own(l.with(i, 1, "--pid")), Reason: hasPID(n, sys)}}, true
	}
	return []model.Suggestion{{Args: l.own(l.with(i, 1, "--"+flag))}}, true
}

// afterTypeWord is typeWord for the word after it: 22 in "port 22". One after
// a word that needs no flag ("process nginx") is a name like any other.
func afterTypeWord(l Line, i int, sys System) ([]model.Suggestion, bool) {
	if i == 0 || !isTypeWord(l, i-1) || typeWords[strings.ToLower(l.Args[i-1])] == "" {
		return nil, false
	}
	return typeWord(l, i-1, sys)
}

func isPort(n int) bool { return n >= 1 && n <= 65535 }

func hasPID(n int, sys System) string {
	candidates, _ := sys.Processes()
	for _, c := range candidates {
		if c.PID == n && len(c.Names) > 0 {
			return fmt.Sprintf("process %d is %s", n, c.Names[0])
		}
	}
	return ""
}

// number is for a number given as a name: a port or a PID, if there is one.
func number(l Line, given string, n int, sys System) []model.Suggestion {
	var out []model.Suggestion
	if isPort(n) {
		out = portHint(l, model.TargetName, given, n, sys)
	}
	if why := hasPID(n, sys); why != "" {
		out = append(out, model.Suggestion{Args: l.say(model.TargetName, given, "--pid", strconv.Itoa(n)), Reason: why})
	}
	return out
}

func portHint(l Line, typ model.TargetType, given string, port int, sys System) []model.Suggestion {
	why := sys.PortUse(port)
	if why == "" {
		return nil
	}
	return []model.Suggestion{{Args: l.say(typ, given, "--port", strconv.Itoa(port)), Reason: why}}
}

// address reads the port of an address of this machine: :8080,
// localhost:3000, [::1]:3000 or http://localhost:3000/login.
func address(s string, sys System) (port int, ok bool) {
	if scheme, _, found := strings.Cut(s, "://"); found {
		u, err := url.Parse(s)
		if err != nil || !sys.IsHere(u.Hostname()) {
			return 0, false
		}
		if s = u.Port(); s == "" {
			port = sys.PortOf(strings.ToLower(scheme))
			return port, port > 0
		}
		s = ":" + s
	}
	i := strings.LastIndexByte(s, ':')
	if i < 0 {
		return 0, false
	}
	host := s[:i]
	port, err := strconv.Atoi(s[i+1:])
	if err != nil || !isPort(port) || strings.HasPrefix(s[i+1:], "+") {
		return 0, false
	}
	bare := strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	if a, err := netip.ParseAddr(bare); err == nil && a.IsUnspecified() || host == "" || host == "*" {
		return port, true
	}
	return port, sys.IsHere(bare)
}

// commandHint is for a first word that is nearly the name of a command, or a
// name other tools have for one of witr's.
func commandHint(l Line, at int) []model.Suggestion {
	word := strings.ToLower(l.Args[at])
	for _, c := range l.Commands {
		if c.Name != "" && nearCommand(word, c) && l.valid(c, at) {
			return []model.Suggestion{{Args: slices.Concat([]string{c.Name}, l.with(at, 1)), Reason: lowerFirst(c.Short)}}
		}
	}
	return nil
}

// nearCommand reports whether word is the start of a command's name, a
// misspelling of it, or what other tools call witr all. One that isn't about
// what runs has to be nearer, as a name does: witr kill isn't witr skill, and
// tcp isn't mcp.
func nearCommand(word string, c Command) bool {
	if len(word) >= 3 && strings.HasPrefix(c.Name, word) {
		return true
	}
	near := target.Near
	if c.apart() {
		near = target.Misspelt
	}
	if _, ok := near(word, c.Name); ok {
		return true
	}
	return c.Name == "all" && (word == "al" || word == "ls" || word == "ps" || word == "list")
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// valid reports whether command c has every option of l, and takes names if l
// has any, leaving out the word at skip.
func (l Line) valid(c Command, skip int) bool {
	if c.NoNames {
		bare := l.as(c)
		if skip >= 0 {
			bare.Args = l.with(skip, 1)
		}
		if firstName(bare) >= 0 || bare.options()+1 < len(bare.Args) {
			return false
		}
	}
	for i, arg := range l.Args[:l.options()] {
		if i == skip || !isOption(arg) {
			continue
		}
		if _, ok := c.option(arg); !ok {
			return false
		}
	}
	return true
}

// notRunning is the reason for a service that isn't.
const notRunning = "that service isn't running"

// similarNames finds the names that value may be a misspelling of: those of
// what runs, then of the services that don't, then of the containers, or for
// witr down what runs last. Only the closest are kept.
func similarNames(l Line, typ model.TargetType, given, value string, sys System, containers []Container) []model.Suggestion {
	var out []model.Suggestion
	var distances []int
	seen := map[string]bool{}
	add := func(name string, distance int, args []string, why string) {
		if key := strings.ToLower(name); !seen[key] {
			seen[key] = true
			out = append(out, model.Suggestion{Args: l.say(typ, given, args...), Reason: why})
			distances = append(distances, distance)
		}
	}
	query := strings.ToLower(value)
	running := func() {
		candidates, skip := sys.Processes()
		for _, like := range target.Similar(value, candidates, skip, sys.Services, l.way()) {
			why := howMany(like)
			if len(like.PIDs) == 1 {
				why = processName(candidates, like.PIDs[0]) + " is running"
				if like.Service {
					why = processName(candidates, like.PIDs[0]) + " runs as that service"
				}
			}
			add(like.Name, like.Distance, l.asName(like.Name), why)
		}
	}
	down := l.Command == "down"
	if !down {
		running()
	}
	for _, name := range l.idle(sys, func(n string) bool { _, ok := target.MisspeltService(query, strings.ToLower(n)); return ok }) {
		d, _ := target.MisspeltService(query, strings.ToLower(name))
		add(name, d, l.asName(name), notRunning)
	}
	for _, c := range containers {
		if d, ok := target.Misspelt(query, strings.ToLower(c.Name)); ok {
			words := []string{"--container", c.Name}
			if down {
				words = l.asName(c.Name)
			}
			add(c.Name, d, words, c.String())
		}
	}
	if down {
		running()
	}
	var closest []model.Suggestion
	for i, h := range out {
		if distances[i] == slices.Min(distances) {
			closest = append(closest, h)
		}
	}
	return closest
}

// processName is "nginx (pid 813)", or "process 813" for one that isn't among
// candidates: it started after they were listed.
func processName(candidates []target.Candidate, pid int) string {
	i := slices.IndexFunc(candidates, func(c target.Candidate) bool { return c.PID == pid && len(c.Names) > 0 })
	if i < 0 {
		return fmt.Sprintf("process %d", pid)
	}
	return fmt.Sprintf("%s (pid %d)", candidates[i].Names[0], pid)
}

func howMany(l target.Like) string {
	switch {
	case l.Service:
		return fmt.Sprintf("%d processes run as that service", len(l.PIDs))
	case l.Whole:
		return fmt.Sprintf("%d processes have that name", len(l.PIDs))
	case l.Word:
		return fmt.Sprintf("%d processes have that word in their name", len(l.PIDs))
	}
	return fmt.Sprintf("%d processes match that name", len(l.PIDs))
}

func called(l Line, typ model.TargetType, given, value string, sys System) []model.Suggestion {
	candidates, skip := sys.Processes()
	like, ok := target.Called(value, candidates, skip, sys.Services, l.way())
	if !ok {
		if len(l.idle(sys, func(n string) bool { return strings.EqualFold(n, value) })) > 0 {
			return []model.Suggestion{{Args: l.say(typ, given, l.asName(value)...), Reason: notRunning}}
		}
		return nil
	}
	why := howMany(like)
	switch {
	case len(like.PIDs) != 1:
	case like.Service:
		why = processName(candidates, like.PIDs[0]) + " runs as that service"
	default:
		why = fmt.Sprintf("process %d has that name", like.PIDs[0])
	}
	return []model.Suggestion{{Args: l.say(typ, given, l.asName(value)...), Reason: why}}
}

func failedPort(l Line, given, value string, sys System) []model.Suggestion {
	if _, err := strconv.Atoi(value); err == nil {
		return nil
	}
	if port, ok := address(value, sys); ok {
		return []model.Suggestion{{Args: l.say(model.TargetPort, given, "--port", strconv.Itoa(port)), Reason: sys.PortUse(port)}}
	}
	var out []model.Suggestion
	if port := sys.PortOf(strings.ToLower(value)); port > 0 {
		out = append(out, model.Suggestion{
			Args:   l.say(model.TargetPort, given, "--port", strconv.Itoa(port)),
			Reason: value + " is port " + strconv.Itoa(port),
		})
	}
	return append(out, called(l, model.TargetPort, given, value, sys)...)
}

func failedPID(l Line, given, value string, sys System) []model.Suggestion {
	if n, err := strconv.Atoi(value); err == nil {
		if !isPort(n) {
			return nil
		}
		return portHint(l, model.TargetPID, given, n, sys)
	}
	return called(l, model.TargetPID, given, value, sys)
}

func failedContainer(l Line, given, value string, sys System) []model.Suggestion {
	var out []model.Suggestion
	closest := 0
	for _, c := range l.containers(sys) {
		d, ok := target.Misspelt(strings.ToLower(value), strings.ToLower(c.Name))
		if !ok || closest > 0 && d > closest {
			continue
		}
		if d < closest {
			out = nil
		}
		closest = d
		out = append(out, model.Suggestion{Args: l.say(model.TargetContainer, given, "--container", c.Name), Reason: c.String()})
	}
	return append(out, called(l, model.TargetContainer, given, value, sys)...)
}

// oneDash is for a flag written with one dash, whose letters after the first
// were taken for its value: -port 80 is -p with the value "ort". value is
// what a lookup was given; "" finds any such flag.
func oneDash(l Line, value string) []model.Suggestion {
	cmd, _ := l.command(l.Command)
	for i, arg := range l.Args[:l.options()] {
		if len(arg) < 3 || arg[0] != '-' || arg[1] == '-' || value != "" && arg[2:] != value {
			continue
		}
		name, _, _ := strings.Cut(arg[1:], "=")
		if _, ok := cmd.flag(name); ok && len(name) > 1 {
			return []model.Suggestion{{Args: l.with(i, 1, "-"+arg)}}
		}
	}
	return nil
}

// BadFlag finds what an unknown option may have meant. name is the option as
// given, without dashes and value; a group of short ones (-xyz) is given as
// its first unknown letter.
func BadFlag(l Line, name string) []model.Suggestion {
	if _, ok := l.command(l.Command); !ok {
		return nil // help, completion
	}
	l = l.commandFirst()
	if out := oneDash(l, ""); out != nil {
		return out
	}
	at := slices.IndexFunc(l.Args[:l.options()], func(arg string) bool {
		given, _, _ := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		return strings.HasPrefix(arg, "-") && given == name
	})
	if at < 0 {
		return nil
	}
	cmd, _ := l.command(l.Command)
	own, _ := l.command("")
	if f, ok := own.flag(name); ok && cmd.NoNames && f.Name == "exact" { // a process that is called mcp
		names := Line{Args: l.Args, Commands: l.Commands}
		return []model.Suggestion{{Args: names.own(l.Args), Reason: "a process called " + l.Command}}
	}
	_, value, attached := strings.Cut(l.Args[at], "=")
	if attached {
		value = "=" + value
	}
	low := strings.ToLower(name)

	// A flag of another command, or the command's own name as a flag.
	if out := otherCommand(l, at, name, name, value); out != nil {
		return out
	}
	if c, ok := l.command(low); ok && low != "" && l.Command == "" {
		moved := Line{Args: l.with(at, 1), Command: l.Command, Commands: l.Commands}
		if moved.valid(c, -1) {
			return []model.Suggestion{{Args: slices.Concat([]string{low}, moved.Args), Reason: lowerFirst(c.Short)}}
		}
	}
	// A flag for what needs none.
	if to, ok := typeWords[low]; !cmd.NoNames && (ok && to == "" || low == "n") {
		if !attached && at+1 < l.options() && !strings.HasPrefix(l.Args[at+1], "-") {
			return []model.Suggestion{{Args: l.own(l.with(at, 1))}}
		}
	}
	given, has := strings.CutPrefix(value, "=")
	if !has && at+1 < l.options() && !isOption(l.Args[at+1]) {
		given, has = l.Args[at+1], true
	}
	var out []model.Suggestion
	for _, f := range nearFlags(cmd, low, given, has) {
		out = append(out, model.Suggestion{Args: l.with(at, 1, "--"+f+value)})
	}
	if out == nil {
		for _, c := range l.Commands {
			if c.Name == l.Command {
				continue
			}
			for _, f := range nearFlags(c, low, given, has) {
				if found := otherCommand(l, at, name, f, value); found != nil && len(out) < maxHints {
					out = append(out, found...)
				}
			}
			if out != nil {
				break
			}
		}
	}
	return out[:min(len(out), maxHints)]
}

// nearFlags are the flags of c that name is the start of, or else a
// misspelling of, the closest only. value is what follows it, if has: a flag
// that can't have that value wasn't meant (--sort memory isn't --port).
func nearFlags(c Command, name, value string, has bool) []string {
	var starts, near []string
	best := 0
	for _, f := range c.Flags {
		if has && !f.takes(value) {
			continue
		}
		if len(name) >= 3 && strings.HasPrefix(f.Name, name) {
			starts = append(starts, f.Name)
		}
		if d, ok := target.Near(name, f.Name); ok {
			if near == nil || d < best {
				near, best = nil, d
			}
			if d == best {
				near = append(near, f.Name)
			}
		}
	}
	if starts != nil {
		return starts
	}
	return near
}

// otherCommand gives l to the command that has the flag called flag, which l
// has at at as given: witr nginx --summary is witr all nginx --summary. Of
// several, that is the one its first word nearly is. A command that isn't about
// what runs is left only for what says which process is meant: witr down --pid 5.
func otherCommand(l Line, at int, given, flag, value string) []model.Suggestion {
	cmd, _ := l.command(l.Command)
	if _, ok := cmd.flag(flag); ok {
		return nil
	}
	var found []model.Suggestion
	for _, c := range l.Commands {
		if c.Name == l.Command {
			continue
		}
		if f, ok := c.flag(flag); !ok || cmd.apart() && (c.Name != "" || !f.target()) {
			continue
		}
		moved := Line{Args: slices.Clone(l.Args), Command: l.Command, Commands: l.Commands}
		if flag != given {
			moved.Args[at] = "--" + flag + value
		}
		if l.Command != "" {
			i := slices.Index(moved.Args, l.Command)
			if i < 0 {
				return nil
			}
			moved.Args = slices.Delete(moved.Args, i, i+1)
		}
		// A first word that is nearly the command's name was meant as it.
		named := false
		if i := firstName(moved.as(c)); c.Name != "" && i >= 0 && nearCommand(strings.ToLower(moved.Args[i]), c) {
			moved.Args, named = moved.with(i, 1), true
		}
		if !moved.valid(c, -1) {
			continue
		}
		if c.Name == "" {
			moved.Command = ""
			return []model.Suggestion{{Args: moved.own(moved.Args)}}
		}
		out := []model.Suggestion{{Args: slices.Concat([]string{c.Name}, moved.Args)}}
		if named {
			return out
		}
		if found == nil {
			found = out
		}
	}
	return found
}

func (l Line) as(c Command) Line { return Line{Args: l.Args, Command: c.Name, Commands: l.Commands} }

// Value finds the one among known that given may be a misspelling of; "" when
// there is none, or more than one equally close.
func Value(given string, known []string, misspelt func(typed, word string) (int, bool)) string {
	var closest []string
	best := 0
	for _, k := range known {
		d, ok := misspelt(strings.ToLower(given), strings.ToLower(k))
		if !ok || slices.Contains(closest, k) {
			continue
		}
		if closest == nil || d < best {
			closest, best = nil, d
		}
		if d == best {
			closest = append(closest, k)
		}
	}
	if len(closest) != 1 {
		return ""
	}
	return closest[0]
}
