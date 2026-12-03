// shell.js — a tiny fake shell around the witr engine.
//
// It is deliberately NOT a general shell: it simulates witr faithfully and
// offers just enough coreutils flavour (ls, cat, ps, ...) to make the box feel
// real to poke at. Everything routes through the world data.

import { Engine, EXIT, targetValueError, withHint } from './engine.js';
import { ESC } from './ansi.js';
import { tokenize, parse } from './parser.js';

// Fallback until app.js fetches the real value from internal/version/VERSION.
const WITR_VERSION_FALLBACK = 'v0.4.0';

const HELP = `Available commands in this playground:

  ${ESC.green}witr${ESC.reset} [name|flags]     the tool itself — try: ${ESC.cyan}witr node${ESC.reset}
  ${ESC.green}witr${ESC.reset} (no args)         launch the interactive TUI dashboard
  ${ESC.green}witr --help${ESC.reset}            full witr flag reference

  ${ESC.dim}ls${ESC.reset} [dir]               list a directory
  ${ESC.dim}cat${ESC.reset} <file>             print a file
  ${ESC.dim}ps${ESC.reset} / ${ESC.dim}top${ESC.reset}               list processes / by CPU
  ${ESC.dim}kill${ESC.reset} <pid>             stop a process (it really goes away here)
  ${ESC.dim}pwd / cd / whoami${ESC.reset}      the usual
  ${ESC.dim}uname${ESC.reset} [-a] / ${ESC.dim}hostname${ESC.reset}  system info
  ${ESC.dim}neofetch${ESC.reset}               about this machine
  ${ESC.dim}clear${ESC.reset}                  clear the screen
  ${ESC.dim}scenario${ESC.reset}               show / switch the machine you're on

Everything here runs against a ${ESC.dimYellow}simulated${ESC.reset} machine — nothing touches your computer.
Type ${ESC.cyan}witr node${ESC.reset} to start, or open the tutorial with the button on the left.`;

// witr --help and witr all --help, exactly as cobra prints them;
// scripts/check-fixtures.mjs compares them with docs/fixtures/help_*.txt.
export const WITR_HELP = `witr explains why a process is running, found by name, PID, port, container or open file, by tracing what started it and what keeps it running.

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

  # Show only warnings (running as root, public bind, restarts, ...)
  witr dockerd --warnings

  # Display only environment variables of the process
  witr --pid 1234 --env

  # Short, single-line output (useful for scripts)
  witr --port 22 --short

  # Disable colorized output (CI or piping)
  witr --port 5432 --no-color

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


Available Commands:
  all         Explain every running process, or every one that matches
  completion  Generate the autocompletion script for the specified shell
  help        Help about any command

Flags:
  -c, --container strings   container(s) to look up (repeatable)
      --env                 show environment variables for the process
  -x, --exact               match the whole name, or a whole command-line argument (no substring search)
  -f, --file strings        file(s) held open by a process (repeatable)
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
      --warnings            show only warnings

Use "witr [command] --help" for more information about a command.
`;

