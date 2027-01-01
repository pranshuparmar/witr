// shell.js — a tiny fake shell around the witr engine.
//
// It is deliberately NOT a general shell: it simulates witr faithfully and
// offers just enough coreutils flavour (ls, cat, ps, ...) to make the box feel
// real to poke at. Everything routes through the world data.

import { Engine, EXIT, targetValueError, withHint, withMeant } from './engine.js';
import { badFlag, failed } from './hint.js';
import { ESC } from './ansi.js';
import { tokenize, parse, goQuote, colorConflict } from './parser.js';
import { t, bidi } from './i18n.js';

// Fallback until app.js fetches the real value from internal/version/VERSION.
const WITR_VERSION_FALLBACK = 'v0.6.0';

// helpText is the playground's own help (help, ?). The commands stay as they
// are; what they do is said in the visitor's language (i18n.t).
function helpText() {
  const g = (x) => `${ESC.green}${x}${ESC.reset}`;
  const d = (x) => `${ESC.dim}${x}${ESC.reset}`;
  const c = (x) => `${ESC.cyan}${x}${ESC.reset}`;
  return `${bidi(t('Available commands in this playground:'))}

  ${g('witr')} [name|flags]     ${bidi(t('the tool itself — try: {cmd}', { cmd: c('witr node') }))}
  ${g('witr')} (no args)         ${bidi(t('launch the interactive TUI dashboard'))}
  ${g('witr --help')}            ${bidi(t('full witr flag reference'))}

  ${d('ls')} [dir]               ${bidi(t('list a directory'))}
  ${d('cat')} <file>             ${bidi(t('print a file'))}
  ${d('ps')} / ${d('top')}               ${bidi(t('list processes / by CPU'))}
  ${d('kill')} <pid>             ${bidi(t('stop a process (it really goes away here)'))}
  ${d('pwd / cd / whoami')}      ${bidi(t('the usual'))}
  ${d('uname')} [-a] / ${d('hostname')}  ${bidi(t('system info'))}
  ${d('neofetch')}               ${bidi(t('about this machine'))}
  ${d('clear')}                  ${bidi(t('clear the screen'))}
  ${d('scenario')}               ${bidi(t('show / switch the machine you’re on'))}

${bidi(t('Everything here runs against a {start}simulated{end} machine — nothing touches your computer.', { start: ESC.yellow, end: ESC.reset }))}
${bidi(t('Type {cmd} to start, or open the tutorial with the Tutorial button at the top.', { cmd: c('witr node') }))}`;
}

// witr --help, witr all --help and witr down --help, exactly as cobra prints them;
// scripts/check-fixtures.mjs compares them with docs/fixtures/help_*.txt.
export const WITR_HELP = `witr explains why a process is running, found by name, PID, port, container or open file, by tracing what started it and what manages it. When it isn't running, witr explains how it ended and what ended it.

Usage:
  witr [process name...] [flags]
  witr [command]

Examples:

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


Available Commands:
  all         Explain every running process, or every one that matches
  completion  Generate the autocompletion script for the specified shell
  down        Explain what isn't running: what failed, crashed or was killed
  help        Help about any command
  mcp         Let an AI app ask witr, over the Model Context Protocol (MCP)
  skill       Print the guide that teaches an AI agent to use witr

Flags:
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

Use "witr [command] --help" for more information about a command.
`;

export const WITR_ALL_HELP = `witr all explains every running process at one moment, with the same answer witr gives for one process: what started it and what manages it. Names and the filter flags narrow it to the processes that match. Every output mode of witr works here too, and --summary shows the whole set at a glance.

Usage:
  witr all [process name...] [flags]

Examples:

  # Explain every running process
  witr all

  # The whole machine at a glance, grouped by what started each process
  witr all --summary

  # One tree of every process, labelled with what started each one
  witr all --summary --tree

  # Every nginx process, where witr nginx explains the one that started the rest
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


Flags:
  -c, --container strings   only processes in these containers (repeatable)
      --env                 show environment variables for each process
  -x, --exact               match whole names, command-line arguments and container names (no substring search)
  -f, --file strings        only processes holding these files open (repeatable)
      --force-color         colorize output even in a pipe or a file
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
`;

