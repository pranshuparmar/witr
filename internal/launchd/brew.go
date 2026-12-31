package launchd

import "strings"

// BrewPrefixes are what the label of a Homebrew service has before its
// formula's name: the first since Homebrew 7, the second in what older
// versions installed.
var BrewPrefixes = []string{"sh.brew.", "homebrew.mxcl."}

// BrewFormula is the formula whose service label is, "" when it isn't
// Homebrew's.
func BrewFormula(label string) string {
	for _, p := range BrewPrefixes {
		if formula, ok := strings.CutPrefix(label, p); ok {
			return formula
		}
	}
	return ""
}

// Labels are the labels that the job called label can have, label itself
// first: a Homebrew service has the one of the version that installed it.
func Labels(label string) []string {
	labels := []string{label}
	if formula := BrewFormula(label); formula != "" {
		for _, p := range BrewPrefixes {
			if other := p + formula; other != label {
				labels = append(labels, other)
			}
		}
	}
	return labels
}
