package tui

import (
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/pranshuparmar/witr/internal/output"
	"github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

var (
	baseStyle          lipgloss.Style
	titleStyle         lipgloss.Style
	tableHeaderStyle   lipgloss.Style
	promptStyle        lipgloss.Style
	placeholderStyle   lipgloss.Style
	noteStyle          lipgloss.Style
	footerStyle        lipgloss.Style
	activeTabStyle     lipgloss.Style
	inactiveTabStyle   lipgloss.Style
	errorStyle         lipgloss.Style
	doneStyle          lipgloss.Style
	actionMenuStyle    lipgloss.Style
	confirmStyle       lipgloss.Style
	actionTargetStyle  lipgloss.Style
	pidStyle           lipgloss.Style
	spacerStyle        lipgloss.Style
	paddedStyle        lipgloss.Style
	statusBarStyle     lipgloss.Style
	paneDividerStyle   lipgloss.Style
	detailDividerStyle lipgloss.Style
	envPanelStyle      lipgloss.Style
	// Cached table styles with customized selection colors
	cachedTableStyles table.Styles
)

// buildStyles makes the styles from the current palette.
func buildStyles() {
	baseStyle = lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(colorBorderDim)

	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(colorBrandFg).
		Background(colorBrandBg).
		Reverse(basicColors && !noColor).
		Padding(0, 1)

	tableHeaderStyle = lipgloss.NewStyle().
		Foreground(colorAccent).
		Bold(true).
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(colorBorderDim).
		Padding(0, 1)

	promptStyle = lipgloss.NewStyle().
		Foreground(colorAccent).
		Bold(true)

	placeholderStyle = lipgloss.NewStyle().Foreground(colorMuted)

	// noteStyle is a note above the footer, wrapped onto up to maxNoteLines
	// lines (the Locks table gives up the rows it takes) and cut past them.
	noteStyle = lipgloss.NewStyle().Foreground(colorMuted).PaddingLeft(1).MaxHeight(maxNoteLines)

	// The layout reserves one line for the footer: text that doesn't fit is
	// cut rather than wrapped onto a second line.
	footerStyle = lipgloss.NewStyle().
		Foreground(colorMuted).
		Border(lipgloss.NormalBorder(), true, false, false, false).
		BorderForeground(colorBorderDim).
		Padding(0, 1).
		Width(100).
		MaxHeight(2)

	// Many terminals draw bold text in the bright color, which turns black on
	// the basic green into grey.
	badgeBold := !basicColors || noColor
	activeTabStyle = lipgloss.NewStyle().
		Foreground(colorOnAccent).
		Background(colorGreenBg).
		Padding(0, 1).
		Bold(badgeBold)

	inactiveTabStyle = lipgloss.NewStyle().
		Foreground(colorOnAccent).
		Background(colorIdleTabBg).
		Padding(0, 1)

	errorStyle = lipgloss.NewStyle().
		Foreground(colorError).
		Bold(true)

	doneStyle = lipgloss.NewStyle().
		Foreground(colorTreeTarget).
		Bold(true)

	actionMenuStyle = lipgloss.NewStyle().
		Foreground(colorAmber).
		Bold(true)

	confirmStyle = lipgloss.NewStyle().
		Foreground(colorConfirm).
		Bold(true)

	// Matches the selected table row: it names the process an action targets.
	actionTargetStyle = lipgloss.NewStyle().
		Foreground(colorSelectFg).
		Background(colorSelectBg).
		Reverse(basicColors).
		Padding(0, 1)

	pidStyle = lipgloss.NewStyle().
		Background(colorGreenBg).
		Foreground(colorOnAccent).
		Padding(0, 1).
		Bold(badgeBold)

	spacerStyle = lipgloss.NewStyle().Height(1)
	paddedStyle = lipgloss.NewStyle().PaddingLeft(1)
	statusBarStyle = lipgloss.NewStyle().MarginBottom(1).PaddingLeft(1)

	paneDividerStyle = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder(), false, false, false, true).
		PaddingLeft(2)

	detailDividerStyle = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder(), false, false, false, true).
		PaddingLeft(1)

	envPanelStyle = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder(), false, false, false, true).
		PaddingLeft(1)

	cachedTableStyles = table.DefaultStyles()
	cachedTableStyles.Selected = cachedTableStyles.Selected.
		Foreground(colorSelectFg).
		Background(colorSelectBg).
		Reverse(basicColors).
		Bold(false)
}

