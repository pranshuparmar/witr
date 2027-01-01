# witr in detail

The [README](../README.md) covers everyday use. This page has the fine print: how witr picks a process, what each part of the report means, every JSON shape, and what each system lets witr see. For the flags, see the [CLI reference](cli/witr.md), and for every way to install witr, [Installing witr](install.md).

- [Finding a process](#finding-a-process)
- [Reading the report](#reading-the-report)
- [When it isn't running](#when-it-isnt-running)
- [Warnings and notes](#warnings-and-notes)
- [JSON shapes](#json-shapes)
- [Interactive mode](#interactive-mode)
- [What witr can see](#what-witr-can-see)
- [fzf and skim](#fzf-and-skim)

---

## Finding a process

### Names

witr explains the closest match. From the closest to the least close, upper and lower case being the same:

| `MatchedBy` | The name is | Example |
|-------------|-------------|---------|
| `name` | what the process, its program or its service is called, the script or Python module it runs, or the macOS app whose main program it is. A version, the script's extension, a login shell's dash and what a server adds about its state don't count | `python` for `python3.12`, `app` or `app.py` for `python3 /srv/app.py`, `http.server` for `python3 -m http.server`, `postgres` for `postgres: writer`, `visual studio code` for `Code`, the main program of `Visual Studio Code.app` |
| `name-word` | a whole word of that name, or all of it but a daemon's final d | `code` in `Code Helper`, `bluetooth` in `bluetoothd` |
| `name-start` | the start of a word of it | `postgr` in `postgres` |
| `name-part` | inside a word of it | `gres` in `postgres` |
| `app` | the name of the macOS app that its program is inside without being the main one, such as a helper or a tool, or a whole word of it | `visual studio code` for the `rg` inside `Visual Studio Code.app` |
| `container` | in the name of its Podman container | `web` for the program `conmon -n web` runs |
| `argument` | an argument on its command line or an option's value, or a file or folder one leads to, or a word of the file's name | `checkout` for `java -jar /opt/checkout.jar`, `/srv/app` for `python3 /srv/app/main.py` |

- Several programs that match equally well are listed to pick from (exit `4`). Programs that match less closely are named (`Near matches`: five of them, then how many more), but an argument or a container's name counts only when no process has the name.
- When no process has the name, a running service answers to it too, whatever its program is called: by its whole name, a word of it or the start of one (`postgresql` for `postgresql@16-main.service`). A number has to be the whole name, since it's more often a PID or a port. On macOS a launchd job also goes by the last part of its label and the name of its plist file, and Apple's own jobs only by their whole labels, where `com.apple.` can be left out for a system daemon. On FreeBSD a service also goes by the name its script gives itself: `mysql` for `mysql-server`.
- When the process isn't called that, the report says how it matched (`Matched     : by /opt/checkout.jar on its command line`).
- A name that is only somewhere else on a command line answers nothing (exit `2`): `node` in `/app/node_modules/esbuild`, a word in the code given to `python3 -c`, or to `sh -c` after the command it starts with, a part of a web address, an option's own name (`sandbox` in `--no-sandbox`) or a part of a dotted name or a list with commas it's set to (`--type=node.mojom.Service`). In a longer list with colons, as a Java program's libraries are, a file counts only by its whole name. The message lists the processes that mention it. One or two letters that are only part of a word (`sh` in `crashpad`) are a mention too.
- Both lists, the one to pick from and the one of mentions, show every process with what started it, as `--short` does, and a line below: its command line, or the part of it with the name. Processes of one program share an entry when the same process started them and the line below is the same. A match that started another one is in that one's entry, and a line about only some of an entry's processes begins with their PIDs (`pid 2400: node …`).
- In `witr nginx | grep nginx`, the `grep` isn't a match: what reads witr's output, directly or through others, counts only by its own name, and so does what that starts. Where a pipe's other end can't be read (another user's program, or any on Windows), those are the programs the same shell started within two seconds of witr.
- `witr all <name>` explains every process whose name has it, the closest first, or when there are none, every one whose command line does.
- `--exact` matches a whole name, or a whole argument or path segment (`app.py` in `/srv/app.py`). When no program is called that, it takes a macOS app's name for its main program: `visual studio code` for `Code`.
- On Linux and FreeBSD, `--exact` also takes the start of a longer name as the kernel keeps it and `ps`, `top` and `pgrep` show it: 15 characters on Linux (`systemd-resolve` for `systemd-resolved`), 19 on FreeBSD.
- The first word is one of witr's commands when it is `all`, `down`, `skill`, `mcp`, `completion` or `help`. After `--` it's a name: `witr -- all`, or `witr --exact --json -- skill`. `witr all skill` needs none, since `witr all` has no commands of its own.

### When nothing matches

After a lookup that finds nothing, or a value or an option it can't use, witr says what else the command may have meant, as whole commands to run. With `--json` they are in `Suggestions`. The exit code stays the same.

| You typed | witr suggests | When |
|-----------|---------------|------|
| `ngnix` | `witr nginx` | a running process, its script or a word of its name is spelled almost like that |
| `postgresql@16-mian`, `com.example.taks` | `witr postgresql@16-main`, `witr com.example.tasks` | a running service is called almost that: a systemd unit, a launchd job, an rc.d or a Windows service |
| `ordres` | `witr orders` | a service that isn't running, failed, stopped or never started, is called almost that: `witr orders` says why it isn't |
| `5432`, `:5432`, `localhost:5432`, `http://localhost:5432/login` | `witr --port 5432` | something uses the port, and the address is this machine's |
| `813` | `witr --pid 813` | a process has that PID |
| `/etc/hosts`, `app.log` | `witr --file /etc/hosts` | the file exists. On Linux witr doesn't look on a FUSE disk (`sshfs`, `rclone mount`), which may never answer |
| `checkout`, `chekcout`, `--container chekcout` | `witr --container checkout` | a container, running or stopped, is called that, or almost |
| `port 22`, `pid 813`, `file /etc/hosts`, `container web` | `witr --port 22`, `witr --pid 813`, `witr --file /etc/hosts`, `witr --container web` | always |
| `process nginx`, `service nginx`, `name nginx` | `witr nginx` | witr finds nothing for the first word |
| `--port http`, `--port :8080` | `witr --port 80`, `witr --port 8080` | the system knows a service of that name; the address is this machine's |
| `--pid nginx`, `--port nginx`, `--container nginx` | `witr nginx` | a process is called that, or a service, running or not |
| `--pid 5432` | `witr --port 5432` | there is no such process, and something uses that port |
| `--prot 80`, `-port 80`, `--name nginx` | `witr --port 80`, `witr nginx` | always |
| `nginx --summary`, `al`, `dwon` | `witr all nginx --summary`, `witr all`, `witr down` | the option or the command is that command's |
| `ps`, `ls`, `list` | `witr all` | witr finds nothing of that name |
| `down --pid 813`, `down 8080` | `witr --pid 813`, `witr --port 8080` | always for an option that only witr itself has, and for a number when something uses the port or has the PID: `witr down` takes names only |
| `down certbto` | `witr down certbot` | a service or container that isn't running, or else something that runs, is called almost that |
| `mcp --exact` | `witr --exact -- mcp` | always: a process called that |

- When something of exactly that name isn't running and the system has on record why, that comes first ([When it isn't running](#when-it-isnt-running)). Only another reading of what you typed follows it, such as a port for a number. After something that has the name only in part, every suggestion does; the word `port` in `witr port 22` isn't looked up that way. `--short` gives none there.
- One letter may be wrong, missing or too many, or two swapped, and in a name of seven letters or more, two such mistakes. The first letter has to be right, or swapped with the second. In names of up to five letters a wrong letter doesn't count (`node` and `code` are different programs), and in names of three only a swap does. In an option any letter may be wrong, and the first three letters of an option or a command are enough: `--sum`, `--cont`, `dow`.
- At most three commands are suggested.
- Names of three parts or more, such as `com.example.tasks`, are compared part by part, with two mistakes at most in all: `com.example.main` isn't taken for `com.example.mail`.
- A name that is only an argument of a running process finds that process ([Names](#names)). When it's a number, or is written as in `port 22`, the port or the PID is suggested after the report, or in the report's `Suggestions` with `--json`. `--short`, `--tree`, `--warnings` and `--env` have none there. After a list to pick from, every view has it.
- An option is only suggested when it can take the value you gave: `--prot nginx` isn't `--port nginx`.
- A suggestion that is the same for two targets is printed once. With `--json`, each target's entry has it.
- A name that can't be shown as it is, one with a tab for example, is never suggested.
- With `--exact`, only names that `--exact` finds are suggested.
- When a running program, a service and a container are all spelled almost like that, the closest is suggested, and of one name used by several, the running program.
- `--tree`, `--env`, `--warnings` and `witr all` are about what runs, so they get no suggestion of something that doesn't.
- The other options of the command stay as they were. After a lookup of several targets, each one's suggestion is about that target alone.
- Container runtimes have a second to answer for this. One that takes longer, or that took too long for the lookup itself, is left out, and the others' containers are still suggested, also when `--container` says that it can't tell.
- On macOS, a launchd job is suggested by its label or, unless it's one of Apple's, by the last part of it: `witr ngnix` finds Homebrew's `sh.brew.nginx` as `witr nginx`. One that is installed but not loaded goes by its plist's file name. FreeBSD's services go by their script's name and the one the script gives itself: `mysql-server` and `mysql`.
- In `witr all`, a `--source` or a `--user` that doesn't exist gets the closest one that does.

### Several matches of one program

When one match started the others, witr explains that one and names the rest (`Also matched`). These stay separate matches:

- programs that an init system or a process manager (supervisord, pm2) started
- programs started from a shell, unless the shell runs a script of the name you gave

A shell or wrapper gives way to the program it runs when it matched only because of the command it was given (`sh -c "devserver --port 3000"`, `flock /tmp/lock python3 app.py`, `npx vite`), or because it was told the name (Podman's `conmon -n web`, FreeBSD's `daemon -t web`).

The report and its warnings are about the process shown. `witr all <name>` explains each one.

### Ports

- **Servers with workers** (nginx, Apache, gunicorn, php-fpm): witr explains the process that opened the port, not each worker.
- **Workers of a killed server:** when they still hold the port, witr explains one of them, says that its original parent has exited, and names the rest (`Also matched: 3 more orphaned nginx processes sharing its socket (pid …)`). The port is free once all of them have stopped.
- **Sockets a manager opens and hands over** (systemd's or launchd's socket activation, inetd, supervisord's `fcgi-program`, circus, einhorn) belong to the program that was started.
- **Servers that each opened a socket of their own** on the port (`SO_REUSEPORT`) are listed as separate matches.
- **Container ports:** a port held by a container port forwarder (`docker-proxy`, Docker Desktop, Podman, RootlessKit) or by no process is traced to the container that publishes it.
- **Closed connections:** when only `TIME_WAIT` or similar connections are left, no process has the port, and witr says that a closed connection still holds it. Beside the explanation of a stopped container that publishes the port, it says so in the `Notes` line (with `--json`, in `Error`).
- **Other networks (Linux):** `--port` looks at the network witr runs in. When only a process with a network of its own (a container, a `PrivateNetwork=yes` service) listens on the port, it's still not found (exit `2`), and the message names that process. `witr all --listening` includes such processes.

### Files

`--file` finds the processes that hold a file open: a lock file, a log, a named pipe, a running program (what "Text file busy" is about), or the server behind a Unix socket (the server and the connections it accepted, not its clients). It goes by the file itself, so a container's program at the same path isn't counted. On Linux, a file on another user's FUSE disk (`sshfs`, `rclone mount`) goes by its path on that disk instead, as the kernel keeps it: such a disk may never answer, and would hold witr with it. There a hard link, or a link on the disk itself, doesn't find the process, and witr can't say whether the file exists.

On Linux, macOS and FreeBSD, other users' open files are hidden without root. When no process you can see holds a file that isn't yours, witr says that another user's process may hold it (exit `3`).

A network disk that is gone doesn't answer either. After 15 seconds `--file` says that it can't tell which process holds the file (exit `5`). On Linux, witr still finds a process that has it open, by the file's path.

### Containers

- `--container` matches a name, image, command, Compose project or service, or an ID (or a prefix of at least 4 characters). When it's a container's whole name, only that container is meant, also when it isn't running: `web` isn't `web-db`.
- When only stopped containers match, witr explains why they aren't running (exit `2`). See [When it isn't running](#when-it-isnt-running).
- Each runtime gets 10 seconds to answer. A lookup of a name or a port that finds nothing running waits only 2 for the containers that aren't, 2 in all when several find nothing, and names a runtime that took longer, once for the whole command. When one doesn't answer, a stopped container of another runtime is still found, and the answer says whose containers weren't read. When nothing else matches, witr says it can't tell (exit `5`) rather than that no container exists.

### `witr all` filters

- Repeating a filter matches any of its values (`--user root --user www-data`); different filters must all match.
- An empty value (`--pid "$PID"` with `PID` unset) is an error, never a filter that quietly matches everything.
- witr itself and kernel threads are left out. Processes that can't be read are listed at the end.
- `--port` finds what `witr --port` finds, including the container behind a published port.
- `--container` takes every process in the container. On macOS and Windows witr ties no process to a container (process-isolated Windows containers included), and the error says so; use `witr --container <name>` there.
- `--warnings` always narrows the run to processes with warnings, whatever the view.
- `--listening` counts TCP listeners and UDP sockets with no fixed peer. Windows doesn't say whether a UDP socket is connected, so there a UDP socket on port 49152 or above, the range Windows gives clients, doesn't count.
- When everything that a name, `--pid`, `--port`, `--file` or `--container` found has ended before witr could read it, or is the kernel's or witr itself, which `witr all` leaves out, `Errors` says so. That counts as nothing found (exit `2`).
- A `Note` says when a filter may miss processes for lack of access, or names a `--user` that doesn't exist or a `--parent` that isn't running.

### `witr all --summary` and its tree

- With `--listening`, `--summary` and `--summary --tree` show the ports beside each program: `:80` is open on every address, `localhost:5432` only on this machine, `10.0.0.5:53` or `[fe80::1]:53` on that address, `:53 on 3 addresses` on several, and `/udp` marks UDP. A port after `own network` is open only inside a network of its own, such as a container's. A line has at most 10, then says how many more there are. A process that listens on just what its parent does, as a server's workers do, doesn't repeat it.
- Processes under one parent that the tree would say the same of share a line: `nginx (pid 1202, 1203)`. One with warnings, or that started something itself, keeps its own.
- `(parent exited)` on a process's own line means that what started it is known all the same. `? (original parent exited)` gets a line of its own where it isn't, and for workers that a killed server left.
- On Linux without root, `--listening` can't see whose processes hold other users' ports. When it's the only filter, they come before the count, by the user who owns them:

  ```
  Not visible : 5 listening ports; running witr with sudo may show their processes
    postgres     localhost:5432
    root         :22, :80, :443
    own network  :3306

  Processes   : 2 of 81 match, as far as witr can see
  ```

  `--short` prints them on stderr, and with another filter a `Note` counts them, since nobody can say whether they match it. An owner without a name shows as `uid 1000`. Ports in a network of their own come without an owner, whose number may be another user's there.

---

## Reading the report

| Part | What it shows |
|------|---------------|
| **Process** | Name, PID, user, command, start time and health (`zombie`, `stopped`, `high-cpu`, `high-mem`). Where they apply: restarts with the restart policy and how the last run ended, the container with its image, ports and Compose project, and how the process is confined |
| **Why It Exists** | The chain of processes that led to this one. `? (original parent exited)` marks where a link is gone, instead of crediting whatever adopted the process |
| **Source** | What started or manages the process, with its unit file, schedule and restart setting where there are any |
| **Logs** | Where to read its logs: the files its output goes to, or the command that shows them, such as `journalctl -u nginx.service` |
| **Login** | For a process that comes from an SSH login: who logged in, and from which address |
| **Clues** | For a process whose starter has exited: what its environment still says about where it was started |
| **Working Dir, Git Repo, Sockets** | Its folder, the repository and branch that folder is in, and its sockets: listeners first, then connections as `local → remote` |
| **Notes** | Facts that are normal for many processes |
| **Warnings** | Signs that something is wrong |

For something that isn't running, the report has **Not Running** (its name and state, and its last run), **Why It Isn't Running** (what led to the end, from what came first to what keeps it down now), **Source**, and **Last Output**.

The text report shows at most 10 entries of a long list (sockets, child processes, open files) and the first 1,000 characters of a command line. `--json` has everything witr read.

### Colors

- Only labels, arrows and tree lines are colored. Names, states and other values that stand out are bold, and the rest is the terminal's normal text, so it can be read on any background.
- A terminal with fewer than 256 colors (`TERM=xterm`) gets bold labels, and only warnings, arrows and a few labels, such as `Started`, are colored. One without colors (`TERM=dumb`, or no `TERM` at all outside Windows) gets plain text, unless `--force-color` is given.

### Process

- **Restarts** come from systemd or the container runtime. The count has automatic restarts only; manual ones aren't counted. Beside it is the setting: the unit's `Restart=` or the container's restart policy, as in `0 (policy: on-failure)`.
- **Last Exit** is how the run before this one ended, when what manages the process started it again after that by itself: `sh (pid 5307) exited with code 4, 3 min ago`, the line of its output that says the most, and as a `note` what witr can't be sure of. It's there for systemd services, launchd jobs with KeepAlive, containers, and Windows services that have recovery actions and a process of their own, while the system still has the record (JSON `LastExit`).
- **User** on Windows adds the integrity level when it isn't the normal Medium, such as `(elevated)` for an administrator. On Linux and FreeBSD it adds the user whose login the process comes from when it runs as another one, as in `root (login: alice)` for a server that alice started with `sudo`. A login of root's isn't shown there (JSON `LoginUser` is there whenever the system has one).
- **Security** shows how the process is confined: its AppArmor profile or SELinux context (Linux), App Sandbox and hardened runtime (macOS), Capsicum capability mode or MAC label (FreeBSD).
- **Times** are in the local time zone. `TZ` picks another (`Europe/Berlin`, or a POSIX rule such as `UTC+3`), except on Windows.

### Source

witr names one primary source, the nearest system that explains the process:

- a systemd unit, launchd job, Windows service or FreeBSD rc.d service
- a container (Docker, Podman, Kubernetes and others), or on Linux a Snap or Flatpak sandbox
- a process manager: pm2, supervisord, runit, s6, circus, monit, god or nssm
- a cron job
- an SSH session, with the remote address and the terminal
- an interactive shell, with its tmux or screen session
- `unknown`, when the process that started it has exited and nothing else explains it

How it decides:

- **Cron and process managers** get the credit for what they start. The description says what runs the manager itself, such as `which systemd runs as cron.service`.
- **Shells** count only when somebody used them, not when a service runs its own commands through one.
- **Interpreters, build tools, editors and terminals** are named with what they are: `python3 (script)`, `java (runtime)`, `make (tool)`, `code (editor)`. Their JSON `Type` stays `shell`.
- **systemd timers** are listed with each setting as systemd writes it (`OnBootSec=15min; OnUnitActiveSec=1d`), and when they last and next start the service.
- **launchd jobs** have launchd's own kind: Launch Agent, Launch Daemon, Launch Angel, XPC service, App extension, Submitted job or App. **For** names the process that launchd runs the job for, such as the app an XPC service belongs to (JSON `Source.Details.for`).
- **When the original parent has exited** and nothing about the process itself (its container, service unit, session or launchd job) explains it, the source is `unknown` rather than a guess. Where init is the source it stays `init`, noting that init only adopted the process. The workers of a killed server get no credit to init: they are `unknown`, or what one of the ways below finds.

### When what started it has exited

witr marks the gap with `? (original parent exited)`, and looks for what the system still knows:

- **Session leader** (Linux, macOS, FreeBSD): a process gets into a session only by being forked in it, so when the session's leader still runs, it did start the process, through others that have exited. The chain goes on from the leader, such as the shell of the terminal or SSH login, past the gap. The source is found as usual. There's no warning, except for the workers of a killed server.
- **launchd's coalitions** (macOS): macOS counts every process a job started as the job's, also after what started it has exited, so the job is the source, for as long as launchd has it: an app's is gone once the app quits. The description says so.
- **Clues** (every system): a process keeps the environment it inherited, which can say where it was started. These are what the environment says, and any program can set its own, so they never decide the source, the warnings or the exit code.

| Clue | From |
|------|------|
| npm, pnpm, yarn or bun script, or npx | `npm_lifecycle_event`, with `npm_package_name` |
| AI coding agent | The variable each one sets for its commands, such as `CLAUDECODE`, `CODEX_THREAD_ID`, `GEMINI_CLI` or `CURSOR_AGENT`, or else `AI_AGENT` |
| CI job | GitHub Actions, GitLab CI, Jenkins, Buildkite, CircleCI and Azure Pipelines, with the job and repository they name |
| supervisord program, pm2 app, launchd job | `SUPERVISOR_PROCESS_NAME`, `pm_id`, `XPC_SERVICE_NAME` |
| sudo or doas, with the user | `SUDO_USER`, `DOAS_USER`. Only the name of sudo's command is shown, where it's clear, and never its arguments |
| tmux or screen session | `TMUX`, `STY` |
| Terminal, SSH login, desktop app, Jupyter | `TERM_PROGRAM` and terminals' own variables, `SSH_CONNECTION`, `__CFBundleIdentifier` or `GIO_LAUNCHED_DESKTOP_FILE`, `JPY_SESSION_NAME` |

The **Clues** line is there when the chain has a gap, or the source is `unknown` or `init`, except in containers. It says whose environment it read: the process's own, or that of the one above it whose starter exited. Where the chain goes on from a session leader and has no other gap, what the leader's environment says too is left out. When witr can't read any (see [What witr can see](#what-witr-can-see)), there's no line.

### SSH logins

For a process that comes from an SSH login, the **Login** line says who logged in, the address and port they came from, and how sshd let them in where witr can read that:

```
Login       : deploy from 203.0.113.24 port 51514, with key ED25519 SHA256:JTCS… (ann@laptop)
```

It's there while the login is open. A process that stays behind after it, or one in tmux, no longer comes from sshd. Nor does what somebody had systemd or Docker start.

- **The address** is the one the connection comes from. Behind a jump host or a NAT, that's theirs. sshd's own process for the login holds the connection, but without root Linux hides that. witr then takes the one that sshd's log names, or `SSH_CONNECTION` in the environment of your own processes. When only the environment names it and the system shows no such connection, the line adds `(only its environment says so)`, since any program can set its own variables. On macOS without `sudo`, such a made-up address is shown, with that mark, even though the user's own sshd process shows a connection: that one may be a port forward's. With forwards in use, a login there may have no Login line, since macOS hides zsh's environment.
- **How they got in** is what sshd logged for that very connection: a password, a key with its type and fingerprint, or a certificate with its ID and authority.
- **The name in parentheses** is the comment beside that key in the user's `~/.ssh/authorized_keys`. It's whatever was written there, so it's a hint and proves nothing. A key from anywhere else (an `AuthorizedKeysCommand`, another file) has none.
- **Which sshd counts:** only one that root runs (SYSTEM on Windows). Anyone can start a program called `sshd`, so what it shows proves nothing, and a process below it has no Login line.

| System | Where sshd's log is read | Needs |
|--------|--------------------------|-------|
| Linux | The systemd journal, or else `/var/log/auth.log`, `secure` or `messages` | root, or a group that may read it, such as `adm` |
| FreeBSD | `/var/log/auth.log` | root |
| macOS | The unified log | root or an administrator, and `--verbose` for a single process, since it takes about half a second |
| Windows | Not read | |

A log file, unlike the journal, takes lines from any user. So witr leaves out how somebody got in when two lines disagree, or when the file starts after the login (it was rotated). Where sshd is set to log less, it can't tell a made-up line from sshd's own.

JSON `Login` has it in fields. Its `Evidence` says what ties the login to the connection: `socket` (sshd's process holds it), `connection` (the environment names it, and the system has it), `log` (sshd's log names it) or `environment` (nothing but the environment).

### Restart settings

witr shows the setting a service manager stores, never whether a killed process will come back: exit codes, start limits and failure counts decide that.

| System | Where | JSON (`Source.Details`) |
|--------|-------|------|
| systemd | The unit's `Restart=`, on the `Restarts` line | `Restart` |
| launchd | **KeepAlive**, as launchd reports it for the loaded job: `true`, or its conditions, such as `after a crash`, `after an unsuccessful exit` or `while <path> exists`, plus `launch only once` | `keepalive` |
| Windows services | **Recovery**: the stored actions, one for each failure in turn, such as `restart, restart, none`. `own restart` is a service that restarts itself. Left out when none are stored, or when the process runs other services too | `recovery` |

For a process that the job's or service's own process started, launchd's and Windows' lines name that process, since the setting is for it.

### Logs

The **Logs** line says where to read the process's logs. When its stdout or stderr writes to a file, witr names that file and the stream, as in `/var/log/app.log (stdout, stderr)`. A file on stdout alone may be data rather than a log.

A file that was deleted (rotated), or that only the process can see (a service's private `/tmp`), is named by `/proc/<pid>/fd/<n>` on Linux, where it can still be read. macOS and FreeBSD have no such path: they show its old path, marked `deleted`, or just `a deleted file`. On FreeBSD, a program run by `daemon -o` gets the file `daemon` writes.

When witr can't read where another user's systemd service writes, it says `the file set by StandardOutput=`, which is all systemd tells it.

Otherwise the line comes from the source:

| Source | Logs |
|--------|------|
| systemd | `journalctl`, with `--namespace` for a unit that logs to its own journal namespace |
| Containers | The runtime's `logs` command; none for the `none` and `passthrough` log drivers |
| launchd | The job's output files (`its job's` for a process the job started), or the process's messages in the unified log |
| Windows services | Event Viewer, where Windows records crashes and setting changes only |
| cron | cron's own log |
| pm2, supervisord | `pm2 logs <app>`, `supervisorctl tail <program>` (`… stderr` when it's kept apart) |
| rc.d | None: these services log through syslog, or to files their configuration picks |

### Sockets

- Listeners come first, each with the number of connections it accepted. A connection shows `local → remote`.
- Sockets are listed as the system lists them: an IPv6 listener on `::` is one entry, whether or not it also takes IPv4.
- `own network` marks a listener in a network of its own (a container's, a `PrivateNetwork=yes` service's, a VNET jail's; JSON `OwnNetwork`). Its port isn't this machine's.
- `--port` with `--verbose` adds the socket's state and what it means.

### Git

The repository and branch of the working folder, or with a detached HEAD the commit, as in `(detached at 1a2b3c4)` (JSON `GitCommit`). There's none for a folder that was deleted, which may have been a repository of its own. On Linux, there's none either for a folder on a FUSE file system that another user mounted, nor where `.git` leads to one: their program could keep witr waiting forever. Nor is there one for a folder on a network disk that is gone, which witr gives 2 seconds to answer.

---

## When it isn't running

When nothing running matches a name, `--pid`, `--container`, or a `--port`, witr looks for what the system has on record of it. The exit code stays `2`. `--tree`, `--env` and `--warnings` are about a process, so they only say that there is none.

- **Not Running** names it, with its state: `failed`, `crashed`, `killed`, `stopped`, `exited`, `not started`, `disabled`, `restarting` (its manager waits before it starts it again), or `ended` (it's gone, and nothing on record says how).
- **Why It Isn't Running** is a chain, as Why It Exists is: from what came first to the end, and what keeps it down since. Every link is something a record says, or that witr can see now.
- **Last Output** has the last lines the run wrote, where the system keeps them, with an earlier line that says what went wrong when the last ones don't. The report shows 3 lines, `--verbose` up to 20. On macOS a job's runs share one output file: when it's older than the last run, the heading says that some lines may be from earlier ones (JSON `OutputMixed`), and only the last line counts for the chain. It says so on FreeBSD too when the lines were found by the program's name, since its PID isn't on record.
- **Also Not Running** names other matches, five at most unless `--verbose` is given. Of several that have the name equally well, one that ended badly since the system started comes first, then a job that launchd has loaded and starts when it's needed, then those that were unloaded or ended before. For a name, `witr down <name>` explains them all.

When a service ran well, was stopped, and its next start failed before its program ran, the answer is about that start and not about the run before: a command of `ExecStartPre=` that failed, a dependency, a file that is missing, a container's port that was taken. Docker and Podman don't record when such a start was, so a note says that, and when the last run ended. Podman keeps other errors in the same place, such as one of stopping the container: when the exit code isn't one of a failed start, the answer is about the last run, and the error is a note.

When the last output, or the container runtime, says that a port was taken, witr looks at who holds it now. The holder comes first in the chain if it was there before the end. If it started later, a note says so instead. When the output doesn't say which port, the command's arguments may name one that's held, and the chain says that it comes from there.

When something else has the name, that is explained, since it runs: `witr shop` finds `python3 /srv/shop/worker.py`. If a service goes by that name too, and it failed, crashed, was killed, keeps restarting, or is gone with no record of why, the report names it below the process, with the command that explains it:

```
Process     : python3 (pid 4120)
Matched     : by /srv/shop/worker.py on its command line
Not Running : shop.service [failed] node (pid 4011) exited with code 1, 5 min ago
              │ Error: Cannot find module 'express'
              see witr down shop
```

That is a service called exactly that, or when none is, up to three that have the name as a whole word: `witr certbot`, while certbot runs, names a `certbot-renew.service` that failed. `--exact` takes only the first kind. Services that systemd starts for one connection (`sshd@3-10.0.0.5:22-…`) and macOS's own jobs are left out of the second.

The list to pick from has it too, and `--json` as `NotRunning`. The exit code goes by the process alone. A container is looked for as well, by its name or its Compose service's, but only when the name is just an argument of the process found, as asking the runtimes takes longer. They have a second for it: when one doesn't answer in time, a line after the report says so (with `--json`, in `Notes`). `--short`, `--tree`, `--warnings`, `--env` and `witr all` don't have it, and neither does what was stopped on request.

### `witr down`

Everything that ended since the system started (or `--since`) without anyone on record asking for it, and isn't running now: the states `failed`, `crashed`, `killed`, `restarting` and `ended`. What has no time of its end on record is left out with a `--since` later than the system's start, unless launchd's log has a different end of that job since then. A program that crashed many times is listed once, with its last crash. Where nothing on record says what a `node`, `python` or the like was running (macOS, FreeBSD and Windows never do), two crashes may have been of different programs: the last three are listed, and a note names those before them.

`--short` prints one line for each on stdout. What witr couldn't read, or that nothing is down, goes to stderr, so a script gets no line when there is nothing to list. `witr all --short` does the same when no process matches.

#### With a name

`witr down certbot` looks only at what isn't running, whether or not something else of that name runs, and explains every match in full: services, containers and programs that crashed.

- **What is in it:** everything of that name, also what was stopped on purpose, finished, is disabled or was never started, each with its state. A name fits as in `witr certbot`, so `certbot-renew` is found too; `--exact` takes only the whole name.
- **The order:** what ended badly comes first, then what fits the name best. The first ten are explained in full and the rest named, unless `--verbose` is given.
- **How far back:** whenever it ended, as far as the system has it on record. `--since` leaves out what ended before, and what has no time of its end, unless it goes back to the system's start.
- **What runs under that name** is one line below, `Running`, with the command that explains it.
- **On macOS**, a job can belong to another user, such as Spotlight's own, and the system and a user can each have one with the same label: a note then says whose it is.
- **Several names** are one report: `witr down certbot nginx`. A name that nothing goes by, running or not, is listed under `Not found`.
- **Exit codes:** `1` when any of it ended badly, `0` when none did (stopped, finished, never started, or all of it runs), and `2` when nothing goes by one of the names.
- **JSON** has `Names`, `Running` and `Errors` as well, and `Since` only with `--since`.

#### What counts as down

A program that crashed counts as running again when another of its name has started since, on Linux and FreeBSD as the same user, or on Linux as the main process of the same service. For `node`, `python`, `java` and the like, and shells, the name says little: there the command line has to be the same. Only systemd-coredump and Apport (Linux) record it. Without it, the crash is listed with a note that another program of the name has started since. Linux's kernel logs only the first 15 characters of a name, and for a program with threads, the name of the thread that crashed: witr takes the program's own name where the line has it, and lists a crash once when the kernel and a service or a crash handler both tell of it.

A container that couldn't be started counts from the end of its last run, or from when it was made if that was later, unless it has a restart policy, by which the runtime starts it by itself: then the failed start may be from any time, and it's always listed.

What the kernel killed or what crashed in a container is named with it: `container web (docker) went over its memory limit`, or the container's short ID when no runtime lists it any more. It's over when the container was started again or runs that program again; another container's program of the same name counts only when the container itself is gone, as it may have taken its place, and one outside containers never does. In a container that was stopped on request, nothing is listed as down.

On macOS, Apple's own jobs count only when they crashed or ran out of memory: they exit with errors, and end one another, as a matter of course. A job that launchd starts a process of for each connection, such as Remote Login, isn't down because one connection ended with an error. Nor is a job that crashed, ran again since and ended well.

macOS's launchd remembers how a loaded job's last run ended, but not who asked for it: only its log says that, where any user can add lines. So a job that was killed, crashed or failed isn't listed when the log has a request to stop it, but a note names it: "Not listed: com.example.db (ended by SIGKILL). …". Jobs you stopped yourself are in it too when they ended that way, until they run again. So is a killed job whose end the log no longer has, with "not in the log", whatever `--since` says. The exit code goes by the list alone. `witr <name>` shows what the log says of the job. FreeBSD has such a note for a service that crashed and that `auth.log` says somebody stopped after that.

It exits `1` when anything is down, `0` when nothing is, and `4` on bad input. When there is something it couldn't read (a log only root may read, a container runtime that refused or didn't answer, or on Linux a journal so long that its search was stopped after 10 seconds: the note says from before when messages may be missing), a note says so, and an empty list says "as far as witr could read".

### Where it comes from

witr runs nothing in the background and records nothing: this is what each system already keeps, for as long as it keeps it.

| System | Read | It tells |
|--------|------|----------|
| macOS | launchd's log and state | How each job and app ended, who sent the signal, and who unloaded or disabled it, with the programs that led to that |
| | Crash and memory reports in `DiagnosticReports` | What a crash was about, or that memory ran out |
| | Homebrew's folders | Services that are installed but not started, by their formula's name: `witr mysql@8.4`. The label works too, the one since Homebrew 7 (`sh.brew.mysql@8.4`) and the older one (`homebrew.mxcl.mysql@8.4`), whichever the service has. When jobs with both are loaded, the one you name is meant. What comes before the formula's name isn't a name: `witr down brew` doesn't list them all |
| Linux | systemd | Exit codes, conditions that weren't met, commands before and after the start that failed, failed dependencies, masked units, start limits |
| | The journal | The runs before this one and their last output, who ran `systemctl` through `sudo` or polkit |
| | The kernel's messages | Crashes, and out-of-memory kills with the limit that was reached and the container it happened in |
| | systemd-coredump, Apport | Crashes, with the report |
| FreeBSD | `/var/log/messages`, `/var/log/daemon.log` | Crashes and out-of-memory kills (the first), and what a service logged |
| | rc.d, `rc.conf`, `rc.conf.d` and pidfiles | Services that aren't enabled, that are set to start at boot but don't run, or that are gone though their pidfile is there |
| | `/var/log/auth.log` | Who stopped or started a service through `sudo` or `doas` |
| Windows | The Service Control Manager and its events | Why a service didn't start or ended, who disabled it |
| | Application events | Crashes and hangs, with the module |
| Containers | The runtime's `inspect`, `logs` and `events` | Exit code, error, last output, and whether somebody asked it to stop or kill the container |

What it can't tell:

- **Who sent a signal.** Only launchd logs it. On Linux and FreeBSD, `kill` leaves no trace unless it was run through `sudo`, and the note says so.
- **Plain programs that just exited.** No system keeps that: only crashes, out-of-memory kills, and services, jobs and containers are on record.
- **Whether a Windows service has run since it ended.** Most systems log only a service's bad ends, not its starts. When nothing says, a note does.
- **What root did, and when a service was started, on FreeBSD.** rc.d logs neither. So a service's crash comes with a note that it may have run again since, and one that is set to start at boot but isn't running with a note that it may have been stopped on purpose: only a stop through `sudo` or `doas` is on record.
- **Whether some services still run, on FreeBSD without root.** daemon(8) writes pidfiles that only root may read. When such a service starts a script, which can have become another program, witr says that it can't tell rather than that the service isn't running. The same goes for services whose processes are hidden (`security.bsd.see_other_uids=0`), and in a jail that has the host's pidfiles.
- **Which program a `node` was, on FreeBSD.** The kernel logs the name alone. When a service runs through `node`, `python` or the like, a crash of that name and user is a note, not the reason. For a service that isn't enabled, the note adds "if somebody started it by hand".
- **The command of a request.** Of what somebody ran with `sudo`, only the part that acts on the service is shown, never the other arguments.
- **What was logged long ago.** Logs are rotated, systemd forgets stopped units, and Docker's events are gone when it restarts. macOS's launchd log goes back a few days or less.

Text that any program can write is never taken for the system's: journal entries count by the fields the journal itself fills in, and only the kernel's own lines tell of kills. On FreeBSD, where any user can send syslog a line that looks like the kernel's, the kernel's message buffer has to have it too, as far back as that goes; where witr may not read that buffer, a note says so. `sudo`'s and `doas`'s lines can't be checked that way, so the chain names their source: "auth.log says alice ran …". A `sudo` command that was refused never counts. On FreeBSD such a line doesn't hide a crash either: when the service's pidfile still names the process that crashed, the crash is the answer and the line a note.

macOS's launchd log is the exception: launchd writes a job's label into it as the job has it, line breaks included, so any user can add lines that read like launchd's own. For a loaded job, what launchd itself remembers of the last run comes first: where the log's last end is another one, witr takes the time, the PID and the sender from the latest that agrees. A note says so when only the log tells who ended, unloaded or disabled a job, launchd included, how a job ended that launchd has as never exited, with no crash report either, or how the last process of a job ended that has one for each connection. A kill that launchd remembers stays one in `witr down`, whoever the log says sent it, unless the log also has a request to stop the job, or a reason macOS had to end it.

---

## Warnings and notes

**Warnings** are signs that something is wrong. Any of them makes witr exit `1`, or `6` when what started the process can't be traced:

- The process is a zombie (defunct) or stopped (T state).
- Its service or container has restarted more than 5 times.
- No known supervisor or service manager was detected.
- Its original parent has exited, so what started it can't be traced.
- Its original parent has exited, leaving it and others that share its socket: the workers of a killed server whose service or container is still known (not on Windows).
- It runs an executable from a temporary folder: `/tmp`, `/var/tmp`, `/dev/shm` or macOS's `/var/folders/…/T`. This isn't checked in containers. An AppImage's own mount doesn't count, nor does an app that macOS runs from its App Translocation mount.
- It runs from a deleted binary.
- It sets `LD_PRELOAD` (Linux, FreeBSD) or `DYLD_*` (macOS), which can inject a library.

**Notes** are facts that are normal for many processes. They never change the exit code, and `witr all` doesn't count or mark them:

- Running as root, or on Linux with elevated capabilities as another user (`CAP_SYS_ADMIN`, `CAP_SYS_PTRACE`, …).
- Listening on all interfaces (`0.0.0.0` or `::`) of this machine, whether or not any of them is public.
- Working folder in `/tmp` or `/var/tmp`, or `/` when no service manager started the process (sshd's own processes and containers aside).
- Over 2 hours of CPU time since it started, or over 1 GB of memory in use.
- Running for over 90 days.
- No healthcheck configured for its container.
- Suspended, on Windows, which does this to background apps itself.
- Sockets may be missing, on FreeBSD when `sockstat` failed or gave no answer within 10 seconds. The report then may not show all that the process listens on.
- A crash before this run of a Windows service may be missing, when the event log gave no answer within a second.

---

## JSON shapes

The README's [JSON Output](../README.md#json) says what is stable. These are the shapes, and [Schemas](#schemas) describe each one field by field:

| Command | Output |
|---------|--------|
| `witr <target> --json` | The full report: `Target`, `Process`, `Ancestry`, `Source`, `Warnings`, `Notes` (left out when there are none) and the rest. Environment variables are left out: use `--env --json` |
| `--short --json` | `{Target, Ancestry}`, with `Ancestry` a list of `{PID, Command}` from the top of the chain to the process, with `PPID` and `ParentExited` where the process that started it has exited, and `SessionLeader` where the entry above is its session's leader. Before 0.6.0 it was that list alone |
| `--tree --json` | `{Target, Ancestry, Children}`, both lists of the same entries |
| `--warnings --json` | `{Target, PID, Process, Command, Warnings, Notes}` |
| `--env --json` | `{Target, PID, Process, Command, Env}` |
| A container whose processes aren't visible | `{Target, Runtime, ContainerID, ContainerName, Image, …, Warnings, Notes, Note}`. Here `Target` is a text label (`container <name>` or `port <n>`), not `{Type, Value}`, and `Note` says why only the container is shown |
| Several processes of one program | Any of the above, plus `AlsoMatched`: the others, as `{PID, Command, Cmdline}`. For a port they carry `SharesSocket: true`: workers holding the same socket, left by a server that exited |
| A process found by name | Any of the above, plus `MatchedBy` (see [Names](#names)), `MatchedArgument` when it was an argument, and `NearMatches`: the programs that match less closely, as `{PID, Command, Cmdline, MatchedBy}`. The full report of an argument's match can have `Suggestions` too, as a failed lookup has. With `--exact` there are none of these. The full report has `NotRunning` when a service [that goes by that name](#when-it-isnt-running) failed, though the process runs |
| A failed lookup | `{Target, Error}`, plus `Matches` when the target was ambiguous: every program that matches equally well, as `{PID, Command, Cmdline}` for processes, with `Under` naming the PID of the match it belongs to. For a name also `NearMatches`: those that match less closely, or when nothing has the name, those that only mention it (`MatchedBy: "command-line"`, or `name-part`). When the system has on record how what you asked for ended, or beside `Matches`, how a service or container of exactly that name failed, `NotRunning`: a list, the best match first, and `Notes` on what witr couldn't read. `Suggestions` lists what else may have been meant ([When nothing matches](#when-nothing-matches)), as `{Args, Reason}`: the arguments to run witr with, and what speaks for it |
| Several targets | A list of the above, one entry per target, in the order given |
| `witr all --json` | `{CapturedAt, Hostname, Version, BootedAt, Total, Filters, Processes, Errors, Notes}` |
| `witr all --summary --json` | The same, with `Sources` in place of `Processes`: one `{Type, Name, Count, PIDs, WarningPIDs, Commands}` per source, with `Ports` under `--listening`: a list of `{Port, Protocol, Addresses, OwnNetwork}` |
| `witr all --summary --tree --json` | The same, with `Tree` in place of `Processes`: nested `{PID, Command, Source, Warnings, Ports, Children}`, with `Ports` as in `Sources`, `PPID` and `ParentExited` where the parent exited (and `SessionLeader`, as above), and `Context` on ancestors shown only to connect the processes that matched. On macOS, where launchd holds the ports of several jobs, its `Source.Name` has all their names: `com.openssh.sshd, com.apple.ftp-proxy` |
| `witr down --json` | `{CapturedAt, Hostname, Version, BootedAt, Since, Down, Notes}`, with `Down` a list of the same entries as `NotRunning`, the last to end first. [With names](#with-a-name), what ended badly comes first, and there are `Names`, those asked for; `Running`, what runs under them, as `{PID, Command, Cmdline, MatchedBy}`; and `Errors`, the names that nothing goes by, as `{Target, Error, Suggestions}`. When witr can't use the command line, such as a bad `--since`, `Error` says why, with `Suggestions` as in a failed lookup, and `Down` is empty |
| `witr mcp`, any tool | `{Outcome, Advice, Error, Ports, Report}`, where `Report` is one of these shapes. See [MCP server](#mcp-server) |

An entry of `NotRunning` or `Down`, and the report's `LastExit`, is `{Type, Manager, Name, Description, File, State, Under, Chain, PID, Command, Cmdline, User, StartedAt, EndedAt, ExitCode, Signal, OutOfMemory, LastOutput, OutputMixed, Restarts, RestartPolicy, Starts, Disabled, Logs, Report, Notes}`, without what isn't known. `Type` is a `Source`'s, and `unknown` for a program that was no service. `Chain` is a list of `{Program, PID, What}`, from what came first; the wording of `What` isn't part of the contract, `State`, `ExitCode`, `Signal` and `OutOfMemory` are.

In `witr all`'s document:

- `Processes` has one entry per process, in the shape of the mode used: in PID order, or with names the closest matches first. The full report's `Target` is the PID, or on macOS the `--port` that launchd holds for a job; the other modes leave `Target` out.
- `Total` counts every process before filtering.
- `HiddenPorts`, with `--listening` as the only filter, lists the listening ports whose process witr can't see: `{Port, Protocol, Addresses, OwnNetwork, User}`. `User` is who owns the port, when known. It is left out when there are none, and `Notes` counts them too.
- `Errors` lists processes that couldn't be read (`{PID, Command, Error}`), targets that found nothing (`{Target, Error}`), or why the run couldn't start. The last two have `Suggestions` when something else may have been meant.
- The document's own `Notes` says what the results may miss for lack of access. Each process's `Notes` are about that process.

About single fields:

- `ParentExited` says that the process that started this one has exited. With `SessionLeader`, the entry above it in `Ancestry` is the leader of its session, whose PID it holds, and did start it through others that have exited; without it, the entry above only adopted it.
- `Clues` is a list of `{Type, Name, Variable, PID}`, left out when there are none: `Name` as on the Clues line, the environment variable that says so, and the process whose environment has it. `Type` is `script`, `agent`, `ci`, `manager`, `job`, `sudo`, `multiplexer`, `terminal`, `ssh` or `app`.
- `Login` is `{PID, User, Address, Port, LocalAddress, LocalPort, ConnectedAt, Evidence}`, for a process that comes from an [SSH login](#ssh-logins). `PID` is sshd's process for the connection. `Method` (sshd's word: `publickey`, `password`, …), `KeyType`, `Fingerprint`, `KeyComment`, `CertificateID` and `Authority` are there where witr could read them.
- `Memory` and `IO` come only with `--verbose`, and only on the process itself; `MemoryRSS` is always there. A number that's left out is one witr couldn't read or the system doesn't give, and 0 is a real 0. One exception: the processes in `Children` have only `PID`, `PPID` and `Command` (on Windows also `StartedAt`).
- `Forked` is `forked` when the process's parent isn't PID 1, `not-forked` when it is (or the process is itself the init system), and always `unknown` on Windows. It doesn't say whether the process put itself in the background: a service systemd started reads `not-forked`.

### Schemas

All of witr's JSON starts with `$schema`, the address of the schema of its shape, such as `https://pranshuparmar.github.io/witr/schema/1/report.json`. With several targets, each entry of the list has its own, and in the answers of `witr mcp`, the `Report`. witr never opens the address itself.

- **`witr`:** [report](schema/1/report.json), [short](schema/1/short.json), [tree](schema/1/tree.json), [warnings](schema/1/warnings.json), [env](schema/1/env.json), [container](schema/1/container.json) (one whose processes aren't visible), [failure](schema/1/failure.json) (a failed lookup)
- **`witr all`:** [all](schema/1/all.json), [all-short](schema/1/all-short.json), [all-tree](schema/1/all-tree.json), [all-warnings](schema/1/all-warnings.json), [all-env](schema/1/all-env.json), [all-summary](schema/1/all-summary.json), [all-summary-tree](schema/1/all-summary-tree.json)
- **`witr down`:** [down](schema/1/down.json)

A schema has the fields that witr prints on any system, what each one means, and which ones are always there. The files are JSON Schema 2020-12, and each stands on its own, for an editor, a validator, or a generator of types for your language.

- The number in the address changes only with a change that breaks what reads the output. Until then, releases add fields to the same files. A field that a later release added is never listed as required, so the output of every release that names a schema follows it.
- The files describe the newest version, which may have fields that no release has yet. For the fields of one release, take them from its tag, such as `https://raw.githubusercontent.com/pranshuparmar/witr/<tag>/docs/schema/1/report.json`.
- The words that a `Type` or `State` field can have are given as `examples`, and those of other fields, such as `Health`, in the description. A release may add one.

---

## MCP server

`witr mcp` answers an AI app over the [Model Context Protocol](https://modelcontextprotocol.io), on its input and output. The README shows [how to add it](../README.md#mcp-server). It speaks every version of the protocol from 2024-11-05 to 2026-07-28, and offers three tools. Their names, arguments and outcomes are a contract, as the JSON is.

**`explain`** takes exactly one of `port`, `pid`, `name`, `file` or `container`, and answers as `witr <target> --json` does. `exact` and `verbose` are those flags. For something that isn't running, that includes `NotRunning` with [why](#when-it-isnt-running).

**`list`** answers as `witr all --json` does. Its filters are `witr all`'s: `name`, `user`, `source`, `since`, `listening`, `warnings`, `parent`, `port`, `pid`, `file`, `container` and `exact`. Those that can be repeated take a list. `view` picks what comes back:

| `view` | Same as | |
|--------|---------|---|
| `summary` (the default) | `--summary` | What started the processes, with counts and PIDs |
| `tree` | `--summary --tree` | All of them as one tree |
| `short` | `--short` | Each one's chain of parents |
| `full` | no mode | Each one's full report, or with `warnings`, only its warnings and notes |

**`down`** answers as `witr down --json` does. `name` takes one name or a list, as `witr down <name>` does, and `exact` and `since` are those flags.

Every answer is `{Outcome, Advice, Error, Ports, Report}`, without the ones that have nothing to say. `Outcome` stands for the command line's exit code, `Advice` says what to do next or how to read the answer, and `Error` replaces a `Report` that couldn't be made:

| `Outcome` | Meaning |
|-----------|---------|
| `found` | Found, no warnings (exit 0) |
| `found_with_warnings` | Found, with warnings (exit 1) |
| `found_cause_unknown` | Found, but what started it can't be traced (exit 6) |
| `listed` | `list` ran, also when no process passed its filters, or `down` did, whether or not anything is down. A `name`, `pid`, `port`, `file` or `container` that finds nothing is `not_found`, and so is a `name` of `down` that nothing goes by, running or not |
| `not_found` | Nothing running matches; `NotRunning` in the report says why it isn't running, when the system has that on record, and `Error` or `Notes` when something may be hidden (exit 2) |
| `no_access` | It exists, or may, but this user can't see it (exit 3). `Advice` has the command to run with more rights, since the server can't ask for a password |
| `ambiguous` | Several separate programs match: `Matches` in the report lists them (exit 4) |
| `invalid_input` | A wrong or missing argument (exit 4) |
| `too_large` | A `list` answer over 48 KB in the views `tree`, `short` or `full` (about 20 full reports): add filters, or use `summary`, which always answers |
| `failed` | witr failed, or a container runtime, a network disk, or macOS's lsof, didn't answer in time (exit 5) |

- `invalid_input`, `too_large` and `failed` are marked as errors, so that the app's model tries again. The others are answers.
- `Report` is what the command line prints, `$schema` included, which is the address of a [description of every field](#schemas). It is shortened: command lines end after 1,000 characters, as in the text report, `Capabilities` needs `verbose`, and `list` with `listening` leaves out the report's own `Ports` and `HiddenPorts`, which the answer's `Ports` has. In a report that would still pass 48 KB, such as a busy server's with a socket for every connection, lists end after 50 entries (or 20, or 8), listening sockets first, and `Advice` says so.
- A `summary` over 48 KB, as on a Mac, which runs hundreds of system jobs, is shortened, and `Advice` says so: a source without `Count` is one process and comes without `Commands`, one without `WarningPIDs` has no warnings, and lists end after 50 entries. All sources of an ordinary Mac fit then, and `Advice` says that none is left out. When they don't, whole sources go, those that say least first: one process, no warnings, no open port, Apple's own. `Advice` counts them by type.
- `Ports` comes with `list`'s `listening`: one `{Port, Protocol, Addresses, OwnNetwork, Command, Source, PIDs, User}` per program and port, in port order. `OwnNetwork` marks a port open only inside a network of its own, such as a container's. A process this user can't see has no `PIDs`, `Command` or `Source`, and `User` says who owns the socket. Those are left out when another filter is given, since nobody can say whether they match it. With hundreds of ports, `Ports` ends early, and `Advice` says how many there are.
- A name is matched [as on the command line](#names). When nothing is called exactly that, `Advice` says so and what the answer is worth: the closest name, a program with it on its command line, or for `list`, programs that only mention it, as `nodev` does `node`. When a service of that name failed, `NotRunning` has it beside the program found, and `Advice` says when it's likely the one meant.
- What a lookup that finds nothing [may have meant](#when-nothing-matches) comes with the answer, as in the JSON: `Suggestions` in the report, or for `list` in each entry of its `Errors`. `Args` are arguments of the witr command: `["--port","3000"]` stands for `port: 3000`, and `["--","web"]` for `name: "web"`.
- In `down`'s report, `LastOutput` has the 5 lines that say the most, where the command line has up to 20: `explain` has those. When the list would pass 48 KB, only what ended last is in it, and `Advice` says how many there are.
- There is no way to ask for environment variables, or to stop, pause or change a process.
- What can only mean one thing is taken: `"3000"` for `3000`, one value where a list goes, and a list of one where a value goes. An empty list counts as not given.
- Each answer reads the system again, one at a time. The server keeps nothing, and stops when the app closes its input. A call that the app cancels stops too, also while it waits for a container runtime.
- A server's name is up to you. Give each machine its own (`web1`, `db1`), so that the app can tell them apart. The server also tells the app its hostname and system, and every `list` carries `Hostname`.
- On macOS 27, an app with only an ad-hoc signature, such as Homebrew's `node`, is shown no other user's sockets, and neither is a witr it starts ([macOS](#macos)). A free port then answers `no_access`, since witr can't tell it from a hidden one. The same question in a terminal works.
- The arguments of one call can have up to 16 KB together.
- Over ssh, the far machine needs witr on the `PATH` that a command run by ssh gets, which can be shorter than your login's. A full path always works: `ssh web1 /usr/local/bin/witr mcp`.

---

## Interactive mode

### Keys

| Where | Keys |
|-------|------|
| Everywhere | `1`–`5` switch tabs (`1`–`4` on Windows, which has no Locks tab); `/` searches the current tab for rows with every word typed, in any order (`python 8000`); `?` lists the keys that work on the screen you are on; `q` or Esc goes back or quits; Ctrl+C always quits |
| Lists | ↑/↓ or `j`/`k` move; Enter opens the row; Tab, ←/→ or `h`/`l` move between the list and its side panel; `a` opens the actions (Processes), or shows all sockets (Ports) or open files (Locks) |
| Sorting (again to reverse) | Processes: `p` PID, `n` name, `u` user, `c` CPU, `m` memory, `t` start time · Ports: `p` port, `t` protocol, `n` address, `s` state · Containers: `i` ID, `n` name, `r` runtime, `g` image, `s` status · Locks: `p` PID, `n` process, `t` type, `m` mode, `f` path · Down: `t` time, `n` name, `s` state, `r` source |
| Process details | ↑/↓ scroll; Tab, ←/→ or `h`/`l` switch between the report and the environment variables; `a` opens the actions |
| Actions (after `a`) | `k` kill, `t` terminate, `h` hang up (SIGHUP), `i` interrupt (SIGINT, as Ctrl+C), `p` pause, `r` resume, `n` renice; then `y` confirms, and `n` or Esc cancels. Renice asks for a nice value (−20 to 19) instead. Windows has no hang up or interrupt |

The mouse works too: click to select, double-click to open, click a column header to sort.

### Behaviour

- With several targets, `witr -i` opens on the first of each kind. The status line names the ones waiting in other tabs, and says when a PID doesn't exist. A name opens on the process that `witr <name>` explains.
- The **Ports** tab lists what `witr all --listening` counts, not a program's outgoing UDP sockets. Ports inside a container's own network aren't listed, only the ones it publishes.
- On a port, Enter opens its owner, or the container it's published for. When a port has several owners, it moves to them first, to pick one.
- The **Locks** tab says what the scan couldn't cover, such as other users' locks without sudo. `a` adds every open file, the programs that processes run included.
- Each list is read again every 3 seconds, or less often, every 30 seconds at the least, when it takes long to read or the machine is too busy to keep up. Opening a tab reads its list at once.
- The **Down** tab is `witr down`. It reads the system's logs, so it looks again every 15 seconds only.
- In a narrow window, names come first: other columns are left out (Command, then Started, User and Avg CPU) before a name gets less than 20 columns, and a longer name loses its middle, not its end. The report has everything.
- **Colors** fit the terminal's background, which witr asks for when it starts. With fewer than 256 colors, or none, a double line marks the pane the keys go to.
- **Actions** refuse witr itself and the shell, `sudo`, tmux or terminal it runs under. On Windows, Terminate is the same as Kill, Renice sets the priority class, and witr won't end or pause a process that Windows would crash without.

---

## What witr can see

### Linux

- Without root, a port held by another user's process shows which user it belongs to, but not the process.
- The system's journal is only for root and the `adm` and `systemd-journal` groups. Without it, witr has your own user services, and what systemd itself still knows of the others: how their last run ended, but not their output or earlier runs. A note says so.
- Of services that users run themselves (`systemctl --user`), witr looks at yours for what isn't running, and under `sudo` at those of the user who ran it. As root without `sudo`, it looks at those of up to 8 users, and a note says when there are more.
- With root, a port that no process holds is reported as not found (exit `2`). On WSL that's usually a process in another distro, since all distros share one network.
- When `/proc` is mounted with `hidepid`, a name or PID witr can't find may be hidden, and it says so.
- `hidepid` also hides systemd from an ordinary user. Your own services are still named, but their chain starts at the service.

**Inside a container**, root usually runs without `CAP_SYS_PTRACE`, so Linux hides other users' processes from it as from anyone else. witr then names that capability instead of sudo (exit `3`). Start the container with `--cap-add SYS_PTRACE` to let witr see every process.

### FreeBSD

- Every user's sockets are visible without root, unless `security.bsd.see_other_uids` or `see_other_gids` is 0, or `see_jail_proc` is 0 while a jail runs. Then witr says which sockets it can't see and exits `2`, `witr all --listening` says in a note that they are missing, and a name or PID it can't find may be hidden.
- A jail with a network stack of its own (VNET) keeps its sockets out of the host's list. witr reads them as root; without root, a port it can't find says so, and so does a note of `witr all --listening`.
- Many services are started through `daemon`, whose PID files only root can read. Without root, witr goes by the file's owner and by what the rc.d script has `daemon` run, and names the same service. What `daemon`'s title says it started for the script is the service even when it has become another program (a script that ends in `exec`), unless that program is an interpreter. Where the PID file names a program that the service's script started, the script and whatever else it started are the service's too. A PID file that `daemon` wrote and doesn't hold locked is left over from an earlier run and doesn't count. Where the script shows that the program writes the file itself, as MySQL's and MariaDB's do in a folder closed to other users, the service is the process that runs the script's program and was given that file, as the file's or the folder's owner or as root. When two programs fit, or the script doesn't say which program it runs, `Source` is `init`.
- A jail hides PID 1. A service in it is still named after its rc.d script, but its chain starts at the service. What no script explains is `unknown` there, where the host says `init`.
- Podman has no rootless mode here, so witr runs it only as root.
- The Locks tab needs FreeBSD 13.2 or later. A jail isn't shown locks on file systems it can't see, and a note says so.

### macOS

- System Integrity Protection keeps some details of system processes private, even with sudo. macOS also keeps its own programs' environments (such as `/bin/zsh`) private, and `--env` says so.
- Without root, witr reads macOS's socket tables itself, so it sees every user's listeners. macOS 27 hides those tables from:
  - a copy of witr that was re-signed (ad-hoc or with a self-signed certificate)
  - a witr run under an ad-hoc-signed program, such as a Homebrew-built tmux
  - the Intel build under Rosetta (use the arm64 build)

  witr then says that other users' sockets are hidden (exit `3`).
- For a socket of another user's server, macOS names only the process that used it last, often a worker. witr explains the main process instead when the worker runs as a different user from the one that opened the socket, as nginx's and Apache's do. Under `sudo` it always can.
- witr asks `lsof` which process holds a file, and `lsof` looks at every mounted disk first. A network disk that is gone holds it up for about 5 seconds. After 15 witr goes on without it: `--file` says that it can't tell who holds the file (exit `5`), and the Locks tab notes what may be missing. Ports and sockets come from the kernel and don't wait for a disk.
- Without Full Disk Access, files in privacy-protected folders (Desktop, Documents, Downloads, iCloud), on other volumes or on network file systems aren't checked for locks. A note counts them.

### Windows

Details of other users' processes and of system services, sshd's included, need a terminal run as Administrator. Protected processes stay closed even then.

For a file on a network folder that Windows can't reach, `--file` says that it can't tell which process holds it (exit `5`).

### Container runtimes

- When a runtime refuses you (Docker without membership of the `docker` group, for example), a `--container` that finds nothing says it can't tell whether the container exists (exit `3`), a `--port` that finds nothing says a container may publish it, and the Containers tab says whose containers are missing.
- Rootless Podman and nerdctl containers belong to the user who runs them. Under `sudo`, witr asks that user's runtime as well as root's. As root without `sudo`, it asks the runtime of every user with rootless containers running.

### Running as root

As root, witr runs helper programs such as `docker`, `crictl` or `tmux` as root only from folders that only root can change, passing over copies in Homebrew's folder or your home. Without such a copy, it runs them as the user who ran `sudo` (and without `sudo`, not at all). On a Mac, that means Docker Desktop's `docker` runs as you under `sudo`, which is where your containers are. On Windows, a witr run as Administrator finds these programs through `PATH`, as any elevated command does.

---

## fzf and skim

witr works as the preview of a fuzzy finder: move through the processes and read why each one runs. In [fzf](https://github.com/junegunn/fzf), or in [skim](https://github.com/skim-rs/skim) with `sk` instead of `fzf`:

```bash
ps -axo user,pid,args | fzf --header-lines 1 --preview 'witr --pid {2} --force-color' --preview-window down:60%:wrap
```

With `witr all --short` as the list, the search covers what started each process too, so `cron python` finds the Python scripts cron started:

```bash
witr all --short | fzf --delimiter '[ )]' --preview 'witr --pid {-1} --force-color' --preview-window down:60%:wrap
```

skim counts the fields of these lines differently: use `{-2}` instead of `{-1}` there. `witr all`'s filters narrow the list first (`witr all --listening --short`).
