package target

import (
	"cmp"
	"runtime"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Like is a name that some running processes go by and that differs from the
// one looked up by a typing mistake.
type Like struct {
	Name string
	// PIDs are the processes that a lookup of Name explains.
	PIDs []int
	// Whole is whether it is their whole name, Word whether it is a word of
	// it, and Service whether it is only their service's name.
	Whole, Word, Service bool
	// Distance is how many letters differ.
	Distance int
}

// maxAlike is how many names that differ by as much are looked into. More than
// a few are never shown.
const maxAlike = 20

// Way is how a command looks names up.
type Way struct {
	Exact bool // --exact
	// List is witr all's way: every process that has the name in its own, not
	// just those it fits closest.
	List bool
}

// Similar finds the names among candidates that name may be a misspelling
// of, and among those of services (Services; nil for none), the closest first.
// Every one of them is a name that a lookup, done in that way, answers with
// those processes.
func Similar(name string, candidates []Candidate, skip map[int]bool, services func(alike func(name string) bool) []Service, way Way) []Like {
	query := strings.ToLower(strings.TrimSpace(name))
	if !way.Exact {
		query = strings.TrimPrefix(query, "-") // a login shell's, which no lookup needs
	}
	found := map[string]*Like{}
	add := func(n string, whole bool, spelled func(typed, word string) (int, bool)) {
		key := strings.ToLower(n)
		d, ok := spelled(query, key)
		if !ok {
			return
		}
		l := found[key]
		if l == nil {
			l = &Like{Name: n, Whole: whole, Distance: d}
			found[key] = l
		}
		// Of several spellings, that of a whole name, or else always the
		// same one.
		if whole && !l.Whole || whole == l.Whole && n < l.Name {
			l.Name, l.Whole = n, whole
		}
	}
	for _, c := range candidates {
		if skip[c.PID] {
			continue
		}
		if way.Exact {
			for _, n := range c.exactNames() {
				add(n, true, Misspelt)
			}
			continue
		}
		names := slices.Clone(c.Names)
		for _, n := range names {
			if strings.HasSuffix(n, ")") { // plainNames leaves it out: "Claude Helper (Renderer)"
				add(n, true, Misspelt)
			}
		}
		if s := scriptRun(c.Cmdline); s != "" {
			names = append(names, s)
		}
		for _, name := range names {
			for _, n := range plainNames(name) {
				add(n, true, Misspelt)
				for _, w := range wordsOf(n) {
					add(w, false, Misspelt)
				}
			}
		}
	}
	alike := func(n string) bool { _, ok := MisspeltService(query, strings.ToLower(n)); return ok }
	var running []Service
	if services != nil {
		running = services(func(n string) bool { return nameOf(n, alike) != "" })
	}
	for _, s := range running {
		add(nameOf(s.Name, alike), true, MisspeltService)
	}
	likes := make([]Like, 0, len(found))
	for _, l := range found {
		likes = append(likes, *l)
	}
	slices.SortFunc(likes, func(a, b Like) int {
		return cmp.Or(cmp.Compare(a.Distance, b.Distance), compareTrueFirst(a.Whole, b.Whole),
			cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)))
	})
	for i, l := range likes {
		if l.Distance > likes[0].Distance || i == maxAlike {
			likes = likes[:i]
			break
		}
	}
	for i, l := range likes {
		likes[i].answer(candidates, skip, running, way)
		likes[i].Word = !l.Whole && !way.List
	}
	return likes
}

// answer sets l's processes: those that a lookup of its name explains, or
// witr all lists. As in a lookup, services count when no process is called
// that, and by another name than the one they are listed by (nameOf) when no
// process has it in its name either. named is whether anything is called that.
func (l *Like) answer(candidates []Candidate, skip map[int]bool, services []Service, way Way) (named bool) {
	fits, apps := map[int]Fit{}, map[int]Fit{}
	for _, c := range candidates {
		if skip[c.PID] {
			continue
		}
		fit := FitOf(l.Name, c)
		if way.Exact {
			fit = NoFit
			switch {
			case !c.called(l.Name):
			case strings.EqualFold(c.App, l.Name):
				apps[c.PID] = IsName
			default:
				fit = IsName
			}
		}
		if fit != NoFit {
			fits[c.PID] = fit
		}
	}
	if len(fits) == 0 {
		fits = apps
	}
	inName := false
	for _, fit := range fits {
		named, inName = named || fit == IsName, inName || fit.Explains() && fit.ByName()
	}
	called := func(n string) bool { return strings.EqualFold(n, l.Name) }
	count := func(is func(service string) bool) {
		for _, s := range services {
			for _, pid := range s.PIDs {
				if is(s.Name) {
					fits[pid], l.Service = IsName, true
				}
			}
		}
	}
	if !named {
		count(called)
	}
	if !l.Service && !inName {
		count(func(n string) bool { return nameOf(n, called) != "" })
	}
	found := foundBy(fits)
	if way.List {
		found = Matching(found)
	}
	for _, f := range found {
		if !way.List && f.Fit != found[0].Fit {
			break
		}
		l.PIDs = append(l.PIDs, f.PID)
		l.Whole = l.Whole && f.Fit == IsName
	}
	return named || l.Service
}

// called reports whether --exact finds c by name.
func (c Candidate) called(name string) bool {
	lower := strings.ToLower(name)
	return slices.ContainsFunc(c.exactNames(), func(n string) bool { return strings.ToLower(n) == lower })
}

