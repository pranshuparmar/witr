// engine.js — a faithful in-browser reimplementation of witr's output layer.
//
// Given a "world" (a fake machine described in worlds/*.json) and a parsed
// command, it produces the exact bytes the real `witr` binary would print,
// including ANSI colour escapes. The port mirrors, function for function:
//   internal/output/standard.go, short.go, tree.go, children.go, docker.go,
//   json.go, envonly.go, started.go   and   internal/app/app.go (routing).
//
// Fidelity is verified by fixtures/gen (Go, using witr's real output package)
// against scripts/check-fixtures.mjs.

import { ESC } from './ansi.js';

const MAX_DISPLAY_ITEMS = 10;

// Exit codes — internal/app/app.go.
export const EXIT = {
  OK: 0,
  WARNINGS: 1,
  NOT_FOUND: 2,
  PERMISSION: 3,
  INVALID_INPUT: 4,
  INTERNAL: 5,
  CAUSE_UNKNOWN: 6,
};

// Severity across several targets (app.go exitSeverity): cause unknown is a
// finding, ranked below every failure.
const SEVERITY = { 0: 0, 1: 1, 6: 2, 2: 3, 3: 4, 4: 5, 5: 6 };

export class Engine {
  constructor(world) {
    this.world = world;
    this.procByPid = new Map();
    this.reindex();
    // Clock is injectable so the fixture generator and the browser agree.
    this._now = () => Date.now();
  }

  // Rebuild the pid index after the world mutates (e.g. a process is killed).
  reindex() {
    this.procByPid = new Map();
    for (const p of this.world.processes) this.procByPid.set(p.pid, p);
  }

  setNow(fn) { this._now = fn; }
  now() { return this._now(); }

  // ---- resolution -------------------------------------------------------

  ancestryOf(proc) {
    // Returns [pid1 ... target], matching model.Result.Ancestry ordering
    // (the target is the last element).
    const chain = [];
    const seen = new Set();
    let cur = proc;
    while (cur && !seen.has(cur.pid)) {
      chain.push(cur);
      seen.add(cur.pid);
      if (cur.ppid === 0) break;
      cur = this.procByPid.get(cur.ppid);
    }
    chain.reverse();
    return chain;
  }

  childrenOf(pid) {
    return this.world.processes
      .filter((p) => p.ppid === pid && p.pid !== pid)
      .sort((a, b) => a.pid - b.pid);
  }

  // Processes by name, and by command line only when none has the name.
  resolveName(name, exact) {
    const lower = name.toLowerCase();
    const byName = [];
    const byCmdline = [];
    for (const p of this.world.processes) {
      const comm = (p.command || '').toLowerCase();
      const cmd = (p.cmdline || '').toLowerCase();
      if (exact ? comm === lower : comm.includes(lower)) byName.push(p.pid);
      else if (exact ? matchesExactToken(cmd, lower) : cmd.includes(lower)) byCmdline.push(p.pid);
    }
    const out = byName.length ? byName : byCmdline;
    out.sort((a, b) => a - b);
    return out;
  }

  resolvePort(port) {
    // Prefer a LISTEN socket, otherwise any socket on the port.
    let fallback = null;
    for (const p of this.world.processes) {
      for (const s of p.sockets || []) {
        if (s.port === port) {
          if (s.state === 'LISTEN') return p.pid;
          if (fallback === null) fallback = p.pid;
        }
      }
    }
    return fallback;
  }

