// Package skill holds the guide that teaches an AI agent to use witr, built
// into the binary so that `witr skill` always describes the witr that prints it.
package skill

import _ "embed"

// Guide is a copy of plugins/witr/skills/witr/SKILL.md, which go:embed can't
// reach from here. A test keeps the two equal.
//
//go:embed SKILL.md
var Guide string