// exactNames are the names --exact finds c by.
func (c Candidate) exactNames() []string {
	if runtime.GOOS != "windows" {
		return c.Names
	}
	names := slices.Clone(c.Names)
	for _, n := range names { // notepad finds notepad.exe
		if i := len(n) - len(".exe"); i > 0 && strings.EqualFold(n[i:], ".exe") {
			names = append(names, n[:i])
		}
	}
	return names
}

func compareTrueFirst(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return -1
	}
	return 1
}

// plainNames are a process's name as one would type it: the shortest of the
// forms a lookup knows it by (nameForms), and that with its version, in its
// own case.
func plainNames(name string) []string {
	name = OwnName(name)
	lower := strings.ToLower(name)
	forms := nameForms(lower)
	names := []string{forms[len(forms)-1]}
	if n := len(forms); n > 1 && withoutVersion(forms[n-2]) == forms[n-1] {
		names = append(names, forms[n-2])
	}
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = n
		if at := strings.Index(lower, n); len(lower) == len(name) {
			out[i] = name[at : at+len(n)]
		}
	}
	return out
}

// wordsOf are the words of a name that a lookup finds it by, when it has
// more than one.
func wordsOf(name string) []string {
	var words []string
	start := -1
	for i, r := range name {
		if start >= 0 && (!wordRune(r) || wordEdge(name, i)) {
			words = append(words, name[start:i])
			start = -1
		}
		if start < 0 && wordRune(r) {
			start = i
		}
	}
	if start > 0 {
		words = append(words, name[start:])
	}
	return words
}

// Misspelt reports whether typed can be word with a typing mistake, both in
// lower case, and how many letters differ. Short words that differ in a
// letter are mostly different words (node and code, mail and main), so up to
// five letters only a swap, a letter too many or one missing counts, up to
// three only a swap; a word of seven letters or more can have two mistakes.
// The first letter is right, or swapped with the second.
//
// Names such as com.example.db are compared part by part: what they all start
// with doesn't make the rest of them long.
func Misspelt(typed, word string) (distance int, ok bool) {
	a, b := strings.Split(typed, "."), strings.Split(word, ".")
	if len(a) < 3 || len(a) != len(b) {
		return misspelt(typed, word)
	}
	for i := range a {
		if a[i] == b[i] {
			continue
		}
		d, ok := misspelt(a[i], b[i])
		if !ok {
			return 0, false
		}
		distance += d
	}
	return distance, distance == 1 || distance == 2
}

func misspelt(typed, word string) (distance int, ok bool) {
	a, b := []rune(typed), []rune(word)
	n := min(len(a), len(b))
	if typed == word || n < 3 || !strings.ContainsFunc(typed, unicode.IsLetter) {
		return 0, false
	}
	if a[0] != b[0] && (a[0] != b[1] || a[1] != b[0]) {
		return 0, false
	}
	if len(a) == len(b) && n <= 5 || n == 3 {
		return 1, len(a) == len(b) && swapped(a, b)
	}
	return near(a, b)
}

// Near is Misspelt for words to choose from a short list, such as flags,
// where any letter can be wrong.
func Near(typed, word string) (distance int, ok bool) {
	a, b := []rune(typed), []rune(word)
	if typed == word || min(len(a), len(b)) < 3 {
		return 0, false
	}
	return near(a, b)
}

func near(a, b []rune) (distance int, ok bool) {
	limit := 1
	if min(len(a), len(b)) >= 6 && max(len(a), len(b)) >= 7 {
		limit = 2
	}
	d := editDistance(a, b, limit)
	return d, d <= limit
}

// swapped reports whether a and b, equally long, differ only by two
// neighbours swapped.
func swapped(a, b []rune) bool {
	i := 0
	for i < len(a) && a[i] == b[i] {
		i++
	}
	return i+1 < len(a) && a[i] == b[i+1] && a[i+1] == b[i] && slices.Equal(a[i+2:], b[i+2:])
}

// editDistance is how many letters have to be changed, added or removed, or
// neighbours swapped, to make a into b; more than limit reads as limit+1.
func editDistance(a, b []rune, limit int) int {
	if len(a)-len(b) > limit || len(b)-len(a) > limit {
		return limit + 1
	}
	var before []int // the row two up
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(a); i++ {
		next := make([]int, len(b)+1)
		next[0] = i
		best := i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			next[j] = min(row[j]+1, next[j-1]+1, row[j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				next[j] = min(next[j], before[j-2]+1)
			}
			best = min(best, next[j])
		}
		if best > limit {
			return limit + 1
		}
		before, row = row, next
	}
	return row[len(b)]
}

// Called is name with what a lookup of it, done in that way, answers; ok is
// whether any of the candidates, or a running service, goes by exactly that
// name.
func Called(name string, candidates []Candidate, skip map[int]bool, services func(alike func(name string) bool) []Service, way Way) (l Like, ok bool) {
	if !utf8.ValidString(name) {
		return Like{}, false
	}
	var running []Service
	if services != nil {
		called := func(n string) bool { return strings.EqualFold(n, name) }
		running = services(func(n string) bool { return nameOf(n, called) != "" })
	}
	l = Like{Name: name, Whole: true}
	if !l.answer(candidates, skip, running, way) {
		return Like{}, false
	}
	return l, true
}

// Candidates are the running processes as a name lookup sees them, and the
// ones among them that it never finds: witr and what launched it.
func Candidates() ([]Candidate, map[int]bool) {
	list, err := candidates()
	if err != nil {
		return nil, nil
	}
	skip, _ := callerChain()
	return list, skip
}
