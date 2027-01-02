// engine.js — a faithful in-browser reimplementation of witr's output layer.
//
// Given a "world" (a fake machine described in worlds/*.json) and a parsed
// command, it produces the exact bytes the real `witr` binary would print,
// including ANSI colour escapes. The port mirrors, function for function:
//   internal/output/standard.go, short.go, tree.go, children.go, docker.go,
//   json.go, envonly.go, started.go, all.go; internal/app/app.go and all.go
//   (routing); ending.js has what isn't running; and internal/target's lookups as they answer on Linux, for a
//   user who isn't root.
//
// Fidelity is verified by fixtures/gen (Go, rendering with witr's own code
// over both worlds) against scripts/check-fixtures.mjs.

import { ESC } from './ansi.js';
import { goQuote, colorConflict, COMMAND_FLAGS, SUBCOMMANDS } from './parser.js';
import { anyBad, downEndings, downJSON, downNamed, endingObject, failedEndings, findEndings, notRunningLines, renderDown, renderDownNamed, renderEnding, renderEndingShort, renderNotKnown, renderNothingDown } from './ending.js';
import { closestValue, commandsOf, didYouMean, failed, misspelt, near, saysType, shellQuote, suggestionsJSON, unclear } from './hint.js';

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

// The commands that explain processes and their flags, for hints.
const COMMANDS = commandsOf(COMMAND_FLAGS);

