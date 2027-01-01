## witr skill

Print the guide that teaches an AI agent to use witr

### Synopsis

witr skill prints witr's agent skill, a guide for AI coding agents: which command answers which question, how to read the JSON and the exit codes, and how to stop a process through what manages it. It is built into witr, so it describes the version you have and needs no network. An agent can run it, or you can save it where your agent looks for skills.

```
witr skill [flags]
```

### Examples

```

  # Let an agent read it
  witr skill

  # Save it as a skill for Claude Code
  mkdir -p ~/.claude/skills/witr && witr skill > ~/.claude/skills/witr/SKILL.md

  # Explain a process named "skill"
  witr -- skill

```

### Options

```
  -h, --help   help for skill
```

### SEE ALSO

* [witr](witr.md)	 - Why is this running?