// The help of the commands the playground doesn't run (see outside).
const OUTSIDE_HELP = {
  skill: `witr skill prints witr's agent skill, a guide for AI coding agents: which command answers which question, how to read the JSON and the exit codes, and how to stop a process through what manages it. It is built into witr, so it describes the version you have and needs no network. An agent can run it, or you can save it where your agent looks for skills.

Usage:
  witr skill [flags]

Examples:

  # Let an agent read it
  witr skill

  # Save it as a skill for Claude Code
  mkdir -p ~/.claude/skills/witr && witr skill > ~/.claude/skills/witr/SKILL.md

  # Explain a process named "skill"
  witr -- skill


Flags:
  -h, --help   help for skill
`,
  mcp: `witr mcp is an MCP server: an AI app starts it and asks it why something is running, or isn't, and it answers with witr's JSON. You add it to the app's settings once, rather than run it yourself.

It offers three tools. explain is witr for one port, PID, name, file or container, list is witr all with its filters, and down is witr down. All of them only read: nothing can be stopped or changed through it, and it never shows environment variables. The app sees processes' command lines, which can hold secrets, as witr --json shows them.

It talks over its input and output, opens no port, and has the rights of the user who runs the app. To ask another machine that has witr, let the app start it there through ssh.

Usage:
  witr mcp [flags]

Examples:

  # Add it to Claude Code
  claude mcp add witr -- witr mcp

  # Add a server you reach over ssh, under its own name
  claude mcp add web1 -- ssh web1 witr mcp

  # Most other apps take the same thing as JSON in their settings
  {"mcpServers": {"witr": {"command": "witr", "args": ["mcp"]}}}

  # Explain a process named "mcp"
  witr -- mcp


Flags:
  -h, --help   help for mcp
`,
};
export const WITR_DOWN_HELP = `witr down lists what ended since the system started without anyone asking for it, and isn't running now: services that failed, programs that crashed or were killed, containers that exited with an error. For each it says why, from what the system has on record.

With a name it explains in full everything of that name that isn't running, also when something else of that name runs, and also what was stopped on purpose or never started.

Usage:
  witr down [name...] [flags]

Examples:

  # What failed, crashed or was killed since the system started
  witr down

  # Only the last hour
  witr down --since 1h

  # One line each
  witr down --short

  # Everything called certbot that isn't running, in full
  witr down certbot


Flags:
  -x, --exact          match whole names only
      --force-color    colorize output even in a pipe or a file
  -h, --help           help for down
      --json           show result as JSON
      --no-color       disable colorized output
  -s, --short          show one line each
      --since string   only what ended at or after a time (2026-11-29 10:00) or within a duration (90m, 1h, 2d)
      --verbose        show more of each program's last output, and with a name every match in full
`;

// witr help completion (= witr completion --help), its shells' help, and witr
// help help, as cobra prints them.
const COMPLETION_HELP = `Generate the autocompletion script for witr for the specified shell.
See each sub-command's help for details on how to use the generated script.

Usage:
  witr completion [flags]
  witr completion [command]

Available Commands:
  bash        Generate the autocompletion script for bash
  fish        Generate the autocompletion script for fish
  powershell  Generate the autocompletion script for powershell
  zsh         Generate the autocompletion script for zsh

Flags:
  -h, --help   help for completion

Use "witr completion [command] --help" for more information about a command.
`;

const HELP_HELP = `Help provides help for any command in the application.
Simply type witr help [path to command] for full details.

Usage:
  witr help [command] [flags]

Flags:
  -h, --help   help for help
`;