  resolveFile(path) {
    const lock = (this.world.locks || []).find((l) => l.path === path);
    if (lock) return lock.pid;
    // Also honour a process's declared lockedFiles ("<path> (MODE)").
    for (const p of this.world.processes) {
      for (const lf of p.lockedFiles || []) {
        if (lf.replace(/\s*\([^)]*\)\s*$/, '') === path) return p.pid;
      }
    }
    return null;
  }

  resolveContainerByPort(port) {
    // Mirrors procpkg.ResolveContainerByPort: a published host port with no
    // visible owning process falls back to the container that exposes it.
    for (const c of this.world.containers || []) {
      const re = /:(\d+)->/g;
      let m;
      while ((m = re.exec(c.ports || '')) !== null) {
        if (parseInt(m[1], 10) === port) return c;
      }
    }
    return null;
  }

  resolveContainer(query, exact) {
    const lower = query.toLowerCase();
    return (this.world.containers || []).filter((c) => {
      const fields = [c.name, c.image, c.command, c.composeProject, c.composeService];
      if (exact) return (c.name || '').toLowerCase() === lower;
      return fields.some((f) => (f || '').toLowerCase().includes(lower));
    });
  }

  // ---- result assembly --------------------------------------------------

  buildResult(pid) {
    const proc = this.procByPid.get(pid);
    if (!proc) return null;
    const ancestry = this.ancestryOf(proc);
    const children = this.childrenOf(pid);
    const source = this.resolveSource(proc, ancestry);
    // Restarts by the managing system, mirroring pipeline.AnalyzePID: a
    // systemd unit's NRestarts, or the container runtime's restart count.
    const container = (this.world.containers || []).find((c) => proc.containerId && c.id === proc.containerId) || null;
    let restartCount = 0;
    if (source.type === 'systemd' && source.details && source.details.NRestarts) {
      restartCount = parseInt(source.details.NRestarts, 10) || 0;
    } else if (source.type === 'container' && container) {
      restartCount = container.restartCount || 0;
    }
    return {
      target: proc,
      ancestry,
      children,
      process: proc,
      source,
      restartCount,
      warnings: proc.warnings || [],
      // Result.Container: the runtime's details for a containerized process.
      container,
    };
  }

  resolveSource(proc, ancestry) {
    if (proc.source) return proc.source;
    // Derive from the nearest ancestor that declares a source.
    for (let i = ancestry.length - 2; i >= 0; i--) {
      if (ancestry[i].source) return ancestry[i].source;
    }
    return { type: 'unknown', name: '' };
  }

  // ---- time (started.go) ------------------------------------------------

  startedAtMs(proc) {
    if (proc.startedAgo == null) return null;
    return this.now() - proc.startedAgo * 1000;
  }

  // ---- top-level routing (app.go) --------------------------------------

  run(parsed) {
    const { targets, flags } = parsed;
    const multiMode = targets.length > 1;
    let out = '';
    let highest = EXIT.OK;
    const jsonResults = [];

    targets.forEach((t, i) => {
      if (multiMode && !flags.json) {
        out += printDivider(t, flags.color, i > 0);
      }
      const r = this.processTarget(t, flags, multiMode, jsonResults);
      out += r.text;
      if (SEVERITY[r.exit] > SEVERITY[highest]) highest = r.exit;
    });

    // As runApp: each entry indented inside the list.
    if (flags.json && multiMode) {
      const indented = jsonResults.map((r) => r.split('\n').map((l) => '  ' + l).join('\n'));
      out = '[\n' + indented.join(',\n') + '\n]\n';
    } else if (flags.json && jsonResults.length === 1 && out === '') {
      out = jsonResults[0] + '\n';
    }
    return { text: out, exit: highest };
  }

  processTarget(t, flags, multiMode, jsonResults) {
    const bad = targetValueError(t);
    if (bad) {
      return { text: failure(t, bad, withHint(bad, EXIT.INVALID_INPUT), flags, multiMode, jsonResults), exit: EXIT.INVALID_INPUT };
    }
    if (flags.env) return this.processEnvTarget(t, flags, multiMode, jsonResults);
    if (t.type === 'container') return this.processContainerTarget(t, flags, multiMode, jsonResults);

    const pids = this.resolvePids(t, flags.exact);
    if (pids.length === 0 && t.type === 'port') {
      const c = this.resolveContainerByPort(parseInt(t.value, 10));
      if (c) return this.renderContainer(c, `port ${t.value}`, t, flags, multiMode, jsonResults);
    }

    if (pids.length === 0) {
      return { text: this.notFound(t, flags, multiMode, jsonResults), exit: EXIT.NOT_FOUND };
    }
    if (pids.length > 1) {
      if (multiMode && flags.json) {
        jsonResults.push(jsonErrorEntry(t, `multiple processes matched (${pids.length} results)`));
        return { text: '', exit: EXIT.INVALID_INPUT };
      }
      const hint = flags.env ? 'witr --pid <pid> --env' : 'witr --pid <pid>';
      return { text: this.printMultiMatch(pids, flags.color, hint, allHint(t, flags.exact, flags.env)), exit: EXIT.INVALID_INPUT };
    }

    return this.renderResult(this.buildResult(pids[0]), t, flags, multiMode, jsonResults);
  }

  resolvePids(t, exact) {
    if (t.type === 'pid') {
      const pid = parseInt(t.value, 10);
      return this.procByPid.has(pid) ? [pid] : [];
    }
    if (t.type === 'port') {
      const pid = this.resolvePort(parseInt(t.value, 10));
      return pid ? [pid] : [];
    }
    if (t.type === 'file') {
      const pid = this.resolveFile(t.value);
      return pid ? [pid] : [];
    }
    return this.resolveName(t.value, exact);
  }

  renderResult(r, t, flags, multiMode, jsonResults) {
    if (flags.json) {
      let js;
      if (flags.short) js = toShortJSON(r, t);
      else if (flags.tree) js = toTreeJSON(r, t);
      else if (flags.warnings) js = toWarningsJSON(r, t);
      else js = toJSON(r, this);
      if (multiMode) { jsonResults.push(js); return { text: '', exit: exitFor(r) }; }
      return { text: js + '\n', exit: exitFor(r) };
    }

    let text;
    if (flags.short) text = renderShort(r, flags.color);
    else if (flags.tree) text = renderTree(r, flags.color);
    else if (flags.warnings) text = renderWarnings(r, flags.color);
    else text = this.renderStandard(r, flags.color, flags.verbose, t);

    return { text, exit: exitFor(r) };
  }

  processEnvTarget(t, flags, multiMode, jsonResults) {
    const fail = (msg, exit) => ({ text: failure(t, msg, withHint(msg, exit), flags, multiMode, jsonResults), exit });
    let pid;
    if (t.type === 'container') {
      const matches = this.resolveContainer(t.value, flags.exact);
      if (matches.length === 0) return fail(notFoundMessage(t), EXIT.NOT_FOUND);
      if (matches.length > 1) return { text: printContainerMultiMatch(matches, flags.color), exit: EXIT.INVALID_INPUT };
      if (!this.procByPid.has(matches[0].pid)) {
        return fail(`container ${matches[0].name} has no process visible from here`, EXIT.NOT_FOUND);
      }
      pid = matches[0].pid;
    } else {
      const pids = this.resolvePids(t, flags.exact);
      if (pids.length === 0) return fail(notFoundMessage(t), EXIT.NOT_FOUND);
      if (pids.length > 1) {
        return { text: this.printMultiMatch(pids, flags.color, 'witr --pid <pid> --env', allHint(t, flags.exact, true)), exit: EXIT.INVALID_INPUT };
      }
      pid = pids[0];
    }
    const r = this.buildResult(pid);
    if (flags.json) {
      const js = toEnvJSON(r, t);
      if (multiMode) { jsonResults.push(js); return { text: '', exit: EXIT.OK }; }
      return { text: js + '\n', exit: EXIT.OK };
    }
    return { text: renderEnvOnly(r, flags.color), exit: EXIT.OK };
  }

  processContainerTarget(t, flags, multiMode, jsonResults) {
    const matches = this.resolveContainer(t.value, flags.exact);
    if (matches.length === 0) {
      return { text: this.notFound(t, flags, multiMode, jsonResults), exit: EXIT.NOT_FOUND };
    }
    if (matches.length > 1) {
      return { text: printContainerMultiMatch(matches, flags.color), exit: EXIT.INVALID_INPUT };
    }
    return this.renderContainer(matches[0], `container ${matches[0].name}`, t, flags, multiMode, jsonResults);
  }

  // Mirrors analyzeContainer: a container whose main process is visible gets
  // the full analysis of that process, with the container's details;
  // otherwise the runtime's own view of the container.
  renderContainer(match, label, t, flags, multiMode, jsonResults) {
    const proc = this.procByPid.get(match.pid);
    if (!proc) return this.renderSingleContainer(match, label, flags, multiMode, jsonResults);
    const r = this.buildResult(proc.pid);
    const shown = { ...proc, container: formatContainerLine(match) };
    r.process = shown;
    r.ancestry = [...r.ancestry.slice(0, -1), shown];
    r.container = match;
    return this.renderResult(r, t, flags, multiMode, jsonResults);
  }

  renderSingleContainer(match, label, flags, multiMode, jsonResults) {
    // The container's own warnings make it exit 1, as a process's do.
    const exit = containerWarnings(match).length ? EXIT.WARNINGS : EXIT.OK;
    if (flags.json) {
      const js = containerToJSON(label, match, this);
      if (multiMode) { jsonResults.push(js); return { text: '', exit }; }
      return { text: js + '\n', exit };
    }
    // As renderResult: --warnings over --tree over --short.
    if (flags.warnings) return { text: renderContainerWarnings(match, flags.color), exit };
    if (flags.tree) return { text: renderContainerTree(match, flags.color), exit };
    if (flags.short) return { text: renderContainerShort(match, flags.color), exit };
    return { text: renderContainerFallback(label, match, flags.color, flags.verbose, this), exit };
  }

  notFound(t, flags, multiMode, jsonResults) {
    const msg = notFoundMessage(t);
    return failure(t, msg, withHint(msg, EXIT.NOT_FOUND), flags, multiMode, jsonResults);
  }

  printMultiMatch(pids, color, hint, everyHint) {
    let s = 'Multiple matching processes found:\n\n';
    pids.forEach((pid, i) => {
      const p = this.procByPid.get(pid);
      const command = p ? p.command : 'unknown';
      const cmdline = commandLine(p ? p.cmdline : '');
      if (color) {
        s += `[${i + 1}] ${ESC.green}${command}${ESC.reset} (${ESC.dim}pid ${pid}${ESC.reset})\n    ${cmdline}\n`;
      } else {
        s += `[${i + 1}] ${command} (pid ${pid})\n    ${cmdline}\n`;
      }
    });
    s += '\nRe-run with:\n';
    s += `  ${hint}\n`;
    if (everyHint) s += `\nOr explain every match:\n  ${everyHint}\n`;
    return s;
  }

  // ---- standard render (standard.go) -----------------------------------

  renderStandard(r, color, verbose, target) {
    if (r.ancestry.length === 0) return 'No process information available.\n';
    let o = '';
    const proc = r.ancestry[r.ancestry.length - 1];

    // A port's socket-activated service answers it before it starts
    // (standard.go: ResolvedTarget).
    const targetName = r.resolvedTarget || proc.command;
    o += color
      ? `${ESC.blue}Target${ESC.reset}      : ${targetName}\n\n`
      : `Target      : ${targetName}\n\n`;

    // Process line + health/forked tags.
    o += color
      ? `${ESC.blue}Process${ESC.reset}     : ${ESC.green}${proc.command}${ESC.reset} (${ESC.dim}pid ${proc.pid}${ESC.reset})`
      : `Process     : ${proc.command} (pid ${proc.pid})`;
    if (proc.health && proc.health !== 'healthy') {
      o += color ? ` ${ESC.red}[${proc.health}]${ESC.reset}` : ` [${proc.health}]`;
    }
    if (proc.forked === 'forked') {
      o += color ? ` ${ESC.dimYellow}{forked}${ESC.reset}` : ` {forked}`;
    }
    o += '\n';

    if (proc.user && proc.user !== 'unknown') {
      const user = proc.user + integrityNote(proc.integrityLevel);
      o += color ? `${ESC.blue}User${ESC.reset}        : ${user}\n` : `User        : ${user}\n`;
    }
    const security = securityLabel(proc);
    if (security) o += color ? `${ESC.blue}Security${ESC.reset}    : ${security}\n` : `Security    : ${security}\n`;
    if (proc.container) {
      o += color ? `${ESC.blue}Container${ESC.reset}   : ${proc.container}\n` : `Container   : ${proc.container}\n`;
    }
    if (r.container) {
      const c = r.container;
      if (c.image) o += color ? `${ESC.blue}Image${ESC.reset}       : ${c.image}\n` : `Image       : ${c.image}\n`;
      if (c.ports) o += color ? `${ESC.blue}Published${ESC.reset}   : ${c.ports}\n` : `Published   : ${c.ports}\n`;
      o += composeOrigin(c, color);
    }
    if (proc.service) {
      o += color ? `${ESC.blue}Service${ESC.reset}     : ${proc.service}\n` : `Service     : ${proc.service}\n`;
    }

    const cmd = commandLine(proc.cmdline || proc.command);
    o += color ? `${ESC.blue}Command${ESC.reset}     : ${cmd}\n` : `Command     : ${cmd}\n`;

    const [rel, abs] = formatStartedAt(this.startedAtMs(proc), this.now());
    const startVal = abs ? `${rel} (${abs})` : rel;
    o += color ? `${ESC.magenta}Started${ESC.reset}     : ${startVal}\n` : `Started     : ${startVal}\n`;

    const restarts = restartsValue(r.restartCount, r.container ? r.container.restartPolicy : '');
    if (restarts) {
      o += color ? `${ESC.magenta}Restarts${ESC.reset}    : ${restarts}\n` : `Restarts    : ${restarts}\n`;
    }
    if (r.source.details && r.source.details.schedule) {
      const sch = r.source.details.schedule;
      o += color ? `${ESC.magenta}Schedule${ESC.reset}    : ${sch}\n` : `Schedule    : ${sch}\n`;
    }

    // Why It Exists chain.
    o += color ? `\n${ESC.magenta}Why It Exists${ESC.reset} :\n  ` : `\nWhy It Exists :\n  `;
    r.ancestry.forEach((p, i) => {
      const name = chainName(p);
      const gap = parentGap(r.ancestry, i);
      if (color) {
        if (gap) o += `${ESC.dimYellow}${gap}${ESC.reset} ${ESC.magenta}→${ESC.reset} `;
        const nameColor = i === r.ancestry.length - 1 ? ESC.green : '';
        o += `${nameColor}${name}${ESC.reset} (${ESC.dim}pid ${p.pid}${ESC.reset})`;
        if (i < r.ancestry.length - 1) o += ` ${ESC.magenta}→${ESC.reset} `;
      } else {
        if (gap) o += `${gap} → `;
        o += `${name} (pid ${p.pid})`;
        if (i < r.ancestry.length - 1) o += ` → `;
      }
    });
    o += '\n\n';

    // Source.
    const label = r.source.type;
    const name = r.source.name;
    if (name && name !== label) {
      o += color ? `${ESC.cyan}Source${ESC.reset}      : ${name} (${label})\n` : `Source      : ${name} (${label})\n`;
    } else {
      o += color ? `${ESC.cyan}Source${ESC.reset}      : ${label}\n` : `Source      : ${label}\n`;
    }
    if (r.source.description) {
      o += color ? `${ESC.cyan}Description${ESC.reset} : ${r.source.description}\n` : `Description : ${r.source.description}\n`;
    }
    if (r.source.unitFile) {
      let ul = 'Unit File';
      if (label === 'launchd') ul = 'Plist File';
      else if (label === 'windows_service') ul = 'Registry Key';
      else if (label === 'bsdrc') ul = 'Rc Script';
      const pad = ul.length < 12 ? ' '.repeat(12 - ul.length) : ' ';
      o += color ? `${ESC.cyan}${ul}${ESC.reset}${pad}: ${r.source.unitFile}\n` : `${ul}${pad}: ${r.source.unitFile}\n`;
    }
    // Source details (a launchd job's type, triggers and KeepAlive), before
    // Logs; the plist is the Plist File line already.
    const details = r.source.details || {};
    for (const [key, dl] of [['type', 'Type'], ['plist', 'Plist'], ['triggers', 'Trigger'], ['keepalive', 'KeepAlive']]) {
      const val = details[key];
      if (val === undefined || (key === 'plist' && val === r.source.unitFile)) continue;
      const lbl = ' '.repeat(14) + dl;
      o += color ? `${ESC.dim}${lbl}${ESC.reset} : ${val}\n` : `${lbl} : ${val}\n`;
    }
    o += logsLine(sourceLogs(r), color);

    // Context group.
    if (proc.workingDir && proc.workingDir !== 'unknown') {
      o += color ? `\n${ESC.cyan}Working Dir${ESC.reset} : ${proc.workingDir}\n` : `\nWorking Dir : ${proc.workingDir}\n`;
    }
    if (proc.gitRepo) {
      // Mirrors gitCheckout: the branch, or the commit of a detached HEAD.
      const at = proc.gitBranch || (proc.gitCommit && proc.gitCommit.length >= 7 ? `detached at ${proc.gitCommit.slice(0, 7)}` : '');
      if (at) {
        o += color ? `${ESC.cyan}Git Repo${ESC.reset}    : ${proc.gitRepo} (${at})\n` : `Git Repo    : ${proc.gitRepo} (${at})\n`;
      } else {
        o += color ? `${ESC.cyan}Git Repo${ESC.reset}    : ${proc.gitRepo}\n` : `Git Repo    : ${proc.gitRepo}\n`;
      }
    }

    // Sockets.
    const rows = socketRows(proc.sockets || []);
    rows.forEach((s, i) => {
      if (i >= MAX_DISPLAY_ITEMS) return;
      const line = formatSocket(s);
      if (i === 0) o += color ? `${ESC.green}Sockets${ESC.reset}     : ${line}\n` : `Sockets     : ${line}\n`;
      else o += `              ${line}\n`;
    });
    if (rows.length > MAX_DISPLAY_ITEMS) {
      o += `              ... and ${rows.length - MAX_DISPLAY_ITEMS} more\n`;
    }

    // Warnings.
    if (r.warnings.length > 0) {
      o += color ? `\n${ESC.red}Warnings${ESC.reset}    :\n` : `\nWarnings    :\n`;
      for (const w of r.warnings) o += `  • ${w}\n`;
    }

    if (verbose) o += this.renderVerbose(r, proc, color, target);
    return o;
  }

  renderVerbose(r, proc, color, target) {
    let o = '\n';

    if (proc.memory && (proc.memory.vms > 0 || proc.memory.rss > 0)) {
      o += color ? `\n${ESC.green}Memory${ESC.reset}:\n` : `\nMemory:\n`;
      if (proc.memory.vms > 0) o += `  Virtual  : ${formatBytes(proc.memory.vms)}\n`;
      o += `  Resident : ${formatBytes(proc.memory.rss)}\n`;
      if (proc.memory.shared > 0) o += `  Shared   : ${formatBytes(proc.memory.shared)}\n`;
      if (proc.memory.text > 0) o += `  Code     : ${formatBytes(proc.memory.text)}\n`;
      if (proc.memory.data > 0) o += `  Data     : ${formatBytes(proc.memory.data)}\n`;
      if (proc.memory.dirty > 0) o += `  Dirty    : ${formatBytes(proc.memory.dirty)}\n`;
    }

    if (proc.io && (proc.io.readBytes > 0 || proc.io.writeBytes > 0)) {
      o += color ? `\n${ESC.green}I/O Statistics${ESC.reset}:\n` : `\nI/O Statistics:\n`;
      if (proc.io.readBytes > 0) o += `  Read  : ${formatBytes(proc.io.readBytes)}${ioOps(proc.io.readOps)}\n`;
      if (proc.io.writeBytes > 0) o += `  Write : ${formatBytes(proc.io.writeBytes)}${ioOps(proc.io.writeOps)}\n`;
    }

    // File context: open files + locks. "Open Files" comes from the file
    // context (openFiles/fileLimit), distinct from the fd list below — matching
    // witr's model.FileContext vs model.Process.FDCount.
    const locked = proc.lockedFiles || [];
    if (proc.openFiles > 0 && proc.fileLimitUnknown) {
      // The process's own limit can't be read (macOS): the count alone.
      o += color ? `\n${ESC.green}Open Files${ESC.reset}  : ${proc.openFiles}\n` : `\nOpen Files  : ${proc.openFiles}\n`;
    } else if (proc.openFiles > 0 && !proc.fileLimit) {
      o += color ? `\n${ESC.green}Open Files${ESC.reset}  : ${proc.openFiles} of unlimited\n` : `\nOpen Files  : ${proc.openFiles} of unlimited\n`;
    } else if (proc.openFiles > 0 && proc.fileLimit > 0) {
      const pct = (proc.openFiles / proc.fileLimit) * 100;
      if (color && pct > 80) {
        o += `\n${ESC.red}Open Files${ESC.reset}  : ${ESC.dimYellow}${proc.openFiles} of ${proc.fileLimit} (${pct.toFixed(0)}%)${ESC.reset}\n`;
      } else {
        o += color
          ? `\n${ESC.green}Open Files${ESC.reset}  : ${proc.openFiles} of ${proc.fileLimit} (${pct.toFixed(0)}%)\n`
          : `\nOpen Files  : ${proc.openFiles} of ${proc.fileLimit} (${pct.toFixed(0)}%)\n`;
      }
    }
    if (locked.length > 0) {
      o += color ? `${ESC.green}Locks${ESC.reset}       : ${locked[0]}\n` : `Locks       : ${locked[0]}\n`;
      for (let i = 1; i < locked.length; i++) {
        if (i >= MAX_DISPLAY_ITEMS) { o += `              ... and ${locked.length - i} more\n`; break; }
        o += `              ${locked[i]}\n`;
      }
    }
    if (proc.lockNote) {
      if (locked.length > 0) o += `              ${proc.lockNote}\n`;
      else o += color ? `${ESC.green}Locks${ESC.reset}       : ${proc.lockNote}\n` : `Locks       : ${proc.lockNote}\n`;
    }

    if (proc.fdCount > 0) {
      // fdSummary: the count alone where the limit can't be read (macOS).
      const fds = proc.fdLimitUnknown ? String(proc.fdCount) : proc.fdLimit ? proc.fdCount + '/' + proc.fdLimit : proc.fdCount + '/unlimited';
      o += color
        ? `\n${ESC.green}File Descriptors${ESC.reset}: ${fds}\n`
        : `\nFile Descriptors: ${fds}\n`;
    }

    // Socket state — only for port queries.
    if (target && target.type === 'port') {
      const info = this.socketInfoFor(proc, parseInt(target.value, 10));
      if (info) {
        o += color ? `${ESC.green}Socket${ESC.reset}      : ${info.state}\n` : `Socket      : ${info.state}\n`;
        if (info.explanation) o += `              ${info.explanation}\n`;
        if (info.workaround) o += color ? `              ${ESC.dimYellow}${info.workaround}${ESC.reset}\n` : `              ${info.workaround}\n`;
      }
    }

    if (proc.threadCount > 1) {
      o += color ? `\n${ESC.green}Threads${ESC.reset}: ${proc.threadCount}\n` : `\nThreads: ${proc.threadCount}\n`;
    }

    if (r.children.length > 0) {
      o += '\n';
      o += printChildren(proc, r.children, color);
    }
    return o;
  }

  socketInfoFor(proc, port) {
    const override = (this.world.socketOverrides || {})[String(port)];
    if (override) return override;
    const s = (proc.sockets || []).find((x) => x.port === port);
    if (!s) return null;
    return { state: displayState(s.state), explanation: '', workaround: '' };
  }

  // ---- witr all (internal/app/all.go, pipeline/all.go) -----------------

  // runAll explains every process of the world, or every one matching the
  // filters, in the view the flags pick. version names the witr in --json.
  runAll(parsed, version) {
    const { targets, flags, filters } = parsed;
    const view = allView(flags);
    let spec;
    try {
      spec = allSpec(targets, flags, filters, this.now());
    } catch (e) {
      if (!flags.json) return { text: `Error: ${e.message}\n`, exit: EXIT.INVALID_INPUT };
      // As allFailed: with --json, the wrapper with the reason in Errors.
      const failed = {
        capturedAt: this.now(), hostname: this.world.hostname, version: version || '', total: 0,
        filters: null, results: [], errors: [e.target ? { target: e.target, error: e.message } : { error: e.message }],
      };
      return { text: allToJSON(failed, view, this) + '\n', exit: EXIT.INVALID_INPUT };
    }
    const snap = this.analyzeAll(spec, view);
    snap.version = version || '';

    let text;
    if (flags.json) text = allToJSON(snap, view, this) + '\n';
    else text = renderAll(snap, { view, verbose: flags.verbose, color: flags.color }, this);

    const exit = spec.hasTargets && snap.targeted === 0 ? EXIT.NOT_FOUND : EXIT.OK;
    return { text, exit };
  }

  // analyzeAll mirrors resolveAllTargets and pipeline.AnalyzeAll on the world.
  analyzeAll(spec, view) {
    const procs = [...this.world.processes].sort((a, b) => a.pid - b.pid);
    const snap = {
      capturedAt: this.now(), hostname: this.world.hostname, total: procs.length,
      filters: spec.record, results: [], errors: [], targeted: 0,
    };
    const fail = (type, value, error) => ({ target: { type, value }, error });

    let allowed = null;
    const hidden = [];
    if (spec.hasTargets) {
      allowed = new Set();
      for (const name of spec.names) {
        const hits = this.resolveName(name, spec.exact);
        if (hits.length === 0) snap.errors.push(fail('name', name, notFoundMessage({ type: 'name', value: name })));
        hits.forEach((pid) => allowed.add(pid));
      }
      for (const pid of spec.pids) {
        if (!this.procByPid.has(pid)) snap.errors.push(fail('pid', String(pid), `process ${pid} does not exist`));
        allowed.add(pid);
      }
      const containerTargets = [];
      for (const port of spec.ports) {
        const hits = procs.filter((p) => (p.sockets || []).some((s) => s.port === port && listeningSocket(s)));
        if (hits.length === 0) {
          // As with witr --port, a port only a container publishes stands
          // for that container.
          const c = this.resolveContainerByPort(port);
          if (c) containerTargets.push({ match: c, target: { type: 'port', value: String(port) } });
          else snap.errors.push(fail('port', String(port), notFoundMessage({ type: 'port', value: port })));
        }
        hits.forEach((p) => allowed.add(p.pid));
      }
      for (const file of spec.files) {
        const pid = this.resolveFile(file);
        if (pid == null) snap.errors.push(fail('file', file, notFoundMessage({ type: 'file', value: file })));
        else allowed.add(pid);
      }
      for (const q of spec.containers) {
        const matches = this.resolveContainer(q, spec.exact);
        if (matches.length === 0) snap.errors.push(fail('container', q, notFoundMessage({ type: 'container', value: q })));
        for (const m of matches) containerTargets.push({ match: m, target: { type: 'container', value: q } });
      }
      for (const { match: m, target } of containerTargets) {
        const inside = procs.filter((p) => p.containerId && p.containerId === m.id);
        if (inside.length === 0) {
          const name = m.name || shortContainerID(m.id);
          hidden.push(target.type === 'port'
            ? fail('port', target.value, `port ${target.value} is published by container ${name}, whose processes aren't visible from here; witr --port ${target.value} shows the container`)
            : fail('container', name, `container ${name} has no process visible from here; witr --container ${name} shows the container`));
        }
        inside.forEach((p) => allowed.add(p.pid));
      }
    }
    snap.errors.push(...hidden);

    let unknownOwners = 0;
    for (const p of procs) {
      if (allowed && !allowed.has(p.pid)) continue;
      snap.targeted++;
      const r = this.buildResult(p.pid);
      if (spec.filter.users.length > 0 && (!r.process.user || r.process.user === 'unknown')) unknownOwners++;
      if (!matchFilter(spec.filter, r, this)) continue;
      snap.results.push(r);
    }
    // As unmatchableNotes. The playground has no user database, so a name
    // no process here runs as counts as no user on this system.
    snap.notes = [];
    for (const u of spec.filter.users) {
      if (/^[+-]?\d+$/.test(u) || procs.some((p) => matchUser([u], p.user || ''))) continue;
      snap.notes.push(`--user ${JSON.stringify(u)}: no such user on this system`);
    }
    for (const pid of spec.filter.parents) {
      if (!this.procByPid.has(pid)) snap.notes.push(`--parent ${pid}: no such process is running`);
    }
    if (unknownOwners > 0) {
      // As unknownOwnersNote, for a user without root (the playground's).
      snap.notes.push(unknownOwners === 1
        ? "the owner of 1 process couldn't be read, so --user can't match it; run witr with sudo to include it"
        : `the owners of ${unknownOwners} processes couldn't be read, so --user can't match them; run witr with sudo to include them`);
    }
    return snap;
  }
}

