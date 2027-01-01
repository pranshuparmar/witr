package output

import (
	"time"

	"github.com/pranshuparmar/witr/internal/snapshot"
	"github.com/pranshuparmar/witr/pkg/model"
)

// SchemaBase is where the project's site serves docs/schema/1. The number
// changes only with a change that breaks readers of the JSON: fields that a
// release adds go into the same files (internal/tools/schemagen).
const SchemaBase = "https://pranshuparmar.github.io/witr/schema/1/"

// SchemaURL is where the JSON schema of the document called name is.
func SchemaURL(name string) string { return SchemaBase + name + ".json" }

// A Document is one form of witr's JSON. Each starts with $schema, which names
// its form.
type Document struct {
	Name    string // names its schema: docs/schema/1/<Name>.json
	Command string // what prints it
	About   string
	Value   any // of the type that is marshalled
	// Either is what a field of type any holds, by its name.
	Either map[string][]any
}

// Documents are all the forms of witr's JSON, for the schemas. With several
// targets, witr prints a list with one of the first seven for each.
func Documents() []Document {
	return []Document{
		{Name: "report", Command: "witr <target> --json", About: "Why a process is running: the full report.", Value: reportDocument{}},
		{Name: "short", Command: "witr <target> --short --json", About: "The chain of processes that led to the target.", Value: shortDocument{}},
		{Name: "tree", Command: "witr <target> --tree --json", About: "The chain of processes that led to the target, and its children.", Value: treeDocument{}},
		{Name: "warnings", Command: "witr <target> --warnings --json", About: "What stands out about a process.", Value: warningsDocument{}},
		{Name: "env", Command: "witr <target> --env --json", About: "A process's environment variables.", Value: envDocument{}},
		{Name: "container", Command: "witr <target> --json", About: "A container whose processes witr can't see, such as Docker Desktop's, which run in a virtual machine.", Value: containerDocument{}},
		{
			Name: "failure", Command: "witr <target> --json", About: "A lookup that didn't end in one process: nothing matched, several programs did, or the answer couldn't be read.", Value: failureDocument{},
			Either: map[string][]any{"Matches": {Candidate{}, model.ContainerMatch{}}},
		},
		{Name: "all", Command: "witr all --json", About: "Every process that matches the filters, each with its full report.", Value: allDocument[model.Result]{}},
		{Name: "all-short", Command: "witr all --short --json", About: "Every process that matches the filters, each as the chain of processes that led to it.", Value: allDocument[[]shortProcess]{}},
		{Name: "all-tree", Command: "witr all --tree --json", About: "Every process that matches the filters, each with the chain that led to it and its children.", Value: allDocument[treeResult]{}},
		{Name: "all-warnings", Command: "witr all --warnings --json", About: "Every process that matches the filters and has warnings, each with its warnings.", Value: allDocument[warningResult]{}},
		{Name: "all-env", Command: "witr all --env --json", About: "Every process that matches the filters, each with its environment variables.", Value: allDocument[envResult]{}},
		{Name: "all-summary", Command: "witr all --summary --json", About: "What started the processes that match the filters, and how many each started.", Value: summaryDocument{}},
		{Name: "all-summary-tree", Command: "witr all --summary --tree --json", About: "The processes that match the filters as one tree, with the ancestors that connect them.", Value: summaryTreeDocument{}},
		{Name: "down", Command: "witr down --json", About: "What failed, crashed or was killed since a time, without anyone asking for it, and hasn't come back.", Value: downDocument{}},
	}
}

type reportDocument struct {
	Schema string `json:"$schema"`
	model.Result
}

type shortDocument struct {
	Schema string `json:"$schema"`
	shortResult
}

type treeDocument struct {
	Schema string `json:"$schema"`
	treeResult
}

type warningsDocument struct {
	Schema string `json:"$schema"`
	warningResult
}

type envDocument struct {
	Schema string `json:"$schema"`
	envResult
}