const COMPLETION_SHELL_HELP = {
  bash: `Generate the autocompletion script for the bash shell.

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

	source <(witr completion bash)

To load completions for every new session, execute once:

#### Linux:

	witr completion bash > /etc/bash_completion.d/witr

#### macOS:

	witr completion bash > $(brew --prefix)/etc/bash_completion.d/witr

You will need to start a new shell for this setup to take effect.

Usage:
  witr completion bash

Flags:
  -h, --help              help for bash
      --no-descriptions   disable completion descriptions
`,
  zsh: `Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(witr completion zsh)

To load completions for every new session, execute once:

#### Linux:

	witr completion zsh > "\${fpath[1]}/_witr"

#### macOS:

	witr completion zsh > $(brew --prefix)/share/zsh/site-functions/_witr

You will need to start a new shell for this setup to take effect.

Usage:
  witr completion zsh [flags]

Flags:
  -h, --help              help for zsh
      --no-descriptions   disable completion descriptions
`,
  fish: `Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	witr completion fish | source

To load completions for every new session, execute once:

	witr completion fish > ~/.config/fish/completions/witr.fish

You will need to start a new shell for this setup to take effect.

Usage:
  witr completion fish [flags]

Flags:
  -h, --help              help for fish
      --no-descriptions   disable completion descriptions
`,
  powershell: `Generate the autocompletion script for powershell.

To load completions in your current shell session:

	witr completion powershell | Out-String | Invoke-Expression

To load completions for every new session, add the output of the above command
to your powershell profile.

Usage:
  witr completion powershell [flags]

Flags:
  -h, --help              help for powershell
      --no-descriptions   disable completion descriptions
`,
};

export class Shell {
  constructor(world) {
    this.version = WITR_VERSION_FALLBACK;
    this.setWorld(world);
    this.cwd = `/home/${world.promptUser}`;
  }

  setVersion(v) { if (v) this.version = v; }

  setWorld(world) {
    this.world = world;
    this.engine = new Engine(world);
    this.cwd = `/home/${world.promptUser}`;
  }

  prompt() {
    const home = `/home/${this.world.promptUser}`;
    let dir = this.cwd;
    if (dir === home) dir = '~';
    else if (dir.startsWith(`${home}/`)) dir = `~${dir.slice(home.length)}`;
    return { user: this.world.promptUser, host: this.world.promptHost, dir };
  }

  // Returns { output, exit, action }.
  exec(line) {
    const trimmed = line.trim();
    if (trimmed === '') return { output: '', exit: 0 };
    const tokens = tokenize(trimmed, `/home/${this.world.promptUser}`);
    const cmd = tokens[0];
    const args = tokens.slice(1);

    switch (cmd) {
      case 'witr': return this.witr(args);
      case 'help': case '?': return { output: helpText() + '\n', exit: 0 };
      case 'clear': return { output: '', exit: 0, action: 'clear' };
      case 'ls': return this.ls(args);
      case 'cat': return this.cat(args);
      case 'pwd': return { output: this.cwd + '\n', exit: 0 };
      case 'cd': return this.cd(args);
      case 'whoami': return { output: this.world.promptUser + '\n', exit: 0 };
      case 'hostname': return { output: this.world.hostname + '\n', exit: 0 };
      case 'uname': return this.uname(args);
      case 'ps': return this.ps(args);
      case 'top': return this.top();
      case 'htop': return { output: `htop: command not found. ${bidi(t('Try {cmd}.', { cmd: `${ESC.cyan}top${ESC.reset}` }))}\n`, exit: 127 };
      case 'neofetch': case 'witr-info': return { output: this.neofetch(), exit: 0 };
      case 'echo': return { output: args.join(' ') + '\n', exit: 0 };
      case 'scenario': case 'scenarios': return { output: '', exit: 0, action: 'scenario' };
      case 'man': return this.man(args);
      case 'exit': case 'logout': return { output: `${bidi(t('There is no escape from a simulation.'))}\n`, exit: 0 };
      case 'sudo': return { output: `${this.world.promptUser} is not in the sudoers file. This incident will (not) be reported.\n`, exit: 1 };
      case 'kill': case 'pkill': return this.kill(cmd, args);
      default:
        return { output: `${cmd}: command not found. ${bidi(t('Type {cmd}.', { cmd: `${ESC.cyan}help${ESC.reset}` }))}\n`, exit: 127 };
    }
  }