function exitFor(r) {
  if (r.source.type === 'unknown') return EXIT.CAUSE_UNKNOWN;
  return r.warnings && r.warnings.length > 0 ? EXIT.WARNINGS : EXIT.OK;
}

// ---- short / tree / children / env (short.go, tree.go, children.go) -----

// parentGap mirrors output.ParentGap: the placeholder shown just above
// chain[i] when the process that started it has exited.
function parentGap(chain, i) {
  const p = chain[i];
  if (!p.parentExited) return '';
  if (i === 0 && p.ppid > 0) return `? (parent pid ${p.ppid} exited)`;
  return '? (original parent exited)';
}

function chainName(p) {
  if (p.command) return p.command;
  if (p.cmdline) return p.cmdline;
  return '(unknown)';
}

function renderShort(r, color) {
  let o = '';
  r.ancestry.forEach((proc, i) => {
    if (i > 0) o += color ? `${ESC.magenta} → ${ESC.reset}` : ` → `;
    const gap = parentGap(r.ancestry, i);
    if (gap) o += color ? `${ESC.dimYellow}${gap}${ESC.reset}${ESC.magenta} → ${ESC.reset}` : `${gap} → `;
    if (color) {
      const nameColor = i === r.ancestry.length - 1 ? ESC.green : '';
      o += `${nameColor}${chainName(proc)}${ESC.reset} (${ESC.dim}pid ${proc.pid}${ESC.reset})`;
    } else {
      o += `${chainName(proc)} (pid ${proc.pid})`;
    }
  });
  return o + '\n';
}