type tab int

const (
	tabProcesses tab = iota
	tabPorts
	tabContainers
	tabLocks
	tabDown
)

// tabNames are the tabs as the header names them.
var tabNames = map[tab]string{tabProcesses: "Processes", tabPorts: "Ports", tabContainers: "Containers", tabLocks: "Locks", tabDown: "Down"}

type modelState int

const (
	stateList modelState = iota
	stateDetail
)

type focusState int

const (
	focusDetail focusState = iota
	focusEnv
	focusMain
	focusSide
)

type actionKind int

const (
	actionNone      actionKind = iota
	actionKill                 // SIGKILL
	actionTerm                 // SIGTERM
	actionHangup               // SIGHUP
	actionInterrupt            // SIGINT
	actionPause                // SIGSTOP
	actionResume               // SIGCONT
	actionRenice               // setpriority
)

type MainModel struct {
	state              modelState
	table              table.Model
	input              textInput
	viewport           viewport.Model
	treeViewport       viewport.Model
	envViewport        viewport.Model
	processes          []model.Process
	filtered           []model.Process
	processRows        []table.Row // m.processes' rows, nil for one no search has shown yet
	rowLayout          processLayout
	selectedDetail     *model.Result
	detailFocus        focusState
	listFocus          focusState
	stylesFor          tableStyles
	activeTab          tab
	portTable          table.Model
	portDetailTable    table.Model
	portDetailKey      string // the port row whose owners portDetailTable lists
	portInput          textInput
	ports              []model.OpenPort
	ownersOld          bool // the process list is newer than the owners portDetailTable names
	containerTable     table.Model
	containerInput     textInput
	containers         []*model.ContainerMatch
	containersMissing  error // proc.ListAllContainers' error
	filteredContainers []*model.ContainerMatch
	selectedContainer  *model.ContainerMatch
	lockTable          table.Model
	lockInput          textInput
	locks              []*model.LockedFile
	filteredLocks      []*model.LockedFile
	lockNote           string // what the lock scan couldn't cover (macOS, FreeBSD)
	portNote           string // why the Ports tab's list may lack some (macOS)
	lockRows           int    // the Locks and Down tables' height without a note's extra lines
	lockHeight         int    // the height the Locks table was last given
	portRows           int    // the Ports tables' height without a note's extra lines
	portHeight         int    // the height the Ports table was last given
	downTable          table.Model
	downInput          textInput
	down               []model.Ending
	filteredDown       []model.Ending
	downNotes          []string  // what the Down tab's list may be missing
	downUnlisted       []string  // the jobs one of them names
	downRead           time.Time // when its list came back
	downHeight         int       // the height its table was last given
	selectedEnding     *model.Ending
	statusMsg          string // transient status/error message shown in status line
	doneMsg            string // the last status that says what was done, so no error
	helpOpen           bool   // the help covers the screen
	helpTop            int    // the help's first line in view
	width              int
	height             int
	quitting           bool

	selectionID int
	treeShown   int // the selection whose tree the side pane has
	tree        treeReads

	sortCol           string
	sortDesc          bool
	sortPortCol       string
	sortPortDesc      bool
	sortContainerCol  string
	sortContainerDesc bool
	sortLockCol       string
	sortLockDesc      bool
	sortDownCol       string
	sortDownDesc      bool
	showAllPorts      bool
	showAllFiles      bool
	showCmdCol        bool
	need              [ownersTable + 1]widths // what the tables have to show, by tab
	version           string

	// Mouse double-click tracking
	lastClickTime time.Time
	lastClickX    int
	lastClickY    int

	// Wheel turns and arrow presses that come in while a frame of their
	// moves is running.
	wheel  wheelTurns
	arrows arrowPresses

	// screen names what the model shows: Update gives it a new name unless
	// the message changed nothing on the screen (sameScreen). drawn keeps the
	// last screen View rendered, so such a message isn't drawn again.
	screen     uint64
	sameScreen bool
	drawn      *drawnScreen

	// Adaptive auto-refresh: refreshEvery is the current cadence (it adapts to
	// how long refreshes take); lastRefresh gates the next one.
	refreshEvery time.Duration
	lastRefresh  time.Time
	slowStreak   int
	fastStreak   int

	// scans tracks the scans of each tab's list, indexed by tab.
	scans [tabDown + 1]scanState

	// detailReq numbers the detail view's reads; only the reply to the
	// latest is shown.
	detailReq int
	// exitWatch numbers the signals after which witr looks whether the
	// process has exited; only the latest one's looks go on.
	exitWatch int

	// Ancestry navigation in the side panel. treeRows maps each tree line
	// below the label to its treePIDs index, or -1 for a line that isn't a
	// process; treeTop is how many of the pane's lines come before them.
	treePIDs      []int
	treeRows      []int
	treeTop       int
	treeCursor    int
	treeResult    *model.Result
	treeAncestry  []model.Process
	treeTargetPID int
	// treeLoaded says the tree pane holds treeTargetPID's tree; until the
	// selected process's tree arrives, the pane shows that it's loading.
	treeLoaded bool

	// Process action state. actionTarget is captured when the menu opens, so
	// the action hits that process even if the list re-sorts underneath.
	actionMenuOpen bool
	pendingAction  actionKind
	actionTarget   *model.Process
	reniceInput    textInput

	// PID to select once the first process list arrives
	initialPID int
	// notes is what the status line says about the CLI targets the tab opened
	// on doesn't show.
	notes targetNotes
	// initialName is the name `witr -i <name>` searches for: the first list
	// opens on a process of that name rather than on the first row, which
	// may only mention it in its command line.
	initialName string
	// namedPID is the process that name stands for when the search itself
	// misses it: a container's program, which only the container's conmon
	// names. It's listed until the user edits the search.
	namedPID int

	// exactName, exactPort and exactFile make filters seeded from CLI
	// targets match exactly (names with -x, ports and files always) until
	// the user edits them.
	exactName bool
	exactPort bool
	exactFile bool
	// file is the file exactFile means, which the search box only shows (cut
	// at its length limit), and fileLocks its holders' rows.
	file      fileTarget
	fileLocks []*model.LockedFile
}

