package target

import (
	"cmp"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// Fit says how closely a name that was looked up fits a process, the closest
// first. A lookup explains the processes of the closest fit it finds, down to
// Argument; the ones after that only mention the name, which says nothing
// about what they are.
type Fit int

const (
	NoFit     Fit = iota
	IsName        // the process, its program or its service is called that, or the script it runs is
	NameWord      // it is a whole word of the name: code in "Code Helper", or bluetooth in bluetoothd
	NameStart     // a word of the name starts with it: postgr in postgres
	NamePart      // it is inside a word of the name: gres in postgres
	InApp         // its program is part of a macOS app that has it as a word of its name
	Container     // its container is called that (Podman's conmon, which is told the name)
	Argument      // it is an argument, a file or a folder on the command line: checkout in "java -jar checkout.jar"

	InsideName    // one or two letters that are only part of a word of the name: sh in crash
	InCommandLine // anywhere else on the command line: node in node_modules
)

// String is the fit as JSON's MatchedBy has it.
func (f Fit) String() string {
	switch f {
	case IsName:
		return "name"
	case NameWord:
		return "name-word"
	case NameStart:
		return "name-start"
	case NamePart, InsideName:
		return "name-part"
	case InApp:
		return "app"
	case Container:
		return "container"
	case Argument:
		return "argument"
	case InCommandLine:
		return "command-line"
	}
	return ""
}

// Explains reports whether a process with this fit answers the lookup.
func (f Fit) Explains() bool { return f >= IsName && f <= Argument }

// ByName reports whether the process's own name has what was looked up, or the
// name of the macOS app it's part of.
func (f Fit) ByName() bool { return f >= IsName && f <= InApp || f == InsideName }

// Found is a process a name lookup found, and how.
type Found struct {
	PID int
	Fit Fit
}

// Candidate is what a name lookup goes by for one process.
type Candidate struct {
	PID int
	// Names are what the process is called: its own name, and where they
	// differ its program file's and its app's.
	Names []string
	// App is the one of Names that is only its app's (macOS), which --exact
	// goes by when no process has that name itself.
	App string
	// Path is its program's whole path, where the system tells it apart from
	// the command line (macOS).
	Path    string
	Cmdline string
}

// FitOf is how closely name fits c.
func FitOf(name string, c Candidate) Fit {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return NoFit
	}
	best := NoFit
	for _, n := range c.Names {
		best = closer(best, nameFit(n, name))
	}
	if best == IsName {
		return best
	}
	best = closer(best, scriptFit(c.Cmdline, name))
	if best != NoFit && best != InsideName {
		return best
	}
	if inApp(c.Path, name) {
		return InApp
	}
	if c.Path != "" {
		best = closer(best, argumentFit(c.Path, name))
	}
	best = closer(best, cmdlineFit(c.Cmdline, name))
	if best == InCommandLine && !strings.ContainsFunc(name, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
		return NoFit // every path has a slash
	}
	return best
}

func closer(a, b Fit) Fit {
	if a == NoFit || b != NoFit && b < a {
		return b
	}
	return a
}

// NameFit is how closely query fits name, of anything that has one.
func NameFit(name, query string) Fit { return nameFit(name, strings.ToLower(query)) }

// nameFit is how closely query, in lower case, fits a process's name.
func nameFit(name, query string) Fit {
	name = OwnName(name)
	lower := strings.ToLower(name)
	if slices.Contains(nameForms(lower), query) {
		return IsName
	}
	if len(lower) != len(name) {
		name = lower // a letter whose lower case takes more or fewer bytes
	}
	best := NoFit
	for at := 0; ; {
		i := strings.Index(lower[at:], query)
		if i < 0 {
			return best
		}
		i += at
		switch {
		case wordEdge(name, i) && (wordEdge(name, i+len(query)) || lower[i+len(query):] == "d"): // a daemon's d
			return NameWord
		case short(query):
			best = InsideName
		case wordEdge(name, i):
			best = NameStart
		default:
			best = closer(best, NamePart)
		}
		_, n := utf8.DecodeRuneInString(lower[i:])
		at = i + n
	}
}

