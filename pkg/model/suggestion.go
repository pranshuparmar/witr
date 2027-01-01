package model

// Suggestion is a command line that may be what the user meant, given with a
// lookup that failed, or that found something else than was most likely meant.
type Suggestion struct {
	// Args are the arguments to run witr with.
	Args []string
	// Reason is what witr checked that speaks for it ("postgres (pid 813)
	// uses port 5432"). Its wording isn't part of the JSON contract.
	Reason string `json:",omitempty"`
}