function renderTree(r, color) {
  let o = '';
  const chain = r.ancestry;
  let depth = 0;
  const branch = () => {
    if (depth > 0) {
      const indent = '  '.repeat(depth);
      o += color ? `${indent}${ESC.magenta}└─ ${ESC.reset}` : `${indent}└─ `;
    }
    depth++;
  };
  chain.forEach((proc, i) => {
    const gap = parentGap(chain, i);
    if (gap) {
      branch();
      o += color ? `${ESC.dimYellow}${gap}${ESC.reset}\n` : `${gap}\n`;
    }
    branch();
    if (color) {
      const cmdColor = i === chain.length - 1 ? ESC.green : '';
      o += `${cmdColor}${chainName(proc)}${ESC.reset} (${ESC.dim}pid ${proc.pid}${ESC.reset})\n`;
    } else {
      o += `${chainName(proc)} (pid ${proc.pid})\n`;
    }
  });

  const children = r.children;
  if (children.length === 0) return o;
  const baseIndent = '  '.repeat(depth);
  const limit = 10;
  const count = children.length;
  for (let i = 0; i < children.length; i++) {
    if (i >= limit) {
      const remaining = count - limit;
      o += color ? `${baseIndent}${ESC.magenta}└─ ${ESC.reset}... and ${remaining} more\n` : `${baseIndent}└─ ... and ${remaining} more\n`;
      break;
    }
    const isLast = i === count - 1 || (i === limit - 1 && count <= limit);
    const connector = isLast ? '└─ ' : '├─ ';
    const child = children[i];
    if (color) {
      o += `${baseIndent}${ESC.magenta}${connector}${ESC.reset}${chainName(child)} (${ESC.dim}pid ${child.pid}${ESC.reset})\n`;
    } else {
      o += `${baseIndent}${connector}${chainName(child)} (pid ${child.pid})\n`;
    }
  }
  return o;
}

function printChildren(root, children, color) {
  let o = '';
  const rootName = root.command || root.cmdline || 'unknown';
  o += color
    ? `${ESC.green}Children${ESC.reset} of ${rootName} (${ESC.dim}pid ${root.pid}${ESC.reset}):\n`
    : `Children of ${rootName} (pid ${root.pid}):\n`;
  if (children.length === 0) {
    return o + (color ? `${ESC.green}No child processes found.${ESC.reset}\n` : `No child processes found.\n`);
  }
  const limit = 10;
  const count = children.length;
  for (let i = 0; i < children.length; i++) {
    if (i >= limit) {
      const remaining = count - limit;
      o += color ? `  ${ESC.magenta}└─ ${ESC.reset}... and ${remaining} more\n` : `  └─ ... and ${remaining} more\n`;
      break;
    }
    const isLast = i === count - 1 || (i === limit - 1 && count <= limit);
    const connector = isLast ? '└─ ' : '├─ ';
    const child = children[i];
    const childName = child.command || child.cmdline || 'unknown';
    o += color
      ? `  ${ESC.magenta}${connector}${ESC.reset}${childName} (${ESC.dim}pid ${child.pid}${ESC.reset})\n`
      : `  ${connector}${childName} (pid ${child.pid})\n`;
  }
  return o;
}

function renderWarnings(r, color) {
  let o = '';
  const proc = r.ancestry.length > 0 ? r.ancestry[r.ancestry.length - 1] : r.process;
  if (color) {
    o += `${ESC.blue}Process${ESC.reset}     : ${ESC.green}${proc.command}${ESC.reset} (${ESC.dim}pid ${proc.pid}${ESC.reset})\n`;
    o += `${ESC.blue}Command${ESC.reset}     : ${commandLine(proc.cmdline || proc.command)}\n`;
  } else {
    o += `Process     : ${proc.command} (pid ${proc.pid})\n`;
    o += `Command     : ${commandLine(proc.cmdline || proc.command)}\n`;
  }
  if (r.warnings.length === 0) {
    return o + (color ? `${ESC.red}Warnings${ESC.reset}    : ${ESC.green}No warnings.${ESC.reset}\n` : `Warnings    : No warnings.\n`);
  }
  o += color ? `${ESC.red}Warnings${ESC.reset}    :\n` : `Warnings    :\n`;
  for (const w of r.warnings) o += `  • ${w}\n`;
  return o;
}

function renderEnvOnly(r, color) {
  let o = '';
  const proc = r.ancestry.length > 0 ? r.ancestry[r.ancestry.length - 1] : r.process;
  const name = proc.command;
  if (color) {
    o += `${ESC.blue}Process${ESC.reset}     : ${ESC.green}${name}${ESC.reset} (${ESC.dim}pid ${r.process.pid}${ESC.reset})\n`;
  } else {
    o += `Process     : ${name} (pid ${r.process.pid})\n`;
  }
  o += color ? `${ESC.blue}Command${ESC.reset}     : ${commandLine(r.process.cmdline)}\n` : `Command     : ${commandLine(r.process.cmdline)}\n`;
  const env = r.process.env || [];
  if (env.length > 0) {
    o += color ? `${ESC.blue}Environment${ESC.reset} :\n` : `Environment :\n`;
    for (const e of env) o += `  ${e}\n`;
  } else {
    o += color
      ? `${ESC.blue}Environment${ESC.reset} : ${ESC.red}No environment variables found.${ESC.reset}\n`
      : `Environment : No environment variables found.\n`;
  }
  return o;
}

// ---- container renders (docker.go) -----------------------------------

// containerLogsCommand mirrors model.ContainerLogsCommand.
function containerLogsCommand(runtime, name, id) {
  id = shortContainerID(id || '');
  name = name || id;
  switch (runtime) {
    case 'docker': case 'podman': case 'nerdctl':
      return name ? `${runtime} logs ${name}` : '';
    case 'container':
      return name ? `container logs ${name}` : '';
    case 'k8s': case 'crictl':
      return id ? `crictl logs ${id}` : '';
  }
  return '';
}

// sourceLogs is Source.Logs: a container's comes from its runtime, as in
// pipeline.AnalyzePID; other sources carry it.
function sourceLogs(r) {
  if (r.source.type === 'container') {
    return r.container ? containerLogsCommand(r.container.runtime, r.container.name, r.container.id) : '';
  }
  return r.source.logs || '';
}

function logsLine(logs, color) {
  if (!logs) return '';
  return color ? `${ESC.cyan}Logs${ESC.reset}        : ${logs}\n` : `Logs        : ${logs}\n`;
}

function containerSourceLabel(m) {
  if (m.runtime === 'docker' && m.composeProject && m.composeService) {
    return `docker-compose: ${m.composeProject}/${m.composeService}`;
  }
  return m.runtime || 'container';
}

function containerChain(m) {
  const runtime = m.runtime || 'container';
  const segs = [runtime];
  if (m.composeProject) segs.push(`${m.composeProject} (docker-compose)`);
  segs.push(m.name);
  return segs;
}

function containerStateTag(m) {
  const state = (m.state || '').toLowerCase();
  const health = (m.health || '').toLowerCase();
  if (health && health !== 'healthy') return health;
  if (health === 'healthy') return 'healthy';
  if (state && state !== 'running') return state;
  return '';
}

// commandLine mirrors output.CommandLine: a command line cut after 1000
// characters, saying how many more there are.
function commandLine(s) {
  const chars = [...(s || '')];
  if (chars.length <= 1000) return s || '';
  return `${chars.slice(0, 1000).join('')} … (${chars.length - 1000} more characters)`;
}

// shortContainerID mirrors model.ShortContainerID: only a hexadecimal ID is
// cut to 12 characters; other runtimes' IDs are names or jail numbers.
function shortContainerID(id) {
  return id && id.length > 12 && /^[0-9a-fA-F]+$/.test(id) ? id.slice(0, 12) : id;
}

function renderContainerFallback(label, m, color, verbose, engine) {
  let o = '';
  o += color ? `${ESC.blue}Target${ESC.reset}      : ${label}\n\n` : `Target      : ${label}\n\n`;
  const id = shortContainerID(m.id);
  o += color
    ? `${ESC.blue}Container${ESC.reset}   : ${ESC.green}${m.name}${ESC.reset} (${ESC.dim}id ${id}${ESC.reset})`
    : `Container   : ${m.name} (id ${id})`;
  const tag = containerStateTag(m);
  if (tag) {
    const c = tag === 'healthy' ? ESC.green : ESC.red;
    o += color ? ` ${c}[${tag}]${ESC.reset}` : ` [${tag}]`;
  }
  o += '\n';
  if (m.image) o += color ? `${ESC.blue}Image${ESC.reset}       : ${m.image}\n` : `Image       : ${m.image}\n`;
  o += composeOrigin(m, color);
  if (m.command) o += color ? `${ESC.blue}Command${ESC.reset}     : ${commandLine(m.command)}\n` : `Command     : ${commandLine(m.command)}\n`;
  if (m.startedAgo != null) {
    const [rel, abs] = formatStartedAt(engine.now() - m.startedAgo * 1000, engine.now());
    o += color ? `${ESC.magenta}Started${ESC.reset}     : ${rel} (${abs})\n` : `Started     : ${rel} (${abs})\n`;
  }
  if (m.createdAgo != null && m.createdAgo !== m.startedAgo) {
    const [, abs] = formatStartedAt(engine.now() - m.createdAgo * 1000, engine.now());
    o += color ? `${ESC.blue}Created${ESC.reset}     : ${abs}\n` : `Created     : ${abs}\n`;
  }
  const restarts = restartsValue(m.restartCount || 0, m.restartPolicy);
  if (restarts) o += color ? `${ESC.magenta}Restarts${ESC.reset}    : ${restarts}\n` : `Restarts    : ${restarts}\n`;
  if (m.networks) o += color ? `${ESC.blue}Network${ESC.reset}     : ${m.networks}\n` : `Network     : ${m.networks}\n`;

  o += color ? `\n${ESC.magenta}Why It Exists${ESC.reset} :\n  ` : `\nWhy It Exists :\n  `;
  o += chainInline(containerChain(m), color) + '\n';

  o += color ? `\n${ESC.cyan}Source${ESC.reset}      : ${containerSourceLabel(m)}\n` : `\nSource      : ${containerSourceLabel(m)}\n`;
  o += logsLine(containerLogsCommand(m.runtime, m.name, m.id), color);

  if (m.ports) o += containerSockets(m.ports, color);

  const warnings = containerWarnings(m);
  if (warnings.length) {
    o += color ? `\n${ESC.red}Warnings${ESC.reset}    :\n` : `\nWarnings    :\n`;
    for (const w of warnings) o += `  • ${w}\n`;
  }

  if (verbose && m.mounts) {
    o += color ? `\n${ESC.blue}Mounts${ESC.reset}      : ${m.mounts}\n` : `\nMounts      : ${m.mounts}\n`;
  }

  o += color
    ? `\n${ESC.dimYellow}Note${ESC.reset}        : The owning process is not visible in this environment.\n`
    : `\nNote        : The owning process is not visible in this environment.\n`;
  return o;
}