func InitialModel(version string) MainModel {
	columns := []table.Column{
		{Title: "PID", Width: 8},
		{Title: "User", Width: 12},
		{Title: "Name", Width: 20},
		{Title: "Avg CPU", Width: 9},
		{Title: "Mem", Width: 16},
		{Title: "Started", Width: 19},
		{Title: "Command", Width: 50},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithHeight(20),
	)

	portColumns := []table.Column{
		{Title: centerHeader("Port", 6), Width: 6},
		{Title: "Protocol", Width: 10},
		{Title: "Address", Width: 30},
		{Title: "State", Width: 20},
	}
	pt := table.New(
		table.WithColumns(portColumns),
		table.WithFocused(true),
		table.WithHeight(20),
	)

	pdt := table.New(
		table.WithColumns(portDetailColumns()),
		table.WithFocused(false),
		table.WithHeight(20),
	)

	containerColumns := []table.Column{
		{Title: "ID", Width: 14},
		{Title: "Name", Width: 22},
		{Title: "Runtime", Width: 10},
		{Title: "Image", Width: 28},
		{Title: "Status", Width: 22},
		{Title: "Ports", Width: 24},
		{Title: "Command", Width: 28},
	}
	ct := table.New(
		table.WithColumns(containerColumns),
		table.WithFocused(true),
		table.WithHeight(20),
	)

	lockColumns := []table.Column{
		{Title: centerHeader("PID", 8), Width: 8},
		{Title: "Process", Width: 18},
		{Title: "Type", Width: 8},
		{Title: "Mode", Width: 8},
		{Title: "Path", Width: 50},
	}
	lt := table.New(
		table.WithColumns(lockColumns),
		table.WithFocused(true),
		table.WithHeight(20),
	)

	dt := table.New(
		table.WithColumns((&MainModel{}).getDownColumns()),
		table.WithFocused(true),
		table.WithHeight(20),
	)

	li := newTextInput("Search PID, Process, Type, Mode, Path...", 156, 50)
	ci := newTextInput("Search ID, Name, Runtime, Image, Status, Ports, Command...", 156, 50)
	di := newTextInput("Search Name, State, Source, Command, Reason...", 156, 50)
	ti := newTextInput("Search PID, Name, User, Command...", 156, 50)
	pi := newTextInput("Search Port, Protocol, Address, State...", 156, 50)

	vp := viewport.New()
	tvp := viewport.New()
	evp := viewport.New()

	// The renice prompt follows the confirmation text, so its "> " is plain.
	ri := newTextInput("−20…19", 4, 8)
	ri.PromptStyle = lipgloss.NewStyle()

	m := MainModel{
		state:             stateList,
		screen:            newScreen(),
		drawn:             &drawnScreen{},
		table:             t,
		portTable:         pt,
		portDetailTable:   pdt,
		containerTable:    ct,
		containerInput:    ci,
		lockTable:         lt,
		lockInput:         li,
		downTable:         dt,
		downInput:         di,
		input:             ti,
		portInput:         pi,
		viewport:          vp,
		treeViewport:      tvp,
		envViewport:       evp,
		reniceInput:       ri,
		detailFocus:       focusDetail,
		listFocus:         focusMain,
		activeTab:         tabProcesses,
		sortCol:           "mem",
		sortDesc:          true,
		sortPortCol:       "port",
		sortPortDesc:      false,
		sortContainerCol:  "name",
		sortContainerDesc: false,
		sortLockCol:       "pid",
		sortLockDesc:      false,
		sortDownCol:       "ended",
		sortDownDesc:      true,
		version:           version,
		refreshEvery:      refreshInterval,
	}
	m.syncTableStyles()
	return m
}

