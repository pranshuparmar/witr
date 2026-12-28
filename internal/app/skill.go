//go:build linux || darwin || freebsd || windows

package app

import (
	"io"

	"github.com/pranshuparmar/witr/internal/skill"
	"github.com/spf13/cobra"
)

var skillCmd = &cobra.Command{
	Use:   "skill",
	Short: "Print the guide that teaches an AI agent to use witr",
	Long: "witr skill prints witr's agent skill, a guide for AI coding agents: which command answers which question, " +
		"how to read the JSON and the exit codes, and how to stop a process through what manages it. " +
		"It is built into witr, so it describes the version you have and needs no network. " +
		"An agent can run it, or you can save it where your agent looks for skills.",
	Example: `
  # Let an agent read it
  witr skill

  # Save it as a skill for Claude Code
  mkdir -p ~/.claude/skills/witr && witr skill > ~/.claude/skills/witr/SKILL.md

  # Explain a process named "skill"
  witr -- skill
`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		// As it is, byte for byte, so that it can be saved as a skill file.
		// Execute reports output that can't be written.
		_, _ = io.WriteString(cmd.OutOrStdout(), skill.Guide)
		return nil
	},
}