  // kill/pkill mutate the world: a signalled process exits, which the engine,
  // map, TUI and incident tracker all reflect. The visitor isn't root, so other
  // users' processes refuse the signal.
  kill(cmd, args) {
    const pids = [];
    let bad = '';
    let notes = '';
    const self = this.selfPids();
    const take = (p, refuse) => {
      const err = this.signalError(p.pid);
      if (err) { bad += refuse(p, err); return; }
      if (self.has(p.pid)) {
        notes += `${ESC.dim}[sim] ${bidi(t('{cmd} (pid {pid}) runs the shell you\'re typing in; the playground leaves it running', { cmd: p.command, pid: p.pid }))}${ESC.reset}\n`;
        return;
      }
      if (p.health === 'zombie') {
        notes += `${ESC.dim}[sim] ${bidi(t('{cmd} (pid {pid}) is a zombie: it has already exited, so the signal does nothing. It clears when its parent reaps it.', { cmd: p.command, pid: p.pid }))}${ESC.reset}\n`;
        return;
      }
      pids.push(p.pid);
    };
    if (cmd === 'pkill') {
      const name = args.find((a) => !a.startsWith('-'));
      if (!name) return { output: 'usage: pkill <name>\n', exit: 1 };
      const matched = this.world.processes.filter((p) => (p.command || '').toLowerCase().includes(name.toLowerCase()));
      if (matched.length === 0) return { output: `pkill: no process matched "${name}"\n`, exit: 1 };
      for (const p of matched) take(p, (q, err) => `pkill: killing pid ${q.pid} failed: ${err}\n`);
    } else {
      for (const a of args) {
        if (a.startsWith('-')) continue; // signal flag, ignored by the sim
        const n = /^\d+$/.test(a) ? parseInt(a, 10) : NaN;
        if (Number.isNaN(n)) { bad += `kill: ${a}: arguments must be process or job IDs\n`; continue; }
        const p = this.engine.procByPid.get(n);
        if (!p) { bad += `kill: (${n}) - No such process\n`; continue; }
        take(p, (q, err) => `kill: (${q.pid}) - ${err}\n`);
      }
      if (pids.length === 0 && !bad && !notes) return { output: 'usage: kill [-signal] <pid>\n', exit: 1 };
    }

    const { removed, adopted } = this.killProcesses(pids);
    let out = bad + notes;
    for (const p of removed) {
      const what = pids.includes(p.pid) ? t('terminated {cmd} (pid {pid})', { cmd: p.command, pid: p.pid }) : t('reaped {cmd} (pid {pid})', { cmd: p.command, pid: p.pid });
      out += `${ESC.dim}[sim] ${bidi(what)}${ESC.reset}\n`;
    }
    for (const p of adopted) {
      out += `${ESC.dim}[sim] ${bidi(t('{cmd} (pid {pid}) keeps running, adopted by pid {ppid}', { cmd: p.command, pid: p.pid, ppid: p.ppid }))}${ESC.reset}\n`;
    }
    const exit = bad ? 1 : 0;
    if (removed.length === 0) return { output: out, exit };
    return { output: out, exit, action: 'killed', killed: removed.map((p) => p.pid), adopted: adopted.map((p) => p.pid) };
  }

  // selfPids are the visitor's shell and what it runs under, up to but not
  // including PID 1: the processes witr -i won't act on (tui isSelf), and that
  // kill here leaves running.
  selfPids() {
    const up = new Set();
    let p = this.engine.procByPid.get(this.world.shellPid);
    while (p && p.pid > 1 && !up.has(p.pid)) {
      up.add(p.pid);
      p = this.engine.procByPid.get(p.ppid);
    }
    return up;
  }