// short reports whether query, in lower case, is so short that names hold it
// by chance: one or two letters or digits. In a script without upper and
// lower case, such as Chinese, two letters are a word.
func short(query string) bool {
	return utf8.RuneCountInString(query) <= 2 &&
		!strings.ContainsFunc(query, func(r rune) bool { return unicode.In(r, unicode.Lo, unicode.Lm) })
}

// nameForms are the names a process goes by, given its name in lower case:
// the name itself, and without what isn't part of it: a login shell's dash,
// Windows' .exe, what a server adds about its state ("postgres: writer",
// "next-server (v14)"), and the version (python3.12, node-22).
func nameForms(lower string) []string {
	forms := []string{lower}
	add := func(s string) string {
		if s = strings.TrimSpace(s); s != "" && !slices.Contains(forms, s) {
			forms = append(forms, s)
		}
		return s
	}
	n := add(strings.TrimSuffix(strings.TrimPrefix(lower, "-"), ".exe"))
	if i := strings.IndexAny(n, ":("); i > 0 && (n[i] == '(' && n[i-1] == ' ' || n[i] == ':' && (i+1 == len(n) || n[i+1] == ' ')) {
		n = add(n[:i])
	}
	add(withoutVersion(n))
	return forms
}

// withoutVersion is name without the version at its end: python for
// python3.12, apache-tomcat for apache-tomcat-9.0.1.
func withoutVersion(name string) string {
	bare := strings.TrimRight(name, "0123456789.")
	if bare == name {
		return name
	}
	if bare = strings.TrimRight(bare, "-_ "); len(bare) < 2 {
		return name // i3
	}
	return bare
}

// wordEdge reports whether a word of s begins or ends at byte i: at either
// end of s, next to anything but a letter or digit, where a number follows a
// letter, and where capitals mark it (CodeSigningHelper, GPUProcess).
func wordEdge(s string, i int) bool {
	if i <= 0 || i >= len(s) {
		return true
	}
	a, _ := utf8.DecodeLastRuneInString(s[:i])
	b, size := utf8.DecodeRuneInString(s[i:])
	switch {
	case !wordRune(a) || !wordRune(b):
		return true
	case unicode.IsDigit(a):
		return false
	case unicode.IsDigit(b):
		return true
	case unicode.IsLower(a) && unicode.IsUpper(b):
		return true
	case unicode.IsUpper(a) && unicode.IsUpper(b):
		next, _ := utf8.DecodeRuneInString(s[i+size:])
		return unicode.IsLower(next)
	}
	return false
}

func wordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// scriptFit is how closely query fits the script or module that a command
// line's interpreter or shell runs, which is what the process is called by
// the people who started it: app.py in "python3 /srv/app.py".
func scriptFit(cmdline, query string) Fit {
	script := scriptRun(cmdline)
	if script == "" {
		return NoFit
	}
	if slices.Contains(fileForms(strings.ToLower(script)), query) {
		return IsName
	}
	if fit := nameFit(script, query); fit != InsideName {
		return fit
	}
	return NoFit
}