// containerWarnings mirrors source.ContainerWarnings: a container's own
// warnings, for the view shown when its processes aren't visible.
function containerWarnings(m) {
  const w = [];
  if ((m.restartCount || 0) > 5) w.push(`Container has restarted ${m.restartCount} times`);
  if ((m.runtime === 'docker' || m.runtime === 'podman') && !m.health) w.push('Container has no healthcheck configured');
  return w;
}

// integrityNote and securityLabel mirror the output helpers of the same name.
function integrityNote(level) {
  if (!level || level === 'Medium') return '';
  if (level === 'High') return ' (elevated)';
  return ` (${level.toLowerCase()} integrity)`;
}

function securityLabel(p) {
  if (!p.securityLabel || p.securityLabel.includes('unconfined')) return '';
  return p.securityModule ? `${p.securityModule} ${p.securityLabel}` : p.securityLabel;
}

// restartsValue mirrors output.restartsValue: a restart count, with a
// container's restart policy when it has one.
function restartsValue(count, policy) {
  const p = policy === 'no' ? '' : policy || '';
  if (p) return `${count} (policy: ${p})`;
  if (count > 0) return String(count);
  return '';
}

// composeOrigin mirrors printComposeOrigin: where a Compose-managed
// container was defined on the host.
function composeOrigin(m, color) {
  let o = '';
  if (m.composeConfigFile) o += color ? `${ESC.blue}Compose File${ESC.reset}: ${m.composeConfigFile}\n` : `Compose File: ${m.composeConfigFile}\n`;
  if (m.composeWorkingDir) o += color ? `${ESC.blue}Compose Dir${ESC.reset} : ${m.composeWorkingDir}\n` : `Compose Dir : ${m.composeWorkingDir}\n`;
  return o;
}

// formatContainerLine mirrors output.FormatContainerLine, the Container line
// of a process reached through its container.
function formatContainerLine(m) {
  let s = m.runtime ? `${m.runtime}: ${m.name}` : m.name;
  const id = shortContainerID(m.id);
  if (id) s += ` (id ${id})`;
  const tag = containerStateTag(m);
  if (tag) s += ` [${tag}]`;
  return s;
}

// failure mirrors app.reportFailure: JSON gets the {Target, Error} entry with
// brief; text gets full, the message with its next step, in the target's
// section when there are several (one target's goes to stderr, which the
// playground shows in the same place).
function failure(t, brief, full, flags, multiMode, jsonResults) {
  if (flags.json) {
    jsonResults.push(jsonErrorEntry(t, brief));
    return '';
  }
  return (multiMode ? 'Error: ' : '') + full + '\n';
}

// withHint mirrors app.withHint: the next step for a failure, by exit code.
export function withHint(msg, exit) {
  if (exit === EXIT.NOT_FOUND) {
    return `${msg}\n\nNo matching process or service found. Please check your query or try a different name/port/PID.\nFor usage and options, run: witr --help`;
  }
  return `${msg}\n\nFor usage and options, run: witr --help`;
}

// targetValueError mirrors target.Validate: a value that isn't empty or only
// spaces, a positive PID, a port from 1 to 65535, read as strconv.Atoi reads
// them (an optional sign, ASCII digits, within 64 bits); "" when the value is
// fine.
export function targetValueError(t) {
  const raw = String(t.value);
  const v = raw.trim();
  if (v === '') return `invalid ${t.type}: must not be empty`;
  if (t.type !== 'pid' && t.type !== 'port') return '';
  let n = null;
  if (/^[+-]?[0-9]+$/.test(v)) {
    const big = BigInt(v);
    if (big <= 9223372036854775807n && big >= -9223372036854775808n) n = big;
  }
  if (t.type === 'pid') {
    if (n === null) return 'invalid pid';
    if (n <= 0n) return 'invalid pid: must be a positive integer';
  } else {
    if (n === null) return 'invalid port';
    if (n < 1n || n > 65535n) return 'invalid port: must be between 1 and 65535';
  }
  return '';
}

function notFoundMessage(t) {
  switch (t.type) {
    case 'pid': return `process ${t.value} does not exist`;
    case 'port': return `no process listening on port ${t.value}`;
    case 'file': return `no process found holding file: ${t.value}`;
    case 'container': return `no container found matching "${t.value}"`;
    default: return `no running process or service named "${t.value}"`;
  }
}

function containerSockets(ports, color) {
  let o = '';
  ports.split(', ').forEach((e, i) => {
    const safe = e.trim();
    if (i === 0) o += color ? `${ESC.green}Sockets${ESC.reset}     : ${safe}\n` : `Sockets     : ${safe}\n`;
    else o += `              ${safe}\n`;
  });
  return o;
}

function chainInline(segs, color) {
  let o = '';
  segs.forEach((s, i) => {
    if (i > 0) o += color ? ` ${ESC.magenta}→${ESC.reset} ` : ` → `;
    if (i === segs.length - 1 && color) o += `${ESC.green}${s}${ESC.reset}`;
    else o += s;
  });
  return o;
}

function renderContainerShort(m, color) {
  return chainInline(containerChain(m), color) + '\n';
}

function renderContainerTree(m, color) {
  let o = '';
  const segs = containerChain(m);
  segs.forEach((s, i) => {
    const indent = '  '.repeat(i);
    if (i === 0 && color && segs.length === 1) o += `${ESC.green}${s}${ESC.reset}\n`;
    else if (i === 0) o += `${s}\n`;
    else if (i === segs.length - 1 && color) o += `${indent}${ESC.magenta}└─ ${ESC.green}${s}${ESC.reset}\n`;
    else if (color) o += `${indent}${ESC.magenta}└─ ${ESC.reset}${s}\n`;
    else o += `${indent}└─ ${s}\n`;
  });
  return o;
}

function renderContainerWarnings(m, color) {
  let o = color ? `${ESC.blue}Container${ESC.reset}   : ${ESC.green}${m.name}${ESC.reset}\n` : `Container   : ${m.name}\n`;
  const warnings = containerWarnings(m);
  if (!warnings.length) {
    return o + (color
      ? `${ESC.red}Warnings${ESC.reset}    : ${ESC.green}No warnings (workload process not visible).${ESC.reset}\n`
      : `Warnings    : No warnings (workload process not visible).\n`);
  }
  o += color ? `${ESC.red}Warnings${ESC.reset}    :\n` : `Warnings    :\n`;
  for (const w of warnings) o += `  • ${w}\n`;
  return o;
}

// ---- JSON (json.go, docker.go) ---------------------------------------

function toJSON(r, engine) {
  // Mirrors the shape of a marshalled model.Result closely enough for the demo.
  const obj = {
    Target: { Type: r.target._targetType || 'name', Value: r.target.command },
    Process: {
      PID: r.process.pid, PPID: r.process.ppid, Command: r.process.command,
      Cmdline: r.process.cmdline || '', User: r.process.user || '',
      // Left out when unknown, as model.Process's omitzero does.
      ...(r.process.startedAgo != null ? { StartedAt: formatStartedAt(engine.now() - r.process.startedAgo * 1000, engine.now())[1] } : {}),
      WorkingDir: r.process.workingDir || '', GitRepo: r.process.gitRepo || '',
      GitBranch: r.process.gitBranch || '',
      ...(r.process.gitCommit ? { GitCommit: r.process.gitCommit } : {}),
    },
    Ancestry: r.ancestry.map(shortEntry),
    Source: { Type: r.source.type, Name: r.source.name || '', Description: r.source.description || '', Logs: sourceLogs(r) },
    Warnings: r.warnings || [],
  };
  if (r.container) {
    const c = r.container;
    obj.Container = {
      Runtime: c.runtime, ID: c.id, Name: c.name, Image: c.image || '', Command: c.command || '',
      State: c.state || '', Status: c.status || '', Health: c.health || '',
      Networks: c.networks || '', Mounts: c.mounts || '', Ports: c.ports || '',
    };
    for (const k of ['composeProject', 'composeService', 'composeConfigFile', 'composeWorkingDir']) {
      if (c[k]) obj.Container[k[0].toUpperCase() + k.slice(1)] = c[k];
    }
  }
  return JSON.stringify(obj, null, 2);
}

// shortEntry mirrors the short/tree JSON process, which keeps the PPID where
// the process that started it has exited.
function shortEntry(p) {
  const e = { PID: p.pid, Command: p.command };
  if (p.parentExited) {
    e.PPID = p.ppid;
    e.ParentExited = true;
  }
  return e;
}

// targetEntry mirrors output.targetOf: the target a main-command result
// answers, for its JSON; witr all passes none.
function targetEntry(t) {
  return t ? { Target: { Type: t.type, Value: String(t.value) } } : {};
}

function toShortJSON(r, t) {
  const list = r.ancestry.map(shortEntry);
  if (t && list.length > 0) Object.assign(list[list.length - 1], targetEntry(t));
  return JSON.stringify(list, null, 2);
}

function toTreeJSON(r, t) {
  const obj = { ...targetEntry(t), Ancestry: r.ancestry.map(shortEntry) };
  if (r.children.length > 0) obj.Children = r.children.map(shortEntry);
  return JSON.stringify(obj, null, 2);
}

function toWarningsJSON(r, t) {
  const proc = r.ancestry.length > 0 ? r.ancestry[r.ancestry.length - 1] : r.process;
  return JSON.stringify({
    ...targetEntry(t), PID: r.process.pid, Process: proc.command,
    Command: r.process.cmdline || r.process.command, Warnings: r.warnings || [],
  }, null, 2);
}

function toEnvJSON(r, t) {
  const proc = r.ancestry.length > 0 ? r.ancestry[r.ancestry.length - 1] : r.process;
  return JSON.stringify({
    ...targetEntry(t), PID: r.process.pid, Process: proc.command,
    Command: r.process.cmdline || '', Env: r.process.env || [],
  }, null, 2);
}

function containerToJSON(label, m, engine) {
  const obj = {
    Target: label, Runtime: m.runtime, ContainerID: m.id, ContainerName: m.name,
    Image: m.image, Command: m.command, State: m.state, Status: m.status, Health: m.health,
    CreatedAt: m.createdAgo != null ? rfc3339(engine.now() - m.createdAgo * 1000) : '',
    StartedAt: m.startedAgo != null ? rfc3339(engine.now() - m.startedAgo * 1000) : '',
    Networks: m.networks, Mounts: m.mounts, Ports: m.ports,
    ComposeProject: m.composeProject, ComposeService: m.composeService,
    ComposeConfigFile: m.composeConfigFile, ComposeWorkingDir: m.composeWorkingDir,
    Source: containerSourceLabel(m), Logs: containerLogsCommand(m.runtime, m.name, m.id), Chain: containerChain(m),
    Warnings: containerWarnings(m).length ? containerWarnings(m) : null,
    Note: 'The owning process is not visible in this environment. This is common when the runtime runs in a separate namespace (e.g., Docker Desktop, WSL2 distro, macOS VM).',
  };
  // Drop empty optional fields to mirror `json:",omitempty"`.
  for (const k of ['Command', 'State', 'Status', 'Health', 'CreatedAt', 'StartedAt', 'Networks', 'Mounts', 'Ports', 'ComposeProject', 'ComposeService', 'ComposeConfigFile', 'ComposeWorkingDir']) {
    if (!obj[k]) delete obj[k];
  }
  return JSON.stringify(obj, null, 2);
}