  // signalError says why the visitor, who isn't root, can't signal pid: kill's
  // errno text, or '' when it can.
  signalError(pid) {
    const p = this.engine.procByPid.get(pid);
    if (!p) return 'No such process';
    if (p.user !== this.world.promptUser) return 'Operation not permitted';
    return '';
  }

  // killProcesses makes the given processes exit, as the kernel does: each
  // closes its files and drops its locks, and its zombie children are reaped
  // while the rest are adopted by the nearest subreaper (systemd --user) or
  // PID 1, their original parent gone. Returns { removed, adopted }: the
  // processes that went away, and the ones that changed parent.
  killProcesses(pids) {
    const removed = [];
    const adopted = new Set();
    for (const pid of pids) {
      const p = this.engine.procByPid.get(pid);
      if (!p) continue;
      const reaper = this.reaperFor(p);
      const gone = new Set([pid]);
      for (const c of this.world.processes) {
        if (c.ppid !== pid || c.pid === pid) continue;
        if (c.health === 'zombie') { gone.add(c.pid); continue; }
        c.ppid = reaper;
        c.parentExited = true;
        adopted.add(c);
      }
      removed.push(...this.world.processes.filter((q) => gone.has(q.pid)));
      this.world.processes = this.world.processes.filter((q) => !gone.has(q.pid));
      for (const q of removed) adopted.delete(q);
      this.engine.reindex();
    }
    const ids = new Set(removed.map((p) => p.pid));
    if (this.world.locks) this.world.locks = this.world.locks.filter((l) => !ids.has(l.pid));
    if (this.world.openFiles) this.world.openFiles = this.world.openFiles.filter((o) => !ids.has(o.pid));
    this.engine.reindex();
    return { removed, adopted: [...adopted] };
  }

  // reaperFor is the process that adopts p's children when p exits: the
  // nearest systemd above it (a user's systemd is a subreaper), else PID 1.
  reaperFor(p) {
    const seen = new Set();
    let up = this.engine.procByPid.get(p.ppid);
    while (up && !seen.has(up.pid)) {
      if (up.command === 'systemd') return up.pid;
      seen.add(up.pid);
      up = this.engine.procByPid.get(up.ppid);
    }
    return 1;
  }

