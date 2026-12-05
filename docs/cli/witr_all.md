## witr all

Explain every running process, or every one that matches

### Synopsis

witr all explains every running process at one moment, with the same answer witr gives for one process: what started it and what keeps it running. Names and the filter flags narrow it to the processes that match. Every output mode of witr works here too, and --summary shows the whole set at a glance.

```
witr all [process name...] [flags]
```

### Examples

```

  # Explain every running process
  witr all

  # The whole machine at a glance, grouped by what keeps each process running
  witr all --summary

  # One tree of every process, labelled with what started each one
  witr all --summary --tree

  # Every process named nginx, where witr nginx would ask you to pick one
  witr all nginx

  # Every process with warnings
  witr all --warnings

  # What nothing explains, one line each
  witr all --source unknown --short

  # Everything listening on this machine, and why it runs
  witr all --listening

  # A user's processes that started in the last hour
  witr all --user postgres --since 1h

  # Everything a process started, directly or through others
  witr all --parent 1234

  # A snapshot to keep, for review later with your own tools
  witr all --json > snapshot.json

```

### Options

```
  -c, --container strings   only processes in these containers (repeatable)
      --env                 show environment variables for each process
  -x, --exact               match whole names, command-line arguments and container names (no substring search)
  -f, --file strings        only processes holding these files open (repeatable)
  -h, --help                help for all
      --json                show result as JSON
      --listening           only processes with a listening socket
      --no-color            disable colorized output
      --parent strings      only processes started by these pids, directly or through others (repeatable)
  -p, --pid strings         only these pids (repeatable)
  -o, --port strings        only processes on these ports, as witr --port finds them (repeatable)
  -s, --short               show only ancestry
      --since string        only processes started at or after a time (2026-11-29 10:00) or within a duration (90m, 1h, 2d)
      --source strings      only processes started by these sources: container, ssh, shell, systemd, launchd, bsdrc, supervisor, cron, windows_service, init, unknown (repeatable)
      --summary             show the processes as a whole: grouped by source, or one tree with --tree
  -t, --tree                show only ancestry as a tree
  -u, --user strings        only processes owned by these users, by name or uid (repeatable)
      --verbose             show extended process information
      --warnings            show only processes with warnings
```

### SEE ALSO

* [witr](witr.md)	 - Why is this running?


### Exit codes

| Code | Meaning |
|------|---------|
| 0 | Ran: every matching process explained (warnings don't change it) |
| 2 | Not found: the names, --pid, --port, --file or --container match no process |
| 3 | Permission denied: a port's owner, a file's holder or a --pid is hidden, or the process list can't be read (retry with sudo, or as root in a container add CAP_SYS_PTRACE) |
| 4 | Invalid input: bad arguments |
| 5 | Internal error: the process list couldn't be read, or nothing else matched and a container runtime didn't answer in time or a published port's container couldn't be identified |

Processes witr couldn't read are listed at the end of the output (Errors in JSON) and don't change the exit code.