// scriptRun is the file name of the script, or the module, that a command
// line gives an interpreter or a shell to run, or "".
func scriptRun(cmdline string) string {
	words := splitCmdlineTokens(cmdline)
	if len(words) < 2 || codeOf(words).at > 0 {
		return ""
	}
	program := firstProgram(words)
	script := shellScript(program, cmdline)
	if script == "" && scriptOf(words) != "" {
		script, _, _ = procpkg.ScriptArg(program, words[1:])
	}
	return script[strings.LastIndexAny(script, `/\`)+1:]
}

// code is the code that a command line gives a shell or an interpreter to run
// (sh -c "cd /srv && ./run", python3 -c "import app").
type code struct {
	at    int    // the word it starts in, 0 when there is none
	text  string // that word, without the option it may follow
	shell bool   // a shell's, which starts with a command
}

// maxLead is how far into a command line the program that another one starts
// is looked for. Command lines are other users' text, and can be very long.
const maxLead = 200

// codeIn finds the code on a command line, also behind a program that starts
// the shell or the interpreter (sudo bash -c, timeout 60 python3 -c).
func codeIn(words []string) code {
	for i := range min(len(words), maxLead) {
		if i > 0 && !startsCommand(words, i) {
			continue
		}
		if c := codeOf(words[i:]); c.at > 0 {
			c.at += i
			return c
		}
	}
	return code{}
}

// startsCommand reports whether word i of a program's command line can be a
// command it runs. That is sure only for the programs whose whole purpose it
// is. For others (docker run web sh -c, find -exec sh -c) only a shell counts,
// and not as an option's value or in a folder, which can be called like a
// program too: docker run --name node -e PORT=80, rsync build/node -e ssh.
func startsCommand(words []string, i int) bool {
	w, before := words[i], words[i-1]
	switch {
	case strings.HasPrefix(w, "-"):
		return false
	case launchers[firstProgram(words)]:
		return true
	case strings.HasPrefix(before, "-") && before != "--" && !strings.HasPrefix(before, "-exec"):
		return false
	case !strings.HasPrefix(w, "/") && strings.Contains(w, "/"):
		return false
	}
	return scriptShells[firstProgram(words[i:])]
}

// scriptShells are the shells that are given code with -c.
var scriptShells = map[string]bool{
	"sh": true, "bash": true, "zsh": true, "fish": true, "dash": true, "ash": true, "ksh": true,
	"mksh": true, "csh": true, "tcsh": true, "nu": true, "elvish": true, "xonsh": true,
}

// codeOf finds the code that words, a shell's or an interpreter's command
// line, give it. With a script, all that follows is the script's.
func codeOf(words []string) code {
	if len(words) < 2 {
		return code{}
	}
	program := firstProgram(words)
	if scriptShells[program] {
		return shellCode(words)
	}
	switch program {
	case "cmd":
		return cmdCode(words)
	case "powershell", "pwsh":
		return powershellCode(words)
	case "python", "node", "ruby", "perl":
		return interpreterCode(program, words)
	}
	return code{}
}

// codeFrom is the code that starts with word at, if there is one.
func codeFrom(words []string, at int, shell bool) code {
	if at >= len(words) {
		return code{}
	}
	return code{at, words[at], shell}
}

func shellCode(words []string) code {
	for i := 1; i < len(words); i++ {
		w := words[i]
		option, value, attached := strings.Cut(w, "=")
		switch {
		case option == "--command" && attached:
			return code{i, value, true}
		case w == "--command":
			return codeFrom(words, i+1, true)
		case w == "--rcfile", w == "--init-file":
			i++ // its value
		case strings.HasPrefix(w, "--"):
		case strings.HasPrefix(w, "-") && strings.Contains(w, "c"):
			if strings.ContainsAny(w, "oO") { // -ceuo pipefail
				i++
			}
			return codeFrom(words, i+1, true)
		case strings.HasPrefix(w, "-"), strings.HasPrefix(w, "+"):
			if strings.HasSuffix(w, "o") || strings.HasSuffix(w, "O") { // -euo pipefail
				i++
			}
		default:
			return code{} // a script
		}
	}
	return code{}
}

func cmdCode(words []string) code {
	for i, w := range words {
		if strings.EqualFold(w, "/c") || strings.EqualFold(w, "/k") {
			c := codeFrom(words, i+1, true)
			if ext := strings.ToLower(path.Ext(strings.TrimSpace(c.text))); ext == ".bat" || ext == ".cmd" {
				return code{} // a script
			}
			return c
		}
	}
	return code{}
}

func powershellCode(words []string) code {
	for i, w := range words {
		switch strings.ToLower(w) {
		case "-file", "-f":
			return code{}
		case "-command", "-c", "-encodedcommand", "-enc", "-e", "-ec":
			return codeFrom(words, i+1, true)
		}
	}
	return code{}
}

// valueLetters are the one-letter options of an interpreter whose value is
// the rest of the word: the "e" in ruby -rdate or perl -MStorable is no -e.
// Those in nextWord have it in the next word when nothing follows them.
var valueLetters = map[string]struct{ code, value, nextWord string }{
	"python": {"c", "mWXQ", "WXQ"},
	"node":   {"ep", "rC", "rC"},
	"ruby":   {"e", "rICEFKTWxiX", "rICE"},
	"perl":   {"eE", "ImMFiCDxV", "I"},
}

func interpreterCode(program string, words []string) code {
	letters := valueLetters[program]
	for i := 1; i < len(words); i++ {
		w := words[i]
		switch {
		case !strings.HasPrefix(w, "-") || program == "python" && w == "-m":
			return code{} // a script or a module
		case strings.HasPrefix(w, "--"):
			option, value, attached := strings.Cut(w, "=")
			if program == "node" && (option == "--eval" || option == "--print") {
				if attached {
					return code{i, value, false}
				}
				return codeFrom(words, i+1, false)
			}
			if !attached && procpkg.TakesValue(program, option) {
				i++
			}
			continue
		}
		for j := 1; j < len(w); j++ {
			l, rest := w[j], w[j+1:]
			if strings.IndexByte(letters.code, l) >= 0 {
				if strings.Trim(rest, letters.code) != "" {
					return code{i, rest, false} // perl -eprint
				}
				return codeFrom(words, i+1, false)
			}
			if program == "python" && l == 'm' {
				return code{} // python3 -mhttp.server
			}
			if strings.IndexByte(letters.value, l) >= 0 {
				if rest == "" && strings.IndexByte(letters.nextWord, l) >= 0 {
					i++
				}
				break
			}
		}
	}
	return code{}
}

// arguments are the words of a command line that say what it runs and on
// what. Of the code a shell is given, that is only the command it starts
// with, and of an interpreter's nothing: a word anywhere in it can be about
// anything.
func arguments(cmdline string) []string {
	words := splitCmdlineTokens(cmdline)
	c := codeIn(words)
	if c.at == 0 {
		return words
	}
	args := slices.Clone(words[:c.at])
	first := strings.Fields(c.text)
	switch {
	case !c.shell || len(first) == 0:
		return args
	case strings.HasSuffix(strings.ToLower(c.text), ".exe"): // cmd /c "C:\My Apps\web.exe"
		return append(args, c.text)
	}
	return append(args, first[0])
}

// maxExtensions is how many extensions of a file name count as such.
const maxExtensions = 10

// fileForms are the names a file goes by, given its file name in lower case:
// with its extensions and without them.
func fileForms(lower string) []string {
	forms := []string{lower}
	for base := lower; len(forms) <= maxExtensions; {
		i := strings.LastIndexByte(base, '.')
		if i <= 0 {
			return forms
		}
		base = base[:i]
		forms = append(forms, base)
	}
	return forms
}

// cmdlineFit is how closely query fits a command line.
func cmdlineFit(cmdline, query string) Fit {
	if !strings.Contains(slashes(strings.ToLower(cmdline)), pathQuery(query)) {
		return NoFit
	}
	args := arguments(cmdline)
	if firstProgram(args) == "conmon" {
		if _, name, _ := procpkg.ConmonContainer(cmdline); nameFit(name, query) != NoFit {
			return Container
		}
	}
	if matchedArgument(args, query) != "" {
		return Argument
	}
	return InCommandLine
}

// MatchedArgument is the argument of a command line that name fits, for a
// process found by it (Argument).
func MatchedArgument(name, cmdline string) string {
	return matchedArgument(arguments(cmdline), strings.ToLower(strings.TrimSpace(name)))
}

// MentionIn is the word of a command line that has name in it, for a process
// that only mentions it (InCommandLine), or all of it when no single one does.
func MentionIn(name, cmdline string) string {
	query := pathQuery(strings.ToLower(strings.TrimSpace(name)))
	for _, word := range splitCmdlineTokens(cmdline) {
		if strings.Contains(slashes(strings.ToLower(word)), query) {
			return word
		}
	}
	return cmdline
}

// matchedArgument is the first of args that query fits, or "". A query of
// several words fits as many arguments in a row ("manage.py runserver").
func matchedArgument(args []string, query string) string {
	n := len(strings.Fields(query))
	for i := 0; i+n <= len(args); i++ {
		if arg := strings.Join(args[i:i+n], " "); argumentFit(arg, query) == Argument {
			return arg
		}
	}
	if n > 1 { // one argument with spaces in it, where the system keeps them apart
		return matchedWhole(args, query)
	}
	return ""
}

func matchedWhole(args []string, query string) string {
	for _, arg := range args {
		if argumentFit(arg, query) == Argument {
			return arg
		}
	}
	return ""
}

// argumentFit is how closely query fits one argument: Argument when that is
// the argument, an option's value, or a folder or the file it leads to, by
// its name, without its extensions or its version, or a word of the file's
// name; InCommandLine when it only holds query. A folder counts by a word of
// its name only when it's named after a product's version
// (apache-tomcat-9.0.1), as node_modules has nothing to do with node. Of a
// web address, only the whole of it counts.
func argumentFit(arg, query string) Fit {
	lower := strings.ToLower(arg)
	if !strings.Contains(slashes(lower), pathQuery(query)) {
		return NoFit
	}
	option := strings.HasPrefix(arg, "-")
	name, value, isValue := strings.Cut(arg, "=")
	if isValue = isValue && (option || !strings.ContainsAny(name, `/\`)); !isValue {
		value = arg
	}
	if lower == query || strings.ToLower(value) == query {
		return Argument
	}
	// -p8080, but not what only begins with a dash and a letter: -stop, or
	// -zsh, as a login shell calls itself.
	if option && len(arg) > 2 && letter(arg[1]) && lower[2:] == query && strings.ContainsAny(query, "0123456789") {
		return Argument
	}
	if strings.Contains(arg, "://") {
		return InCommandLine
	}
	parts := []string{value}
	if !strings.ContainsAny(query, ":;") {
		parts = listed(value)
	}
	for _, part := range parts {
		if partFit(part, query, option, isValue, len(parts) <= 2) == Argument {
			return Argument
		}
	}
	return InCommandLine
}

// listed are the parts of a value that is a list (a.jar:lib/b.jar) or a pair
// (checkout:1.2, /srv/app:/data), or the value itself. A Windows drive's
// colon parts nothing.
func listed(value string) []string {
	var parts []string
	start := 0
	add := func(end int) {
		if end > start {
			parts = append(parts, value[start:end])
		}
		start = end + 1
	}
	for i := 0; i < len(value); i++ {
		drive := i-start == 1 && i+1 < len(value) && (value[i+1] == '\\' || value[i+1] == '/') && letter(value[start])
		if value[i] == ';' || value[i] == ':' && !drive {
			add(i)
		}
	}
	add(len(value))
	if len(parts) < 2 {
		return []string{value}
	}
	return parts
}

func letter(b byte) bool { return 'a' <= b|0x20 && b|0x20 <= 'z' }

// partFit is argumentFit for one part of an argument. words says whether a
// word of the file's name counts: in a longer list, as a Java program's
// libraries are, only a whole name does.
func partFit(value, query string, option, isValue, words bool) Fit {
	if strings.ContainsAny(query, `/\`) {
		return pathFit(strings.ToLower(value), query)
	}
	parts := strings.FieldsFunc(value, func(r rune) bool { return r == '/' || r == '\\' })
	if len(parts) == 1 && (option || isValue) {
		return valueFit(strings.ToLower(value), query, isValue)
	}
	for i, part := range parts {
		p := strings.ToLower(part)
		switch last := i == len(parts)-1; {
		case p == query, withoutVersion(p) == query, strings.TrimSuffix(p, ".app") == query:
			return Argument
		case last && slices.Contains(fileForms(p), query):
			return Argument
		case last && words || withoutVersion(p) != p:
			if fit := nameFit(part, query); fit == IsName || fit == NameWord {
				return Argument
			}
		}
	}
	return InCommandLine
}

// valueFit is argumentFit for an option, or for its value when it has one
// after an equals sign, that isn't a path. A value counts by a word of it when
// it is a name or a file (--name=checkout-service, --config=checkout.yml), and
// only whole when it's a list or an identifier of several parts
// (--sub-type=node.mojom.NodeService), whose parts say nothing about the
// process. Neither do an option's own words (--no-sandbox).
func valueFit(value, query string, isValue bool) Fit {
	if !isValue {
		return InCommandLine
	}
	stem := withoutVersion(value)
	if stem == query {
		return Argument
	}
	if i := strings.LastIndexByte(stem, '.'); i > 0 && len(stem)-i <= 6 {
		stem = stem[:i]
	}
	if stem == query {
		return Argument
	}
	if !strings.ContainsAny(stem, "., ") && !short(query) && nameFit(stem, query) == NameWord {
		return Argument
	}
	return InCommandLine
}

// slashes is a path with Windows' separators as everyone else's.
func slashes(path string) string { return strings.ReplaceAll(path, `\`, "/") }

// pathQuery is a path looked up as it can appear in others: without what a
// shell adds to it (./app.py, /srv/app/).
func pathQuery(query string) string {
	q := strings.TrimPrefix(slashes(query), "./")
	if len(q) > 1 {
		q = strings.TrimSuffix(q, "/")
	}
	return q
}

// pathFit is argumentFit for a query with a path in it (/srv/app,
// src/server.js): it counts when it is value, a folder that value is in, or
// a part of it from one slash to another. The file may go without its
// extensions.
func pathFit(value, query string) Fit {
	value, query = slashes(value), pathQuery(query)
	if query == "" {
		return InCommandLine
	}
	file := value[strings.LastIndexByte(value, '/')+1:]
	for _, form := range fileForms(file) {
		whole := value[:len(value)-len(file)] + form + "/"
		if strings.HasPrefix(whole, query+"/") || !strings.HasPrefix(query, "/") && strings.Contains(whole, "/"+query+"/") {
			return Argument
		}
	}
	return InCommandLine
}

// AppName is the name of the macOS app whose main program path is
// ("Visual Studio Code" for /Applications/Visual Studio
// Code.app/Contents/MacOS/Code), or "".
func AppName(path string) string {
	dir, program, ok := cutLast(path, ".app/Contents/MacOS/")
	if !ok || strings.Contains(program, "/") {
		return ""
	}
	return dir[strings.LastIndexByte(dir, '/')+1:]
}

// inApp reports whether path leads into a macOS app that is called query or
// has it as a word of its name.
func inApp(path, query string) bool {
	for {
		app, _, ok := cutLast(path, ".app/")
		if !ok {
			return false
		}
		if fit := nameFit(app[strings.LastIndexByte(app, '/')+1:], query); fit == IsName || fit == NameWord {
			return true
		}
		path = app
	}
}

func cutLast(s, sep string) (before, after string, ok bool) {
	i := strings.LastIndex(s, sep)
	if i < 0 {
		return s, "", false
	}
	return s[:i], s[i+len(sep):], true
}

// FindIn is FindName among candidates, for the playground's fixture generator.
func FindIn(name string, candidates []Candidate, skip, nameOnly map[int]bool, service func(string) int) []Found {
	services := oneService(func(name string) (int, error) { return service(name), nil })
	return lookup{name: name, candidates: candidates, skip: skip, nameOnly: nameOnly, services: services}.find()
}

// oneService is for a service manager that has at most one service by a name:
// pidOf gives its main process.
func oneService(pidOf func(name string) (int, error)) func(name string) []int {
	return func(name string) []int {
		if pid, err := pidOf(name); err == nil && pid > 0 {
			return []int{pid}
		}
		return nil
	}
}

// lookup is one name lookup, as each system fills it in.
type lookup struct {
	name       string
	candidates []Candidate
	// skip holds witr and what launched it, nameOnly the rest of its
	// ancestry (callerChain).
	skip, nameOnly map[int]bool
	// services asks the system's service manager for the main processes of the
	// services of that name (Windows can have several). Asked only when no
	// process is called that, as it may start a program.
	services func(name string) []int
	// pipeline finds those of pids that run in the same pipeline as witr, or
	// as launchers, the programs that launched it.
	pipeline func(launchers map[int]bool, pids []int) map[int]bool
}

// find returns every process the name fits in any way, the closest first and
// by PID among equals.
func (l lookup) find() []Found {
	fits := map[int]Fit{}
	named := false
	mate := sync.OnceValue(func() map[int]bool { // seldom needed
		if l.pipeline == nil {
			return nil
		}
		pids := make([]int, len(l.candidates))
		for i, c := range l.candidates {
			pids[i] = c.PID
		}
		return l.pipeline(l.skip, pids)
	})
	for _, c := range l.candidates {
		if l.skip[c.PID] || l.name == strconv.Itoa(c.PID) {
			continue
		}
		fit := FitOf(l.name, c)
		if l.nameOnly[c.PID] && !fit.ByName() {
			continue
		}
		if fit == NoFit || !fit.ByName() && mate()[c.PID] {
			continue
		}
		fits[c.PID] = fit
		named = named || fit == IsName
	}
	if !named && l.services != nil {
		for _, pid := range l.services(l.name) {
			fits[pid] = IsName
		}
	}
	return foundBy(fits)
}

// foundBy is the fits by PID as a list, the closest first.
func foundBy(fits map[int]Fit) []Found {
	found := make([]Found, 0, len(fits))
	for pid, fit := range fits {
		found = append(found, Found{PID: pid, Fit: fit})
	}
	SortFound(found)
	return found
}

// SortFound puts the closest fits first, by PID among equals.
func SortFound(found []Found) {
	slices.SortFunc(found, func(a, b Found) int {
		return cmp.Or(cmp.Compare(a.Fit, b.Fit), cmp.Compare(a.PID, b.PID))
	})
}

// Matching are the processes a list of a name's matches has (witr all): those
// whose name has it, or when no process's does, those whose command line does.
func Matching(found []Found) []Found {
	if named := keep(found, Fit.ByName); len(named) > 0 {
		return named
	}
	return found
}

// Answers are the processes a lookup can explain: those whose name has the
// name looked up, or else those with it as an argument. Without any, the
// processes in found only mention it.
func Answers(found []Found) []Found {
	if named := keep(found, func(f Fit) bool { return f.Explains() && f.ByName() }); len(named) > 0 {
		return named
	}
	return keep(found, Fit.Explains)
}

func keep(found []Found, ok func(Fit) bool) []Found {
	var out []Found
	for _, f := range found {
		if ok(f.Fit) {
			out = append(out, f)
		}
	}
	return out
}

func pidsOf(found []Found) []int {
	pids := make([]int, len(found))
	for i, f := range found {
		pids[i] = f.PID
	}
	return pids
}