  witr(args) {
    const parsed = parse(args);
    const { targets, flags } = parsed;
    const errors = parsed.errors;
    if (parsed.command === 'help') return this.witrHelp(parsed.args, flags, errors);
    // pflag stops at the first bad flag, and cobra reports it before --help.
    // witr all --json still prints its snapshot document (allFlagError), and
    // witr down --json its report (downFlagError).
    if (errors.length > 0) {
      const hints = badFlag(this.engine.commandLine(parsed), errors[0]);
      const document = {
        all: () => this.engine.allFailedJSON(flags, this.version, errors[0], hints),
        down: () => this.engine.failedDownJSON(this.version, errors[0], hints),
      }[parsed.command];
      const doc = flags.json && document ? document() : '';
      return { output: `${doc}Error: ${withMeant(errors[0], hints)}\n`, exit: EXIT.INVALID_INPUT };
    }
    if (parsed.command === 'completion') return this.completion(parsed.args, flags, parsed.shell);
    if (OUTSIDE_HELP[parsed.command]) return this.outside(parsed.command, parsed.args, flags);
    if (flags.help) return { output: { all: WITR_ALL_HELP, down: WITR_DOWN_HELP }[parsed.command] || WITR_HELP, exit: 0 };
    if (parsed.command === 'down') {
      const { text, exit } = this.engine.runDown(parsed, this.version);
      return { output: text, exit };
    }
    if (parsed.command === 'all') {
      const { text, exit, pids } = this.engine.runAll(parsed, this.version, this.cwd);
      return { output: text, exit, pids };
    }
    // cobra's version template (app.SetVersion). The playground isn't a
    // stamped build: it says what `go install` builds say.
    if (flags.version) return { output: `witr ${this.version} (commit unknown, built unknown)\n`, exit: 0 };
    if (colorConflict(flags)) return { output: `Error: ${colorConflict(flags)}\n`, exit: EXIT.INVALID_INPUT };
    // -i refuses output modes and bad target values before the TUI starts,
    // as runApp does; a bad value reads as it does without -i.
    const modes = ['json', 'short', 'tree', 'warnings', 'env', 'verbose'];
    if (flags.interactive) {
      const mode = modes.find((m) => flags[m]);
      if (mode) return { output: `Error: --${mode} can't be used with --interactive\n`, exit: EXIT.INVALID_INPUT };
      const bad = targets.find((x) => targetValueError(x));
      if (bad) {
        const hints = failed(this.engine.commandLine(parsed), bad, this.engine.hintSystem(this.cwd));
        return { output: withHint(targetValueError(bad), EXIT.INVALID_INPUT, hints) + '\n', exit: EXIT.INVALID_INPUT };
      }
      // The TUI opens on the targets, as tui.Start does.
      return { output: '', exit: 0, action: 'tui', tui: { targets, exact: flags.exact, cwd: this.cwd } };
    }
    // No targets opens the TUI, unless an output mode needs something to
    // explain.
    if (targets.length === 0) {
      if (modes.some((m) => flags[m])) {
        return { output: 'Error: must specify --pid, --port, --file, --container, or a process name\n', exit: EXIT.INVALID_INPUT };
      }
      return { output: '', exit: 0, action: 'tui', tui: { targets: [], exact: flags.exact } };
    }
    const { text, exit } = this.engine.run({ ...parsed, cwd: this.cwd });
    return { output: text, exit };
  }

  // completion mirrors cobra's completion command: a shell's script, which the
  // playground doesn't print, or a usage error; --help shows the shell's help
  // where the parser found the shell (found), the command's otherwise,
  // whatever else follows.
  completion(args, flags, found) {
    const shells = ['bash', 'zsh', 'fish', 'powershell'];
    const shell = args[0];
    if (flags.help) return { output: found ? COMPLETION_SHELL_HELP[found] : COMPLETION_HELP, exit: 0 };
    if (shell === undefined) return { output: 'Error: specify a shell: witr completion bash, zsh, fish or powershell\n', exit: EXIT.INVALID_INPUT };
    const known = shells.includes(shell);
    if (!known || args.length > 1) {
      const [bad, cmd] = known ? [args[1], `witr completion ${shell}`] : [shell, 'witr completion'];
      return { output: `Error: unknown command ${goQuote(bad)} for ${goQuote(cmd)}\n`, exit: EXIT.INVALID_INPUT };
    }
    return { output: `${bidi(t('Shell completion scripts aren\'t part of the playground. On your machine, run {cmd}.', { cmd: `${ESC.cyan}witr completion ${shell}${ESC.reset}` }))}\n`, exit: 0 };
  }

  // outside answers for witr skill and witr mcp, which are for an AI agent on
  // a real machine: their help and usage errors are witr's own.
  outside(command, args, flags) {
    if (flags.help) return { output: OUTSIDE_HELP[command], exit: 0 };
    if (args.length > 0) return { output: `Error: unknown command ${goQuote(args[0])} for ${goQuote(`witr ${command}`)}\n`, exit: EXIT.INVALID_INPUT };
    return { output: `${bidi(t('{cmd} is for AI agents and isn\'t part of the playground. Run it on your machine.', { cmd: `${ESC.cyan}witr ${command}${ESC.reset}` }))}\n`, exit: 0 };
  }