// rfc3339 formats a time as Go's time.RFC3339Nano does in UTC, the
// playground's zone: no fraction when it is zero.
function rfc3339(ms) {
  return new Date(ms).toISOString().replace(/\.000Z$/, 'Z').replace(/(\.\d*?)0+Z$/, '$1Z');
}

function jsonErrorEntry(t, msg) {
  return JSON.stringify({ Target: { Type: t.type, Value: t.value }, Error: msg }, null, 2);
}

// ---- dividers / multi-match containers (app.go) ----------------------

function targetLabel(t) {
  switch (t.type) {
    case 'pid': return `pid: ${t.value}`;
    case 'port': return `port: ${t.value}`;
    case 'file': return `file: ${t.value}`;
    case 'container': return `container: ${t.value}`;
    default: return `name: ${t.value}`;
  }
}

function printDivider(t, color, needsNewline) {
  const label = targetLabel(t);
  let o = '';
  if (needsNewline) o += '\n';
  o += color ? `${ESC.cyan}----- [${label}] -----${ESC.reset}\n` : `----- [${label}] -----\n`;
  return o;
}

function printContainerMultiMatch(matches, color) {
  let o = 'Multiple matching containers found:\n\n';
  matches.forEach((m, i) => {
    if (color) o += `[${i + 1}] ${ESC.green}${m.name}${ESC.reset} (${ESC.dim}${m.runtime}${ESC.reset})\n`;
    else o += `[${i + 1}] ${m.name} (${m.runtime})\n`;
    let detail = `image: ${m.image}`;
    if (m.status) detail += `, status: ${m.status}`;
    if (m.ports) detail += `, ports: ${m.ports}`;
    o += `    ${detail}\n`;
  });
  o += '\nRe-run with the exact container name to disambiguate:\n';
  o += '  witr -c <container-name> --exact\n';
  return o;
}

// ---- sockets (standard.go) -------------------------------------------

function displayState(state) {
  if (state === '') return '?';
  if (state === 'LISTEN') return 'LISTENING';
  return state;
}

function socketSortRank(state) {
  switch (state) {
    case 'LISTEN': return 0;
    case 'OPEN': return 1;
    case 'ESTABLISHED': return 2;
    default: return 3;
  }
}

function visibleSockets(sockets) {
  return sockets.filter((s) => s.address !== '' && s.port > 0).map((s) => ({ ...s }));
}

// sortSockets mirrors output.sortSockets: listeners first, then connected
// sockets, then the rest; addresses grouped, ports ascending, remote ends last.
function sortSockets(sockets) {
  sockets.sort((a, b) => {
    const ra = socketSortRank(a.state);
    const rb = socketSortRank(b.state);
    if (ra !== rb) return ra - rb;
    if (a.address !== b.address) return a.address < b.address ? -1 : 1;
    if (a.port !== b.port) return a.port - b.port;
    const aa = a.remoteAddress || '';
    const ba = b.remoteAddress || '';
    if (aa !== ba) return aa < ba ? -1 : 1;
    return (a.remotePort || 0) - (b.remotePort || 0);
  });
}

// socketRows mirrors output.socketRows: established connections on a port the
// process listens on fold into that listener's count.
function socketRows(sockets) {
  const visible = visibleSockets(sockets);
  sortSockets(visible);
  const family = (s) => (s.protocol || '').replace(/6$/, '');
  const endpoint = (s, addr, port) => `${family(s)}|${joinHostPort(addr, port)}`;
  const own = new Set(visible.filter((s) => s.state === 'ESTABLISHED').map((s) => endpoint(s, s.address, s.port)));
  const shown = new Set();
  const listener = new Map();
  const key = (s) => `${family(s)}|${s.port}`;
  const rows = [];
  for (const s of visible) {
    if (s.state === 'ESTABLISHED' && s.remotePort > 0 && own.has(endpoint(s, s.remoteAddress, s.remotePort))) {
      if (!shown.has(endpoint(s, s.address, s.port))) {
        shown.add(endpoint(s, s.remoteAddress, s.remotePort));
        rows.push({ ...s, accepted: 0, internal: true });
      }
      continue;
    }
    if (s.state === 'ESTABLISHED' && listener.has(key(s))) {
      rows[listener.get(key(s))].accepted++;
      continue;
    }
    if (s.state === 'LISTEN' && !listener.has(key(s))) listener.set(key(s), rows.length);
    rows.push({ ...s, accepted: 0 });
  }
  return rows;
}

function joinHostPort(addr, port) {
  // net.JoinHostPort wraps IPv6 (addresses containing ':') in brackets.
  if (addr.includes(':')) return `[${addr}]:${port}`;
  return `${addr}:${port}`;
}

function formatSocket(r) {
  let hostPort = joinHostPort(r.address, r.port);
  if (r.remoteAddress && r.remotePort > 0) hostPort += `${r.internal ? ' ↔ ' : ' → '}${joinHostPort(r.remoteAddress, r.remotePort)}`;
  const proto = r.protocol || '?';
  let state = displayState(r.state);
  if (r.internal) state += ', within the process';
  else if (r.accepted === 1) state += ', 1 connection';
  else if (r.accepted > 1) state += `, ${r.accepted} connections`;
  return `${hostPort} (${proto} | ${state})`;
}

// ---- bytes (standard.go) ---------------------------------------------

// ioOps mirrors output.ioOps: the operation count after an I/O byte total,
// when the system counts operations (macOS reports bytes only).
function ioOps(n) {
  return n ? ` (${n} ops)` : '';
}

function formatBytes(n) {
  const unit = 1024;
  if (n < unit) return `${n} B`;
  let div = unit;
  let exp = 0;
  for (let m = Math.floor(n / unit); m >= unit; m = Math.floor(m / unit)) {
    div *= unit;
    exp++;
  }
  return `${(n / div).toFixed(1)} ${'KMGTPE'[exp]}B`;
}

// ---- started (started.go) --------------------------------------------

const WEEKDAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];

// formatStartedAt(absoluteMs, nowMs) -> [relativePhrase, absoluteString].
// Ports internal/output/started.go exactly; the absolute timestamp is rendered
// in UTC so the browser and the Go fixture generator agree byte-for-byte.
export function formatStartedAt(ms, nowMs) {
  if (ms == null) return ['unknown', ''];
  const dur = nowMs - ms; // ms
  const hours = dur / 3600000;
  const minutes = dur / 60000;
  let rel;
  if (hours >= 48) rel = `${Math.floor(Math.floor(hours) / 24)} days ago`;
  else if (hours >= 24) rel = '1 day ago';
  else if (hours >= 2) rel = `${Math.floor(hours)} hours ago`;
  else if (minutes >= 60) rel = '1 hour ago';
  else {
    const mins = Math.floor(minutes);
    rel = mins > 0 ? `${mins} min ago` : 'just now';
  }
  const abs = formatAbsUTC(ms);
  return [rel, abs];
}

function formatAbsUTC(ms) {
  const d = new Date(ms);
  const wd = WEEKDAYS[d.getUTCDay()];
  const y = d.getUTCFullYear();
  const mo = String(d.getUTCMonth() + 1).padStart(2, '0');
  const da = String(d.getUTCDate()).padStart(2, '0');
  const h = String(d.getUTCHours()).padStart(2, '0');
  const mi = String(d.getUTCMinutes()).padStart(2, '0');
  const s = String(d.getUTCSeconds()).padStart(2, '0');
  return `${wd} ${y}-${mo}-${da} ${h}:${mi}:${s} +00:00`;
}

function matchesExactToken(cmdLower, nameLower) {
  return cmdLower.split(/\s+/).some((tok) => {
    const base = tok.split('/').pop();
    return tok === nameLower || base === nameLower;
  });
}

// ---- witr all (internal/app/all.go, internal/output/all.go, internal/snapshot)

const SOURCE_TYPES = ['container', 'ssh', 'shell', 'systemd', 'launchd', 'bsdrc', 'supervisor', 'cron', 'windows_service', 'init', 'unknown'];

const VIEW = {
  STANDARD: 'standard', SHORT: 'short', TREE: 'tree', WARNINGS: 'warnings',
  ENV: 'env', SUMMARY: 'summary', SUMMARY_TREE: 'summary-tree',
};

function perProcess(view) { return view !== VIEW.SUMMARY && view !== VIEW.SUMMARY_TREE; }

// allView mirrors app.allView: --env first, then --summary (one tree with
// --tree), then the main command's precedence.
function allView(f) {
  if (f.env) return VIEW.ENV;
  if (f.summary && f.tree) return VIEW.SUMMARY_TREE;
  if (f.summary) return VIEW.SUMMARY;
  if (f.json && f.short) return VIEW.SHORT;
  if (f.json && f.tree) return VIEW.TREE;
  if (f.warnings) return VIEW.WARNINGS;
  if (f.tree) return VIEW.TREE;
  if (f.short) return VIEW.SHORT;
  return VIEW.STANDARD;
}

// allSpec mirrors app.parseAllSpec, throwing its usage errors.
function allSpec(targets, flags, filters, nowMs) {
  const of = (type) => targets.filter((t) => t.type === type).map((t) => t.value);
  // A bad target value names its target, as app.badFilter does.
  const bad = (message, type, value) => Object.assign(new Error(message), type ? { target: { type, value } } : {});
  const positive = (values, what, type) => values.map((v) => {
    const n = /^[+-]?\d+$/.test(v) ? parseInt(v, 10) : NaN;
    if (!(n > 0)) throw bad(`invalid ${what} "${v}": must be a positive integer`, type, v);
    return n;
  });

  const names = of('name');
  const empty = names.find((n) => n.trim() === '');
  if (empty !== undefined) throw bad('invalid name: must not be empty', 'name', empty);
  const pids = positive(of('pid'), 'pid', 'pid');
  const ports = of('port').map((v) => {
    const n = /^[+-]?\d+$/.test(v) ? parseInt(v, 10) : NaN;
    if (!(n >= 1 && n <= 65535)) throw bad(`invalid port "${v}": must be between 1 and 65535`, 'port', v);
    return n;
  });
  const files = of('file');
  const blankFile = files.find((f) => f.trim() === '');
  if (blankFile !== undefined) throw bad('invalid file: must not be empty', 'file', blankFile);
  const containers = of('container');
  if (containers.includes('')) throw bad('invalid container: must not be empty', 'container', '');
  if (filters.user.includes('')) throw new Error('invalid user: must not be empty');
  const sources = filters.source.map((s) => {
    const st = s.toLowerCase();
    if (!SOURCE_TYPES.includes(st)) throw new Error(`invalid source "${s}": use one of ${SOURCE_TYPES.join(', ')}`);
    return st;
  });
  const since = filters.since || filters.sinceGiven ? parseSince(filters.since, nowMs) : null;
  const parents = positive(filters.parent, 'parent');

  const filter = {
    users: filters.user, sources, since, listening: flags.listening, parents, warnings: flags.warnings,
  };
  const hasTargets = names.length + pids.length + ports.length + files.length + containers.length > 0;
  let record = null;
  if (hasTargets || filter.users.length + sources.length + parents.length > 0 || since != null || filter.listening || filter.warnings) {
    record = {};
    if (names.length) record.Names = names;
    if (flags.exact && (names.length || containers.length)) record.Exact = true;
    if (pids.length) record.PIDs = pids;
    if (ports.length) record.Ports = ports;
    if (files.length) record.Files = files;
    if (containers.length) record.Containers = containers;
    if (filter.users.length) record.Users = filter.users;
    if (sources.length) record.Sources = sources;
    if (since != null) record.Since = new Date(since).toISOString();
    if (filter.listening) record.Listening = true;
    if (parents.length) record.Parents = parents;
    if (filter.warnings) record.Warnings = true;
  }
  return { names, exact: flags.exact, pids, ports, files, containers, filter, hasTargets, record };
}