// tableStyles says what the tables' styles were made for: the focus picks the
// header borders, and the theme the colours.
type tableStyles struct {
	focus focusState
	theme int
}

// syncTableStyles gives the tables the styles of the current focus and theme.
// Setting a table's styles draws its rows again, so it's done only when one of
// them has changed, never once a frame.
func (m *MainModel) syncTableStyles() {
	want := tableStyles{focus: m.listFocus, theme: themeVersion}
	if m.stylesFor == want {
		return
	}
	m.stylesFor = want

	active, dim := focusRule(tableHeaderStyle, true), focusRule(tableHeaderStyle, false)
	list, side := cachedTableStyles, cachedTableStyles
	list.Header, side.Header = active, dim
	if m.listFocus == focusSide {
		list.Header, side.Header = dim, active
	}
	m.table.SetStyles(list)
	m.portTable.SetStyles(list)
	m.containerTable.SetStyles(list)
	m.lockTable.SetStyles(list)
	m.downTable.SetStyles(list)
	m.portDetailTable.SetStyles(side)
}

func Start(version string, targets []model.Target, exact bool) error {
	limitProcs()
	if bg := consoleBackground(); bg != nil {
		setTheme(bg)
	}
	p := tea.NewProgram(InitialModel(version).withTargets(targets, exact), tea.WithColorProfile(renderProfile(colorProfile)))
	stop := quitOnHangup(p)
	_, err := p.Run()
	stop()
	return runError(err)
}

// runError is the error Start reports for how the program ended. A SIGINT from
// outside the terminal (kill -INT) ends the TUI as q does.
func runError(err error) error {
	if err == nil || errors.Is(err, tea.ErrInterrupted) {
		return nil
	}
	return fmt.Errorf("error running tui: %w", err)
}

// targetNotes are the CLI targets the tab the TUI opened on doesn't show.
type targetNotes struct {
	// missing says why the PID to select isn't selected.
	missing string
	// opened are the targets each tab opened on, skipped the ones none did.
	opened  []openedTarget
	skipped []model.Target
}

type openedTarget struct {
	target model.Target
	tab    tab
}

