## witr

Why is this running?

### Synopsis

witr explains why a process is running, found by name, PID, port, container or open file, by tracing what started it and what manages it. When it isn't running, witr explains how it ended and what ended it.

```
witr [process name...] [flags]
```

### Examples

```

  # Inspect a running process by name
  witr redis-server

  # Look up a process by PID
  witr --pid 1234

  # Find the process listening on a specific port
  witr --port 5432

  # Find the process holding a file open
  witr --file /var/lib/dpkg/lock

  # Inspect a container by name
  witr --container redis

  # Inspect a process by name with exact matching (no fuzzy search)
  witr bun --exact

  # Show the full process ancestry (who started whom)
  witr mysqld --tree

  # Show only warnings (deleted binary, restarts, stopped, ...) and notes
  witr dockerd --warnings

  # Display only environment variables of the process
  witr --pid 1234 --env

  # Short, single-line output (useful for scripts)
  witr --port 22 --short

  # Disable colorized output (CI or piping)
  witr --port 5432 --no-color

  # Keep the colors in a pipe (a pager, or fzf's preview)
  witr --port 5432 --force-color | less -R

  # Output machine-readable JSON
  witr --port 3000 --json

  # Show extended process information (memory, I/O, file descriptors)
  witr mysqld --verbose

  # Combine flags: inspect port, show environment variables, output JSON
  witr --port 8080 --env --json

  # Multiple inputs
  witr mysqld redis-server
  witr --port 8080 --port 3000
  witr --pid 1234 --pid 5678

  # Mixed inputs
  witr redis-server --pid 1234 --port 8080

  # Every running process, or every one that matches (see witr all --help)
  witr all --summary
  witr all nginx

  # What failed, crashed or was killed, and why (see witr down --help)
  witr down
  witr down certbot

```

### Options

```
  -c, --container strings   container(s) to look up (repeatable)
      --env                 show environment variables for the process
  -x, --exact               match the whole name, or a whole command-line argument (no substring search)
  -f, --file strings        file(s) held open by a process (repeatable)
      --force-color         colorize output even in a pipe or a file
  -h, --help                help for witr
  -i, --interactive         interactive mode (TUI)
      --json                show result as JSON
      --no-color            disable colorized output
  -p, --pid strings         pid(s) to look up (repeatable)
  -o, --port strings        port(s) to look up (repeatable)
  -s, --short               show only ancestry
  -t, --tree                show only ancestry as a tree
      --verbose             show extended process information
  -v, --version             version for witr
      --warnings            show only warnings and notes
```

### SEE ALSO

* [witr all](witr_all.md)	 - Explain every running process, or every one that matches
* [witr completion](witr_completion.md)	 - Generate the autocompletion script for the specified shell
* [witr down](witr_down.md)	 - Explain what isn't running: what failed, crashed or was killed
* [witr mcp](witr_mcp.md)	 - Let an AI app ask witr, over the Model Context Protocol (MCP)
* [witr skill](witr_skill.md)	 - Print the guide that teaches an AI agent to use witr


### Exit codes

| Code | Meaning |
|------|---------|
| 0 | Clean: process found, no warnings (it may have notes) |
| 1 | Warnings: process found but has one or more warnings |
| 2 | Not found: no matching process, service or container, or none you may see (the message then says so) |
| 3 | Permission denied: insufficient privileges, or a container runtime that refuses you (retry with sudo) |
| 4 | Invalid input: bad arguments, or several separate programs match |
| 5 | Internal error: an unexpected failure occurred, or a container runtime, a network disk, or macOS's lsof, didn't answer in time |
| 6 | Cause unknown: process found, but what started it can't be traced (its warnings say why) |

With several targets, the most severe result wins. Cause unknown ranks above warnings but below every failure (2 to 5).