// parseSince mirrors app.parseSince: a duration back from now (90m, 1h, 2d,
// 1.5d, 1d12h) or a time. The playground's clock is UTC.
function parseSince(s, nowMs) {
  const d = parseGoDuration(s, true);
  if (d != null && d >= 0) return nowMs - d;

  const now = new Date(nowMs);
  const layouts = [
    [/^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})(Z|[+-]\d{2}:\d{2})$/, 'ymdhms', true],
    [/^(\d{4})-(\d{2})-(\d{2})[T ](\d{2}):(\d{2}):(\d{2})$/, 'ymdhms'],
    [/^(\d{4})-(\d{2})-(\d{2})[T ](\d{2}):(\d{2})$/, 'ymdhm'],
    [/^(\d{4})-(\d{2})-(\d{2})$/, 'ymd'],
    [/^(\d{2}):(\d{2}):(\d{2})$/, 'hms'],
    [/^(\d{2}):(\d{2})$/, 'hm'],
  ];
  for (const [re, kind, zoned] of layouts) {
    const m = s.match(re);
    if (!m) continue;
    const n = m.slice(1).map((x) => parseInt(x, 10));
    let y = now.getUTCFullYear(), mo = now.getUTCMonth() + 1, da = now.getUTCDate(), h = 0, mi = 0, se = 0;
    if (kind.startsWith('ymd')) [y, mo, da] = n;
    if (kind === 'ymdhms') [h, mi, se] = n.slice(3, 6);
    if (kind === 'ymdhm') [h, mi] = n.slice(3, 5);
    if (kind === 'hms') [h, mi, se] = n;
    if (kind === 'hm') [h, mi] = n;
    let ms = Date.UTC(y, mo - 1, da, h, mi, se);
    const back = new Date(ms);
    if (back.getUTCMonth() + 1 !== mo || back.getUTCDate() !== da || h > 23 || mi > 59 || se > 59) continue;
    if (zoned && m[7] !== 'Z') {
      const sign = m[7][0] === '-' ? -1 : 1;
      ms -= sign * (parseInt(m[7].slice(1, 3), 10) * 60 + parseInt(m[7].slice(4, 6), 10)) * 60000;
    }
    return ms;
  }
  throw new Error(`invalid --since "${s}": use a duration (90m, 1h, 2d) or a time (2026-11-29 10:00)`);
}

// parseGoDuration reads a Go duration ("1h30m", "90m", "0") in ms, or null;
// withDays also takes the day unit --since adds (2d, 1.5d).
function parseGoDuration(s, withDays = false) {
  const units = { ns: 1e-6, us: 1e-3, 'µs': 1e-3, ms: 1, s: 1000, m: 60000, h: 3600000 };
  if (withDays) units.d = 86400000;
  let rest = s;
  let sign = 1;
  if (rest[0] === '-' || rest[0] === '+') { sign = rest[0] === '-' ? -1 : 1; rest = rest.slice(1); }
  if (rest === '0') return 0;
  if (rest === '') return null;
  let total = 0;
  while (rest !== '') {
    const m = rest.match(withDays ? /^(\d+(?:\.\d*)?|\.\d+)(ns|us|µs|ms|s|m|h|d)/ : /^(\d+(?:\.\d*)?|\.\d+)(ns|us|µs|ms|s|m|h)/);
    if (!m) return null;
    total += parseFloat(m[1]) * units[m[2]];
    rest = rest.slice(m[0].length);
  }
  // Go's durations stop at about 292 years (int64 nanoseconds).
  if (total > 9223372036854.775) return null;
  return sign * total;
}

// listeningSocket mirrors snapshot.Listening for one socket.
function listeningSocket(s) {
  return s.port > 0 && (s.state === 'LISTEN' || (s.state === 'OPEN' && !s.remotePort));
}

// matchFilter mirrors snapshot.Filter.Match.
function matchFilter(f, r, engine) {
  const p = r.process;
  if (f.users.length > 0 && !matchUser(f.users, p.user || '')) return false;
  if (f.sources.length > 0 && !f.sources.includes(r.source.type)) return false;
  if (f.since != null) {
    const started = engine.startedAtMs(p);
    if (started == null || started < f.since) return false;
  }
  if (f.listening && !(p.sockets || []).some(listeningSocket)) return false;
  if (f.parents.length > 0 && !r.ancestry.slice(0, -1).some((a) => f.parents.includes(a.pid))) return false;
  if (f.warnings && (r.warnings || []).length === 0) return false;
  return true;
}

function matchUser(users, user) {
  if (user === '' || user === 'unknown') return false;
  const cut = user.indexOf('\\');
  const short = cut >= 0 ? user.slice(cut + 1) : '';
  return users.some((u) => u.toLowerCase() === user.toLowerCase() || (short !== '' && u.toLowerCase() === short.toLowerCase()));
}

// groupName mirrors snapshot's: containers are told apart by the container.
function groupName(r) {
  if (r.source.type === 'container') {
    const c = r.container;
    if (c && c.name && c.runtime) return `${c.name} (${c.runtime})`;
    if (c && c.name) return c.name;
    if (r.process.container) return containerLabel(r.process.container);
  }
  return r.source.name || '';
}

// containerLabel mirrors snapshot's: "runtime: name" becomes "name (runtime)".
function containerLabel(line) {
  const i = line.indexOf(': ');
  if (i > 0 && !/[ ()]/.test(line.slice(0, i))) return `${line.slice(i + 2)} (${line.slice(0, i)})`;
  return line;
}

// shortIDs mirrors output.shortIDs: 64-character IDs shown as 12.
function shortIDs(s) { return s.replace(/[0-9a-f]{64}/g, (id) => id.slice(0, 12)); }

const cmpStr = (a, b) => (a < b ? -1 : a > b ? 1 : 0);

// summarize mirrors snapshot.Summarize.
function summarize(results) {
  const index = new Map();
  const groups = [];
  for (const r of [...results].sort((a, b) => a.process.pid - b.process.pid)) {
    const key = `${r.source.type}\x00${groupName(r)}`;
    if (!index.has(key)) {
      index.set(key, groups.length);
      groups.push({ type: r.source.type, name: groupName(r), count: 0, pids: [], warningPids: [], commands: [] });
    }
    const g = groups[index.get(key)];
    g.count++;
    g.pids.push(r.process.pid);
    if ((r.warnings || []).length > 0) g.warningPids.push(r.process.pid);
    const cmd = r.process.command;
    if (cmd && !g.commands.includes(cmd)) g.commands.push(cmd);
  }
  const typeCount = {};
  for (const g of groups) typeCount[g.type] = (typeCount[g.type] || 0) + g.count;
  groups.sort((a, b) => {
    if (a.type !== b.type) {
      const au = a.type === 'unknown', bu = b.type === 'unknown';
      if (au !== bu) return au ? 1 : -1;
      if (typeCount[a.type] !== typeCount[b.type]) return typeCount[b.type] - typeCount[a.type];
      return cmpStr(a.type, b.type);
    }
    if (a.count !== b.count) return b.count - a.count;
    return cmpStr(a.name, b.name);
  });
  return groups;
}

// snapshotTree mirrors snapshot.Tree: each result's ancestry merged into one
// tree, a process placed by its own analysis.
function snapshotTree(results) {
  const nodes = new Map();
  const parent = new Map();
  const fromOwn = new Map();
  const place = (chain, i, own) => {
    const p = chain[i];
    let n = nodes.get(p.pid);
    if (!n) {
      n = { pid: p.pid, command: p.command || '', ppid: 0, parentExited: false, source: null, warnings: [], context: true, children: [] };
      nodes.set(p.pid, n);
    }
    if (fromOwn.get(p.pid) || (parent.has(p.pid) && !own)) return;
    parent.set(p.pid, i > 0 ? chain[i - 1].pid : 0);
    n.parentExited = !!p.parentExited;
    n.ppid = p.parentExited ? p.ppid : 0;
    fromOwn.set(p.pid, own);
  };
  for (const r of [...results].sort((a, b) => a.process.pid - b.process.pid)) {
    const chain = r.ancestry.length > 0 ? r.ancestry : [r.process];
    chain.forEach((p, i) => place(chain, i, i === chain.length - 1 && p.pid === r.process.pid));
    const n = nodes.get(r.process.pid);
    n.context = false;
    n.command = r.process.command || '';
    n.source = { type: r.source.type, name: groupName(r) };
    n.warnings = r.warnings || [];
  }
  const reaches = (pid, target) => {
    const seen = new Set();
    while (pid !== 0 && pid !== undefined && !seen.has(pid)) {
      if (pid === target) return true;
      seen.add(pid);
      pid = parent.get(pid);
    }
    return false;
  };
  const roots = [];
  for (const [pid, n] of nodes) {
    const up = parent.get(pid);
    const p = nodes.get(up);
    if (up !== 0 && p && !reaches(up, pid)) p.children.push(n);
    else roots.push(n);
  }
  const sortNodes = (list) => {
    list.sort((a, b) => a.pid - b.pid);
    list.forEach((n) => sortNodes(n.children));
  };
  sortNodes(roots);
  return roots;
}

// ---- rendering (internal/output/all.go)

function renderAll(snap, opts, engine) {
  const { view, color } = opts;
  let o = '';
  if (view === VIEW.SHORT) {
    snap.results.forEach((r, i) => { o += renderAllEntry(r, i, opts, engine); });
    // The binary prints these on stderr, which the terminal shows after.
    return o + renderAllErrors(snap, color);
  }
  o += renderAllHeader(snap, color);
  if (view === VIEW.SUMMARY) o += renderSummary(snap, color);
  else if (view === VIEW.SUMMARY_TREE) o += renderSnapshotTree(snapshotTree(snap.results), color);
  else snap.results.forEach((r, i) => { o += renderAllEntry(r, i, opts, engine); });
  return o + renderAllFooter(snap, snap.results.length, opts);
}