// Ports the system knows by name (/etc/services).
const SERVICE_PORTS = { ftp: 21, ssh: 22, telnet: 23, smtp: 25, domain: 53, http: 80, https: 443, mysql: 3306, postgresql: 5432, postgres: 5432 };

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

  // ---- resolution (internal/target, as on Linux) ------------------------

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

  // callerChain mirrors target.callerChain for a witr run from the world's
  // shell (shellPid): the shell and the launchers right above it are
  // skipped, and the rest of its ancestry matches by name only.
  callerChain() {
    const skip = new Set();
    const nameOnly = new Set();
    let launching = true;
    for (let pid = this.world.shellPid, p; pid > 0 && (p = this.procByPid.get(pid)) && !skip.has(pid) && !nameOnly.has(pid); pid = p.ppid) {
      if (launching && pid !== 1 && LAUNCHERS.has(programName(p.command))) skip.add(pid);
      else { launching = false; nameOnly.add(pid); }
    }
    return { skip, nameOnly };
  }

  // findName mirrors target.FindName: every process the name fits in any
  // way as {pid, fit}, the closest first. witr's own shell isn't matched, nor
  // the rest of its ancestry by command line. When no process is called that,
  // a systemd unit of that name gives its main process, and when none has it in
  // its name, so does one whose name it fits (target.WithServices).
  findName(name) {
    const { skip, nameOnly } = this.callerChain();
    const fits = new Map();
    for (const p of this.world.processes) {
      if (skip.has(p.pid) || name === String(p.pid)) continue;
      const fit = fitOf(name, { names: [p.command || ''], cmdline: p.cmdline || '' });
      if (fit !== FIT.NONE && !(nameOnly.has(p.pid) && !byName(fit))) fits.set(p.pid, fit);
    }
    if (![...fits.values()].includes(FIT.IS_NAME)) {
      const unit = name.endsWith('.service') ? name : `${name}.service`;
      const svc = this.world.processes.find((p) => p.source && p.source.type === 'systemd' && p.source.name === unit);
      if (svc) fits.set(svc.pid, FIT.IS_NAME);
    }
    if (![...fits.values()].some((f) => byName(f) && explains(f))) {
      for (const s of this.runningServices((n) => serviceFit(n, name) !== FIT.NONE)) {
        for (const pid of s.pids) fits.set(pid, closer(fits.get(pid) ?? FIT.NONE, serviceFit(s.name, name)));
      }
    }
    return [...fits].map(([pid, fit]) => ({ pid, fit })).sort((x, y) => x.fit - y.fit || x.pid - y.pid);
  }

  // runningServices mirrors target.Services: the services running whose name
  // alike accepts, each with its main process, the first the world has of it.
  runningServices(alike) {
    const found = new Map();
    for (const p of this.world.processes) {
      if (!p.source || p.source.type !== 'systemd' || !p.source.name.endsWith('.service')) continue;
      const name = p.source.name.slice(0, -'.service'.length);
      if (!found.has(name) && alike(name)) found.set(name, { name, pids: [p.pid] });
    }
    return [...found.values()];
  }

  // resolveName mirrors target.ResolveName, the processes a list of a name's
  // matches has, the closest first. --exact matches the whole name (or the 15
  // characters ps shows of a longer one), or when no process has it, a running
  // service's, or else a whole command-line argument or path segment of one.
  resolveName(name, exact) {
    if (!exact) return matching(this.findName(name)).map((f) => f.pid);
    const lower = name.toLowerCase();
    const { skip, nameOnly } = this.callerChain();
    const named = [];
    const byCmdline = [];
    for (const p of this.world.processes) {
      if (lower === String(p.pid) || skip.has(p.pid)) continue;
      const comm = (p.command || '').toLowerCase();
      if (comm === lower || cutName(comm) === lower) named.push(p.pid);
      else if (!nameOnly.has(p.pid) && matchesExactToken((p.cmdline || '').toLowerCase(), lower)) byCmdline.push(p.pid);
    }
    let out = named;
    if (out.length === 0) out = this.runningServices((n) => serviceFit(n, name) === FIT.IS_NAME).flatMap((s) => s.pids);
    if (out.length === 0) out = byCmdline;
    return [...out].sort((x, y) => x - y);
  }

  // nameAnswers is what app.processName makes of a name: the programs it fits
  // closest and the others it fits, as groupFound gives them, or none and the
  // processes that only mention it.
  nameAnswers(name) {
    const found = this.findName(name);
    const answers = answersOf(found);
    if (answers.length === 0) return { best: [], others: [], mentions: matching(found) };
    const groups = this.groupFound(answers, name);
    return { best: groups.filter((g) => g.fit === groups[0].fit), others: groups.filter((g) => g.fit !== groups[0].fit), mentions: [] };
  }

  // portHolders mirrors target.portHolders on Linux: the sockets listening
  // on the port, else every socket on it, each with the processes holding
  // it (the world names a socket by its addresses and state), leaving out
  // those in a network of their own (a container's: ownNetwork). A manager that
  // hands a socket on (systemd, PID 1 named init, socketPassers) drops out
  // when another holder remains (dropPassers).
  portHolders(port) {
    const sockets = (listenersOnly) => {
      const groups = new Map();
      for (const p of this.world.processes) {
        for (const s of p.sockets || []) {
          if (s.ownNetwork || s.port !== port || (listenersOnly && !listeningSocket(s))) continue;
          const key = [s.protocol, s.address, s.state, s.remoteAddress || '', s.remotePort || ''].join('|');
          if (!groups.has(key)) groups.set(key, []);
          if (!groups.get(key).includes(p.pid)) groups.get(key).push(p.pid);
        }
      }
      return groups;
    };
    let groups = sockets(true);
    if (groups.size === 0) groups = sockets(false);
    const passes = (pid) => {
      const p = this.procByPid.get(pid) || {};
      return p.command === 'systemd' || (pid === 1 && p.command === 'init') || SOCKET_PASSERS.has(commandProgram(p.cmdline || ''));
    };
    return [...groups.values()].map((group) => (group.some((pid) => !passes(pid)) ? group.filter((pid) => !passes(pid)) : group));
  }

  // resolvePorts mirrors target.ResolvePort: of each socket's holders, the
  // ones no other holder of it started (socketOwners): a forking server's
  // master, not its workers.
  resolvePorts(port) {
    const startedBy = (pid, group) => {
      const seen = new Set([pid]);
      for (let p = (this.procByPid.get(pid) || {}).ppid; p > 0 && !seen.has(p); p = (this.procByPid.get(p) || {}).ppid) {
        if (group.includes(p)) return true;
        seen.add(p);
      }
      return false;
    };
    const out = new Set();
    for (const group of this.portHolders(port)) {
      for (const pid of group) if (!startedBy(pid, group)) out.add(pid);
    }
    return [...out].sort((a, b) => a - b);
  }

  // resolveFile mirrors target.ResolveFile: the path made absolute against
  // the working directory, every process holding it (a lock, any open
  // descriptor, as /proc/*/fd shows, or running it as its program), and why
  // none does.
  // Returns { pids, abs, error }.
  resolveFile(path, cwd) {
    const abs = cleanPath(path.startsWith('/') ? path : `${cwd || `/home/${this.world.promptUser}`}/${path}`);
    const set = new Set();
    for (const l of this.world.locks || []) if (l.path === abs) set.add(l.pid);
    for (const o of this.world.openFiles || []) if (o.path === abs) set.add(o.pid);
    for (const p of this.world.processes) {
      if (p.exe === abs && !p.exeDeleted) set.add(p.pid);
      for (const lf of p.lockedFiles || []) {
        if (lf.replace(/\s*\([^)]*\)\s*$/, '') === abs) set.add(p.pid);
      }
    }
    const pids = [...set].sort((a, b) => a - b);
    if (pids.length > 0) return { pids, abs, error: '' };
    const exists = this.fileExists(abs);
    return { pids, abs, error: exists ? `no process found holding file: ${abs}` : `file ${abs} does not exist` };
  }

  // fileExists says whether the world has abs: a file, a directory, or an
  // entry of its parent's listing.
  fileExists(abs) {
    const fs = this.world.fs || {};
    if ((this.world.files || {})[abs] != null || fs[abs] || fs[`${abs}/`]) return true;
    const cut = abs.lastIndexOf('/');
    const dir = abs.slice(0, cut) || '/';
    const base = abs.slice(cut + 1);
    return [dir, `${dir}/`].some((d) => (fs[d] || []).some((e) => e.replace(/\/$/, '') === base));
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

  // resolveContainer mirrors proc.ResolveContainer: the containers matchContainer
  // finds, or the one that query is the whole name of. When that one isn't
  // running, none is.
  resolveContainer(query, exact) {
    const q = query.toLowerCase();
    const called = (c) => q !== '' && (c.name || '').toLowerCase() === q;
    const found = this.matchContainers(q, exact);
    const named = found.filter(called);
    if (named.length > 0) return named;
    return (this.world.endings || []).some((e) => e.container && called(e)) ? [] : found;
  }

  // matchContainers mirrors proc.matchContainer: an ID prefix of 4 or more hex
  // digits (with --exact the whole ID, or its short 12), or the name, image,
  // command, Compose project or service, whole with --exact.
  matchContainers(q, exact) {
    return (this.world.containers || []).filter((c) => {
      const id = (c.id || '').toLowerCase();
      if (q.length >= 4 && /^[0-9a-f]+$/.test(q)) {
        if (exact && (id === q || (id.length > 12 && id.slice(0, 12) === q))) return true;
        if (!exact && id.startsWith(q)) return true;
      }
      return [c.name, c.image, c.command, c.composeProject, c.composeService].some((f) => {
        f = (f || '').toLowerCase();
        return f !== '' && (exact ? f === q : f.includes(q));
      });
    });
  }

  // containerMainPID is the container's main process when it is visible here,
  // else 0 (app.containerMainPID).
  containerMainPID(m) {
    return this.procByPid.has(m.pid) ? m.pid : 0;
  }

  // envReadable says whether witr can read pid's environment: the visitor
  // isn't root, so only their own processes' (proc.ReadProcess's
  // EnvUnreadable).
  envReadable(proc) {
    return proc.user === this.world.promptUser;
  }

  // ---- result assembly (pipeline.AnalyzePID) ---------------------------

  // buildResult explains pid. opts: verbose and tree, as AnalyzeConfig's,
  // target, the Target it answers (none for witr all's, which names the PID),
  // and container, the container it was reached through.
  buildResult(pid, opts = {}) {
    const proc = this.procByPid.get(pid);
    if (!proc) return null;
    const ancestry = this.ancestryOf(proc);
    const source = this.resolveSource(proc, ancestry);
    // Result.Container: the runtime's details for a containerized process.
    let container = null;
    if (proc.containerId) {
      container = (this.world.containers || []).find((c) => c.id === proc.containerId) || opts.container || null;
    }
    // Restarts by the managing system: a systemd unit's NRestarts, or the
    // container runtime's restart count.
    let restartCount = 0;
    if (source.type === 'systemd' && source.details && source.details.NRestarts) {
      restartCount = parseInt(source.details.NRestarts, 10) || 0;
    } else if (source.type === 'container' && container) {
      restartCount = container.restartCount || 0;
    }
    const verbose = !!opts.verbose;
    const r = {
      target: opts.target || null,
      resolvedTarget: proc.command,
      ancestry,
      // Children are read for --verbose and --tree only.
      children: verbose || opts.tree ? this.childrenOf(pid) : [],
      process: proc,
      source,
      restartCount,
      warnings: proc.warnings || [],
      notes: proc.notes || [],
      clues: proc.clues || [],
      // The SSH login the process comes from: that of what sshd started.
      login: (ancestry.findLast((p) => p.login) || {}).login || null,
      container,
      verbose,
      socketInfo: null,
      resourceContext: null,
      fileContext: null,
    };
    if (verbose) {
      // On Linux the resource context is always there; its CPU is the
      // average over the process's life.
      const cpu = proc.cpuPercent || 0;
      r.resourceContext = { energyImpact: energyImpact(cpu), cpuUsage: cpu };
      if ((proc.lockedFiles || []).length > 0 || proc.lockNote) {
        r.fileContext = { lockedFiles: proc.lockedFiles || [], lockNote: proc.lockNote || '' };
      }
    }
    return r;
  }

  resolveSource(proc, ancestry) {
    if (proc.source) return proc.source;
    // Derive from the nearest ancestor that declares a source.
    for (let i = ancestry.length - 2; i >= 0; i--) {
      if (ancestry[i].source) return ancestry[i].source;
    }
    return { type: 'unknown', name: '' };
  }

  // socketState mirrors proc.GetSocketStateForPort on Linux and
  // source.EnrichSocketInfo: the port's TCP socket in a problem state, else
  // its listener, else the first, with what that state means.
  socketState(port) {
    const states = [];
    for (const p of this.world.processes) {
      for (const s of p.sockets || []) {
        if (s.ownNetwork || s.port !== port || !(s.protocol || '').toUpperCase().startsWith('TCP')) continue;
        const remote = s.remoteAddress || ((s.address || '').includes(':') ? '::' : '0.0.0.0');
        states.push({ port, state: s.state, localAddr: s.address, remoteAddr: remote });
      }
    }
    if (states.length === 0) return null;
    // proc.PickSocketState: the listener, else a closed connection still
    // holding the port, else the first.
    const info = states.find((s) => s.state === 'LISTEN')
      || states.find((s) => ['TIME_WAIT', 'CLOSE_WAIT', 'FIN_WAIT_1', 'FIN_WAIT_2'].includes(s.state)) || states[0];
    return { ...info, ...explainSocketState(info.state) };
  }

  // ---- time (started.go) ------------------------------------------------

  startedAtMs(proc) {
    if (proc.startedAgo == null) return null;
    return this.now() - proc.startedAgo * 1000;
  }

  // ---- top-level routing (app.go) --------------------------------------

  run(parsed) {
    const { targets, flags } = parsed;
    const ctx = { flags, cwd: parsed.cwd, multiMode: targets.length > 1, jsonResults: [], line: this.commandLine(parsed), given: new Set() };
    let out = '';
    let highest = EXIT.OK;

    targets.forEach((t, i) => {
      if (ctx.multiMode && !flags.json) {
        out += printDivider(t, flags.color, i > 0);
      }
      const r = this.processTarget(t, ctx);
      out += r.text;
      if (SEVERITY[r.exit] > SEVERITY[highest]) highest = r.exit;
    });

    // As runApp: each entry indented inside the list.
    if (flags.json && ctx.multiMode) {
      const indented = ctx.jsonResults.map((r) => r.split('\n').map((l) => '  ' + l).join('\n'));
      out = '[\n' + indented.join(',\n') + '\n]\n';
    }
    return { text: out, exit: highest };
  }

  // commandLine mirrors app.commandLine, for what a line that names nothing
  // may have been meant as.
  commandLine(parsed) {
    return { args: parsed.words, several: parsed.targets.length > 1 && parsed.command === 'witr' && !parsed.flags.interactive, command: parsed.command === 'witr' ? '' : parsed.command, commands: COMMANDS };
  }

  // hintSystem mirrors app.hintSystem: what hints check on the machine.
  hintSystem(cwd) {
    const abs = (path) => cleanPath(path.startsWith('/') ? path : `${cwd || `/home/${this.world.promptUser}`}/${path}`);
    const ended = this.world.endings || [];
    return {
      processes: () => ({
        candidates: this.world.processes.map((p) => ({ pid: p.pid, names: [p.command || ''], cmdline: p.cmdline || '' })),
        skip: this.callerChain().skip,
      }),
      services: (alike) => this.runningServices(alike),
      portUse: (port) => {
        const [pid] = this.resolvePorts(port);
        if (pid !== undefined) return `${this.procByPid.get(pid).command} (pid ${pid}) uses port ${port}`;
        const c = this.resolveContainerByPort(port);
        return c ? `container ${c.name} (${c.runtime}) publishes port ${port}` : '';
      },
      idle: (alike) => ended.filter((e) => e.type === 'systemd').map((e) => e.name.replace(/\.service$/, '')).filter(alike),
      containers: () => [
        ...(this.world.containers || []).map((c) => ({ name: c.name, runtime: c.runtime, state: c.state || '', down: false })),
        ...ended.filter((e) => e.container).map((e) => ({ name: e.name, runtime: e.container.runtime, state: e.container.status.split(' ')[0], down: true })),
      ],
      pathKind: (path) => {
        const full = abs(path);
        const fs = this.world.fs || {};
        if (fs[full] || fs[`${full}/`] || full === '/') return 'folder';
        const listed = Object.entries(fs).some(([dir, entries]) => entries.some((e) => e.endsWith('/') && `${dir.replace(/\/$/, '')}/${e}` === `${full}/`));
        if (listed) return 'folder';
        return this.fileExists(full) || this.resolveFile(full).pids.length > 0 ? 'file' : '';
      },
      portOf: (service) => SERVICE_PORTS[service] || 0,
      isHere: (host) => {
        const h = host.toLowerCase().replace(/\.$/, '');
        const own = this.world.hostname.toLowerCase();
        return h === 'localhost' || h.endsWith('.localhost') || /^127(\.[0-9]{1,3}){3}$/.test(h) || ['::1', '0.0.0.0', '::'].includes(h)
          || (h !== '' && (h === own || h === own.split('.')[0]));
      },
    };
  }

  // suggestions mirrors app.suggestions, for a target of the main command.
  suggestions(t, ctx, exit) {
    if (exit !== EXIT.NOT_FOUND && exit !== EXIT.INVALID_INPUT) return [];
    return this.once(failed(ctx.line, t, this.hintSystem(ctx.cwd)), ctx);
  }

  // unclear mirrors app.unclear, or app.notAName with asFlag.
  unclear(t, ctx, asFlag = false) {
    return this.once(unclear(ctx.line, t, this.hintSystem(ctx.cwd), asFlag), ctx);
  }

  // once mirrors app.once: in text, a suggestion is given once.
  once(hints, ctx) {
    return ctx.flags.json ? hints : newHints(hints, ctx.given);
  }

  // emit is app.emitJSON: an entry of several targets' list, or the whole
  // output of one.
  emit(ctx, js) {
    if (ctx.multiMode) { ctx.jsonResults.push(js); return ''; }
    return js + '\n';
  }

  // report is app.reportHinted/reportFailure: JSON gets the {Target, Error}
  // entry with brief and the hints; text gets full, the message with its next
  // step, in the target's section when there are several (one target's goes
  // to stderr, which the playground shows in the same place).
  report(t, ctx, brief, exit, hints = this.suggestions(t, ctx, exit), full = withHint(brief, exit, hints)) {
    const why = exit === EXIT.NOT_FOUND && this.explainEnding(t, ctx, brief);
    if (why) return { text: why, exit };
    if (ctx.flags.json) return { text: this.emit(ctx, jsonErrorEntry(t, brief, null, [], hints)), exit };
    return { text: (ctx.multiMode ? 'Error: ' : '') + full + '\n', exit };
  }

  // explainEnding mirrors app.explainEnding: why what the target names isn't
  // running, when the world has something on that; '' otherwise. brief is
  // the lookup's message, near the processes that only mention the name.
  explainEnding(t, ctx, brief, near = []) {
    const { flags } = ctx;
    if (flags.env || flags.tree || flags.warnings) return '';
    const list = findEndings(this, t, flags.exact);
    if (list.length === 0 || !list.named && saysType(ctx.line, t, this.hintSystem(ctx.cwd))) return '';
    if (flags.short && !flags.json) return renderEndingShort(list[0], flags.color);
    let hints = [];
    if (!flags.short) hints = list.named ? this.unclear(t, ctx) : this.suggestions(t, ctx, EXIT.NOT_FOUND);
    if (flags.json) return this.emit(ctx, jsonErrorEntry(t, brief, null, near, hints, list.map((e) => endingObject(this, e))));
    const meant = hints.length > 0 ? `\n${didYouMean(hints)}\n` : '';
    return renderEnding(this, t, list, flags.color, flags.verbose) + meant;
  }

  // runDown is `witr down` (internal/app/down.go).
  runDown(parsed, version) {
    const { targets, flags, filters } = parsed;
    const bad = (msg) => ({ text: flags.json ? this.failedDownJSON(version, msg) : `Error: ${msg}\n`, exit: EXIT.INVALID_INPUT });
    if (colorConflict(flags)) return bad(colorConflict(flags));
    const invalid = targets.map(targetValueError).find((why) => why);
    if (invalid) return bad(invalid);
    let since = targets.length ? null : this.bootedAt();
    if (filters.sinceGiven) {
      try { since = parseSince(filters.since.trim(), this.now()); } catch (e) { return bad(e.message); }
    }
    if (targets.length) return this.explainDown(parsed, version, since);
    const list = downEndings(this, since);
    const exit = list.length ? EXIT.WARNINGS : EXIT.OK;
    if (flags.json) return { text: downJSON(this, list, since, version) + '\n', exit };
    // The binary says on stderr that nothing is down.
    if (flags.short) return { text: list.map((e) => renderEndingShort(e, flags.color)).join('') || renderNothingDown(this, since), exit };
    return { text: renderDown(this, list, since, flags.color, flags.verbose), exit };
  }

  // explainDown mirrors app.explainDown: everything of the names asked for that
  // isn't running.
  explainDown(parsed, version, since) {
    const { flags } = parsed;
    const names = parsed.targets.map((x) => String(x.value).trim());
    const { endings: list, known } = downNamed(this, names, flags.exact, since);
    const line = { ...this.commandLine(parsed), several: names.length > 1 };
    const running = [];
    const runningNames = [];
    const errors = [];
    names.forEach((name, i) => {
      const runs = this.runningCalled(name, flags.exact);
      if (runs.length) runningNames.push(name);
      running.push(...runs.filter((m) => !running.some((x) => x.PID === m.PID)));
      if (known[i] || runs.length) return;
      const t = { type: 'name', value: String(parsed.targets[i].value) };
      errors.push({ target: t, error: `no running process or service named ${goQuote(name)}; nothing on record of one that isn't running either`, hints: failed(line, t, this.hintSystem()) });
    });
    const r = { list, names, running, runningNames, errors, since };
    const exit = errors.length ? EXIT.NOT_FOUND : anyBad(list) ? EXIT.WARNINGS : EXIT.OK;
    if (names.length === 1 && errors.length && !flags.json) return { text: `Error: ${withMeant(errors[0].error, errors[0].hints)}\n`, exit };
    if (flags.json) return { text: downJSON(this, list, since, version, null, r) + '\n', exit };
    if (!flags.short) return { text: renderDownNamed(this, r, flags.color, flags.verbose), exit };
    const lines = list.map((e) => renderEndingShort(e, flags.color)).join('') || renderNothingDown(this, since, r, flags.color);
    return { text: lines + renderNotKnown(errors, flags.color), exit };
  }

  // runningCalled mirrors app.runningCalled: the programs that name fits by what
  // they, or their containers, are called, the closest only.
  runningCalled(name, exact) {
    const found = answersOf(this.findName(name)).filter((f) => f.fit !== FIT.ARGUMENT && (!exact || f.fit === FIT.IS_NAME));
    if (!found.length) return [];
    const groups = this.groupFound(found, name);
    return groups.filter((g) => g.fit === groups[0].fit).map((g) => this.nearMatch(g));
  }

  // failedDownJSON mirrors printFailedDown: a command line witr down can't
  // use, with the reason in Error.
  failedDownJSON(version, msg, hints = []) {
    return downJSON(this, [], null, version, { Error: msg, ...suggested({ hints }) }) + '\n';
  }

  // processTarget mirrors app.processTarget.
  processTarget(t, ctx) {
    const { flags } = ctx;
    const bad = targetValueError(t);
    if (bad) return this.report(t, ctx, bad, EXIT.INVALID_INPUT);
    if (t.type === 'container') return this.processContainerTarget(t, ctx);
    if (t.type === 'name' && !flags.exact) return this.processName(t, ctx);

    const value = String(t.value).trim();
    let pids;
    let notFound;
    if (t.type === 'pid') {
      const pid = parseInt(value, 10);
      pids = [pid];
    } else if (t.type === 'port') {
      pids = this.resolvePorts(parseInt(value, 10));
      notFound = `no process listening on port ${parseInt(value, 10)}`;
    } else if (t.type === 'file') {
      const f = this.resolveFile(t.value, ctx.cwd);
      pids = f.pids;
      notFound = f.error;
    } else {
      pids = this.resolveName(value, flags.exact);
      notFound = `no running process or service named ${goQuote(value)}`;
    }
    if (pids.length === 0) {
      // handleResolveError: a port no visible process holds may still be
      // published for a container.
      if (t.type === 'port') {
        const c = this.resolveContainerByPort(parseInt(value, 10));
        if (c) return this.explainContainer(t, `port ${t.value}`, c, ctx);
      }
      return this.report(t, ctx, notFound, EXIT.NOT_FOUND);
    }

    // Matches of one program are explained by the process that started the
    // rest, or for workers left on a port by a master that exited, by the
    // first of them; only separate programs are listed to pick from.
    let pid = pids[0];
    let under = [];
    const notRunning = t.type === 'name' ? this.failedByName(t, ctx, () => this.exactFit(value)) : [];
    if (this.needsGroup(t, pids)) {
      const groups = this.group(t, pids);
      if (groups.length > 1) return this.reportChoices(t, ctx, groups, { nearMatches: [], notRunning });
      pid = groups[0].pid;
      under = groups[0].under.map((u) => this.processMatch(u, groups[0].sharesSocket));
    }

    if (!this.procByPid.has(pid)) return this.report(t, ctx, `process ${pid} does not exist`, EXIT.NOT_FOUND);
    return this.explainProcess(t, ctx, pid, { alsoMatched: under, notRunning });
  }

  // failedByName mirrors app.failedByName: the services that go by t, a name,
  // and failed, beside what the lookup found.
  failedByName(t, ctx, fit) {
    const { env, short, tree, warnings } = ctx.flags;
    if (env || short || tree || warnings) return [];
    if (saysType(ctx.line, t, this.hintSystem(ctx.cwd))) return [];
    const name = String(t.value).trim();
    return failedEndings(this, name, ctx.flags.exact, !/^[+-]?[0-9]+$/.test(name) && fit() === FIT.ARGUMENT);
  }

  // exactFit mirrors app.exactFit: --exact takes a whole name first, and else
  // a whole argument.
  exactFit(name) {
    const { skip } = this.callerChain();
    const called = (n) => (n || '').toLowerCase() === name.toLowerCase();
    const named = this.world.processes.some((p) => !skip.has(p.pid) && (called(p.command) || (p.source && p.source.type === 'systemd' && called(p.source.name.replace(/\.service$/, '')))));
    return named ? FIT.IS_NAME : FIT.ARGUMENT;
  }

  // processName mirrors app.processName: the process a name fits closest is
  // explained, programs it fits less closely are named beside it, and ones
  // that only mention it answer nothing.
  processName(t, ctx) {
    const name = String(t.value).trim();
    const { best, others, mentions } = this.nameAnswers(name);
    if (best.length === 0) {
      const msg = `no running process or service named ${goQuote(name)}`;
      if (mentions.length === 0) return this.report(t, ctx, msg, EXIT.NOT_FOUND);
      const near = ctx.flags.json ? mentions.map((f) => this.nearMatch(f)) : [];
      const why = this.explainEnding(t, ctx, msg, near);
      if (why) return { text: why, exit: EXIT.NOT_FOUND };
      const hints = this.suggestions(t, ctx, EXIT.NOT_FOUND);
      if (ctx.flags.json) return { text: this.emit(ctx, jsonErrorEntry(t, msg, null, near, hints)), exit: EXIT.NOT_FOUND };
      const inName = byName(mentions[0].fit);
      const list = mentions.map(({ pid }) => {
        const p = this.procByPid.get(pid);
        return listedMention(this.ancestryOf(p), name, inName ? '' : mentionIn(name, p.cmdline || ''));
      });
      const meant = hints.length > 0 ? `${didYouMean(hints)}\n\n` : '';
      return this.report(t, ctx, msg, EXIT.NOT_FOUND, hints, `${msg}\n\n${meant}${mentionsText(list, inName, ctx.flags.env, allHint(t, false, ctx.flags.env), ctx.flags.color)}`);
    }
    const nearMatches = others.map((g) => this.nearMatch(g));
    const notRunning = this.failedByName(t, ctx, () => best[0].fit);
    if (best.length > 1) return this.reportChoices(t, ctx, best, { nearMatches, notRunning });
    const { pid, under, fit } = best[0];
    const how = { alsoMatched: under.map((u) => this.processMatch(u)), matchedBy: FIT_NAMES[fit], nearMatches, notRunning };
    if (fit === FIT.ARGUMENT) {
      how.matchedArgument = matchedArgument(argumentsOf(this.procByPid.get(pid).cmdline || ''), name.toLowerCase());
      const { env, short, tree, warnings } = ctx.flags;
      if (!env && !short && !tree && !warnings) how.hints = this.unclear(t, ctx, true);
    }
    return this.explainProcess(t, ctx, pid, how);
  }

  // explainProcess mirrors app.explainProcess; how says how t matched pid.
  explainProcess(t, ctx, pid, how) {
    const { flags } = ctx;
    if (flags.env) return this.renderEnv(t, pid, ctx, how);
    const r = Object.assign(this.buildResult(pid, { verbose: flags.verbose, tree: flags.tree, target: t }), how);
    if (t.type === 'port') r.socketInfo = this.socketState(parseInt(String(t.value).trim(), 10));
    return this.renderResult(r, ctx);
  }

  // reportChoices mirrors app.reportChoices: the programs that answer t
  // equally well, to pick from.
  reportChoices(t, ctx, groups, how) {
    const { flags } = ctx;
    const hints = this.unclear(t, ctx);
    if (flags.json) {
      const matches = groups.flatMap((g) => [this.processMatch(g.pid), ...g.under.map((u) => ({ ...this.processMatch(u, g.sharesSocket), Under: g.pid }))]);
      return { text: this.emit(ctx, jsonErrorEntry(t, `multiple processes matched (${matches.length} results)`, matches, how.nearMatches, hints, how.notRunning.map((e) => endingObject(this, e)))), exit: EXIT.INVALID_INPUT };
    }
    const hint = flags.env ? 'witr --pid <pid> --env' : 'witr --pid <pid>';
    const meant = hints.length > 0 ? `\n${didYouMean(hints)}\n` : '';
    return { text: this.printMultiMatch(String(t.value), groups, how, flags.color, hint, allHint(t, flags.exact, flags.env)) + meant, exit: EXIT.INVALID_INPUT };
  }

  // nearMatch mirrors app.nearMatches, for one found process or group.
  nearMatch({ pid, fit }) {
    return { ...this.processMatch(pid), MatchedBy: FIT_NAMES[fit] };
  }

  // processMatch is app.processMatch, one candidate of an ambiguous target.
  processMatch(pid, sharesSocket = false) {
    const p = this.procByPid.get(pid);
    const m = { PID: pid, Command: p ? p.command : 'unknown', Cmdline: p ? p.cmdline || '' : '' };
    return sharesSocket ? { ...m, SharesSocket: true } : m;
  }

  // needsGroup mirrors target.NeedsGroup: several matches, or a container's
  // conmon alone.
  needsGroup(t, pids) {
    if (pids.length !== 1 || t.type !== 'name') return pids.length > 1;
    return firstProgram(splitWords((this.procByPid.get(pids[0]) || {}).cmdline || '')) === 'conmon';
  }

  // group mirrors target.Group: the processes a target matched, sorted into
  // separate programs, each {pid, under, sharesSocket}.
  group(t, pids) {
    if (t.type === 'port') return this.groupOwners(pids, this.portHolders(parseInt(t.value, 10)));
    return this.groupMatches(pids, t.type === 'name' ? String(t.value).trim() : '');
  }

  // groupOwners mirrors target.GroupOwners: a port's owners that hold one
  // socket, with the same parent and name, are what a master that exited (or
  // closed its own copy) left behind, so one match.
  groupOwners(pids, holders) {
    const out = [];
    for (const pid of pids) {
      const p = this.procByPid.get(pid);
      const g = p && out.find((m) => {
        const q = this.procByPid.get(m.pid);
        return q && q.ppid === p.ppid && q.command === p.command && holders.some((h) => h.includes(m.pid) && h.includes(pid));
      });
      if (!g) out.push({ pid, under: [] });
      else { g.under.push(pid); g.sharesSocket = true; }
    }
    return out;
  }

  // groupMatches mirrors target.GroupMatches: a match another match started
  // goes under that one. Nothing goes under an init system, a process
  // manager, or a shell or wrapper, unless the shell runs a script of the
  // name looked up; one that only carries the name for the match it started
  // (sh -c "devserver", flock /tmp/lock python3 app.py, conmon -n app) is left
  // out.
  //
  // fitFor, unless it's left out, is how closely the name fits each match: one
  // goes only under one it fits as closely.
  groupMatches(pids, query, fitFor = null) {
    const lower = query.toLowerCase();
    const carrier = new Set();
    if (lower !== '') pids = this.containerPrograms(pids, lower, carrier);
    const matched = new Set(pids);
    const parent = (pid) => {
      const p = this.procByPid.get(pid);
      return p && p.ppid !== pid && matched.has(p.ppid) && this.procByPid.has(p.ppid) ? p.ppid : null;
    };
    const separate = new Set();
    for (const pid of new Set(pids.map(parent).filter((p) => p !== null))) {
      const p = this.procByPid.get(pid);
      const name = programName(p.command);
      const cmdline = p.cmdline || '';
      const named = lower === '' || name.includes(lower) || (!LAUNCHERS.has(name) && scriptOf(splitWords(cmdline)).includes(lower));
      if (!LAUNCHERS.has(name)) {
        const matches = pids.filter((m) => parent(m) === pid);
        if (STARTS_OTHERS.has(name) || managesOthers(cmdline)) separate.add(pid);
        else if (!named && (carriesName(name, cmdline) || (matches.length === 1 && runsCommand(cmdline, this.procByPid.get(matches[0]).cmdline || '')))) carrier.add(pid);
      } else if (named) separate.add(pid);
      else if (!shellScript(name, cmdline).toLowerCase().includes(lower)) carrier.add(pid);
    }
    const top = (pid) => {
      const seen = new Set([pid]);
      for (let pp = parent(pid); pp !== null && !seen.has(pp) && !separate.has(pp); pp = parent(pp)) {
        seen.add(pp);
        if (!carrier.has(pp) && (!fitFor || fitFor(pp) <= fitFor(pid))) pid = pp;
      }
      return pid;
    };
    const groups = new Map();
    for (const pid of pids) {
      if (carrier.has(pid)) continue;
      const at = top(pid);
      if (!groups.has(at)) groups.set(at, { pid: at, under: [] });
      if (at !== pid) groups.get(at).under.push(pid);
    }
    return [...groups.values()];
  }

  // groupFound mirrors target.GroupFound: what findName found, sorted into
  // separate programs, the closest first.
  groupFound(found, query) {
    const fits = new Map(found.map((f) => [f.pid, f.fit]));
    // The program of a container of that name, whose conmon gives way to it.
    const contained = (pid) => {
      const conmon = (this.procByPid.get(pid) || {}).ppid;
      return fits.get(conmon) === FIT.CONTAINER && !conmonContainer(this.procByPid.get(conmon).cmdline || '').exec;
    };
    const fitFor = (pid) => {
      const f = fits.get(pid);
      return f && (f < FIT.CONTAINER || !contained(pid)) ? f : FIT.CONTAINER;
    };
    return this.groupMatches(found.map((f) => f.pid), query, fitFor)
      .map((g) => ({ ...g, fit: fitFor(g.pid) })).sort((x, y) => x.fit - y.fit);
  }

  // containerPrograms mirrors target.containerPrograms: pids with the main
  // program of each container whose name holds lower and whose conmon matched.
  // The conmons of programs `podman exec` started there become carriers.
  containerPrograms(pids, lower, carrier) {
    const out = [];
    const execs = [];
    const found = new Set();
    for (const pid of pids) {
      out.push(pid);
      const p = this.procByPid.get(pid);
      if (!p || programName(p.command) !== 'conmon') continue;
      const { id, name, exec } = conmonContainer(p.cmdline || '');
      if (!name.toLowerCase().includes(lower)) continue;
      if (exec) { execs.push({ pid, id }); continue; }
      const started = this.world.processes.filter((c) => c.ppid === pid && c.pid !== pid);
      if (started.length === 0) continue;
      const main = started.reduce((a, b) => {
        const [at, bt] = [this.startedAtMs(a), this.startedAtMs(b)];
        return bt < at || (bt === at && b.pid < a.pid) ? b : a;
      });
      found.add(id);
      if (!pids.includes(main.pid)) out.push(main.pid);
    }
    for (const e of execs) if (found.has(e.id)) carrier.add(e.pid);
    return out;
  }

  // renderEnv mirrors app.renderEnv: the environment of pid, for --env; how
  // says how the target matched it.
  renderEnv(t, pid, ctx, how = {}) {
    const proc = this.procByPid.get(pid);
    // An environment witr isn't allowed to read is not an empty one.
    if (!this.envReadable(proc)) {
      return this.report(t, ctx, `can't read the environment of process ${pid} (insufficient permissions)`, EXIT.PERMISSION);
    }
    const r = { target: t, process: proc, ancestry: [proc], ...how };
    if (ctx.flags.json) return { text: this.emit(ctx, toEnvJSON(r, t)), exit: EXIT.OK };
    return { text: renderEnvOnly(r, ctx.flags.color), exit: EXIT.OK };
  }

  // processContainerTarget mirrors app.processContainerTarget.
  processContainerTarget(t, ctx) {
    const { flags } = ctx;
    const matches = this.resolveContainer(t.value, flags.exact);
    if (matches.length === 0) {
      // app.findContainer: the stopped ones that match, by name.
      const stopped = findEndings(this, t, flags.exact).filter((e) => e.container);
      const named = stopped.map((e) => `${e.name} (${e.container.runtime}, ${e.container.status})`);
      let msg = `no container found matching ${goQuote(t.value)}`;
      if (stopped.length === 1) msg = `container ${stopped[0].name} (${stopped[0].container.runtime}) is not running: ${stopped[0].container.status}`;
      else if (stopped.length) msg = `no running container matches ${goQuote(t.value)}; stopped: ${named.join(', ')}`;
      return this.report(t, ctx, msg, EXIT.NOT_FOUND);
    }
    if (matches.length > 1) {
      if (flags.json) {
        return { text: this.emit(ctx, jsonErrorEntry(t, `multiple containers matched (${matches.length} results)`, matches.map((m) => containerMatchJSON(m, this)))), exit: EXIT.INVALID_INPUT };
      }
      return { text: printContainerMultiMatch(matches, flags.color), exit: EXIT.INVALID_INPUT };
    }
    return this.explainContainer(t, `container ${matches[0].name}`, matches[0], ctx);
  }

  // explainContainer mirrors app.explainContainer: a container whose main
  // process is visible gets the full analysis of that process, with the
  // container's details; otherwise the runtime's own view of the container.
  // --env shows the main process's environment, and without it fails.
  explainContainer(t, label, match, ctx) {
    const { flags } = ctx;
    const pid = this.containerMainPID(match);
    if (flags.env) {
      if (pid === 0) return this.report(t, ctx, `container ${match.name} has no process visible from here`, EXIT.NOT_FOUND, []);
      return this.renderEnv(t, pid, ctx);
    }
    if (pid === 0) return this.renderContainerMatch(t, label, match, ctx);
    const r = this.buildResult(pid, { verbose: flags.verbose, tree: flags.tree, target: t, container: match });
    const shown = { ...r.process, container: formatContainerLine(match) };
    r.process = shown;
    r.ancestry = [...r.ancestry.slice(0, -1), shown];
    if (!r.container) r.container = match;
    if (t.type === 'port') r.socketInfo = this.socketState(parseInt(String(t.value).trim(), 10));
    return this.renderResult(r, ctx);
  }

  // renderResult mirrors app.renderResult: --warnings over --tree over
  // --short; JSON's own modes the other way round.
  renderResult(r, ctx) {
    const { flags } = ctx;
    if (flags.json) {
      let js;
      if (flags.short) js = toShortJSON(r, r.target);
      else if (flags.tree) js = toTreeJSON(r, r.target);
      else if (flags.warnings) js = toWarningsJSON(r, r.target);
      else js = resultToJSON(r, this);
      return { text: this.emit(ctx, js), exit: exitFor(r) };
    }
    let text;
    if (flags.warnings) text = renderWarnings(r, flags.color);
    else if (flags.tree) text = renderTree(r, flags.color) + ((r.alsoMatched || []).some((m) => m.SharesSocket) ? alsoMatchedLine(r, flags.color) : '');
    else if (flags.short) text = renderShort(r, flags.color);
    else {
      text = this.renderStandard(r, flags.color, flags.verbose);
      if (r.hints && r.hints.length > 0) text += `\n${didYouMean(r.hints)}\n`;
    }
    return { text, exit: exitFor(r) };
  }

  // renderContainerMatch mirrors app.renderContainerMatch, the runtime's view
  // of a container whose processes aren't visible: its own warnings make it
  // exit 1, as a process's do.
  renderContainerMatch(t, label, match, ctx) {
    const { flags } = ctx;
    const exit = containerWarnings(match).length ? EXIT.WARNINGS : EXIT.OK;
    if (flags.json) return { text: this.emit(ctx, containerToJSON(label, match, this)), exit };
    if (flags.warnings) return { text: renderContainerWarnings(match, flags.color), exit };
    if (flags.tree) return { text: renderContainerTree(match, flags.color), exit };
    if (flags.short) return { text: renderContainerShort(match, flags.color), exit };
    return { text: renderContainerFallback(label, match, flags.color, flags.verbose, this), exit };
  }

  // printMultiMatch mirrors output.PrintChoices.
  printMultiMatch(name, groups, { nearMatches: near, notRunning }, color, hint, everyHint) {
    const list = groups.map(({ pid, under, sharesSocket }) => listedChoice(this.ancestryOf(this.procByPid.get(pid)), under, sharesSocket));
    let s = `Multiple matching processes found:\n\n${entriesText(list, true, color)}`;
    if (near.length > 0) s += `\nNear matches: ${nearMatchesText(near)}\n`;
    if (notRunning.length > 0) s += `\n${notRunningLines(this, name, notRunning, color)}`;
    s += `\nRe-run with:\n  ${hint}\n`;
    if (everyHint) s += `\nOr explain every match:\n  ${everyHint}\n`;
    return s;
  }

  // ---- standard render (standard.go) -----------------------------------

  renderStandard(r, color, verbose) {
    if (r.ancestry.length === 0) return 'No process information available.\n';
    let o = '';
    const proc = r.ancestry[r.ancestry.length - 1];

    // A port's socket-activated service answers it before it starts
    // (standard.go: ResolvedTarget).
    const targetName = r.resolvedTarget || proc.command;
    o += color
      ? `${ESC.blue}Target${ESC.reset}      : ${targetName}\n\n`
      : `Target      : ${targetName}\n\n`;

    // Process line + health tag (Forked is JSON only).
    o += color
      ? `${ESC.blue}Process${ESC.reset}     : ${ESC.bold}${proc.command}${ESC.reset} (pid ${proc.pid})`
      : `Process     : ${proc.command} (pid ${proc.pid})`;
    if (proc.health && proc.health !== 'healthy') {
      o += color ? ` ${ESC.bold}[${proc.health}]${ESC.reset}` : ` [${proc.health}]`;
    }
    o += '\n';
    o += alsoMatchedLine(r, color);
    o += matchedLines(r, color);
    o += notRunningLines(this, String(r.target.value), r.notRunning || [], color);

    if (proc.user && proc.user !== 'unknown') {
      const user = proc.user + integrityNote(proc.integrityLevel) + loginNote(proc);
      o += color ? `${ESC.blue}User${ESC.reset}        : ${user}\n` : `User        : ${user}\n`;
    }
    const security = securityLabel(proc);
    if (security) o += color ? `${ESC.blue}Security${ESC.reset}    : ${security}\n` : `Security    : ${security}\n`;
    if (proc.container) {
      const line = containerLine(proc);
      o += color ? `${ESC.blue}Container${ESC.reset}   : ${line}\n` : `Container   : ${line}\n`;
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

    // With the unit's Restart= or the container's restart policy.
    let policy = '';
    if (r.source.type === 'systemd') policy = (r.source.details && r.source.details.Restart) || '';
    else if (r.container) policy = r.container.restartPolicy;
    const restarts = restartsValue(r.restartCount, policy);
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
        if (gap) o += `${ESC.bold}${gap}${ESC.reset} ${ESC.magenta}→${ESC.reset} `;
        const bold = i === r.ancestry.length - 1 ? ESC.bold : '';
        o += `${bold}${name}${ESC.reset} (pid ${p.pid})`;
        if (i < r.ancestry.length - 1) o += ` ${ESC.magenta}→${ESC.reset} `;
      } else {
        if (gap) o += `${gap} → `;
        o += `${name} (pid ${p.pid})`;
        if (i < r.ancestry.length - 1) o += ` → `;
      }
    });
    o += '\n\n';

    // Source
    const label = r.source.type;
    o += color ? `${ESC.cyan}Source${ESC.reset}      : ${sourceName(r.source)}\n` : `Source      : ${sourceName(r.source)}\n`;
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
    // Source details (a launchd job's type, the process it runs for, its
    // triggers and KeepAlive), before Logs; the plist is the Plist File line
    // already.
    const details = r.source.details || {};
    for (const [key, dl] of [['type', 'Type'], ['for', 'For'], ['plist', 'Plist'], ['triggers', 'Trigger'], ['keepalive', 'KeepAlive']]) {
      const val = details[key];
      if (val === undefined || (key === 'plist' && val === r.source.unitFile)) continue;
      const lbl = ' '.repeat(14) + dl;
      o += color ? `${ESC.cyan}${lbl}${ESC.reset} : ${val}\n` : `${lbl} : ${val}\n`;
    }
    // A Windows service's stored recovery actions, one for each failure.
    if (details.recovery) {
      o += color ? `${ESC.cyan}Recovery${ESC.reset}    : ${details.recovery}\n` : `Recovery    : ${details.recovery}\n`;
    }
    o += logsLine(sourceLogs(r), color);
    o += loginLine(r.login, color);
    o += cluesLine(r, color);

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

    if (r.notes.length) o += '\n' + notesLine(r.notes, color);

    // Warnings.
    if (r.warnings.length > 0) {
      o += color ? `\n${ESC.red}Warnings${ESC.reset}    :\n` : `\nWarnings    :\n`;
      for (const w of r.warnings) o += `  • ${w}\n`;
    }

    if (verbose) o += this.renderVerbose(r, proc, color);
    return o;
  }

  renderVerbose(r, proc, color) {
    let o = '\n';

    // The resource context: on Linux, the CPU averaged over the process's
    // life (the playground's machines have no sleep or thermal data).
    if (r.resourceContext) {
      const cpu = goFixed(r.resourceContext.cpuUsage, 1);
      if (!color) o += `CPU (avg)   : ${cpu}%\n`;
      else if (r.resourceContext.cpuUsage > 70) o += `${ESC.red}CPU (avg)${ESC.reset}   : ${ESC.bold}${cpu}%${ESC.reset}\n`;
      else o += `${ESC.green}CPU (avg)${ESC.reset}   : ${cpu}%\n`;
    }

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
    const fc = r.fileContext || {};
    const locked = fc.lockedFiles || [];
    if (proc.openFiles > 0 && proc.fileLimitUnknown) {
      // The process's own limit can't be read (macOS): the count alone.
      o += color ? `\n${ESC.green}Open Files${ESC.reset}  : ${proc.openFiles}\n` : `\nOpen Files  : ${proc.openFiles}\n`;
    } else if (proc.openFiles > 0 && !proc.fileLimit) {
      o += color ? `\n${ESC.green}Open Files${ESC.reset}  : ${proc.openFiles} of unlimited\n` : `\nOpen Files  : ${proc.openFiles} of unlimited\n`;
    } else if (proc.openFiles > 0 && proc.fileLimit > 0) {
      const pct = (proc.openFiles / proc.fileLimit) * 100;
      if (color && pct > 80) {
        o += `\n${ESC.red}Open Files${ESC.reset}  : ${ESC.bold}${proc.openFiles} of ${proc.fileLimit} (${goFixed(pct, 0)}%)${ESC.reset}\n`;
      } else {
        o += color
          ? `\n${ESC.green}Open Files${ESC.reset}  : ${proc.openFiles} of ${proc.fileLimit} (${goFixed(pct, 0)}%)\n`
          : `\nOpen Files  : ${proc.openFiles} of ${proc.fileLimit} (${goFixed(pct, 0)}%)\n`;
      }
    }
    if (locked.length > 0) {
      o += color ? `${ESC.green}Locks${ESC.reset}       : ${locked[0]}\n` : `Locks       : ${locked[0]}\n`;
      for (let i = 1; i < locked.length; i++) {
        if (i >= MAX_DISPLAY_ITEMS) { o += `              ... and ${locked.length - i} more\n`; break; }
        o += `              ${locked[i]}\n`;
      }
    }
    if (fc.lockNote) {
      if (locked.length > 0) o += `              ${fc.lockNote}\n`;
      else o += color ? `${ESC.green}Locks${ESC.reset}       : ${fc.lockNote}\n` : `Locks       : ${fc.lockNote}\n`;
    }

    if (proc.fdCount > 0) {
      // fdSummary: the count alone where the limit can't be read (macOS).
      const fds = proc.fdLimitUnknown ? String(proc.fdCount) : proc.fdLimit ? proc.fdCount + '/' + proc.fdLimit : proc.fdCount + '/unlimited';
      o += color
        ? `\n${ESC.green}File Descriptors${ESC.reset}: ${fds}\n`
        : `\nFile Descriptors: ${fds}\n`;
    }

    // Socket state, for a port: the port's TCP state and what it means.
    const info = r.socketInfo;
    if (info) {
      o += color ? `${ESC.green}Socket${ESC.reset}      : ${info.state}\n` : `Socket      : ${info.state}\n`;
      if (info.explanation) o += `              ${info.explanation}\n`;
      if (info.workaround) o += color ? `              ${ESC.bold}${info.workaround}${ESC.reset}\n` : `              ${info.workaround}\n`;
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

  // ---- witr all (internal/app/all.go, pipeline/all.go) -----------------

  // runAll explains every process of the world, or every one matching the
  // filters, in the view the flags pick. version names the witr in --json;
  // cwd is where relative --file paths start.
  runAll(parsed, version, cwd) {
    const { targets, flags, filters } = parsed;
    const view = allView(flags);
    const line = this.commandLine(parsed);
    let spec;
    try {
      if (colorConflict(flags)) throw new Error(colorConflict(flags));
      spec = allSpec(targets, flags, filters, this.now(), this.world.uids || {});
    } catch (e) {
      // As allFailed: with --json, the snapshot document with the reason in
      // Errors, and nothing on stderr.
      const hints = e.target ? failed(line, e.target, this.hintSystem(cwd)) : [];
      if (!flags.json) return { text: `Error: ${withMeant(e.message, hints)}\n`, exit: EXIT.INVALID_INPUT };
      return { text: this.failedSnapshotJSON(view, version, e.message, hints, e.target) + '\n', exit: EXIT.INVALID_INPUT };
    }
    const snap = this.analyzeAll(spec, view, cwd || `/home/${this.world.promptUser}`, line);
    snap.version = version || '';

    let text;
    if (flags.json) text = allToJSON(snap, view, this) + '\n';
    else text = renderAll(snap, { view, verbose: flags.verbose, color: flags.color }, this);

    const exit = spec.hasTargets && snap.targeted === 0 ? EXIT.NOT_FOUND : EXIT.OK;
    // pids, the processes listed, tell the tutorial what witr all found.
    return { text, exit, pids: snap.results.map((r) => r.process.pid) };
  }

  // allFailedJSON is the snapshot document witr all --json prints when its
  // command line can't be parsed (allFlagError); the message itself goes to
  // stderr.
  allFailedJSON(flags, version, msg, hints) {
    return this.failedSnapshotJSON(allView(flags), version, msg, hints) + '\n';
  }

  // failedSnapshotJSON mirrors printFailedSnapshot: a run that couldn't
  // start, with the reason in Errors.
  failedSnapshotJSON(view, version, msg, hints, target) {
    const failed = {
      capturedAt: this.now(), hostname: this.world.hostname, version: version || '', bootedAt: null, total: 0,
      filters: null, results: [], errors: [{ target, error: msg, hints }],
    };
    return allToJSON(failed, view, this);
  }

  // bootedAt is when the world's machine started: PID 1's start.
  bootedAt() {
    const init = this.procByPid.get(1);
    return init && init.startedAgo ? this.now() - init.startedAgo * 1000 : null;
  }

  // analyzeAll mirrors resolveAllTargets and pipeline.AnalyzeAll on the world.
  analyzeAll(spec, view, cwd, line) {
    const procs = [...this.world.processes].sort((a, b) => a.pid - b.pid);
    const snap = {
      capturedAt: this.now(), hostname: this.world.hostname, bootedAt: this.bootedAt(), total: procs.length,
      filters: spec.record, results: [], errors: [], targeted: 0,
    };
    const fail = (type, value, error) => ({ target: { type, value }, error });
    // missing is fail for a target that nothing answers, with what it may
    // have been meant as.
    const missing = (type, value, error) => ({ ...fail(type, value, error), hints: failed(line, { type, value }, this.hintSystem(cwd)) });

    let allowed = null;
    const rank = new Map(); // how closely a name fits each process
    const hidden = [];
    if (spec.hasTargets) {
      allowed = new Set();
      for (const name of spec.names) {
        const found = spec.exact ? [] : matching(this.findName(name.trim()));
        found.forEach(({ pid, fit }) => { if (!allowed.has(pid) || fit < rank.get(pid)) rank.set(pid, fit); });
        const hits = spec.exact ? this.resolveName(name.trim(), true) : found.map((f) => f.pid);
        if (hits.length === 0) snap.errors.push(missing('name', name, notFoundMessage({ type: 'name', value: name.trim() })));
        hits.forEach((pid) => allowed.add(pid));
      }
      for (const pid of spec.pids) {
        if (!this.procByPid.has(pid)) snap.errors.push(missing('pid', String(pid), `process ${pid} does not exist`));
        else allowed.add(pid);
      }
      const containerTargets = [];
      for (const port of spec.ports) {
        const hits = this.resolvePorts(port);
        if (hits.length === 0) {
          // As with witr --port, a port only a container publishes stands
          // for that container.
          const c = this.resolveContainerByPort(port);
          if (c) containerTargets.push({ match: c, target: { type: 'port', value: String(port) } });
          else snap.errors.push(missing('port', String(port), notFoundMessage({ type: 'port', value: port })));
        }
        hits.forEach((pid) => allowed.add(pid));
      }
      for (const file of spec.files) {
        const f = this.resolveFile(file, cwd);
        if (f.pids.length === 0) snap.errors.push(missing('file', file, f.error));
        f.pids.forEach((pid) => allowed.add(pid));
      }
      for (const q of spec.containers) {
        const matches = this.resolveContainer(q, spec.exact);
        if (matches.length === 0) snap.errors.push(missing('container', q, notFoundMessage({ type: 'container', value: q })));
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

    const opts = { verbose: spec.verbose && view === VIEW.STANDARD, tree: view === VIEW.TREE };
    // Each result answers its PID, as AnalyzeAll's AnalyzeConfig.Target.
    let unknownOwners = 0;
    const flat = view !== VIEW.SUMMARY && view !== VIEW.SUMMARY_TREE;
    const ordered = flat ? [...procs].sort((a, b) => (rank.get(a.pid) || 0) - (rank.get(b.pid) || 0)) : procs;
    for (const p of ordered) {
      if (allowed && !allowed.has(p.pid)) continue;
      snap.targeted++;
      const r = this.buildResult(p.pid, { ...opts, target: { type: 'pid', value: String(p.pid) } });
      if (spec.filter.users.length > 0 && (!r.process.user || r.process.user === 'unknown')) unknownOwners++;
      if (!matchFilter(spec.filter, r, this)) continue;
      // --env: an environment witr can't read is a process not read.
      if (view === VIEW.ENV && !this.envReadable(p)) {
        snap.errors.push({ pid: p.pid, command: p.command, error: "can't read its environment (insufficient permissions)" });
        continue;
      }
      snap.results.push(r);
    }
    // As unmatchableNotes. The playground's user database is the world's
    // uids, so a name no process here runs as and that isn't there counts as
    // no user on this system.
    snap.notes = [];
    for (const u of spec.filter.users) {
      if (/^[+-]?\d+$/.test(u) || procs.some((p) => matchUser([u], p.user || '')) || Object.hasOwn(this.world.uids || {}, u)) continue;
      const meant = closestValue(u, procs.map((p) => p.user || ''), misspelt);
      snap.notes.push(`--user ${goQuote(u)}: no such user on this system${meant ? `; did you mean ${goQuote(meant)}?` : ''}`);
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
  if (i === 0 && p.ppid > 1) return `? (parent pid ${p.ppid} exited)`;
  return '? (original parent exited)';
}

function chainName(p) {
  if (p.command) return p.command;
  if (p.cmdline) return p.cmdline;
  return '(unknown)';
}

function renderShort(r, color) {
  return `${chainText(r.ancestry, color, new Set(), r.ancestry.slice(-1).map((p) => p.pid))}\n`;
}

// chainText mirrors output.printChain: what started a process on one line, down
// to the process itself or several alike.
function chainText(chain, color, matched, pids) {
  let o = '';
  chain.forEach((proc, i) => {
    if (i > 0) o += color ? `${ESC.magenta} → ${ESC.reset}` : ` → `;
    const gap = parentGap(chain, i);
    if (gap) o += color ? `${ESC.bold}${gap}${ESC.reset}${ESC.magenta} → ${ESC.reset}` : `${gap} → `;
    const last = i === chain.length - 1;
    const pid = last ? pids.join(', ') : proc.pid;
    if (color) o += `${last || matched.has(proc.pid) ? ESC.bold : ''}${chainName(proc)}${ESC.reset} (pid ${pid})`;
    else o += `${chainName(proc)} (pid ${pid})`;
  });
  return o;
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
      o += color ? `${ESC.bold}${gap}${ESC.reset}\n` : `${gap}\n`;
    }
    branch();
    if (color) {
      const bold = i === chain.length - 1 ? ESC.bold : '';
      o += `${bold}${chainName(proc)}${ESC.reset} (pid ${proc.pid})\n`;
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
      o += `${baseIndent}${ESC.magenta}${connector}${ESC.reset}${chainName(child)} (pid ${child.pid})\n`;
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
    ? `${ESC.green}Children${ESC.reset} of ${rootName} (pid ${root.pid}):\n`
    : `Children of ${rootName} (pid ${root.pid}):\n`;
  if (children.length === 0) {
    return o + (color ? `No child processes found.\n` : `No child processes found.\n`);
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
      ? `  ${ESC.magenta}${connector}${ESC.reset}${childName} (pid ${child.pid})\n`
      : `  ${connector}${childName} (pid ${child.pid})\n`;
  }
  return o;
}

// pidList mirrors output.pidList: the first of the PIDs and how many more.
function pidList(pids, limit = 10) {
  const more = pids.length - limit;
  return `pid ${pids.slice(0, limit).join(', ')}${more > 0 ? `, and ${more} more` : ''}`;
}

// alsoMatchedLine mirrors output.printAlsoMatched: the target's other matches
// that belong to the process shown, or "".
function alsoMatchedLine(r, color) {
  const under = r.alsoMatched || [];
  if (under.length === 0) return '';
  const name = under[0].Command && under.every((m) => m.Command === under[0].Command) ? `${under[0].Command} ` : '';
  const noun = under.length === 1 ? 'process' : 'processes';
  const pids = pidList(under.map((m) => m.PID));
  const proc = r.ancestry && r.ancestry[r.ancestry.length - 1];
  const line = under[0].SharesSocket
    ? `${under.length} more ${proc && proc.parentExited ? 'orphaned ' : ''}${name}${noun} sharing its socket (${pids})`
    : `${under.length} ${name}${noun} under it (${pids})`;
  return color ? `${ESC.blue}Also matched${ESC.reset}: ${line}\n` : `Also matched: ${line}\n`;
}

// nearMatchesText mirrors output.NearMatches.
function nearMatchesText(near) {
  const more = near.length - 5;
  return near.slice(0, 5).map((m) => `${m.Command} (pid ${m.PID})`).join(', ') + (more > 0 ? `, and ${more} more` : '');
}

// matchedLines mirrors output.printMatched: how the name fits the process
// when its own name doesn't have it, and the programs it fits less closely.
function matchedLines(r, color) {
  const line = (label, value) => `${color ? `${ESC.blue}${label}${ESC.reset}` : label}${' '.repeat(12 - label.length)}: ${value}\n`;
  let o = '';
  if (r.matchedBy === 'argument') {
    const arg = r.matchedArgument.length > 200 ? excerpt(r.matchedArgument, String(r.target.value).trim()) : r.matchedArgument;
    o += line('Matched', `by ${arg} on its command line`);
  }
  else if (r.matchedBy === 'container') o += line('Matched', "by its container's name");
  if (r.nearMatches && r.nearMatches.length > 0) o += line('Near matches', nearMatchesText(r.nearMatches));
  return o;
}

// excerpt mirrors output.Excerpt: cmdline around the first place it holds
// word.
function excerpt(cmdline, word) {
  const line = [...cmdline];
  const i = cmdline.toLowerCase().indexOf(word.toLowerCase());
  const at = i > 0 ? [...cmdline.slice(0, i)].length : 0;
  const from = Math.max(at - 40, 0);
  const to = Math.min(at + [...word].length + 60, line.length);
  return (from > 0 ? '…' : '') + line.slice(from, to).join('') + (to < line.length ? '…' : '');
}

// listedChoice, listedMention, entriesOf, linesBelow and entriesText mirror
// output's listed.go: the processes of a list to pick from, or that only
// mention a name, on one line where nothing shown would tell them apart.
function listedChoice(chain, under, sharesSocket) {
  const { cmdline = '' } = chain[chain.length - 1];
  return { chain, under, sharesSocket, key: cmdline, shared: commandLine(cmdline), own: commandLine(cmdline) };
}

function listedMention(chain, word, argument) {
  const own = argument ? excerpt(chain[chain.length - 1].cmdline || '', word) : '';
  return { chain, under: [], key: argument, shared: [...argument].length > 100 ? excerpt(argument, word) : argument, own };
}

const lastPID = (l) => l.chain[l.chain.length - 1].pid;

function entriesOf(list) {
  const byPID = new Map(list.map((l) => [lastPID(l), l]));
  const linked = new Set(); // the matches in the chain of one they started
  for (const l of list) {
    for (const { pid } of l.chain.slice(0, -1)) {
      const m = byPID.get(pid);
      if (m && m.under.length === 0 && m.chain.length < l.chain.length) linked.add(pid);
    }
  }
  const alike = new Map();
  for (const l of list) {
    if (linked.has(lastPID(l))) continue;
    const last = l.chain[l.chain.length - 1];
    const k = JSON.stringify([l.chain.slice(0, -1).map((p) => p.pid), !!last.parentExited, last.ppid, chainName(last), l.key, l.under.length > 0 ? last.pid : 0]);
    alike.set(k, [...(alike.get(k) || []), l]);
  }
  const said = new Set();
  return [...alike.values()].map((group) => {
    const { chain, under, sharesSocket } = group[0];
    const matched = new Set(chain.slice(0, -1).map((p) => p.pid).filter((pid) => linked.has(pid)));
    const about = [...matched].filter((pid) => !said.has(pid)).map((pid) => byPID.get(pid));
    for (const pid of matched) said.add(pid);
    return { chain, under, sharesSocket, matched, pids: group.map(lastPID), lines: linesBelow([...about, ...group], matched.size + group.length) };
  });
}

function linesBelow(about, matched) {
  const by = new Map();
  for (const l of about) by.set(l.key, [...(by.get(l.key) || []), l]);
  const out = [];
  for (const ls of by.values()) {
    const line = ls.length === 1 ? ls[0].own : ls[0].shared;
    if (line) out.push(ls.length < matched ? `pid ${ls.map(lastPID).join(', ')}: ${line}` : line);
  }
  return out;
}

function entriesText(list, numbered, color) {
  let o = '';
  entriesOf(list).forEach((e, i) => {
    const more = e.under.length > 0 ? `, and ${e.under.length} ${e.sharesSocket ? 'more sharing its socket' : 'under it'} (${pidList(e.under, e.under.length)})` : '';
    o += `${numbered ? `[${i + 1}] ` : '  '}${chainText(e.chain, color, e.matched, e.pids)}${more}\n`;
    for (const line of e.lines) o += `    ${line}\n`;
  });
  return o;
}

// mentionIn mirrors target.MentionIn: the word of a command line that has name
// in it, or all of it when no single one does.
function mentionIn(name, cmdline) {
  const query = pathQuery(name.trim().toLowerCase());
  return splitWords(cmdline).find((w) => slashes(w.toLowerCase()).includes(query)) || cmdline;
}

// mentionsText mirrors output.PrintMentions: the processes that only mention
// a name nothing running has, and how to explain them.
function mentionsText(list, inName, env, every, color) {
  const n = list.length;
  let o;
  if (n === 1) o = inName ? '1 process has it only as part of a word in its name:\n' : '1 process mentions it on its command line:\n';
  else o = inName ? `${n} processes have it only as part of a word in their names:\n` : `${n} processes mention it on their command lines:\n`;
  o += entriesText(list, false, color);
  o += `\nIf that's what you mean, run:\n  witr --pid ${n === 1 ? lastPID(list[0]) : '<pid>'}${env ? ' --env' : ''}`;
  return n > 1 ? `${o}\n\nOr explain every one:\n  ${every}` : o;
}

function renderWarnings(r, color) {
  let o = '';
  const proc = r.ancestry.length > 0 ? r.ancestry[r.ancestry.length - 1] : r.process;
  if (color) {
    o += `${ESC.blue}Process${ESC.reset}     : ${ESC.bold}${proc.command}${ESC.reset} (pid ${proc.pid})\n`;
    o += alsoMatchedLine(r, color);
    o += `${ESC.blue}Command${ESC.reset}     : ${commandLine(proc.cmdline || proc.command)}\n`;
  } else {
    o += `Process     : ${proc.command} (pid ${proc.pid})\n`;
    o += alsoMatchedLine(r, color);
    o += `Command     : ${commandLine(proc.cmdline || proc.command)}\n`;
  }
  if (r.warnings.length === 0) {
    o += color ? `${ESC.red}Warnings${ESC.reset}    : No warnings.\n` : `Warnings    : No warnings.\n`;
    return o + notesLine(r.notes, color);
  }
  o += color ? `${ESC.red}Warnings${ESC.reset}    :\n` : `Warnings    :\n`;
  for (const w of r.warnings) o += `  • ${w}\n`;
  return o + notesLine(r.notes, color);
}

// loginLine mirrors output.printLogin: the SSH login the process comes from.
// The machines' user can't read sshd's log, which says how they got in.
function loginLine(l, color) {
  if (!l) return '';
  const line = `${l.user} from ${l.address} port ${l.port}`;
  return color ? `${ESC.cyan}Login${ESC.reset}       : ${line}\n` : `Login       : ${line}\n`;
}

// cluesLine mirrors output.printClues: what the environment says about where
// the process was started, and whose environment it is.
function cluesLine(r, color) {
  if (!r.clues || r.clues.length === 0) return '';
  const pid = r.clues[0].pid;
  let from = 'from its environment';
  if (pid !== r.process.pid) {
    const p = r.ancestry.find((a) => a.pid === pid);
    from = p ? `from the environment of ${chainName(p)}, pid ${pid}` : `from the environment of pid ${pid}`;
  }
  const line = `${r.clues.map((c) => c.name).join(', ')} (${from})`;
  return color ? `${ESC.cyan}Clues${ESC.reset}       : ${line}\n` : `Clues       : ${line}\n`;
}

// notesLine mirrors output.printNotes: a result's notes on one line, or "".
function notesLine(notes, color) {
  if (!notes || notes.length === 0) return '';
  const line = notes.join(', ');
  return color ? `${ESC.yellow}Notes${ESC.reset}       : ${line}\n` : `Notes       : ${line}\n`;
}

function renderEnvOnly(r, color) {
  let o = '';
  const proc = r.ancestry.length > 0 ? r.ancestry[r.ancestry.length - 1] : r.process;
  const name = proc.command;
  if (color) {
    o += `${ESC.blue}Process${ESC.reset}     : ${ESC.bold}${name}${ESC.reset} (pid ${r.process.pid})\n`;
  } else {
    o += `Process     : ${name} (pid ${r.process.pid})\n`;
  }
  o += alsoMatchedLine(r, color);
  o += color ? `${ESC.blue}Command${ESC.reset}     : ${commandLine(r.process.cmdline)}\n` : `Command     : ${commandLine(r.process.cmdline)}\n`;
  const env = r.process.env || [];
  if (env.length > 0) {
    o += color ? `${ESC.blue}Environment${ESC.reset} :\n` : `Environment :\n`;
    for (const e of env) o += `  ${e}\n`;
  } else {
    o += color
      ? `${ESC.blue}Environment${ESC.reset} : No environment variables found.\n`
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
    case 'containerd':
      return name ? `nerdctl logs ${name}` : '';
    case 'container':
      return name ? `container logs ${name}` : '';
    case 'k8s': case 'crictl':
      return id ? `crictl logs ${id}` : '';
  }
  return '';
}

// containerLogs mirrors ContainerMatch.LogsCommand: none for a container
// whose runtime keeps no logs (logDriver none, passthrough).
function containerLogs(m) {
  if (['none', 'passthrough', 'passthrough-tty'].includes(m.logDriver)) return '';
  return containerLogsCommand(m.runtime, m.name, m.id);
}

// sourceLogs is Source.Logs: a container's comes from its runtime, as in
// pipeline.AnalyzePID; other sources carry it.
function sourceLogs(r) {
  if (r.source.type === 'container') {
    return r.container ? containerLogs(r.container) : '';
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
  if (health === 'unhealthy') return health;
  if (state && state !== 'running') return state;
  return health;
}

// commandLine mirrors output.CommandLine: a command line cut after 1000
// characters, saying how many more there are.
export function commandLine(s) {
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
    ? `${ESC.blue}Container${ESC.reset}   : ${ESC.bold}${m.name}${ESC.reset} (id ${id})`
    : `Container   : ${m.name} (id ${id})`;
  const tag = containerStateTag(m);
  if (tag) {
    o += color ? ` ${ESC.bold}[${tag}]${ESC.reset}` : ` [${tag}]`;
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
  o += logsLine(containerLogs(m), color);

  if (m.ports) o += containerSockets(m.ports, color);

  if (containerNotes(m).length) o += '\n' + notesLine(containerNotes(m), color);

  const warnings = containerWarnings(m);
  if (warnings.length) {
    o += color ? `\n${ESC.red}Warnings${ESC.reset}    :\n` : `\nWarnings    :\n`;
    for (const w of warnings) o += `  • ${w}\n`;
  }

  if (verbose && m.mounts) {
    o += color ? `\n${ESC.blue}Mounts${ESC.reset}      : ${m.mounts}\n` : `\nMounts      : ${m.mounts}\n`;
  }

  o += color
    ? `\n${ESC.yellow}Note${ESC.reset}        : The owning process is not visible in this environment.\n`
    : `\nNote        : The owning process is not visible in this environment.\n`;
  return o;
}

// containerWarnings mirrors source.ContainerWarnings: a container's own
// warnings, for the view shown when its processes aren't visible.
function containerWarnings(m) {
  const w = [];
  if ((m.restartCount || 0) > 5) w.push(`Container has restarted ${m.restartCount} times`);
  return w;
}

// containerNotes mirrors source.ContainerNotes, for the same view.
function containerNotes(m) {
  return (m.runtime === 'docker' || m.runtime === 'podman') && !m.health ? ['no container healthcheck'] : [];
}

// loginNote, integrityNote and securityLabel mirror the output helpers of the
// same name.
function loginNote(p) {
  if (!p.loginUser || p.loginUser === 'root' || p.loginUser === p.user) return '';
  return ` (login: ${p.loginUser})`;
}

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

// containerLine mirrors output.containerLine: the container's name with the
// ID, unless the name already holds it.
function containerLine(p) {
  const id = shortContainerID(p.containerId || '');
  if (!id || p.containerRuntime === 'lxc' || p.container.split(/[ (),]+/).includes(id)) return p.container;
  if (p.container.endsWith(')')) return `${p.container.slice(0, -1)}, id ${id})`;
  return `${p.container} (id ${id})`;
}

// failure mirrors app.reportFailure: JSON gets the {Target, Error} entry with
// brief; text gets full, the message with its next step, in the target's
// section when there are several (one target's goes to stderr, which the
// playground shows in the same place).
// withMeant is a message with what may have been meant, if anything.
export const withMeant = (msg, hints) => (hints.length > 0 ? `${msg}\n\n${didYouMean(hints)}` : msg);

// withHint mirrors app.withSuggestions and app.withHint: the next step for a
// failure, what it may have been meant as or by its exit code.
export function withHint(msg, exit, hints = []) {
  if (hints.length > 0) return `${withMeant(msg, hints)}\n\nFor usage and options, run: witr --help`;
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
    case 'container': return `no container found matching ${goQuote(String(t.value))}`;
    default: return `no running process or service named ${goQuote(String(t.value))}`;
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
    if (i === segs.length - 1 && color) o += `${ESC.bold}${s}${ESC.reset}`;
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
    if (i === 0 && color && segs.length === 1) o += `${ESC.bold}${s}${ESC.reset}\n`;
    else if (i === 0) o += `${s}\n`;
    else if (i === segs.length - 1 && color) o += `${indent}${ESC.magenta}└─ ${ESC.bold}${s}${ESC.reset}\n`;
    else if (color) o += `${indent}${ESC.magenta}└─ ${ESC.reset}${s}\n`;
    else o += `${indent}└─ ${s}\n`;
  });
  return o;
}

function renderContainerWarnings(m, color) {
  let o = color ? `${ESC.blue}Container${ESC.reset}   : ${ESC.bold}${m.name}${ESC.reset}\n` : `Container   : ${m.name}\n`;
  const warnings = containerWarnings(m);
  if (!warnings.length) {
    return o + (color
      ? `${ESC.red}Warnings${ESC.reset}    : No warnings (workload process not visible).\n`
      : `Warnings    : No warnings (workload process not visible).\n`) + notesLine(containerNotes(m), color);
  }
  o += color ? `${ESC.red}Warnings${ESC.reset}    :\n` : `Warnings    :\n`;
  for (const w of warnings) o += `  • ${w}\n`;
  return o + notesLine(containerNotes(m), color);
}

// ---- JSON (json.go, docker.go) ---------------------------------------

// ---- JSON (output/json.go, pkg/model) ---------------------------------

// visibleFormat mirrors output.visibleFormat: the format characters that
// writing systems need, which hide and reorder nothing.
function visibleFormat(cp) {
  return cp === 0x200c || cp === 0x200d || cp === 0x200e || cp === 0x200f || cp === 0x061c
    || (cp >= 0x0600 && cp <= 0x0605) || cp === 0x06dd || cp === 0x070f || cp === 0x0890 || cp === 0x0891 || cp === 0x08e2
    || cp === 0x180e || cp === 0x110bd || cp === 0x110cd
    || (cp >= 0x13430 && cp <= 0x1343f) || (cp >= 0x1bca0 && cp <= 0x1bca3) || (cp >= 0x1d173 && cp <= 0x1d17a);
}

const FORMAT_CHAR = /^\p{Cf}$/u;

// jsonEscaped is what goJSON writes as a \u escape: what encoding/json
// escapes beyond JSON.stringify (U+2028, U+2029), and what output.MarshalJSON
// adds (DEL, the C1 controls, format characters that hide or reorder text).
function jsonEscaped(cp) {
  if (cp === 0x2028 || cp === 0x2029 || cp === 0x7f || (cp >= 0x80 && cp <= 0x9f)) return true;
  return cp > 0x7f && FORMAT_CHAR.test(String.fromCodePoint(cp)) && !visibleFormat(cp);
}

// goJSON mirrors output.MarshalJSON: indented by two spaces, without
// escaping <, > and &. JSON's own syntax is ASCII, so a rune to escape can
// only be inside a string.
export function goJSON(v) {
  const s = JSON.stringify(v, null, 2);
  let out = '';
  for (const ch of s) {
    const cp = ch.codePointAt(0);
    if (cp < 0x7f || !jsonEscaped(cp)) { out += ch; continue; }
    for (let i = 0; i < ch.length; i++) out += '\\u' + ch.charCodeAt(i).toString(16).padStart(4, '0');
  }
  return out;
}

// documentJSON mirrors output's document types: goJSON of an object that
// starts with $schema, the address of the schema of its form.
export function documentJSON(form, o) {
  return goJSON({ $schema: `https://pranshuparmar.github.io/witr/schema/1/${form}.json`, ...o });
}

// sortedMap is a Go map as encoding/json writes it: keys in order.
function sortedMap(m) {
  const o = {};
  for (const k of Object.keys(m || {}).sort(cmpStr)) o[k] = String(m[k]);
  return o;
}

function socketJSON(s) {
  const o = { Inode: '', Port: s.port, Address: s.address || '', State: s.state || '', Protocol: s.protocol || '' };
  if (s.remoteAddress) o.RemoteAddress = s.remoteAddress;
  if (s.remotePort) o.RemotePort = s.remotePort;
  if (s.ownNetwork) o.OwnNetwork = true;
  return o;
}

// processJSON mirrors a marshalled model.Process as ReadProcess fills it on
// Linux; extended adds what AnalyzePID reads for --verbose (memory, I/O,
// descriptors, children, threads).
function processJSON(p, engine, extended = null) {
  const mem = p.memory || {};
  const memTotal = engine.world.memTotalBytes || 0;
  const o = { PID: p.pid, PPID: p.ppid, Command: p.command, Cmdline: p.cmdline || '', Exe: p.exe || '' };
  if (p.startedAgo) o.StartedAt = rfc3339(engine.now() - p.startedAgo * 1000);
  Object.assign(o, {
    User: p.user || '',
    ...(p.loginUser ? { LoginUser: p.loginUser } : {}),
    CPUPercent: p.cpuPercent || 0,
    MemoryRSS: mem.rss || 0,
    MemoryPercent: memTotal > 0 && mem.rss ? (mem.rss / memTotal) * 100 : 0,
    WorkingDir: p.workingDir || '',
    GitRepo: p.gitRepo || '',
    GitBranch: p.gitBranch || '',
  });
  if (p.gitCommit) o.GitCommit = p.gitCommit;
  o.Container = p.container || '';
  o.Service = p.service || '';
  if (p.containerId) o.ContainerID = p.containerId;
  o.Sockets = (p.sockets || []).map(socketJSON);
  o.Health = p.health || 'healthy';
  o.Forked = p.forked || (p.ppid !== 1 && p.command !== 'systemd' ? 'forked' : 'not-forked');
  if (p.parentExited) o.ParentExited = true;
  o.ExeDeleted = !!p.exeDeleted;
  if ((p.capabilities || []).length) o.Capabilities = p.capabilities;
  if (p.securityModule) o.SecurityModule = p.securityModule;
  if (p.securityLabel) o.SecurityLabel = p.securityLabel;
  if (p.integrityLevel) o.IntegrityLevel = p.integrityLevel;
  if (extended) {
    // What wasn't read is left out; a 0 that was read stays.
    const given = (obj) => Object.fromEntries(Object.entries(obj).filter(([, v]) => v != null));
    if (p.memory) {
      const vms = mem.vms || 0;
      const rss = mem.rss || 0;
      o.Memory = {
        VMS: vms, RSS: rss, VMSMB: vms / (1024 * 1024), RSSMB: rss / (1024 * 1024),
        ...given({ Shared: mem.shared, Text: mem.text, Data: mem.data, Dirty: mem.dirty || null }),
      };
    }
    if (p.io) {
      const io = p.io;
      o.IO = { ReadBytes: io.readBytes || 0, WriteBytes: io.writeBytes || 0, ...given({ ReadOps: io.readOps, WriteOps: io.writeOps }) };
    }
    if (p.fdCount) o.FDCount = p.fdCount;
    if (p.fdLimit) o.FDLimit = p.fdLimit;
    if (extended.children.length) o.Children = extended.children.map((c) => c.pid);
    if (p.threadCount) o.ThreadCount = p.threadCount;
  }
  return o;
}

// containerMatchJSON mirrors a marshalled model.ContainerMatch.
function containerMatchJSON(m, engine) {
  const o = {
    Runtime: m.runtime || '', ID: m.id || '', Name: m.name || '', Image: m.image || '', Command: m.command || '',
    State: m.state || '', Status: m.status || '', Health: m.health || '',
  };
  if (m.restartCount) o.RestartCount = m.restartCount;
  if (m.restartPolicy) o.RestartPolicy = m.restartPolicy;
  if (m.createdAgo) o.CreatedAt = rfc3339(engine.now() - m.createdAgo * 1000);
  if (m.startedAgo) o.StartedAt = rfc3339(engine.now() - m.startedAgo * 1000);
  Object.assign(o, { Networks: m.networks || '', Mounts: m.mounts || '', Ports: m.ports || '' });
  for (const k of ['composeProject', 'composeService', 'composeConfigFile', 'composeWorkingDir']) {
    if (m[k]) o[k[0].toUpperCase() + k.slice(1)] = m[k];
  }
  return o;
}

// resultObject mirrors a marshalled model.Result (output.ToJSON).
function resultObject(r, engine) {
  const ext = r.verbose ? { children: r.children } : null;
  const proc = processJSON(r.process, engine, ext);
  const ancestry = r.ancestry.map((p, i) => (i === r.ancestry.length - 1 ? proc : processJSON(p, engine)));
  const t = r.target || { type: '', value: '' };
  const o = {
    Target: { Type: t.type, Value: String(t.value) },
    ResolvedTarget: r.resolvedTarget || '',
    Process: proc,
    RestartCount: r.restartCount || 0,
    Ancestry: ancestry,
  };
  // witr lists the children without reading each of them.
  if (r.children.length) {
    o.Children = r.children.map((c) => ({
      ...processJSON({ pid: c.pid, ppid: c.ppid, command: c.command }, engine), Health: '', Forked: '',
    }));
  }
  o.Source = {
    Type: r.source.type, Name: r.source.name || '', Description: r.source.description || '',
    UnitFile: r.source.unitFile || '', Logs: sourceLogs(r), Details: sortedMap(r.source.details),
  };
  o.Warnings = r.warnings;
  if (r.notes.length) o.Notes = r.notes;
  if (r.clues.length) o.Clues = r.clues.map((c) => ({ Type: c.type, Name: c.name, Variable: c.variable, PID: c.pid }));
  if (r.login) {
    const l = r.login;
    o.Login = {
      PID: l.pid, User: l.user, Address: l.address, Port: l.port, LocalAddress: l.localAddress, LocalPort: l.localPort,
      ConnectedAt: rfc3339(engine.startedAtMs(engine.procByPid.get(l.pid))), Evidence: l.evidence,
    };
  }
  Object.assign(o, matchedEntry(r), r.notRunning && r.notRunning.length > 0 ? { NotRunning: r.notRunning.map((e) => endingObject(engine, e)) } : {}, suggested(r));
  if (r.container) o.Container = containerMatchJSON(r.container, engine);
  const si = r.socketInfo;
  o.SocketInfo = si ? { Port: si.port, State: si.state, LocalAddr: si.localAddr || '', RemoteAddr: si.remoteAddr || '', Explanation: si.explanation || '', Workaround: si.workaround || '' } : null;
  const rc = r.resourceContext;
  o.ResourceContext = rc ? { EnergyImpact: rc.energyImpact, PreventsSleep: false, ThermalState: '', AppNapped: false, CPUUsage: rc.cpuUsage } : null;
  const fc = r.fileContext;
  if (fc) {
    o.FileContext = { OpenFiles: 0, FileLimit: 0, LockedFiles: fc.lockedFiles };
    if (fc.lockNote) o.FileContext.LockNote = fc.lockNote;
  } else {
    o.FileContext = null;
  }
  return o;
}

function resultToJSON(r, engine) {
  return documentJSON('report', resultObject(r, engine));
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

// withNames mirrors output.withNames: names as they are typed after command, so
// that none is taken for an option, and lookupCommand output.LookupCommand, nor
// for a command of witr's.
export function withNames(command, names, dashes = false) {
  return [command, ...(dashes || names.some((n) => n.startsWith('-')) ? ['--'] : []), ...names.map(shellQuote)].join(' ');
}

export const lookupCommand = (names) => withNames('witr', names, SUBCOMMANDS.has(names[0]));

// targetEntry mirrors output.targetOf: the target a main-command result
// answers, for its JSON; witr all passes none.
function targetEntry(t) {
  return t ? { Target: { Type: t.type, Value: String(t.value) } } : {};
}

// matchedEntry mirrors output.matched, the fields of a main-command result's
// JSON that say how the target matched it, each left out when it's empty.
function matchedEntry(r) {
  const o = {};
  if (r.alsoMatched && r.alsoMatched.length > 0) o.AlsoMatched = r.alsoMatched;
  if (r.matchedBy) o.MatchedBy = r.matchedBy;
  if (r.matchedArgument) o.MatchedArgument = r.matchedArgument;
  if (r.nearMatches && r.nearMatches.length > 0) o.NearMatches = r.nearMatches;
  return o;
}

function toShortJSON(r, t) {
  return documentJSON('short', { ...targetEntry(t), Ancestry: r.ancestry.map(shortEntry), ...matchedEntry(r) });
}

function treeObject(r, t) {
  const obj = { ...targetEntry(t), Ancestry: r.ancestry.map(shortEntry) };
  // witr lists the children without reading how each came to be one.
  if (r.children.length > 0) obj.Children = r.children.map((c) => ({ PID: c.pid, Command: c.command }));
  return Object.assign(obj, matchedEntry(r));
}

function toTreeJSON(r, t) {
  return documentJSON('tree', treeObject(r, t));
}

function warningsObject(r, t) {
  const proc = r.ancestry.length > 0 ? r.ancestry[r.ancestry.length - 1] : r.process;
  return {
    ...targetEntry(t), PID: r.process.pid, Process: proc.command,
    Command: r.process.cmdline || r.process.command, Warnings: r.warnings || [],
    ...(r.notes.length ? { Notes: r.notes } : {}), ...matchedEntry(r),
  };
}

function toWarningsJSON(r, t) {
  return documentJSON('warnings', warningsObject(r, t));
}

// envObject mirrors output.envValue.
function envObject(r, t) {
  const proc = r.ancestry.length > 0 ? r.ancestry[r.ancestry.length - 1] : r.process;
  return {
    ...targetEntry(t), PID: r.process.pid, Process: proc.command,
    Command: r.process.cmdline || '', Env: r.process.env || [],
    ...matchedEntry(r),
  };
}

function toEnvJSON(r, t) {
  return documentJSON('env', envObject(r, t));
}

function containerToJSON(label, m, engine) {
  const obj = {
    Target: label, Runtime: m.runtime || '', ContainerID: m.id || '', ContainerName: m.name || '',
    Image: m.image || '', Command: m.command, State: m.state, Status: m.status, Health: m.health,
    RestartCount: m.restartCount, RestartPolicy: m.restartPolicy,
    CreatedAt: m.createdAgo ? rfc3339(engine.now() - m.createdAgo * 1000) : '',
    StartedAt: m.startedAgo ? rfc3339(engine.now() - m.startedAgo * 1000) : '',
    Networks: m.networks, Mounts: m.mounts, Ports: m.ports,
    ComposeProject: m.composeProject, ComposeService: m.composeService,
    ComposeConfigFile: m.composeConfigFile, ComposeWorkingDir: m.composeWorkingDir,
    Source: containerSourceLabel(m), Logs: containerLogs(m), Chain: containerChain(m),
    Warnings: containerWarnings(m),
    Notes: containerNotes(m).length ? containerNotes(m) : null,
    Note: 'The owning process is not visible in this environment. This is common when the runtime runs in a separate namespace (e.g., Docker Desktop, WSL2 distro, macOS VM).',
  };
  // Drop empty optional fields to mirror `json:",omitempty"`.
  for (const k of ['Command', 'State', 'Status', 'Health', 'RestartCount', 'RestartPolicy', 'CreatedAt', 'StartedAt', 'Networks', 'Mounts', 'Ports', 'ComposeProject', 'ComposeService', 'ComposeConfigFile', 'ComposeWorkingDir', 'Notes']) {
    if (!obj[k]) delete obj[k];
  }
  return documentJSON('container', obj);
}

// rfc3339 formats a time as Go's time.RFC3339Nano does in UTC, the
// playground's zone: no fraction when it is zero.
export function rfc3339(ms) {
  return new Date(ms).toISOString().replace(/\.000Z$/, 'Z').replace(/(\.\d*?)0+Z$/, '$1Z');
}

const suggested = (e) => (e.hints && e.hints.length > 0 ? { Suggestions: suggestionsJSON(e.hints) } : {});

// jsonErrorEntry mirrors output.ToFailureJSON: a failed lookup, with the
// candidates of an ambiguous one, why what was asked for isn't running, and
// the programs a name fits less closely.
function jsonErrorEntry(t, msg, matches = null, near = [], hints = [], notRunning = []) {
  const o = { Target: { Type: t.type, Value: String(t.value) }, Error: msg };
  if (matches && matches.length) o.Matches = matches;
  if (notRunning.length) o.NotRunning = notRunning;
  if (near.length) o.NearMatches = near;
  if (hints.length) o.Suggestions = suggestionsJSON(hints);
  return documentJSON('failure', o);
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
    if (color) o += `[${i + 1}] ${ESC.bold}${m.name}${ESC.reset} (${m.runtime})\n`;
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
  if (r.ownNetwork && listeningSocket(r)) state += ', own network';
  return `${hostPort} (${proto} | ${state})`;
}

// ---- bytes (standard.go) ---------------------------------------------

// ioOps mirrors output.ioOps: the operation count after an I/O byte total,
// when the system counts operations (macOS reports bytes only).
function ioOps(n) {
  return n ? ` (${n} ops)` : '';
}

// goFixed is Go's %.<digits>f for a value that isn't negative: toFixed, but a
// value exactly halfway goes to the even digit, where toFixed rounds it up.
export function goFixed(v, digits) {
  const s = v.toFixed(digits);
  const halfway = v * 2 ** (digits + 1) % 2 === 1;
  return halfway && s.at(-1) % 2 === 1 ? (v - 10 ** -digits / 2).toFixed(digits) : s;
}

// formatBytes mirrors output.FormatBytes.
export function formatBytes(n) {
  if (n < 1024) return `${n} B`;
  let v = n / 1024;
  let exp = 0;
  for (; v >= 1023.95; exp++) v /= 1024;
  return `${goFixed(v, 1)} ${'KMGTPE'[exp]}B`;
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

// LAUNCHERS mirrors target.launchers: the programs between the user and
// witr (shells, privilege changers, wrappers).
const LAUNCHERS = new Set([
  'sh', 'bash', 'zsh', 'fish', 'dash', 'ash', 'ksh', 'mksh', 'csh', 'tcsh', 'nu', 'elvish',
  'xonsh', 'cmd', 'powershell', 'pwsh',
  'sudo', 'doas', 'su', 'runuser', 'pkexec',
  'env', 'nohup', 'timeout', 'time', 'nice', 'ionice', 'stdbuf', 'setsid', 'script', 'watch',
  'xargs', 'go',
]);

// ownName mirrors target.OwnName: the part of a process's name, in lower
// case, that a lookup matches. npm calls itself what it was told to do.
export const ownName = (name) => (name.startsWith('npm ') ? 'npm' : name);

// programName mirrors target.programName: the base name, lowercased, without
// a login shell's leading dash or Windows' ".exe".
function programName(command) {
  let name = ownName((command || '').trim().toLowerCase());
  const i = Math.max(name.lastIndexOf('/'), name.lastIndexOf('\\'));
  if (i >= 0) name = name.slice(i + 1);
  if (name.startsWith('-')) name = name.slice(1);
  return name.endsWith('.exe') ? name.slice(0, -4) : name;
}

export function matchesExactToken(cmdLower, nameLower) {
  // target.MatchesExactToken: a whole argument (strings.Fields, as Unix
  // splits a command line), or any path segment of one.
  if (nameLower === '') return false;
  return cmdLower.split(/\s+/).filter(Boolean).some((tok) =>
    tok === nameLower || tok.replace(/\\/g, '/').split('/').includes(nameLower));
}

// cleanPath mirrors Go's path.Clean for an absolute path: no empty, "." or
// ".." segments, and no trailing slash.
function cleanPath(p) {
  const out = [];
  for (const seg of p.split('/')) {
    if (seg === '' || seg === '.') continue;
    if (seg === '..') out.pop();
    else out.push(seg);
  }
  return '/' + out.join('/');
}

// energyImpact mirrors proc.energyImpactLabel on Linux.
function energyImpact(cpu) {
  if (cpu > 50) return 'Very High';
  if (cpu > 25) return 'High';
  if (cpu > 10) return 'Medium';
  if (cpu > 2) return 'Low';
  if (cpu > 0) return 'Very Low';
  return '';
}

// cutName is a name longer than Linux keeps of it, cut as ps shows it, or ''.
export function cutName(comm) {
  return comm.length > 15 ? comm.slice(0, 15) : '';
}

// SOCKET_STATES mirrors proc.socketStateText: what a TCP state means.
const SOCKET_STATES = {
  LISTEN: 'Listening for connections',
  ESTABLISHED: 'Active connection',
  SYN_SENT: 'Connection request sent, waiting for an answer',
  SYN_RECV: 'Connection request received and answered, waiting for its acknowledgment',
  SYN_RCVD: 'Connection request received and answered, waiting for its acknowledgment',
  SYN_RECEIVED: 'Connection request received and answered, waiting for its acknowledgment',
  FIN_WAIT_1: 'This side has closed the connection, waiting for the other end to acknowledge',
  FIN_WAIT_2: 'This side has closed the connection, waiting for the other end to finish sending',
  CLOSE_WAIT: 'The other end has finished sending; this process still has its side open',
  CLOSING: 'Both ends closed the connection at once, waiting for the acknowledgment',
  LAST_ACK: 'Both ends have closed the connection, waiting for the final acknowledgment',
  TIME_WAIT: "Connection closed; the system holds the port for a while so its late packets aren't taken for a new connection's",
  CLOSE: 'Closed',
  CLOSED: 'Closed',
};

// explainSocketState mirrors proc.ExplainSocketState on Linux.
function explainSocketState(state) {
  return {
    explanation: SOCKET_STATES[state] || `Socket in ${state} state`,
    workaround: state === 'TIME_WAIT' ? 'The system releases the port when the wait ends; a server can bind it sooner with SO_REUSEADDR' : '',
  };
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

// allSpec mirrors app.parseAllSpec, throwing its usage errors. uids is the
// world's accounts, name to uid.
function allSpec(targets, flags, filters, nowMs, uids = {}) {
  const of = (type) => targets.filter((t) => t.type === type).map((t) => t.value);
  // A bad target value names its target, as app.badFilter does.
  const bad = (message, type, value) => Object.assign(new Error(message), type ? { target: { type, value } } : {});
  const positive = (values, what, type) => values.map((v) => {
    const n = /^[+-]?\d+$/.test(v) ? parseInt(v, 10) : NaN;
    if (!(n > 0)) throw bad(`invalid ${what} ${goQuote(v)}: must be a positive integer`, type, v);
    return n;
  });

  const names = of('name');
  const empty = names.find((n) => n.trim() === '');
  if (empty !== undefined) throw bad('invalid name: must not be empty', 'name', empty);
  const pids = positive(of('pid'), 'pid', 'pid');
  const ports = of('port').map((v) => {
    const n = /^[+-]?\d+$/.test(v) ? parseInt(v, 10) : NaN;
    if (!(n >= 1 && n <= 65535)) throw bad(`invalid port ${goQuote(v)}: must be between 1 and 65535`, 'port', v);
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
    if (!SOURCE_TYPES.includes(st)) {
      const meant = closestValue(s, SOURCE_TYPES, near);
      throw new Error(`invalid source ${goQuote(s)}${meant ? ` (did you mean ${meant}?)` : ''}: use one of ${SOURCE_TYPES.join(', ')}`);
    }
    return st;
  });
  const since = filters.since || filters.sinceGiven ? parseSince(filters.since, nowMs) : null;
  const parents = positive(filters.parent, 'parent');

  // As parseAllSpec, each form of a user matches: the name for a uid and the
  // uid for a name. The record keeps the users as given.
  const users = [];
  for (const u of filters.user) {
    users.push(u);
    if (/^[+-]?\d+$/.test(u)) {
      // LookupUserID: only a uid that fits in 32 bits, without a sign.
      const name = /^\d+$/.test(u) ? Object.keys(uids).find((n) => uids[n] === Number(u)) : undefined;
      if (name !== undefined) users.push(name);
    } else if (Object.hasOwn(uids, u)) {
      users.push(String(uids[u]));
    }
  }
  const filter = {
    users, sources, since, listening: flags.listening, parents, warnings: flags.warnings,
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
    if (filters.user.length) record.Users = filters.user;
    if (sources.length) record.Sources = sources;
    if (since != null) record.Since = rfc3339(since);
    if (filter.listening) record.Listening = true;
    if (parents.length) record.Parents = parents;
    if (filter.warnings) record.Warnings = true;
  }
  return { names, exact: flags.exact, verbose: flags.verbose, pids, ports, files, containers, filter, hasTargets, record };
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
  throw new Error(`invalid --since ${goQuote(s)}: use a duration (90m, 1h, 2d) or a time (2026-11-29 10:00)`);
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

// shellLabel mirrors source.ShellLabel: what a shell source's program is when
// it isn't a shell.
const BUILD_TOOLS = new Set(['go', 'cargo', 'npm', 'yarn', 'make']);
const RUNTIMES = new Set(['python', 'python3', 'node', 'ruby', 'perl', 'php', 'go', 'java', 'cargo', 'npm', 'yarn', 'make']);
const USER_TOOLS = {
  code: 'editor', cursor: 'editor', vim: 'editor', nvim: 'editor', emacs: 'editor', nano: 'editor',
  'gnome-terminal-': 'terminal', kitty: 'terminal', alacritty: 'terminal', wezterm: 'terminal', konsole: 'terminal',
};
function shellLabel(base) {
  let name = String(base || '').toLowerCase();
  for (const ext of ['.exe', '.cmd', '.bat', '.com']) {
    if (name.endsWith(ext)) { name = name.slice(0, -ext.length); break; }
  }
  if (['bash', 'zsh', 'sh', 'fish', 'csh', 'tcsh', 'ksh', 'dash', 'ash'].includes(name)) return '';
  if (base === 'tmux' || String(base).startsWith('tmux:') || base === 'screen' || String(base).startsWith('SCREEN')) return '';
  if (BUILD_TOOLS.has(name)) return 'tool';
  if (name === 'java') return 'runtime';
  if (RUNTIMES.has(name) || name.startsWith('python') || name.startsWith('node')) return 'script';
  return USER_TOOLS[name] || '';
}

// SOCKET_PASSERS mirrors target.socketPassers: managers that hand a socket
// to the program they start.
const SOCKET_PASSERS = new Set(['inetd', 'xinetd', 'supervisord', 'circusd', 'einhorn']);

// STARTS_OTHERS mirrors target.startsOthers: programs that start others of
// every kind (init systems, the kernel, process managers).
const STARTS_OTHERS = new Set([
  'systemd', 'init', 'launchd', 'kthreadd', 'kernel', 'wininit', 'services', 'svchost',
  'supervisord', 'circusd', 'monit', 'god', 'nssm', 'pm2',
]);

// CARRIERS mirrors target.carriers: programs told what to call the program
// they start.
const CARRIERS = new Set(['conmon', 'daemon', 'runsv', 's6-supervise', 'supervise', 'tmux', 'screen', 'npm', 'npm-cli.js', 'npx-cli.js']);

// carriesName mirrors target.carriesName: whether a program of CARRIERS only
// carries the name a lookup matched.
function carriesName(name, cmdline) {
  const words = splitWords(cmdline);
  return CARRIERS.has(name.split(':')[0]) || CARRIERS.has(firstProgram(words)) || CARRIERS.has(scriptOf(words));
}

const splitWords = (cmdline) => cmdline.split(/\s+/).filter(Boolean);

// conmonContainer mirrors proc.ConmonContainer.
function conmonContainer(cmdline) {
  const words = splitWords(cmdline);
  const flag = (short, long) => {
    for (let i = 0; i < words.length; i++) {
      if ((words[i] === short || words[i] === long) && i + 1 < words.length) return words[i + 1];
      for (const f of [short, long]) if (words[i].startsWith(`${f}=`)) return words[i].slice(f.length + 1);
    }
    return '';
  };
  const id = flag('-c', '--cid');
  const session = flag('-u', '--cuuid');
  return { id, name: flag('-n', '--name'), exec: session !== '' && session !== id };
}

// runsCommand mirrors target.runsCommand: whether the program with the
// command line parent, another one than child's, was told to run child.
function runsCommand(parent, child) {
  const pw = splitWords(parent);
  const cw = splitWords(child);
  if (pw.length < 2 || cw.length < 2) return false;
  if (!` ${pw.slice(1).join(' ')}`.endsWith(` ${cw.slice(1).join(' ')}`)) return false;
  return firstProgram(pw) !== firstProgram(cw) || scriptOf(pw) !== scriptOf(cw);
}

// firstProgram mirrors target.firstProgram: a command line's program, without
// its version.
function firstProgram(words) {
  if (words.length === 0) return '';
  const name = programName(words[0]).replace(/:$/, '');
  return name.replace(/[0-9.]+$/, '') || name;
}

// scriptOf mirrors target.scriptOf: the script or module an interpreter's
// command line runs, or "".
function scriptOf(words) {
  return programName(scriptWord(words));
}

// SHORT_FLAGS mirrors proc.shortFlags: one-letter options of an interpreter
// when bundled in a short flag word.
const SHORT_FLAGS = {
  python: { code: 'c', value: 'mWXQ', nextWord: 'WXQ' },
  node: { code: 'ep', value: 'rC', nextWord: 'rC' },
  ruby: { code: 'e', value: 'rICEFKTWxiX', nextWord: 'rICE' },
  perl: { code: 'eE', value: 'ImMFiCDxV', nextWord: 'I' },
};

// scriptArg mirrors proc.ScriptArg: the script that words, an interpreter's
// command line, run, or the module after Python's -m, in the same word or the
// next; null for neither.
function scriptArg(interp, words) {
  const options = VALUE_OPTIONS[interp];
  if (!options) return null;
  const flags = SHORT_FLAGS[interp];
  for (let i = 1; i < words.length; i++) {
    const w = words[i];
    if (!w.startsWith('-')) return { script: w, module: false };
    if (w === '--') {
      const next = words[i + 1];
      return next && next !== '-' ? { script: next, module: false } : null;
    }
    if (w === '-') return null; // it comes from standard input
    if (w.startsWith('--')) {
      const eq = w.indexOf('=');
      const opt = eq >= 0 ? w.slice(0, eq) : w;
      if (interp === 'node' && (opt === '--eval' || opt === '--print')) return null;
      if (eq < 0 && options.includes(opt)) i++;
      continue;
    }
    if (flags) {
      for (let j = 1; j < w.length; j++) {
        const l = w[j];
        const rest = w.slice(j + 1);
        if (flags.code.includes(l)) return null;
        if (interp === 'python' && l === 'm') {
          const script = rest || words[i + 1] || '';
          return script ? { script, module: true } : null;
        }
        if (flags.value.includes(l)) {
          if (!rest && flags.nextWord.includes(l)) i++;
          break;
        }
      }
    }
  }
  return null;
}

// managesOthers mirrors target.managesOthers: a process manager's command
// line, run by an interpreter or as pm2's daemon.
function managesOthers(cmdline) {
  const lower = cmdline.toLowerCase();
  return STARTS_OTHERS.has(commandProgram(cmdline).toLowerCase()) || lower.startsWith('pm2 v') || lower.includes('/pm2/lib/daemon.js');
}

const SCRIPT_SHELLS = new Set(['sh', 'bash', 'zsh', 'fish', 'dash', 'ash', 'ksh', 'mksh', 'csh', 'tcsh', 'nu', 'elvish', 'xonsh']);

// shellScript mirrors target.shellScript for Unix shells, as every playground
// machine is Linux: the script a shell runs, or "" when it's interactive or
// was given a command (sh -c).
function shellScript(shell, cmdline) {
  if (!SCRIPT_SHELLS.has(shell)) return '';
  const words = cmdline.split(/\s+/).filter(Boolean).slice(1);
  for (let i = 0; i < words.length; i++) {
    const w = words[i];
    if (w === '--') continue;
    if (['-o', '+o', '-O', '+O', '--rcfile', '--init-file'].includes(w)) i++;
    else if (w.startsWith('--') || w.startsWith('+')) continue;
    else if (w.startsWith('-')) {
      if (/[cs]/.test(w)) return ''; // -c: a command; -s: from standard input
      if (w.endsWith('o')) i++;
    } else return w;
  }
  return '';
}

// VALUE_OPTIONS mirrors proc.valueOptions: interpreters' options that take the
// next word as their value.
const VALUE_OPTIONS = {
  python: ['-W', '-X', '-Q', '--check-hash-based-pycs'],
  node: ['-r', '--require', '--import', '--loader', '--experimental-loader', '-C', '--conditions', '--env-file', '--env-file-if-exists', '--title'],
  ruby: ['-r', '-I', '-E', '-C'],
  perl: ['-I'],
};

// commandProgram mirrors target.commandProgram: a command line's program, or
// an interpreter's script or module.
function commandProgram(cmdline) {
  const words = cmdline.split(/\s+/).filter(Boolean);
  if (words.length === 0) return '';
  const base = (w) => w.slice(w.lastIndexOf('/') + 1);
  const name = base(words[0]);
  const interp = (/^(python|ruby|perl)/i.exec(name) || [''])[0].toLowerCase();
  if (interp === '') return name;
  const run = scriptArg(interp, words);
  if (!run) return name;
  return run.module ? run.script.slice(run.script.lastIndexOf('.') + 1) : base(run.script);
}

// ---- how closely a name fits a process (target/fit.go) ----------------

// FIT mirrors target.Fit, the closest first, and FIT_NAMES its String.
export const FIT = { NONE: 0, IS_NAME: 1, NAME_WORD: 2, NAME_START: 3, NAME_PART: 4, IN_APP: 5, CONTAINER: 6, ARGUMENT: 7, INSIDE_NAME: 8, IN_COMMAND_LINE: 9 };
export const FIT_NAMES = ['', 'name', 'name-word', 'name-start', 'name-part', 'app', 'container', 'argument', 'name-part', 'command-line'];

const byName = (fit) => (fit >= FIT.IS_NAME && fit <= FIT.IN_APP) || fit === FIT.INSIDE_NAME;
const explains = (fit) => fit >= FIT.IS_NAME && fit <= FIT.ARGUMENT;
const closer = (a, b) => (a === FIT.NONE || (b !== FIT.NONE && b < a) ? b : a);

// matching and answersOf mirror target.Matching and target.Answers.
export function matching(found) {
  const named = found.filter((f) => byName(f.fit));
  return named.length > 0 ? named : found;
}
export function answersOf(found) {
  const named = found.filter((f) => explains(f.fit) && byName(f.fit));
  return named.length > 0 ? named : found.filter((f) => explains(f.fit));
}

// fitOf mirrors target.FitOf, without the path macOS tells apart.
export function fitOf(query, { names, cmdline }) {
  const name = query.trim().toLowerCase();
  if (name === '') return FIT.NONE;
  let best = FIT.NONE;
  for (const n of names) best = closer(best, nameFit(n, name));
  if (best === FIT.IS_NAME) return best;
  best = closer(best, scriptFit(cmdline, name));
  if (best !== FIT.NONE && best !== FIT.INSIDE_NAME) return best;
  return closer(best, cmdlineFit(cmdline, name));
}

// serviceFit mirrors target.serviceFit: a running service is found by its whole
// name, a word of it or the start of one, by a number only whole.
function serviceFit(service, name) {
  const q = name.trim().toLowerCase();
  const unit = q.replace(/\.service$/, '');
  if (unit !== '' && [q, unit].includes(service.toLowerCase())) return FIT.IS_NAME;
  const fit = q === '' || /^[0-9]+$/.test(q) ? FIT.NONE : nameFit(service, q);
  return [FIT.IS_NAME, FIT.NAME_WORD, FIT.NAME_START].includes(fit) ? fit : FIT.NONE;
}

// nameFit mirrors target.nameFit: how closely query, in lower case, fits a
// process's name.
export function nameFit(full, query) {
  const name = ownName(full);
  const lower = name.toLowerCase();
  if (nameForms(lower).includes(query)) return FIT.IS_NAME;
  let best = FIT.NONE;
  for (let i = lower.indexOf(query); i >= 0; i = lower.indexOf(query, i + 1)) {
    const end = i + query.length;
    if (wordEdge(name, i) && (wordEdge(name, end) || lower.slice(end) === 'd')) return FIT.NAME_WORD;
    if (shortQuery(query)) best = FIT.INSIDE_NAME;
    else if (wordEdge(name, i)) best = FIT.NAME_START;
    else best = closer(best, FIT.NAME_PART);
  }
  return best;
}

// shortQuery mirrors target.short: one or two letters or digits, which names
// hold by chance; two Chinese letters are a word.
const shortQuery = (query) => [...query].length <= 2 && !/[\p{Lo}\p{Lm}]/u.test(query);

// nameForms mirrors target.nameForms: the names a process goes by.
export function nameForms(lower) {
  const forms = [lower];
  const add = (s) => { const f = s.trim(); if (f) forms.push(f); return f; };
  let n = add(lower.replace(/^-/, '').replace(/\.exe$/, ''));
  const i = n.search(/[:(]/);
  if (i > 0 && (n[i] === '(' ? n[i - 1] === ' ' : i + 1 === n.length || n[i + 1] === ' ')) n = add(n.slice(0, i));
  add(withoutVersion(n));
  return forms;
}

export function withoutVersion(name) {
  let bare = name.replace(/[0-9.]+$/, '');
  if (bare === name) return name;
  bare = bare.replace(/[-_ ]+$/, '');
  return bare.length < 2 ? name : bare;
}

// wordEdge mirrors target.wordEdge: whether a word begins or ends at i.
export function wordEdge(s, i) {
  if (i <= 0 || i >= s.length) return true;
  const [a, b] = [s[i - 1], s[i]];
  const word = /[\p{L}\p{Nd}]/u;
  if (!word.test(a) || !word.test(b)) return true;
  if (/\p{Nd}/u.test(a)) return false;
  if (/\p{Nd}/u.test(b)) return true;
  if (/\p{Ll}/u.test(a) && /\p{Lu}/u.test(b)) return true;
  return /\p{Lu}/u.test(a) && /\p{Lu}/u.test(b) && /\p{Ll}/u.test(s[i + 1] || '');
}

// scriptFit and what follows, down to pathFit, mirror their namesakes in
// target, without what only Windows has (cmd).
function scriptFit(cmdline, query) {
  const script = scriptRun(cmdline);
  if (script === '') return FIT.NONE;
  if (fileForms(script.toLowerCase()).includes(query)) return FIT.IS_NAME;
  const fit = nameFit(script, query);
  return fit === FIT.INSIDE_NAME ? FIT.NONE : fit;
}

export function scriptRun(cmdline) {
  const words = splitWords(cmdline);
  if (words.length < 2 || codeOf(words)) return '';
  const script = shellScript(firstProgram(words), cmdline) || powershellFile(words) || scriptWord(words);
  return script.slice(Math.max(script.lastIndexOf('/'), script.lastIndexOf('\\')) + 1);
}

// scriptWord is the word an interpreter's command line gives as its script or
// module, or "".
function scriptWord(words) {
  return scriptArg(firstProgram(words), words)?.script || '';
}

// powershellFile is target.shellScript for PowerShell.
function powershellFile(words) {
  if (!['powershell', 'pwsh'].includes(firstProgram(words))) return '';
  const i = words.findIndex((w, i) => i > 0 && i < words.length - 1 && /^-f(?:ile)?$/i.test(w));
  return i < 0 ? '' : words[i + 1];
}

// codeIn finds the code a command line gives a shell or an interpreter, as
// { at, text, shell }: the word it starts in, and that word without the option
// it may follow; also behind a program that starts the shell. null for none.
function codeIn(words) {
  for (let i = 0; i < Math.min(words.length, 200); i++) {
    if (i > 0 && !startsCommand(words, i)) continue;
    const c = codeOf(words.slice(i));
    if (c) return { ...c, at: c.at + i };
  }
  return null;
}

function startsCommand(words, i) {
  const [before, w] = [words[i - 1], words[i]];
  if (w.startsWith('-')) return false;
  if (LAUNCHERS.has(firstProgram(words))) return true;
  if (before.startsWith('-') && before !== '--' && !before.startsWith('-exec')) return false;
  if (!w.startsWith('/') && w.includes('/')) return false;
  return SCRIPT_SHELLS.has(firstProgram(words.slice(i)));
}

const codeFrom = (words, at, shell) => (at < words.length ? { at, text: words[at], shell } : null);

function codeOf(words) {
  if (words.length < 2) return null;
  const program = firstProgram(words);
  if (SCRIPT_SHELLS.has(program)) return shellCode(words);
  if (program === 'powershell' || program === 'pwsh') return powershellCode(words);
  return VALUE_LETTERS[program] ? interpreterCode(program, words) : null;
}

function shellCode(words) {
  for (let i = 1; i < words.length; i++) {
    const w = words[i];
    if (w.startsWith('--command=')) return { at: i, text: w.slice('--command='.length), shell: true };
    if (w === '--command') return codeFrom(words, i + 1, true);
    if (w === '--rcfile' || w === '--init-file') i++;
    else if (w.startsWith('--')) continue;
    else if (w.startsWith('-') && w.includes('c')) return codeFrom(words, i + (/o/i.test(w) ? 2 : 1), true);
    else if (/^[-+]/.test(w)) { if (/o$/i.test(w)) i++; }
    else return null;
  }
  return null;
}

function powershellCode(words) {
  for (const [i, w] of words.entries()) {
    if (/^-f(?:ile)?$/i.test(w)) return null;
    if (/^-(?:command|c|encodedcommand|enc|e|ec)$/i.test(w)) return codeFrom(words, i + 1, true);
  }
  return null;
}

const VALUE_LETTERS = {
  python: { code: 'c', value: 'mWXQ', nextWord: 'WXQ' },
  node: { code: 'ep', value: 'rC', nextWord: 'rC' },
  ruby: { code: 'e', value: 'rICEFKTWxiX', nextWord: 'rICE' },
  perl: { code: 'eE', value: 'ImMFiCDxV', nextWord: 'I' },
};

function interpreterCode(program, words) {
  const letters = VALUE_LETTERS[program];
  for (let i = 1; i < words.length; i++) {
    const w = words[i];
    if (!w.startsWith('-') || (program === 'python' && w === '-m')) return null;
    if (w.startsWith('--')) {
      const eq = w.indexOf('=');
      const option = eq < 0 ? w : w.slice(0, eq);
      if (program === 'node' && (option === '--eval' || option === '--print')) {
        return eq < 0 ? codeFrom(words, i + 1, false) : { at: i, text: w.slice(eq + 1), shell: false };
      }
      if (eq < 0 && VALUE_OPTIONS[program].includes(option)) i++;
      continue;
    }
    const flags = [...w.slice(1)];
    for (const [j, l] of flags.entries()) {
      const rest = flags.slice(j + 1);
      if (letters.code.includes(l)) {
        return rest.some((x) => !letters.code.includes(x)) ? { at: i, text: rest.join(''), shell: false } : codeFrom(words, i + 1, false);
      }
      if (program === 'python' && l === 'm') return null;
      if (letters.value.includes(l)) {
        if (rest.length === 0 && letters.nextWord.includes(l)) i++;
        break;
      }
    }
  }
  return null;
}

function argumentsOf(cmdline) {
  const words = splitWords(cmdline);
  const c = codeIn(words);
  if (!c) return words;
  const args = words.slice(0, c.at);
  if (c.shell && c.text !== '') args.push(c.text);
  return args;
}

function fileForms(lower) {
  const forms = [lower];
  for (let i = lower.lastIndexOf('.'); i > 0 && forms.length <= 10; i = lower.lastIndexOf('.')) {
    lower = lower.slice(0, i);
    forms.push(lower);
  }
  return forms;
}

function cmdlineFit(cmdline, query) {
  if (!slashes(cmdline.toLowerCase()).includes(pathQuery(query))) return FIT.NONE;
  const args = argumentsOf(cmdline);
  if (firstProgram(args) === 'conmon') {
    if (nameFit(conmonContainer(cmdline).name, query) !== FIT.NONE) return FIT.CONTAINER;
  }
  if (matchedArgument(args, query)) return FIT.ARGUMENT;
  return /[\p{L}\p{Nd}]/u.test(query) ? FIT.IN_COMMAND_LINE : FIT.NONE; // every path has a slash
}

function matchedArgument(args, query) {
  const n = splitWords(query).length;
  for (let i = 0; i + n <= args.length; i++) {
    const arg = args.slice(i, i + n).join(' ');
    if (argumentFit(arg, query) === FIT.ARGUMENT) return arg;
  }
  return '';
}

function argumentFit(arg, query) {
  const lower = arg.toLowerCase();
  if (!slashes(lower).includes(pathQuery(query))) return FIT.NONE;
  const option = arg.startsWith('-');
  const eq = arg.indexOf('=');
  const isValue = eq >= 0 && (option || !/[/\\]/.test(arg.slice(0, eq)));
  const value = isValue ? arg.slice(eq + 1) : arg;
  if (lower === query || value.toLowerCase() === query) return FIT.ARGUMENT;
  if (option && arg.length > 2 && /[a-z]/i.test(arg[1]) && lower.slice(2) === query && /[0-9]/.test(query)) return FIT.ARGUMENT; // -p8080, not -zsh or -stop
  if (arg.includes('://')) return FIT.IN_COMMAND_LINE;
  const parts = /[:;]/.test(query) ? [value] : listed(value);
  const fits = parts.some((part) => partFit(part, query, option, isValue, parts.length <= 2) === FIT.ARGUMENT);
  return fits ? FIT.ARGUMENT : FIT.IN_COMMAND_LINE;
}

function listed(value) {
  const parts = [];
  let start = 0;
  const add = (end) => { if (end > start) parts.push(value.slice(start, end)); start = end + 1; };
  for (let i = 0; i < value.length; i++) {
    const drive = i - start === 1 && /[/\\]/.test(value[i + 1] || '') && /[a-z]/i.test(value[start]);
    if (value[i] === ';' || (value[i] === ':' && !drive)) add(i);
  }
  add(value.length);
  return parts.length < 2 ? [value] : parts;
}

function partFit(value, query, option, isValue, words) {
  if (/[/\\]/.test(query)) return pathFit(value.toLowerCase(), query);
  const parts = value.split(/[/\\]/).filter(Boolean);
  if (parts.length === 1 && (option || isValue)) return valueFit(value.toLowerCase(), query, isValue);
  for (const [i, part] of parts.entries()) {
    const p = part.toLowerCase();
    const last = i === parts.length - 1;
    if (p === query || withoutVersion(p) === query || p.replace(/\.app$/, '') === query) return FIT.ARGUMENT;
    if (last && fileForms(p).includes(query)) return FIT.ARGUMENT;
    if (((last && words) || withoutVersion(p) !== p) && [FIT.IS_NAME, FIT.NAME_WORD].includes(nameFit(part, query))) return FIT.ARGUMENT;
  }
  return FIT.IN_COMMAND_LINE;
}

function valueFit(value, query, isValue) {
  if (!isValue) return FIT.IN_COMMAND_LINE;
  let stem = withoutVersion(value);
  if (stem === query) return FIT.ARGUMENT;
  const dot = stem.lastIndexOf('.');
  if (dot > 0 && stem.length - dot <= 6) stem = stem.slice(0, dot);
  if (stem === query) return FIT.ARGUMENT;
  return !/[., ]/.test(stem) && !shortQuery(query) && nameFit(stem, query) === FIT.NAME_WORD ? FIT.ARGUMENT : FIT.IN_COMMAND_LINE;
}

const slashes = (path) => path.replaceAll('\\', '/');

function pathQuery(query) {
  const q = slashes(query).replace(/^\.\//, '');
  return q.length > 1 ? q.replace(/\/$/, '') : q;
}

function pathFit(value, query) {
  value = slashes(value);
  query = pathQuery(query);
  if (query === '') return FIT.IN_COMMAND_LINE;
  const file = value.slice(value.lastIndexOf('/') + 1);
  const folder = value.slice(0, value.length - file.length);
  const fits = fileForms(file).some((form) => {
    const whole = `${folder}${form}/`;
    return whole.startsWith(`${query}/`) || (!query.startsWith('/') && whole.includes(`/${query}/`));
  });
  return fits ? FIT.ARGUMENT : FIT.IN_COMMAND_LINE;
}

// listeningSocket mirrors model.Socket.Listening (snapshot.Listening for one
// socket, the TUI's OpenPort.Listening). The Windows-only rule for UDP sockets
// on dynamic ports is left out, as every playground machine is Linux.
export function listeningSocket(s) {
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

// listeningPorts mirrors snapshot.Ports: what the processes listen on, a port
// open on several addresses once.
function listeningPorts(processes) {
  const ports = [];
  for (const p of processes) {
    for (const s of p.sockets || []) {
      if (!listeningSocket(s)) continue;
      const protocol = s.protocol.replace(/6$/, '');
      const own = !!s.ownNetwork;
      const known = ports.find((q) => q.port === s.port && q.protocol === protocol && q.ownNetwork === own);
      if (!known) ports.push({ port: s.port, protocol, addresses: [s.address], ownNetwork: own });
      else if (!known.addresses.includes(s.address)) known.addresses.push(s.address);
    }
  }
  ports.sort((a, b) => a.ownNetwork - b.ownNetwork || a.port - b.port || cmpStr(a.protocol, b.protocol));
  ports.forEach((p) => p.addresses.sort(cmpStr));
  return ports;
}

// listsPorts mirrors output.listsPorts: whether the snapshot is of what listens.
const listsPorts = (snap) => !!(snap.filters && snap.filters.Listening);

// summarize mirrors snapshot.Summarize.
function summarize(results, ports) {
  const index = new Map();
  const groups = [];
  for (const r of [...results].sort((a, b) => a.process.pid - b.process.pid)) {
    const key = `${r.source.type}\x00${groupName(r)}`;
    if (!index.has(key)) {
      index.set(key, groups.length);
      groups.push({ type: r.source.type, name: groupName(r), count: 0, pids: [], warningPids: [], commands: [], members: [], ports: [] });
    }
    const g = groups[index.get(key)];
    g.count++;
    g.pids.push(r.process.pid);
    if ((r.warnings || []).length > 0) g.warningPids.push(r.process.pid);
    const cmd = r.process.command;
    if (cmd && !g.commands.includes(cmd)) g.commands.push(cmd);
    g.members.push(r.process);
  }
  if (ports) for (const g of groups) g.ports = listeningPorts(g.members);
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
function snapshotTree(results, ports) {
  const nodes = new Map();
  const parent = new Map();
  const fromOwn = new Map();
  const place = (chain, i, own) => {
    const p = chain[i];
    let n = nodes.get(p.pid);
    if (!n) {
      n = { pid: p.pid, command: p.command || '', ppid: 0, parentExited: false, source: null, warnings: [], ports: [], context: true, children: [] };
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
    if (ports) n.ports = listeningPorts([r.process]);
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
    // The binary prints these on stderr, which the terminal shows after;
    // witr's stderr writer isn't a terminal file, so they are never coloured.
    if (!snap.results.length) return renderAllFooter(snap, 0, { view, color: false });
    return o + renderAllErrors(snap, false);
  }
  o += renderAllHeader(snap, color);
  if (view === VIEW.SUMMARY) o += renderSummary(snap, color);
  else if (view === VIEW.SUMMARY_TREE) o += renderSnapshotTree(snapshotTree(snap.results, listsPorts(snap)), color);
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
  else o += engine.renderStandard(r, color, verbose);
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

// errorObject is model.SnapshotError as JSON has it.
export function errorObject(e) {
  return e.target
    ? { Target: { Type: e.target.type, Value: e.target.value }, Error: e.error, ...suggested(e) }
    : { PID: e.pid, Command: e.command, Error: e.error, ...suggested(e) };
}

// renderAllErrors mirrors output.RenderAllErrors: what couldn't be read, then
// the notes.
export function renderAllErrors(snap, color, label = 'Not read') {
  const [red, yellow, reset] = color ? [ESC.red, ESC.yellow, ESC.reset] : ['', '', ''];
  let o = '';
  if (snap.errors.length > 0) {
    o += `${red}${label}${reset}${' '.repeat(12 - label.length)}: ${snap.errors.length}\n`;
    const given = new Set();
    for (const e of snap.errors) {
      o += `  ${errorSubject(e)}: ${e.error}\n`;
      const hints = newHints(e.hints || [], given);
      if (hints.length > 0) o += `${didYouMean(hints, '    ')}\n`;
    }
  }
  for (const n of snap.notes || []) o += `${yellow}Note${reset}        : ${n}\n`;
  return o;
}

// newHints are the hints that aren't in given, which gets them: "port 80" is
// two names that were meant as one.
function newHints(hints, given) {
  return hints.filter((h) => {
    const line = h.args.join('\0');
    const first = !given.has(line);
    given.add(line);
    return first;
  });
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
  const groups = summarize(snap.results, listsPorts(snap));
  const commands = new Map(snap.results.map((r) => [r.process.pid, chainName(r.process)]));
  const ports = new Map(listsPorts(snap) ? snap.results.map((r) => [r.process.pid, portList(listeningPorts([r.process]), PORTS_SHOWN)]) : []);
  let labelWidth = 1, countWidth = 1;
  for (const g of groups) {
    labelWidth = Math.max(labelWidth, [...summaryLabel(g.name)].length);
    countWidth = Math.max(countWidth, String(g.count).length);
  }
  labelWidth = Math.min(labelWidth, SUMMARY_LABEL_WIDTH);
  const [cyan, red, bold, reset] = color ? [ESC.cyan, ESC.red, ESC.bold, ESC.reset] : ['', '', '', ''];
  const typeCount = {};
  for (const g of groups) typeCount[g.type] = (typeCount[g.type] || 0) + g.count;

  let o = '';
  let current = null;
  groups.forEach((g, i) => {
    if (i === 0 || g.type !== current) {
      current = g.type;
      o += `${cyan}${g.type}${reset} · ${plural(typeCount[g.type], 'process', 'processes')}\n`;
    }
    const label = truncateRunes(summaryLabel(g.name), labelWidth);
    o += `  ${padRunes(label, labelWidth)}  ${String(g.count).padStart(countWidth)}  ${summaryCommands(g, commands, ports)}`;
    if (g.ports.length > 0 && g.type !== 'unknown') o += `  ${portList(g.ports, PORTS_SHOWN)}`;
    if (g.warningPids.length > 0) o += `  ${red}⚠${reset} ${bold}${g.warningPids.length}${reset}`;
    o += '\n';
  });
  return o;
}

function summaryLabel(name) { return name === '' ? '-' : shortIDs(name); }

function summaryCommands(g, commands, ports) {
  const one = (pid) => `${commands.get(pid)} (pid ${pid}${ports.get(pid) ? ` on ${ports.get(pid)}` : ''})`;
  const items = g.type === 'unknown' ? g.pids.map(one) : g.commands;
  if (items.length > SUMMARY_SHOWN) return items.slice(0, SUMMARY_SHOWN).join(', ') + `, +${items.length - SUMMARY_SHOWN} more`;
  return items.join(', ');
}

function truncateRunes(s, n) {
  const r = [...s];
  return r.length <= n ? s : r.slice(0, n - 1).join('') + '…';
}

function padRunes(s, n) { return s + ' '.repeat(Math.max(0, n - [...s].length)); }

// portList mirrors output.portList: ":80, :443, localhost:9000, :53/udp",
// those in networks of their own after these words.
const PORTS_SHOWN = 10;
function portList(ports, limit) {
  let own = false;
  const items = ports.map((p) => {
    if (!p.ownNetwork || own) return portText(p);
    own = true;
    return `own network ${portText(p)}`;
  });
  if (limit > 0 && items.length > limit) items.splice(limit, items.length, `+${items.length - limit} more`);
  return items.join(', ');
}

// portText mirrors output.portText. The addresses in the playground's worlds
// are plain ones.
function portText(p) {
  const port = `:${p.port}${p.protocol.toLowerCase() === 'udp' ? '/udp' : ''}`;
  if (p.addresses.some((a) => ['0.0.0.0', '::', '*', ''].includes(a))) return port;
  const hosts = new Set(p.addresses.map((a) => {
    if (a === '::1' || /^127\.\d+\.\d+\.\d+$/.test(a)) return 'localhost';
    return a.includes(':') ? `[${a}]` : a;
  }));
  return hosts.size === 1 ? `${[...hosts][0]}${port}` : `${port} on ${p.addresses.length} addresses`;
}

// traced mirrors snapshot.Node.Traced: what started the process is known,
// though its parent may have exited.
function traced(n) {
  if (!n.context) return n.source.type !== 'unknown';
  return n.children.every(traced);
}

function renderSnapshotTree(roots, color) {
  const c = color
    ? { branch: ESC.magenta, warn: ESC.red, bold: ESC.bold, reset: ESC.reset }
    : { branch: '', warn: '', bold: '', reset: '' };
  // Processes whose shared parent has exited stand together under one marker.
  const orphans = new Map();
  for (const n of roots) {
    if (n.parentExited && n.ppid > 1) {
      if (!orphans.has(n.ppid)) orphans.set(n.ppid, []);
      orphans.get(n.ppid).push(n);
    }
  }
  let o = '';
  for (const n of roots) {
    if (n.parentExited && n.ppid > 1) {
      const group = orphans.get(n.ppid);
      if (!group) continue;
      orphans.delete(n.ppid);
      if (group.length === 1 && traced(n)) {
        o += treeLine([n], '', null, false, c) + treeChildren(n, '', c);
        continue;
      }
      o += `${c.bold}? (parent pid ${n.ppid} exited)${c.reset}\n`;
      o += treeSiblings(group, '', null, true, c);
    } else if (n.parentExited && !traced(n)) {
      o += `${c.bold}? (original parent exited)${c.reset}\n`;
      o += treeSiblings([n], '', null, true, c);
    } else {
      o += treeLine([n], '', null, false, c) + treeChildren(n, '', c);
    }
  }
  return o;
}

const treeChildren = (n, prefix, c) => treeSiblings(n.children, prefix, n, false, c);

// treeSiblings mirrors output.renderSiblings: the processes parent started,
// those alike on one line. marked: a marker above says their parent exited.
function treeSiblings(siblings, prefix, parent, marked, c) {
  const groups = alikeSiblings(siblings);
  let o = '';
  groups.forEach((group, i) => {
    const n = group[0];
    const last = i === groups.length - 1;
    const connector = last ? '└─ ' : '├─ ';
    const next = prefix + (last ? '   ' : '│  ');
    if (n.parentExited && !marked && !traced(n)) {
      o += `${c.branch}${prefix}${connector}${c.reset}${c.bold}? (original parent exited)${c.reset}\n`;
      o += treeSiblings(group, next, null, true, c);
      return;
    }
    o += treeLine(group, prefix + connector, parent, marked, c) + treeChildren(n, next, c);
  });
  return o;
}

// alikeSiblings mirrors output.alikeSiblings: processes the tree would say the
// same of, such as a server's workers, go together.
function alikeSiblings(siblings) {
  const groups = [];
  const index = new Map();
  for (const n of siblings) {
    if (n.context || n.parentExited || n.children.length + n.warnings.length > 0) {
      groups.push([n]);
      continue;
    }
    const key = JSON.stringify([n.command, nodeLabel(n), portList(n.ports, 0)]);
    if (index.has(key)) {
      groups[index.get(key)].push(n);
      continue;
    }
    index.set(key, groups.length);
    groups.push([n]);
  }
  return groups;
}

// treeLine mirrors output.renderTreeLine.
function treeLine(alike, lead, parent, marked, c) {
  const n = alike[0];
  const [bold, reset] = n.context ? ['', ''] : [c.bold, c.reset];
  let o = `${c.branch}${lead}${c.reset}${bold}${n.command || '(unknown)'}${reset} (pid ${alike.map((a) => a.pid).join(', ')})`;
  if (n.parentExited && !marked) {
    parent = null; // it isn't what started n
    o += lead === '' && n.ppid > 1 ? `  (parent pid ${n.ppid} exited)` : '  (parent exited)';
  }
  const label = nodeLabel(n);
  const sameSource = !!parent && label === nodeLabel(parent);
  if (n.ports.length > 0 && !(sameSource && portList(n.ports, 0) === portList(parent.ports, 0))) o += `  ${portList(n.ports, PORTS_SHOWN)}`;
  if (label !== '' && !sameSource) o += `  ${label}`;
  if (n.warnings.length > 0) o += `  ${c.warn}⚠${c.reset} ${c.bold}${n.warnings.length}${c.reset}`;
  return o + '\n';
}

function nodeLabel(n) {
  if (!n.source) return '';
  // A source named after its type (launchd adopting a process whose job has
  // no label) is named once: "launchd", not "launchd: launchd".
  if (n.source.name === '' || n.source.name === n.source.type) return n.source.type;
  return `${n.source.type}: ${shortIDs(n.source.name)}`;
}

// portsJSON is the Ports of a source or a process in the tree, left out when
// there are none.
function portsJSON(ports) {
  if (ports.length === 0) return {};
  return { Ports: ports.map((p) => ({ Port: p.port, Protocol: p.protocol, Addresses: p.addresses, ...(p.ownNetwork ? { OwnNetwork: true } : {}) })) };
}

// allToJSON mirrors output.AllToJSON: the snapshot's header, then
// Processes, Sources or Tree, then Errors.
function allToJSON(snap, view, engine) {
  const doc = {
    CapturedAt: rfc3339(snap.capturedAt),
    Hostname: snap.hostname,
    Version: snap.version,
  };
  if (snap.bootedAt != null) doc.BootedAt = rfc3339(snap.bootedAt);
  doc.Total = snap.total;
  if (snap.filters) doc.Filters = snap.filters;
  if (view === VIEW.SUMMARY) {
    doc.Sources = summarize(snap.results, listsPorts(snap)).map((g) => ({
      Type: g.type, Name: g.name, Count: g.count, PIDs: g.pids, WarningPIDs: g.warningPids, Commands: g.commands, ...portsJSON(g.ports),
    }));
  } else if (view === VIEW.SUMMARY_TREE) {
    const node = (n) => {
      const o = { PID: n.pid, Command: n.command };
      if (n.parentExited) { o.PPID = n.ppid; o.ParentExited = true; }
      if (n.source) o.Source = { Type: n.source.type, Name: n.source.name };
      if (n.warnings.length > 0) o.Warnings = n.warnings;
      Object.assign(o, portsJSON(n.ports));
      if (n.context) o.Context = true;
      if (n.children.length > 0) o.Children = n.children.map(node);
      return o;
    };
    doc.Tree = snapshotTree(snap.results, listsPorts(snap)).map(node);
  } else {
    const one = {
      [VIEW.SHORT]: (r) => r.ancestry.map(shortEntry),
      [VIEW.TREE]: (r) => treeObject(r),
      [VIEW.WARNINGS]: (r) => warningsObject(r),
      [VIEW.ENV]: (r) => envObject(r),
    }[view] || ((r) => resultObject(r, engine));
    doc.Processes = snap.results.map(one);
  }
  doc.Errors = snap.errors.map(errorObject);
  if ((snap.notes || []).length > 0) doc.Notes = snap.notes;
  const form = {
    [VIEW.SHORT]: 'all-short', [VIEW.TREE]: 'all-tree', [VIEW.WARNINGS]: 'all-warnings', [VIEW.ENV]: 'all-env',
    [VIEW.SUMMARY]: 'all-summary', [VIEW.SUMMARY_TREE]: 'all-summary-tree',
  }[view] || 'all';
  return documentJSON(form, doc);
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

// sourceName mirrors output.SourceName: a source's name and kind,
// "nginx.service (systemd)", or the kind alone. A shell source's program that
// isn't a shell says what it is (source.ShellLabel).
export function sourceName(source) {
  const { type, name } = source;
  if (!name || name === type) return type;
  return `${name} (${(type === 'shell' && shellLabel(name)) || type})`;
}