type containerDocument struct {
	Schema            string `json:"$schema"`
	Target            string // the container by its full name, or the port that was looked up: "container web", "port 8080"
	Runtime           string // the runtime: docker, podman, containerd (nerdctl), k8s, incus, lxd, lxc, jail or container (Apple's)
	ContainerID       string
	ContainerName     string
	Image             string    // empty for jails and other runtimes without images
	Command           string    `json:",omitempty"` // what the container runs, as the runtime shows it
	State             string    `json:",omitempty"` // the runtime's word for its state, such as running or exited
	Status            string    `json:",omitempty"` // the runtime's longer text, such as "Up 3 hours (healthy)"
	Health            string    `json:",omitempty"` // its healthcheck's verdict, when it has one
	RestartCount      int       `json:",omitempty"` // how often the runtime restarted it
	RestartPolicy     string    `json:",omitempty"` // its restart policy, such as always, unless-stopped or on-failure:5
	CreatedAt         time.Time `json:",omitzero"`  // when it was created, when the runtime says
	StartedAt         time.Time `json:",omitzero"`  // when it last started, when the runtime says
	Networks          string    `json:",omitempty"`
	Mounts            string    `json:",omitempty"`
	Ports             string    `json:",omitempty"` // the published ports, as the runtime shows them
	ComposeProject    string    `json:",omitempty"`
	ComposeService    string    `json:",omitempty"`
	ComposeConfigFile string    `json:",omitempty"`
	ComposeWorkingDir string    `json:",omitempty"`
	Source            string    // the runtime, or for Docker Compose "docker-compose: <project>/<service>"
	Logs              string    // the command that shows its logs; empty when the runtime keeps none
	Chain             []string  // from the runtime to the container, with its Compose project
	Warnings          []string  // what stands out about the container
	Notes             []string  `json:",omitempty"` // facts worth knowing that are normal for many containers
	Note              string    // why only the container is shown, not its processes
}

// Candidate is one program that a target matched as well as others.
type Candidate struct {
	model.ProcessMatch
	// Under is the PID of the match that this one belongs to, left out for a
	// match of its own.
	Under int `json:",omitempty"`
}

// Failure is a lookup that didn't end in one process.
type Failure struct {
	Target model.Target // what was looked up
	Error  string       // what went wrong, in words
	// Matches are the processes, or the containers, that the target matched
	// equally well. To look up one of them, use its PID or its container's
	// name.
	Matches any `json:",omitempty"`
	// NotRunning is what the system knows of services, containers and
	// processes that were called this and aren't running, the best match
	// first. Beside Matches, only those that are called exactly this and
	// failed.
	NotRunning []model.Ending `json:",omitempty"`
	// NearMatches are the programs that a name fits less closely than those
	// in Matches, or when nothing has the name, those that only mention it.
	NearMatches []model.NearMatch  `json:",omitempty"`
	Suggestions []model.Suggestion `json:",omitempty"` // the command lines that may have been meant
	// Notes say what the answer may be missing, such as a container runtime
	// that didn't answer. Their wording isn't part of the JSON contract.
	Notes []string `json:",omitempty"`
}

type failureDocument struct {
	Schema string `json:"$schema"`
	Failure
}

// ToFailureJSON is the entry of a failed lookup.
func ToFailureJSON(f Failure) (string, error) {
	f.NotRunning = listedEndings(f.NotRunning)
	return MarshalJSON(failureDocument{SchemaURL("failure"), f})
}

type downDocument struct {
	Schema string `json:"$schema"`
	model.DownReport
}

// DownToJSON is `witr down --json`.
func DownToJSON(r model.DownReport) (string, error) {
	r.Down = nonNil(listedEndings(r.Down))
	return MarshalJSON(downDocument{SchemaURL("down"), r})
}

// allHeader is the part of every `witr all --json` document that describes
// the snapshot itself.
type allHeader struct {
	Schema     string    `json:"$schema"`
	CapturedAt time.Time // when the run started
	Hostname   string
	Version    string    // the version of witr
	BootedAt   time.Time `json:",omitzero"`
	// Total counts the processes running at CapturedAt that witr explains,
	// before any filter.
	Total   int
	Filters *model.SnapshotFilters `json:",omitempty"` // the filters given; left out when there were none
}

// allFooter is what every `witr all --json` document ends with.
type allFooter struct {
	// HiddenPorts are, with --listening as the only filter, the ports that
	// something listens on and whose process witr can't see.
	HiddenPorts []model.ListeningPort `json:",omitempty"`
	Errors      []model.SnapshotError // the processes that couldn't be read, the targets that found nothing, or why the run couldn't start
	Notes       []string              `json:",omitempty"` // what the results may miss, such as processes whose owner couldn't be read
}

// allDocument is `witr all --json` with one of the main command's modes, and
// the two below are its summaries. AllJSONWriter writes them in pieces.
type allDocument[T any] struct {
	allHeader
	// Processes has one entry per process that matches, in PID order, or with
	// names the closest matches first. On macOS, launchd has one for each port
	// that was looked up and that it holds for a job.
	Processes []T
	allFooter
}

type summaryDocument struct {
	allHeader
	Sources []snapshot.Group // by type, the type with the most processes first and what nothing explains last
	allFooter
}

type summaryTreeDocument struct {
	allHeader
	Tree []*snapshot.Node // the processes at the top, in PID order
	allFooter
}

// document names the schema of view's JSON.
func (v AllView) document() string {
	switch v {
	case AllShort:
		return "all-short"
	case AllTree:
		return "all-tree"
	case AllWarnings:
		return "all-warnings"
	case AllEnv:
		return "all-env"
	case AllSummary:
		return "all-summary"
	case AllSummaryTree:
		return "all-summary-tree"
	}
	return "all"
}