  // witrHelp mirrors cobra's help command, witr help [command], with witr's
  // RunE: a topic it doesn't know is a usage error.
  witrHelp(args, flags, errors) {
    if (errors.length > 0) return { output: `Error: ${errors[0]}\n`, exit: EXIT.INVALID_INPUT };
    if (flags.help) return { output: HELP_HELP, exit: 0 };
    const topic = args.join(' ');
    const shells = ['bash', 'zsh', 'fish', 'powershell'];
    if (args.length === 0) return { output: WITR_HELP, exit: 0 };
    if (topic === 'all') return { output: WITR_ALL_HELP, exit: 0 };
    if (topic === 'down') return { output: WITR_DOWN_HELP, exit: 0 };
    if (topic === 'help') return { output: HELP_HELP, exit: 0 };
    if (topic === 'completion') return { output: COMPLETION_HELP, exit: 0 };
    if (Object.hasOwn(OUTSIDE_HELP, topic)) return { output: OUTSIDE_HELP[topic], exit: 0 };
    if (args.length === 2 && args[0] === 'completion' && shells.includes(args[1])) return { output: COMPLETION_SHELL_HELP[args[1]], exit: 0 };
    return { output: `Error: unknown help topic ${goQuote(topic)}; run witr --help for usage\n`, exit: EXIT.INVALID_INPUT };
  }

  // ---- filesystem flavour ----------------------------------------------

  resolvePath(p) {
    if (!p) return this.cwd;
    if (p === '~') return `/home/${this.world.promptUser}`;
    if (p.startsWith('~/')) return `/home/${this.world.promptUser}/` + p.slice(2);
    if (p.startsWith('/')) return normalizePath(p);
    return normalizePath(this.cwd + '/' + p);
  }

  ls(args) {
    const target = args.find((a) => !a.startsWith('-'));
    const path = this.resolvePath(target);
    const fs = this.world.fs || {};
    const entries = fs[path];
    if (!entries) {
      // A file rather than a dir?
      if ((this.world.files || {})[path]) return { output: path + '\n', exit: 0 };
      return { output: `ls: cannot access '${target || path}': No such file or directory\n`, exit: 2 };
    }
    const colored = entries.map((e) => (e.endsWith('/') ? `${ESC.blue}${e}${ESC.reset}` : e));
    return { output: colored.join('  ') + '\n', exit: 0 };
  }

  cat(args) {
    if (args.length === 0) return { output: 'cat: missing file operand\n', exit: 1 };
    const path = this.resolvePath(args[0]);
    const content = (this.world.files || {})[path];
    if (content == null) {
      if ((this.world.fs || {})[path]) return { output: `cat: ${args[0]}: Is a directory\n`, exit: 1 };
      return { output: `cat: ${args[0]}: No such file or directory\n`, exit: 1 };
    }
    return { output: content.endsWith('\n') ? content : content + '\n', exit: 0 };
  }

  cd(args) {
    if (args.length === 0 || args[0] === '~') { this.cwd = `/home/${this.world.promptUser}`; return { output: '', exit: 0 }; }
    const path = this.resolvePath(args[0]);
    const fs = this.world.fs || {};
    if (fs[path] || fs[path + '/']) { this.cwd = path; return { output: '', exit: 0 }; }
    return { output: `cd: ${args[0]}: No such file or directory\n`, exit: 1 };
  }

  uname(args) {
    if (args.includes('-a')) {
      const w = this.world;
      return { output: `Linux ${w.hostname} ${w.kernel} #1 SMP ${w.arch} GNU/Linux\n`, exit: 0 };
    }
    return { output: 'Linux\n', exit: 0 };
  }