export const WITR_ALL_HELP = `witr all explains every running process at one moment, with the same answer witr gives for one process: what started it and what keeps it running. Names and the filter flags narrow it to the processes that match. Every output mode of witr works here too, and --summary shows the whole set at a glance.

Usage:
  witr all [process name...] [flags]

Examples:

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


Flags:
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
`;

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
    const dir = this.cwd === `/home/${this.world.promptUser}` ? '~' : this.cwd;
    return { user: this.world.promptUser, host: this.world.promptHost, dir };
  }

  // Returns { output, exit, action }.
  exec(line) {
    const trimmed = line.trim();
    if (trimmed === '') return { output: '', exit: 0 };
    const tokens = tokenize(trimmed);
    const cmd = tokens[0];
    const args = tokens.slice(1);

    switch (cmd) {
      case 'witr': return this.witr(args);
      case 'help': case '?': return { output: HELP + '\n', exit: 0 };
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
      case 'htop': return { output: `htop: command not found. Try ${ESC.cyan}top${ESC.reset}.\n`, exit: 127 };
      case 'neofetch': case 'witr-info': return { output: this.neofetch(), exit: 0 };
      case 'echo': return { output: args.join(' ') + '\n', exit: 0 };
      case 'scenario': case 'scenarios': return { output: '', exit: 0, action: 'scenario' };
      case 'man': return this.man(args);
      case 'exit': case 'logout': return { output: 'There is no escape from a simulation.\n', exit: 0 };
      case 'sudo': return { output: `${this.world.promptUser} is not in the sudoers file. This incident will (not) be reported.\n`, exit: 1 };
      case 'kill': case 'pkill': return this.kill(cmd, args);
      default:
        return { output: `${cmd}: command not found. Type ${ESC.cyan}help${ESC.reset}.\n`, exit: 127 };
    }
  }

  // kill/pkill mutate the world: the target process (and its subtree) goes away,
  // which the engine, map, TUI, and incident tracker all reflect.
  kill(cmd, args) {
    const pids = [];
    let bad = '';
    if (cmd === 'pkill') {
      const name = args.find((a) => !a.startsWith('-'));
      if (!name) return { output: 'usage: pkill <name>\n', exit: 1 };
      for (const p of this.world.processes) {
        if ((p.command || '').toLowerCase().includes(name.toLowerCase())) pids.push(p.pid);
      }
      if (pids.length === 0) return { output: `pkill: no process matched "${name}"\n`, exit: 1 };
    } else {
      for (const a of args) {
        if (a.startsWith('-')) continue; // signal flag, ignored by the sim
        const n = parseInt(a, 10);
        if (Number.isNaN(n)) { bad += `kill: illegal pid: ${a}\n`; continue; }
        if (!this.world.processes.some((p) => p.pid === n)) { bad += `kill: (${n}): No such process\n`; continue; }
        pids.push(n);
      }
      if (pids.length === 0) return { output: bad || 'usage: kill [-signal] <pid>\n', exit: 1 };
    }

    const killed = this.killProcesses(pids);
    let out = bad;
    for (const p of killed) {
      out += `${ESC.dim}[sim] terminated ${p.command} (pid ${p.pid})${ESC.reset}\n`;
    }
    return { output: out, exit: bad ? 1 : 0, action: 'killed', killed: killed.map((p) => p.pid) };
  }

  // Remove the given pids and their descendants; returns the removed processes.
  killProcesses(pids) {
    const toRemove = new Set();
    const collect = (pid) => {
      if (toRemove.has(pid)) return;
      toRemove.add(pid);
      for (const c of this.world.processes) if (c.ppid === pid) collect(c.pid);
    };
    for (const pid of pids) collect(pid);
    const removed = this.world.processes.filter((p) => toRemove.has(p.pid));
    this.world.processes = this.world.processes.filter((p) => !toRemove.has(p.pid));
    // A killed process also drops any locks it held.
    if (this.world.locks) this.world.locks = this.world.locks.filter((l) => !toRemove.has(l.pid));
    this.engine.reindex();
    return removed;
  }

  witr(args) {
    const parsed = parse(args);
    const { targets, flags, errors } = parsed;
    if (parsed.command === 'help') return this.witrHelp(parsed.args);
    // As the completion command's RunE and cobra's NoArgs: a shell it knows,
    // or a usage error.
    if (parsed.command === 'completion' && !flags.help) {
      const shell = parsed.args[0];
      if (shell === undefined) return { output: 'Error: specify a shell: witr completion bash, zsh, fish or powershell\n', exit: EXIT.INVALID_INPUT };
      const known = ['bash', 'zsh', 'fish', 'powershell'].includes(shell);
      if (!known || parsed.args.length > 1) {
        const [bad, cmd] = known ? [parsed.args[1], `witr completion ${shell}`] : [shell, 'witr completion'];
        return { output: `Error: unknown command "${bad}" for "${cmd}"\n`, exit: EXIT.INVALID_INPUT };
      }
      return { output: `Shell completion scripts aren't part of the playground. On your machine, run ${ESC.cyan}witr completion ${shell}${ESC.reset}.\n`, exit: 0 };
    }
    if (flags.help) return { output: parsed.command === 'all' ? WITR_ALL_HELP : WITR_HELP, exit: 0 };
    if (errors.length > 0) {
      return { output: errors.map((e) => `Error: ${e}`).join('\n') + '\n', exit: EXIT.INVALID_INPUT };
    }
    if (parsed.command === 'all') {
      const { text, exit } = this.engine.runAll(parsed, this.version);
      return { output: text, exit };
    }
    if (flags.version) return { output: `witr ${this.version}\n`, exit: 0 };
    // -i refuses output modes and bad target values before the TUI starts,
    // as runApp does; a bad value reads as it does without -i.
    const modes = ['json', 'short', 'tree', 'warnings', 'env', 'verbose'];
    if (flags.interactive) {
      const mode = modes.find((m) => flags[m]);
      if (mode) return { output: `Error: --${mode} can't be used with --interactive\n`, exit: EXIT.INVALID_INPUT };
      const bad = targets.map(targetValueError).find(Boolean);
      if (bad) return { output: withHint(bad, EXIT.INVALID_INPUT) + '\n', exit: EXIT.INVALID_INPUT };
      return { output: '', exit: 0, action: 'tui' };
    }
    // No targets opens the TUI, unless an output mode needs something to
    // explain.
    if (targets.length === 0) {
      if (modes.some((m) => flags[m])) {
        return { output: 'Error: must specify --pid, --port, --file, --container, or a process name\n', exit: EXIT.INVALID_INPUT };
      }
      return { output: '', exit: 0, action: 'tui' };
    }
    const { text, exit } = this.engine.run({ targets, flags });
    return { output: text, exit };
  }

  // witrHelp mirrors cobra's help command: witr help [command].
  witrHelp(args) {
    if (args.length === 0) return { output: WITR_HELP, exit: 0 };
    if (args[0] === 'all' && args.length === 1) return { output: WITR_ALL_HELP, exit: 0 };
    return { output: `Error: unknown help topic "${args.join(' ')}"; run witr --help for usage\n`, exit: EXIT.INVALID_INPUT };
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
      `${ESC.dimYellow}note${ESC.reset}:   this machine is simulated`,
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