function renderAllHeader(snap, color) {
  const [blue, reset] = color ? [ESC.blue, ESC.reset] : ['', ''];
  return `${blue}Snapshot${reset}    : ${snap.hostname} · ${formatAbsUTC(snap.capturedAt)}\n\n`;
}

function renderAllEntry(r, i, opts, engine) {
  const { view, color, verbose } = opts;
  if (view === VIEW.SHORT) return renderShort(r, color);
  const target = { type: 'pid', value: String(r.process.pid) };
  let o = printDivider(target, color, i > 0);
  if (view === VIEW.TREE) o += renderTree(r, color);
  else if (view === VIEW.WARNINGS) o += renderWarnings(r, color);
  else if (view === VIEW.ENV) o += renderEnvOnly(r, color);
  else o += engine.renderStandard(r, color, verbose, target);
  return o;
}

function renderAllFooter(snap, shown, opts) {
  const [blue, red, reset] = opts.color ? [ESC.blue, ESC.red, ESC.reset] : ['', '', ''];
  let o = shown > 0 ? '\n' : '';
  const count = snap.filters == null ? String(shown) : `${shown} of ${snap.total} match`;
  o += `${blue}Processes${reset}   : ${count}\n`;
  if (!perProcess(opts.view) && !(snap.filters && snap.filters.Warnings)) {
    const n = snap.results.filter((r) => (r.warnings || []).length > 0).length;
    if (n > 0) o += `${red}Warnings${reset}    : ${plural(n, 'process', 'processes')} with warnings (witr all --warnings)\n`;
  }
  return o + renderAllErrors(snap, opts.color);
}

// renderAllErrors mirrors output.RenderAllErrors: what couldn't be read, then
// the notes.
function renderAllErrors(snap, color) {
  const [red, yellow, reset] = color ? [ESC.red, ESC.dimYellow, ESC.reset] : ['', '', ''];
  let o = '';
  if (snap.errors.length > 0) {
    o += `${red}Not read${reset}    : ${snap.errors.length}\n`;
    for (const e of snap.errors) o += `  ${errorSubject(e)}: ${e.error}\n`;
  }
  for (const n of snap.notes || []) o += `${yellow}Note${reset}        : ${n}\n`;
  return o;
}

function errorSubject(e) {
  if (e.target) return `${e.target.type} ${e.target.value}`;
  if (e.command) return `${e.command} (pid ${e.pid})`;
  return `pid ${e.pid}`;
}

function plural(n, one, many) { return n === 1 ? `1 ${one}` : `${n} ${many}`; }

const SUMMARY_SHOWN = 4;
const SUMMARY_LABEL_WIDTH = 40;

function renderSummary(snap, color) {
  const groups = summarize(snap.results);
  const commands = new Map(snap.results.map((r) => [r.process.pid, chainName(r.process)]));
  let labelWidth = 1, countWidth = 1;
  for (const g of groups) {
    labelWidth = Math.max(labelWidth, [...summaryLabel(g.name)].length);
    countWidth = Math.max(countWidth, String(g.count).length);
  }
  labelWidth = Math.min(labelWidth, SUMMARY_LABEL_WIDTH);
  const [cyan, dim, red, reset] = color ? [ESC.cyan, ESC.dim, ESC.red, ESC.reset] : ['', '', '', ''];
  const typeCount = {};
  for (const g of groups) typeCount[g.type] = (typeCount[g.type] || 0) + g.count;

  let o = '';
  let current = null;
  groups.forEach((g, i) => {
    if (i === 0 || g.type !== current) {
      current = g.type;
      o += `${cyan}${g.type}${reset} ${dim}· ${plural(typeCount[g.type], 'process', 'processes')}${reset}\n`;
    }
    const label = truncateRunes(summaryLabel(g.name), labelWidth);
    o += `  ${padRunes(label, labelWidth)}  ${String(g.count).padStart(countWidth)}  ${summaryCommands(g, commands)}`;
    if (g.warningPids.length > 0) o += `  ${red}⚠ ${g.warningPids.length}${reset}`;
    o += '\n';
  });
  return o;
}

function summaryLabel(name) { return name === '' ? '-' : shortIDs(name); }

function summaryCommands(g, commands) {
  const items = g.type === 'unknown' ? g.pids.map((pid) => `${commands.get(pid)} (pid ${pid})`) : g.commands;
  if (items.length > SUMMARY_SHOWN) return items.slice(0, SUMMARY_SHOWN).join(', ') + `, +${items.length - SUMMARY_SHOWN} more`;
  return items.join(', ');
}

function truncateRunes(s, n) {
  const r = [...s];
  return r.length <= n ? s : r.slice(0, n - 1).join('') + '…';
}

function padRunes(s, n) { return s + ' '.repeat(Math.max(0, n - [...s].length)); }

function renderSnapshotTree(roots, color) {
  const c = color
    ? { branch: ESC.magenta, dim: ESC.dim, label: ESC.cyan, warn: ESC.red, gap: ESC.dimYellow, reset: ESC.reset }
    : { branch: '', dim: '', label: '', warn: '', gap: '', reset: '' };
  // Processes whose shared parent has exited stand together under one marker.
  const orphans = new Map();
  for (const n of roots) {
    if (n.parentExited && n.ppid > 0) {
      if (!orphans.has(n.ppid)) orphans.set(n.ppid, []);
      orphans.get(n.ppid).push(n);
    }
  }
  let o = '';
  for (const n of roots) {
    if (n.parentExited && n.ppid > 0) {
      const group = orphans.get(n.ppid);
      if (!group) continue;
      orphans.delete(n.ppid);
      o += `${c.gap}? (parent pid ${n.ppid} exited)${c.reset}\n`;
      group.forEach((m, i) => {
        const last = i === group.length - 1;
        o += treeLine(m, last ? '└─ ' : '├─ ', '', c);
        o += treeChildren(m, last ? '   ' : '│  ', c);
      });
    } else if (n.parentExited) {
      o += `${c.gap}? (original parent exited)${c.reset}\n`;
      o += treeLine(n, '└─ ', '', c);
      o += treeChildren(n, '   ', c);
    } else {
      o += treeLine(n, '', '', c);
      o += treeChildren(n, '', c);
    }
  }
  return o;
}

function treeNode(n, prefix, last, parentLabel, c) {
  let connector = last ? '└─ ' : '├─ ';
  let next = prefix + (last ? '   ' : '│  ');
  let o = '';
  if (n.parentExited) {
    o += `${c.branch}${prefix}${connector}${c.reset}${c.gap}? (original parent exited)${c.reset}\n`;
    prefix = next;
    connector = '└─ ';
    next += '   ';
    parentLabel = '';
  }
  o += treeLine(n, prefix + connector, parentLabel, c);
  return o + treeChildren(n, next, c);
}

function treeChildren(n, prefix, c) {
  const label = nodeLabel(n);
  return n.children.map((child, i) => treeNode(child, prefix, i === n.children.length - 1, label, c)).join('');
}

function treeLine(n, lead, parentLabel, c) {
  const name = n.command || '(unknown)';
  let o = `${c.branch}${lead}${c.reset}`;
  if (n.context) return o + `${c.dim}${name} (pid ${n.pid})${c.reset}\n`;
  o += `${name} ${c.dim}(pid ${n.pid})${c.reset}`;
  const label = nodeLabel(n);
  if (label !== '' && label !== parentLabel) o += `  ${c.label}${label}${c.reset}`;
  if (n.warnings.length > 0) o += `  ${c.warn}⚠ ${n.warnings.length}${c.reset}`;
  return o + '\n';
}

function nodeLabel(n) {
  if (!n.source) return '';
  // A source named after its type (launchd adopting a process whose job has
  // no label) is named once: "launchd", not "launchd: launchd".
  if (n.source.name === '' || n.source.name === n.source.type) return n.source.type;
  return `${n.source.type}: ${shortIDs(n.source.name)}`;
}

// allToJSON mirrors output.AllToJSON: the snapshot's header, then
// Processes, Sources or Tree, then Errors.
function allToJSON(snap, view, engine) {
  const doc = {
    CapturedAt: new Date(snap.capturedAt).toISOString(),
    Hostname: snap.hostname,
    Version: snap.version,
    Total: snap.total,
  };
  if (snap.filters) doc.Filters = snap.filters;
  if (view === VIEW.SUMMARY) {
    doc.Sources = summarize(snap.results).map((g) => ({
      Type: g.type, Name: g.name, Count: g.count, PIDs: g.pids, WarningPIDs: g.warningPids, Commands: g.commands,
    }));
  } else if (view === VIEW.SUMMARY_TREE) {
    const node = (n) => {
      const o = { PID: n.pid, Command: n.command };
      if (n.parentExited) { o.PPID = n.ppid; o.ParentExited = true; }
      if (n.source) o.Source = { Type: n.source.type, Name: n.source.name };
      if (n.warnings.length > 0) o.Warnings = n.warnings;
      if (n.context) o.Context = true;
      if (n.children.length > 0) o.Children = n.children.map(node);
      return o;
    };
    doc.Tree = snapshotTree(snap.results).map(node);
  } else {
    const one = {
      [VIEW.SHORT]: (r) => r.ancestry.map(shortEntry),
      [VIEW.TREE]: (r) => JSON.parse(toTreeJSON(r)),
      [VIEW.WARNINGS]: (r) => JSON.parse(toWarningsJSON(r)),
      [VIEW.ENV]: (r) => JSON.parse(toEnvJSON(r)),
    }[view] || ((r) => {
      const full = JSON.parse(toJSON(r, engine));
      full.Target = { Type: 'pid', Value: String(r.process.pid) };
      return full;
    });
    doc.Processes = snap.results.map(one);
  }
  doc.Errors = snap.errors.map((e) => (e.target
    ? { Target: { Type: e.target.type, Value: e.target.value }, Error: e.error }
    : { PID: e.pid, Command: e.command, Error: e.error }));
  if ((snap.notes || []).length > 0) doc.Notes = snap.notes;
  return JSON.stringify(doc, null, 2);
}

// allHint mirrors app.allHint: the witr all command that explains every
// match of an ambiguous target. A name that starts with "-" goes last, after
// "--", so it isn't read as a flag.
function allHint(t, exact, env) {
  let cmd;
  if (t.type === 'name' && t.value.startsWith('-')) {
    return 'witr all' + (exact ? ' --exact' : '') + (env ? ' --env' : '') + ' -- ' + shellQuote(t.value);
  }
  if (t.type === 'name') cmd = 'witr all ' + shellQuote(t.value);
  else if (t.type === 'port') cmd = 'witr all --port ' + shellQuote(String(t.value));
  else if (t.type === 'file') cmd = 'witr all --file ' + shellQuote(t.value);
  else return '';
  if (exact && t.type === 'name') cmd += ' --exact';
  if (env) cmd += ' --env';
  return cmd;
}

// shellQuote mirrors app.shellQuote. In zsh, a word that starts with "=" is a
// command's path, so it is quoted.
function shellQuote(s) {
  if (/^[A-Za-z0-9._/:@%+=,-]+$/.test(s) && !s.startsWith('=')) return s;
  return "'" + s.replace(/'/g, "'\\''") + "'";
}
