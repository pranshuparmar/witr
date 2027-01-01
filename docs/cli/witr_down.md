## witr down

Explain what isn't running: what failed, crashed or was killed

### Synopsis

witr down lists what ended since the system started without anyone asking for it, and isn't running now: services that failed, programs that crashed or were killed, containers that exited with an error. For each it says why, from what the system has on record.

With a name it explains in full everything of that name that isn't running, also when something else of that name runs, and also what was stopped on purpose or never started.

```
witr down [name...] [flags]
```

### Examples

```

  # What failed, crashed or was killed since the system started
  witr down

  # Only the last hour
  witr down --since 1h

  # One line each
  witr down --short

  # Everything called certbot that isn't running, in full
  witr down certbot

```

### Options

```
  -x, --exact          match whole names only
      --force-color    colorize output even in a pipe or a file
  -h, --help           help for down
      --json           show result as JSON
      --no-color       disable colorized output
  -s, --short          show one line each
      --since string   only what ended at or after a time (2026-11-29 10:00) or within a duration (90m, 1h, 2d)
      --verbose        show more of each program's last output, and with a name every match in full
```

### SEE ALSO

* [witr](witr.md)	 - Why is this running?


### Exit codes

| Code | Meaning |
|------|---------|
| 0 | Nothing is down |
| 1 | Something is down |
| 4 | Invalid input |

What witr couldn't read is said at the end of the output (Notes in JSON) and doesn't change the exit code.
