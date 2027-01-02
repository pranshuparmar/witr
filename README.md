<div align="center">

<!-- i18n-languages:start -->
**English** · [简体中文](i18n/README.zh-CN.md) · [Русский](i18n/README.ru.md) · [Français](i18n/README.fr.md) · [繁體中文](i18n/README.zh-TW.md) · [Español](i18n/README.es.md) · [日本語](i18n/README.ja.md) · [Português (Brasil)](i18n/README.pt-BR.md) · [한국어](i18n/README.ko.md) · [Deutsch](i18n/README.de.md) · [Українська](i18n/README.uk.md) · [Bahasa Indonesia](i18n/README.id.md) · [ไทย](i18n/README.th.md) · [עברית](i18n/README.he.md) · [Türkçe](i18n/README.tr.md) · [Italiano](i18n/README.it.md) · [العربية](i18n/README.ar.md)
<!-- i18n-languages:end -->

<h1><img src="docs/images/witr.svg" alt="witr" height="76"></h1>

### Why is this running? And why isn't that?

Ask about a port, a process, a container or a file.<br>
witr tells you what started it, what manages it and where its logs are.<br>
[`witr all`](#the-whole-machine-at-once) does the same for everything that runs, in one go.<br>
And when something *isn't* running, [`witr down`](#when-it-isnt-running) says how it ended and what is in its way.

[![Latest release](https://img.shields.io/github/v/release/pranshuparmar/witr?label=release&style=flat-square&color=2da44e)](https://github.com/pranshuparmar/witr/releases/latest) [![setup-witr action](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square&color=2da44e)](https://github.com/marketplace/actions/setup-witr) [![Platforms](https://img.shields.io/badge/linux%20·%20macos%20·%20windows%20·%20freebsd-1b8fa6?style=flat-square)](#platforms)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr on Trendshift" width="205" height="45"></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="#1 Go repository of the month on Trendshift" width="205" height="45"></a>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="#1 Show HN of the Month on Hacker News, December 2025" width="205" height="45"></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - Why is this running? Trace process, port, container or file. | Product Hunt" width="205" height="45" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

[Install](#install) &nbsp;·&nbsp; [Questions it answers](#ask-it-a-question) &nbsp;·&nbsp; [Dashboard](#the-dashboard) &nbsp;·&nbsp; [AI agents](#for-ai-agents) &nbsp;·&nbsp; [GitHub Actions](#in-github-actions) &nbsp;·&nbsp; [Look it up](#look-it-up)

<a href="https://pranshuparmar.github.io/witr/"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/report-dark.svg">
  <img width="1000" src="docs/images/report-light.svg" alt="witr --port 5000 reports the process node (pid 14233), started 2 days ago by the chain systemd, PM2, node. Its source is pm2, which systemd runs as pm2-pranshu.service. The report also names its logs, its working folder, its Git repository and its connections.">
</picture></a>

**Try it in your browser:** [a guided tour](https://pranshuparmar.github.io/witr/) or [a real Linux machine](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>

<a id="1-purpose"></a>

## One question instead of five

Port 5000 is taken, and you want to know by what. It usually goes like this:

```bash
sudo lsof -i :5000         # node, PID 14233. Which node?
ps aux | grep 14233        # node /srv/expense-manager/index.js. Who started it?
docker ps                  # not a container
systemctl status node      # not a service of that name either
sudo kill 14233            # and a moment later it's back, with a new PID
```

`witr --port 5000` answers it in one go, as in the picture above: PM2 started it, and systemd runs PM2 as `pm2-pranshu.service`. So `pm2 stop` is what ends it, not `kill`. It's the same command on Linux, macOS, Windows and FreeBSD.

<details>
<summary>The report in the picture, as text</summary>
<br>

```console
$ witr --port 5000
Target      : node

Process     : node (pid 14233)
User        : pranshu
Command     : node /srv/expense-manager/index.js
Started     : 2 days ago (Wed 2026-12-30 10:15:02 +00:00)

Why It Exists :
  systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)

Source      : pm2 (supervisor)
Description : Started by pm2 (pid 5034), which systemd runs as pm2-pranshu.service
Logs        : pm2 logs

Working Dir : /srv/expense-manager
Git Repo    : expense-manager (main)
Sockets     : 127.0.0.1:5000 (TCP | LISTENING, 2 connections)
              127.0.0.1:51744 → 127.0.0.1:5432 (TCP | ESTABLISHED)
```
</details>

witr knows systemd, launchd, Windows services and rc.d; Docker, Podman, Kubernetes and other containers; cron; process managers such as PM2 and supervisord; SSH logins, tmux and plain shells.

- **It only reads.** Nothing is stopped or changed unless you ask for it in the [dashboard](#the-dashboard).
- **It sends nothing anywhere.** No telemetry, and no record of its own: every answer comes from what the system already knows.
- **It's one file.** A static binary with no dependencies, which works without root.
- **It doesn't make things up.** Where a link in the chain is gone, it says so.

Curious how it came to be? [Read the story](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

<a id="2-installation"></a><a id="21-quick-install"></a>

## Install

**Linux, macOS and FreeBSD**

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

FreeBSD needs `pkg install bash curl` first. Or install witr itself with `pkg install witr`.

**Windows**, in PowerShell

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

**Homebrew**, on macOS and Linux

```bash
brew install witr
```

<a id="22-package-managers"></a>

**Debian and Ubuntu**, from witr's own apt repository

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

<details>
<summary><b>More about the apt repository</b>: in a Dockerfile, supported versions, updates</summary>
<br>

In a Dockerfile, run the commands above without `sudo`, after `apt-get install -y curl ca-certificates`, and end with `apt-get install -y witr`.

The repository serves Debian 11, Ubuntu 20.04 and later, and their relatives, on every processor witr is built for. `sudo apt upgrade` keeps witr up to date.

Debian testing and Ubuntu 26.04 also have witr themselves (`sudo apt install witr`), usually in an older version.
</details>

<details>
<summary><b>Every package manager</b>: Homebrew, AUR, Nix, Winget, Scoop, Chocolatey, Conda, npm, mise and more</summary>
<br>

| | Command | Version |
|---|---------|---------|
| **Homebrew** · macOS, Linux | `brew install witr` | [![Homebrew](https://img.shields.io/homebrew/v/witr?style=flat-square&label=&color=0969da)](https://formulae.brew.sh/formula/witr) |
| **deb, rpm, apk** · any Linux | [download the file](docs/install.md#deb-rpm-and-apk-files) | [![GitHub release](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/pranshuparmar/witr/releases/latest) |
| **AUR** · Arch Linux | `yay -S witr-bin` | [![AUR](https://img.shields.io/aur/version/witr-bin?style=flat-square&label=&color=0969da)](https://aur.archlinux.org/packages/witr-bin) |
| **Nixpkgs** · NixOS, Nix | `nix profile install nixpkgs#witr` | [![Nixpkgs](https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?header=)](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) |
| **FreeBSD** | `pkg install witr` | [![FreeBSD port](https://repology.org/badge/version-for-repo/freebsd/witr.svg?header=)](https://www.freshports.org/sysutils/witr/) |
| **Winget** · Windows | `winget install -e --id PranshuParmar.witr` | [![Winget](https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square&label=&color=0969da)](https://winstall.app/apps/PranshuParmar.witr) |
| **Scoop** · Windows | `scoop install main/witr` | [![Scoop](https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square&label=&color=0969da)](https://scoop.sh/#/apps?q=witr) |
| **Chocolatey** · Windows | `choco install witr` | [![Chocolatey](https://img.shields.io/chocolatey/v/witr?style=flat-square&label=&color=0969da)](https://community.chocolatey.org/packages/witr) |
| **Conda** · macOS, Linux, Windows | `conda install -c conda-forge witr` | [![Conda](https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square&label=&color=0969da)](https://anaconda.org/conda-forge/witr) |
| **npm** · macOS, Linux, Windows | `npm install -g @pranshuparmar/witr` | [![npm](https://img.shields.io/npm/v/@pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://www.npmjs.com/package/@pranshuparmar/witr) |
| **mise** · macOS, Linux, Windows | `mise use -g witr` | [![mise](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/jdx/mise/blob/main/registry/witr.toml) |
| **Go** 1.26+ · any | `go install github.com/pranshuparmar/witr/cmd/witr@latest` | [![Go](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://pkg.go.dev/github.com/pranshuparmar/witr) |
| **MacPorts** · macOS | `sudo port install witr` | [![MacPorts](https://repology.org/badge/version-for-repo/macports/witr.svg?header=)](https://ports.macports.org/port/witr/) |
| **GNU Guix** | `guix install witr` | [![GNU Guix](https://repology.org/badge/version-for-repo/gnuguix/witr.svg?header=)](https://hpc.guix.info/package/witr) |
| **Gentoo** · [gentoo-zh overlay](https://github.com/gentoo-zh/overlay) | [three commands](docs/install.md#package-managers) | [![Gentoo](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgentoo-zh%2Foverlay%2Fmaster%2Fsys-process%2Fwitr%2FManifest&search=%5B%5Cs%5CS%5D%2ADIST%20witr-%28%5B0-9.%5D%2B%29%5C.tar%5B%5Cs%5CS%5D%2A&replace=v%241&label=&style=flat-square&color=0969da)](https://github.com/gentoo-zh/overlay/tree/master/sys-process/witr) |
| **pkgx** · macOS, Linux | `pkgm install witr` | [![pkgx](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fdist.pkgx.dev%2Fgithub.com%2Fpranshuparmar%2Fwitr%2Flinux%2Fx86-64%2Fversions.txt&search=%28%5B0-9.%5D%2B%29%5Cs*%24&replace=v%241&label=&style=flat-square&color=0969da)](https://pkgx.dev/pkgs/github.com/pranshuparmar/witr/) |
| **aqua** · macOS, Linux, Windows | `aqua g -i pranshuparmar/witr`, then `aqua i` | [![aqua](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr) |
| **AOSC OS** | `oma install witr` | [![AOSC OS](https://repology.org/badge/version-for-repo/aosc/witr.svg?header=)](https://packages.aosc.io/packages/witr) |
| **uniget** · Linux | `uniget install witr` | [![uniget](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=&prefix=v&style=flat-square&color=0969da)](https://github.com/uniget-org/tools/tree/main/tools/witr) |

Most of these are kept by volunteers, so some are a release or two behind. [Repology](https://repology.org/project/witr/versions) tracks witr's version across distributions.
</details>

<a id="24-run-without-installation"></a>

<details>
<summary><b>Run without installing</b>: with Nix, Pixi or pkgx, or as one downloaded file</summary>
<br>

```bash
nix run nixpkgs#witr -- --port 8080
pixi exec witr --port 8080
pkgx witr --port 8080
```

Without any of these, [download the program itself](docs/install.md#without-installing), a single file, and run it from where it is. Delete the file when you're done: witr leaves nothing else behind.
</details>

<a id="with-an-ai-coding-agent"></a>

**With an AI coding agent** (Claude Code, Codex, Cursor and others): paste this, and it installs witr and learns to use it.

```text
Set up witr from https://github.com/pranshuparmar/witr and read its skill.
```

<a id="23-source--manual-installation"></a><a id="25-other-operations"></a>

The steps by hand, checking a download's signature, shell completion and removing witr are in [Installing witr](docs/install.md).

<a id="6-example-outputs"></a>

## Ask it a question

| You wonder | You type |
|------------|----------|
| What is using port 8080? | `witr --port 8080` |
| Why is nginx running? | `witr nginx` |
| What is process 14233? | `witr --pid 14233` |
| Which process holds this file, log or lock? | `witr --file /var/lib/dpkg/lock` |
| What is this container, and where is its Compose file? | `witr --container api` |
| Why did my service stop? | `witr certbot` |
| One `certbot` runs, but what about the one that failed? | `witr down certbot` |
| What failed while I was away? | `witr down` |
| What is listening on this machine? | `witr all --listening --summary --tree` |
| What did people start over SSH? | `witr all --source ssh` |
| What was started in the last hour by `deploy`? | `witr all --since 1h --user deploy` |
| Which processes can't be traced? | `witr all --source unknown` |
| Can I just look around? | `witr` |

Ask several at once by mixing them: `witr nginx --port 5432 --pid 8123`. Then choose how much you want to read:

| Add | You get |
|-----|---------|
| `--short` | Only the chain, on one line: `systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)` |
| `--tree` | The chain as a tree, with the processes it started |
| `--verbose` | The report, plus CPU, memory, I/O, threads, open files, locks and child processes |
| `--warnings` | Only its warnings and notes |
| `--env` | Its environment variables, which may hold passwords or tokens |
| `--json` | The report as JSON, for [scripts](#json) and AI agents. Memory and I/O come with `--verbose` |

<a id="610-what-isnt-running-witr-down"></a>

### When it isn't running

The answer to "why is this running?" is sometimes that it isn't. witr then looks for how it ended:

```console
$ witr certbot
Target      : certbot

Not Running : certbot.service [failed]
Description : Certbot
Command     : /usr/bin/python3 /usr/bin/certbot -q renew --no-random-sleep-on-renew
Started     : 5 hours ago (Fri 2027-01-01 04:34:49 +00:00)
Ended       : 5 hours ago (Fri 2027-01-01 04:34:52 +00:00), after 3.4 s

Why It Isn't Running :
  nginx (pid 1201) holds port 80 → certbot (pid 21877) exited with code 1

Source      : certbot.service (systemd)
Unit File   : /lib/systemd/system/certbot.service
Starts      : on a timer: OnCalendar=*-*-* 00,12:00:00, next: in 6h
Logs        : journalctl -u certbot.service
```

Below that comes the last output of the program itself. The [exit code](#exit-codes) is 2, as for anything that isn't running.

If something else of that name does run, you get that one, with a line about the one that failed. `witr down certbot` looks only at what isn't running, and explains up to ten matches in full, or all of them with `--verbose`.

`witr down` without a name lists everything that failed, crashed or was killed since the system started and hasn't come back:

```console
$ witr down --short
expense-manager-worker-1 [killed] it went over its memory limit of 256 MB → the kernel killed celery
certbot.service [failed] nginx (pid 1201) holds port 80 → certbot (pid 21877) exited with code 1
convert-im6.q16 [crashed] convert-im6.q16 (pid 19344) crashed with SIGSEGV
```

witr keeps no records for this. It reads what the system already has: the service manager, its logs, the kernel's messages, crash reports and the container runtimes. Where none of them knows, [neither does witr](docs/reference.md#when-it-isnt-running).

<a id="69-every-process-witr-all"></a>

### The whole machine at once

`witr all` explains every process, or those that match a name or a filter. Here is everything that listens on a small web server, and what started it:

```console
$ witr all --listening --summary --tree
Snapshot    : webbox · Fri 2027-01-01 10:15:02 +00:00

systemd (pid 1)
├─ sshd (pid 711)  :22  systemd: ssh.service
│  └─ sshd (pid 40122)
│     └─ sshd (pid 40140)
│        └─ bash (pid 40141)
│           ├─ python3 (pid 8123)  :8000  ssh: sshd
│           └─ ngrok (pid 14290)  localhost:4040  ssh: sshd
├─ nginx (pid 1201)  :80, :443  systemd: nginx.service
├─ dockerd (pid 1480)  :2375  systemd: docker.service
├─ postgres (pid 2010)  localhost:5432  systemd: postgresql@16-main.service
└─ PM2 v5.3.1: God (pid 5034)
   └─ node (pid 14233)  localhost:5000  supervisor: pm2

Processes   : 7 of 26 match
```

Two things here deserve a look: Docker's API listens on every network interface (`:2375`), and somebody's SSH session still serves a folder on port 8000. That is what this view is for. As JSON, `witr all --listening --summary --json` has the same, with the `Ports` of each source. To keep a snapshot and compare it later, save `witr all --json`.

### When it isn't sure

**Several programs have the name.** witr shows what started each one, and lets you pick:

```console
$ witr node
Multiple matching processes found:

[1] systemd (pid 1) → systemd (pid 2200) → gnome-terminal- (pid 2280) → bash (pid 2281) → node (pid 2400)
    node /home/pranshu/projects/shop/node_modules/.bin/vite
[2] systemd (pid 1) → systemd (pid 2200) → code (pid 3400) → code (pid 3520) → node (pid 3560)
    node /home/pranshu/.vscode/extensions/typescript/tsserver.js

Re-run with:
  witr --pid <pid>

Or explain every match:
  witr all node
```

A server and the workers it started count as one: you get the server, and the workers' PIDs.

**Nothing has the name.** You get the command you may have meant:

```console
$ witr ngnix
no running process or service named "ngnix"

Did you mean:
  witr nginx    3 processes have that name
```

**What started it has exited.** The chain says `? (original parent exited)`, and witr looks for what is left: the login session, the service, and what the process's own environment says about where it was started, such as an npm script, an AI agent or a CI job.

How names are matched, and every other rule, is in [witr in detail](docs/reference.md).

<a id="5-interactive-mode-tui"></a>

## The dashboard

`witr` on its own opens it. Add `-i` to open it on something: `witr -i nginx`, or `witr -i --port 5432`.

<p><picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/dashboard-dark.svg">
  <img width="1000" src="docs/images/dashboard-light.svg" alt="The dashboard: tabs for processes, ports, containers, locks and what is down, a list of processes with their CPU and memory use, and beside it the source, the ancestry and the command of the selected one.">
</picture></p>

- **Five tabs:** processes, ports, containers, file locks (not on Windows), and what is down. They refresh by themselves.
- **Enter** opens the full report. **/** searches, **Tab** moves between the panes, and **?** shows every key of the screen you're on. The mouse works too.
- **a** stops, pauses, resumes or renices a process, after a confirmation that names it. witr won't act on itself or on the shell it runs in.

The keys, and how each tab behaves, are in [Interactive mode](docs/reference.md#interactive-mode).

<a id="3-using-witr-with-ai-coding-agents"></a>

## For AI agents

Coding agents run into busy ports and leftover dev servers all day, and piece the answer together from `lsof`, `ps` and `docker ps`. witr answers in one call, as JSON that is [described field by field](#json), with an exit code that says what happened.

If witr isn't there yet, [one sentence](#with-an-ai-coding-agent) has the agent install it and read its guide. Otherwise, pick what fits.

<a id="official-agent-skill"></a>

### A skill

It teaches an agent which command fits, how to read the answer, and to ask before it stops anything:

- Claude Code: `/plugin marketplace add pranshuparmar/witr`, then `/plugin install witr@witr`
- Other agents: copy [`plugins/witr/skills/witr`](plugins/witr/skills/witr) into the agent's skills folder
- Anywhere: `witr skill` prints the guide for the witr you have, with no network. To keep it: `witr skill > SKILL.md`, or in Windows PowerShell 5.1 `cmd /c "witr skill > SKILL.md"`

### MCP server

For apps that speak the [Model Context Protocol](https://modelcontextprotocol.io). You ask in plain words: "what is on port 3000?", "why did nginx stop on web1?" In Claude Code:

```bash
claude mcp add witr -- witr mcp
```

Most other apps take it in their settings. The second entry asks another machine, over the SSH login you already use (with a key, since it can't type a password):

```json
{
  "mcpServers": {
    "witr": { "command": "witr", "args": ["mcp"] },
    "web1": { "command": "ssh", "args": ["web1", "witr", "mcp"] }
  }
}
```

It offers three tools, `explain`, `list` and `down`, and they only read. It opens no port, never shows environment variables, and has the rights of the user who runs the app. The app does see command lines, and these sometimes hold passwords or tokens. [More about it](docs/reference.md#mcp-server).

### A note for your project

<details>
<summary>What to put in <code>AGENTS.md</code> or <code>CLAUDE.md</code>, so that agents think of witr</summary>
<br>

```markdown
## Process and port debugging

Use `witr` instead of chaining lsof/ps/netstat/docker commands:

- Port already in use: `witr --port <PORT> --json`
- Unknown or stuck process: `witr <name> --json`, or `witr --pid <PID> --tree`
- Container: `witr --container <name or ID> --json`
- Every match of a name, or everything running: `witr all <name> --json`,
  `witr all --json` (filters: --user, --source, --listening, --since, --parent)
- A service, container or process that should be running and isn't:
  `witr <name> --json` says why in `NotRunning`. `witr down <name> --json` does
  so even if something else of that name runs; `witr down --json` lists all
- To stop something, go through what manages it (`Source` in the JSON:
  systemctl stop, docker stop, pm2 stop, ...), and ask first. witr only reads

Exit codes: 0 found, 1 found with warnings (not a failure), 2 not found
or not running (`NotRunning` says how it ended, `Error` whether it may be
hidden from you), 3 permission denied (retry with sudo), 4 ambiguous name
or bad input (re-run with --pid, or witr all <name>), 5 something failed
or didn't answer in time (retry), 6 found but what started it can't be
traced. witr all exits 0 whenever it ran, and 2 (3 when they may be
hidden) when its targets match nothing. witr down exits 1 when anything is
down, 0 when nothing is, and 2 for a name that nothing has. Run
`witr --help` for all options.
```
</details>

[llms.txt](llms.txt) lists witr's documentation as plain Markdown.

<a id="4-using-witr-in-github-actions"></a>

## In GitHub Actions

[setup-witr](https://github.com/marketplace/actions/setup-witr) installs witr on Linux, macOS and Windows runners. When a test fails because something already holds its port, the log then says what:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` keeps witr's own [exit code](#exit-codes) from failing the step. setup-witr has [more recipes](https://github.com/pranshuparmar/setup-witr#recipes), such as listing what a job left running on a self-hosted runner.

<a id="7-flags--options"></a><a id="8-output-behavior"></a>

## Look it up

### Options

```text
witr <name>                  the closest match; with -x, --exact only the whole name
  -o, --port <number>        who uses this port
  -p, --pid <number>         this process
  -f, --file <path>          who holds this file
  -c, --container <name>     this container
      --short, --tree, --verbose, --warnings, --env, --json     how much you get
  -i, --interactive          open the dashboard

witr all                     every process, or those that pass every filter you give:
                             a name, --port, --pid, --file, --container, --user, --source,
                             --since 30m (2h, 1d), --listening, --parent <pid>, --warnings
      --summary              grouped by what started them; with --tree, as one tree
      --short, --tree, --verbose, --env, --json     how much you get

witr down                    what ended badly and is still down
witr down <name>             everything of that name that isn't running
      --since 1d             only what ended within that time
      --short, --verbose, --json     how much you get

witr skill, witr mcp         for AI agents
witr completion <shell>      for bash, zsh, fish and powershell
```

<a id="71-witr-all"></a><a id="72-witr-down"></a><a id="73-other-commands"></a>

- Targets repeat and mix. All but `--file` also take a list: `--port 80,443`.
- Color is for terminals only. `--no-color` or `NO_COLOR` turns it off, and `--force-color` keeps it in a pipe, for `less -R` or [fzf](docs/reference.md#fzf-and-skim).
- A process named like one of witr's own commands (`all`, `down`, `skill`, `mcp`, `completion`, `help`) needs `--` before it: `witr -- down`.

Every option is in the [CLI reference](docs/cli/witr.md) and in `man witr`.

<a id="81-exit-codes"></a>

### Exit codes

| Code | Meaning |
|:----:|---------|
| 0 | Found, and nothing looks wrong |
| 1 | Found, with warnings |
| 2 | Not found, or not running, even when witr can say how it ended. If it may only be hidden from you, the message says so |
| 3 | It's there, or may be, but the system or a container runtime doesn't let you see it, such as a port that another user's process holds: try again with `sudo` |
| 4 | Invalid input, or several programs match equally well |
| 5 | Something failed, or a container runtime, a network disk or macOS's `lsof` didn't answer in time |
| 6 | Found, but what started it can't be traced |

With several targets, the most severe one counts; 6 ranks above 1 and below the rest. `witr all` exits 0 whenever it ran, unless the targets it was given match nothing (2, or 3 when they may be hidden). `witr down` exits 1 when anything ended badly and is still down, 0 when nothing did, and 2 when it was given a name that nothing has.

<a id="82-standard-output-sections"></a>

### Warnings and notes

**Warnings** are signs that something is wrong. They set the exit code to 1, or to 6 when what started the process can't be traced:

- a zombie or a stopped process
- more than 5 automatic restarts
- no service manager or supervisor behind it
- the process that started it has exited
- a program that was deleted since it started, or that runs from a temporary folder
- `LD_PRELOAD` or `DYLD_*` set, which can inject a library

**Notes** are worth knowing but normal: running as root, listening on all interfaces, a container without a healthcheck, over 90 days of uptime, and [a few more](docs/reference.md#warnings-and-notes).

[Reading the report](docs/reference.md#reading-the-report) goes through every line.

<a id="83-json-output"></a>

### JSON

`--json` works with every view. This is `witr --port 5000 --json`, with only the fields that answer most questions:

```json
{
  "$schema": "https://pranshuparmar.github.io/witr/schema/1/report.json",
  "Target": { "Type": "port", "Value": "5000" },
  "Process": {
    "PID": 14233,
    "Command": "node",
    "Cmdline": "node /srv/expense-manager/index.js",
    "User": "pranshu"
  },
  "Ancestry": [
    { "PID": 1, "Command": "systemd" },
    { "PID": 5034, "Command": "PM2 v5.3.1: God" },
    { "PID": 14233, "Command": "node" }
  ],
  "Source": {
    "Type": "supervisor",
    "Name": "pm2",
    "Description": "Started by pm2 (pid 5034), which systemd runs as pm2-pranshu.service",
    "Logs": "pm2 logs"
  },
  "Warnings": []
}
```

`Source` is what manages the process, and `Ancestry` the chain that started it, from the first process to this one.

A lookup without one clear answer is JSON as well: `{Target, Error}`, with `Matches` when there are several to pick from, `Suggestions` for what you may have meant, and `NotRunning` for how it ended. Each entry there has a `State` (`failed`, `crashed`, `killed`, `stopped`, `exited`, `not started`, `disabled`, `restarting` or `ended`), a `Chain` of what led to it, and its `LastOutput`. [Every shape](docs/reference.md#json-shapes) is listed with its fields.

The output is a contract:

- **Names, types and meanings of fields don't change.** Releases only add fields, so ignore those you don't know. Anything else would be called out in the release notes.
- **The wording can change.** Match on fields and exit codes, not on the text of errors, notes, warnings or descriptions.
- **Every document names its schema.** `$schema`, the first field, is the address of a [JSON Schema](https://json-schema.org) that says what each field means.
- **Missing is not zero.** A number witr couldn't read is left out; a 0 is a real 0, with one [exception](docs/reference.md#json-shapes). A list with nothing in it is `[]` or left out, never `null`.

<a id="9-platform-support"></a><a id="91-feature-compatibility-matrix"></a>

## Platforms

**Linux** on x86_64, arm64, loong64, 32-bit x86 and 32-bit ARM (ARMv6 and later). **macOS, Windows and FreeBSD** on x86_64 and arm64.

Every kind of lookup works on all four, and so do the chain, service and process managers, containers, SSH logins, sockets, Git, warnings, JSON and the dashboard. The rest depends on what the system offers:

| | Linux | macOS | Windows | FreeBSD | |
|---|:---:|:---:|:---:|:---:|---|
| Why something isn't running, `witr down` | ✅ | ✅ | ◐ | ◐ | Windows: no last output. FreeBSD: a service that exits by itself, or that root stops without `sudo`, leaves no record |
| How the previous run ended | ✅ | ✅ | ✅ | ◐ | FreeBSD: containers only |
| Cron jobs | ✅ | ✅ | – | ✅ | Windows: jobs of its Task Scheduler aren't recognized as such |
| Schedules | ✅ | ✅ | – | – | systemd timers, launchd intervals and calendars |
| Restart setting | ✅ | ✅ | ✅ | – | `Restart=`, KeepAlive, recovery actions. Containers' everywhere |
| Restart count | ✅ | ◐ | ◐ | ◐ | Linux: services and containers. The others: containers |
| Log location | ✅ | ✅ | ◐ | ✅ | Windows: Event Viewer, not the files a process writes to |
| Environment variables | ✅ | ◐ | ◐ | ✅ | macOS and Windows keep those of protected programs private |
| File locks | ✅ | ✅ | – | ✅ | FreeBSD: 13.2 and later |
| Open files (`--verbose`) | ✅ | ◐ | ◐ | ◐ | macOS: the count and the first ten. The others: the count |
| Whose login started it, as with `sudo` | ✅ | – | – | ✅ | |
| Which key an SSH login used | ✅ | ◐ | – | ✅ | With `sudo`; on macOS also `--verbose` |
| tmux or screen session | ✅ | ✅ | – | ✅ | |
| Snap, Flatpak, elevated capabilities | ✅ | – | – | – | |
| Pausing, renicing and signals | ✅ | ✅ | ◐ | ✅ | Windows: no hang up or interrupt, and Terminate is the same as Kill |

✅ yes &nbsp; ◐ in part &nbsp; – no

Containers: Docker, Podman, nerdctl and Kubernetes everywhere; Colima on Linux and macOS; Incus, LXC and LXD on Linux; jails on FreeBSD; Apple's `container` on macOS.

<a id="92-permissions-note"></a>

### Permissions

witr works without root, but the system may hide other users' processes from it. When that matters for the answer, witr says so, and `sudo` (or a terminal run as Administrator) usually shows the rest.

- **`sudo: witr: command not found`:** sudo doesn't look in the folder witr is in. Use `sudo "$(command -v witr)"` instead.
- **Inside a container,** even root may not see other users' processes. Start the container with `--cap-add SYS_PTRACE`.
- **For why something isn't running on Linux,** reading the system's journal takes `sudo`, or membership of the `adm` or `systemd-journal` group.

What each system hides is in [What witr can see](docs/reference.md#what-witr-can-see).

---

<div align="center">

**Now you know why it's running. And why that isn't.**

witr got something wrong, or couldn't say? [Open an issue](https://github.com/pranshuparmar/witr/issues/new/choose).<br>
Questions and ideas are welcome in [Discussions](https://github.com/pranshuparmar/witr/discussions), and code in [pull requests](CONTRIBUTING.md).

[Apache 2.0](LICENSE) &nbsp;·&nbsp; [Security](SECURITY.md) &nbsp;·&nbsp; [GitHub Action](https://github.com/marketplace/actions/setup-witr) &nbsp;·&nbsp; [Playground](https://pranshuparmar.github.io/witr/) &nbsp;·&nbsp; [Real Linux machine](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>