// status is the status line's text for a TUI that opened on the tab active.
func (n targetNotes) status(active tab) string {
	label := func(t model.Target) string {
		return output.SanitizeTerminalLine(string(t.Type) + " " + t.Value)
	}
	var parts, elsewhere, skipped []string
	if n.missing != "" {
		parts = append(parts, n.missing)
	}
	for _, o := range n.opened {
		// A PID that's missing isn't selected in its tab either.
		if o.tab != active && (n.missing == "" || o.target.Type != model.TargetPID) {
			elsewhere = append(elsewhere, label(o.target)+" ("+tabNames[o.tab]+")")
		}
	}
	if len(elsewhere) > 0 {
		parts = append(parts, "In other tabs: "+strings.Join(elsewhere, ", "))
	}
	for _, t := range n.skipped {
		skipped = append(skipped, label(t))
	}
	if len(skipped) > 0 {
		parts = append(parts, "Interactive mode shows one target of each type; not shown: "+strings.Join(skipped, ", "))
	}
	return strings.Join(parts, " | ")
}

// withTargets seeds the initial tab, filter and selection from the CLI
// targets so `witr -i` opens where a non-interactive run would have looked.
// The TUI shows one target of each type; the status line names the ones in
// another tab and any others, rather than dropping them silently.
func (m MainModel) withTargets(targets []model.Target, exact bool) MainModel {
	for _, t := range targets {
		used := false
		opened := func(in tab) {
			m.notes.opened = append(m.notes.opened, openedTarget{t, in})
			used = true
		}
		switch t.Type {
		case model.TargetPID:
			if pid, err := strconv.Atoi(t.Value); err == nil && m.initialPID == 0 {
				m.initialPID = pid
				opened(tabProcesses)
			}
		case model.TargetName:
			name := strings.TrimSpace(t.Value)
			if name == "" {
				used = true // nothing to filter by
			} else if m.input.Value() == "" {
				m.input.SetValue(name)
				m.exactName = exact
				m.initialName = name
				opened(tabProcesses)
			}
		case model.TargetPort:
			if m.portInput.Value() == "" {
				// The port as the CLI reads it: "080" and "+80" are port 80.
				port := strings.TrimSpace(t.Value)
				if n, err := strconv.Atoi(port); err == nil {
					port = strconv.Itoa(n)
				}
				m.portInput.SetValue(port)
				m.exactPort = true
				m.activeTab = tabPorts
				opened(tabPorts)
			}
		case model.TargetContainer:
			if m.containerInput.Value() == "" {
				m.containerInput.SetValue(t.Value)
				m.activeTab = tabContainers
				opened(tabContainers)
			}
		case model.TargetFile:
			// The file's holders, as --file finds them (fileHolders).
			if locksTabEnabled && m.lockInput.Value() == "" {
				m.file = fileTarget{arg: t.Value, path: resolvedPath(t.Value)}
				m.lockInput.SetValue(m.file.path)
				m.exactFile = true
				m.showAllFiles = true
				m.activeTab = tabLocks
				opened(tabLocks)
			}
		}
		if !used {
			m.notes.skipped = append(m.notes.skipped, t)
		}
	}
	m.statusMsg = m.notes.status(m.activeTab)
	return m
}

// Init starts the first refresh with a tick, as every later one starts: the
// model can't record a scan Init starts, so the next tick couldn't tell that
// one is running. The terminal is asked for its background only when the
// palette depends on it: without color, or with the basic colors, the answer
// can't change anything, so the query isn't sent.
func (m MainModel) Init() tea.Cmd {
	tick := func() tea.Msg { return tickMsg(time.Now()) }
	if basicColors {
		return tick
	}
	return tea.Batch(tick, tea.RequestBackgroundColor)
}

// resolvedPath is path made absolute with its links followed, as the
// systems list an open file; path as it is when it can't be.
func resolvedPath(path string) string {
	abs, err := proc.AbsPath(path)
	if err != nil {
		return path
	}
	there, theirs, err := proc.OnOthersMount(abs)
	if theirs {
		return there // looking further could hang
	}
	if err != nil || !proc.DiskAnswers(abs, proc.DiskWait) {
		return abs
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real
	}
	return abs
}

// samePath reports whether two paths are the same, case ignored where the
// usual file systems ignore it (Windows, macOS).
func samePath(a, b string) bool {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return strings.EqualFold(a, b)
	}
	return a == b
}