  // A static top-style snapshot: processes sorted by CPU then memory. This is
  // how you *find* the pid that's pinning a core (the devbox CPU task).
  top() {
    const w = this.world;
    const total = w.memTotalBytes || 8 * 1024 * 1024 * 1024;
    const procs = [...w.processes].sort((a, b) => {
      const c = (b.cpuPercent || 0) - (a.cpuPercent || 0);
      if (c !== 0) return c;
      return ((b.memory && b.memory.rss) || 0) - ((a.memory && a.memory.rss) || 0);
    });
    const totalCpu = procs.reduce((s, p) => s + (p.cpuPercent || 0), 0);
    let o = `${ESC.dim}top - snapshot  up 21 days,  ${w.processes.length} tasks,  load average: ${(totalCpu / 100).toFixed(2)}${ESC.reset}\n`;
    o += `${ESC.dim}%Cpu(s): ${totalCpu.toFixed(1)} us   MiB Mem: ${(total / 1048576).toFixed(0)} total${ESC.reset}\n\n`;
    o += `${ESC.dim}  PID USER       %CPU  %MEM COMMAND${ESC.reset}\n`;
    for (const p of procs.slice(0, 12)) {
      const cpu = (p.cpuPercent || 0).toFixed(1).padStart(5);
      const mem = ((((p.memory && p.memory.rss) || 0) / total) * 100).toFixed(1).padStart(5);
      const hot = (p.cpuPercent || 0) > 50;
      const line = `${String(p.pid).padStart(5)} ${(p.user || '').padEnd(10).slice(0, 10)} ${cpu} ${mem} ${p.command}`;
      o += hot ? `${ESC.red}${line}${ESC.reset}\n` : `${line}\n`;
    }
    o += `${ESC.dim}(static snapshot — pass a pid to witr to find out *why* it's running)${ESC.reset}\n`;
    return { output: o, exit: 0 };
  }

  ps() {
    let o = `${ESC.dim}  PID USER      COMMAND${ESC.reset}\n`;
    const procs = [...this.world.processes].sort((a, b) => a.pid - b.pid);
    for (const p of procs) {
      const pid = String(p.pid).padStart(5);
      const user = (p.user || '').padEnd(9).slice(0, 9);
      o += `${pid} ${user} ${p.cmdline || p.command}\n`;
    }
    return { output: o, exit: 0 };
  }

  neofetch() {
    const w = this.world;
    const art = [
      `${ESC.cyan}   __      _ _        ${ESC.reset}`,
      `${ESC.cyan}  / /_ __ (_) |_ _ __ ${ESC.reset}`,
      `${ESC.cyan} / / '_ \\| | __| '__|${ESC.reset}`,
      `${ESC.cyan}/ /| | | | | |_| |   ${ESC.reset}`,
      `${ESC.cyan}\\_/|_| |_|_|\\__|_|   ${ESC.reset}`,
    ];
    const info = [
      `${ESC.green}${w.promptUser}@${w.hostname}${ESC.reset}`,
      `${ESC.dim}─────────────────${ESC.reset}`,
      `${ESC.blue}OS${ESC.reset}:     ${w.distro} ${w.arch}`,
      `${ESC.blue}Kernel${ESC.reset}: ${w.kernel}`,
      `${ESC.blue}Procs${ESC.reset}:  ${w.processes.length}`,
      `${ESC.blue}Shell${ESC.reset}:  witr-playground`,
      `${ESC.yellow}note${ESC.reset}:   ${bidi(t('this machine is simulated'))}`,
    ];
    let o = '';
    const rows = Math.max(art.length, info.length);
    for (let i = 0; i < rows; i++) {
      const left = art[i] || '                     ';
      o += `${left}   ${info[i] || ''}\n`;
    }
    return o;
  }

  man(args) {
    if (args[0] === 'witr') return { output: WITR_HELP, exit: 0 };
    return { output: `No manual entry for ${args[0] || ''}\n`, exit: 1 };
  }
}

function normalizePath(p) {
  const parts = p.split('/');
  const out = [];
  for (const part of parts) {
    if (part === '' || part === '.') continue;
    if (part === '..') out.pop();
    else out.push(part);
  }
  return '/' + out.join('/');
}
