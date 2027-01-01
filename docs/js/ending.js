// ending.js — why something isn't running, and `witr down`, as witr explains
// them (internal/ending, internal/output/ending.go, internal/app/down.go).
//
// A world's `endings` are what such a machine would have on record: how each
// service, container or program that isn't running ended. The rendering is
// witr's own, byte for byte; scripts/check-fixtures.mjs holds it to that.

import { ESC } from './ansi.js';
import { FIT, commandLine, documentJSON, errorObject, formatStartedAt, lookupCommand, nameFit, renderAllErrors, rfc3339, withNames } from './engine.js';

const BAD = new Set(['failed', 'crashed', 'killed', 'restarting', 'ended']);
const PLAIN = Object.fromEntries(Object.keys(ESC).map((k) => [k, '']));
const palette = (color) => (color ? ESC : PLAIN);
const LAST_OUTPUT_LINES = 3; // output.lastOutputLines
const MAX_OTHERS = 5;        // output.maxOthers

const ms = (engine, ago) => (ago == null ? null : engine.now() - Math.round(ago * 1000));
export const endedAt = (engine, e) => ms(engine, e.endedAgo);
const startedAt = (engine, e) => ms(engine, e.startedAgo);

// ---- finding (internal/ending/ending.go) ------------------------------------

// matchName ranks a name as the engine ranks those of processes; a runtime's
// own search finds a container by any part of its names.
function matchName(query, name, exact, container) {
  const q = query.trim();
  if (q === '' || !name) return 0;
  if (q.toLowerCase() === name.toLowerCase()) return 3;
  if (exact || !container && /^[0-9]+$/.test(q)) return 0; // 1000 isn't user@1000.service
  return { [FIT.IS_NAME]: 3, [FIT.NAME_WORD]: 2, [FIT.NAME_START]: 1 }[nameFit(name, q.toLowerCase())] || (container && name.toLowerCase().includes(q.toLowerCase()) ? 1 : 0);
}

// names are what a search by name looks at.
function names(e) {
  if (e.container) return [e.name, e.container.composeService, e.container.composeProject, e.container.image, (e.container.image || '').replace(/^.*\//, '').replace(/:.*$/, '')];
  if (e.type === 'systemd') return [e.name, e.name.replace(/\.service$/, '')];
  return [e.name];
}

// weight mirrors found.weight: what ended badly before the system started
// counts less than what did since.
function weight(engine, e) {
  if (BAD.has(e.state)) return e.endedAgo == null || endedAt(engine, e) >= engine.bootedAt() ? 4 : 2;
  return { stopped: 2, exited: 2, disabled: 1 }[e.state] || 0;
}

// findEndings mirrors ending.Find on the world: the best match first. The
// list's named is whether that one is called exactly what was asked for.
export function findEndings(engine, t, exact) {
  const found = ranked(engine, t, exact);
  return Object.assign(found.map((f) => f.e), { named: found.length > 0 && found[0].match === 3 });
}

// ranked are the endings that t finds, each with how well it matches.
function ranked(engine, t, exact) {
  const all = engine.world.endings || [];
  const value = String(t.value).trim();
  let found = [];
  if (t.type === 'pid') found = all.filter((e) => !e.container && String(e.pid) === value).slice(0, 1).map((e) => ({ e, match: 3 }));
  else if (t.type === 'port') found = all.filter((e) => e.container && (e.container.ports || []).includes(Number(value))).map((e) => ({ e, match: 3 }));
  else if (t.type === 'name' || t.type === 'container') {
    found = all.filter((e) => t.type === 'name' || e.container)
      .map((e) => ({ e, match: Math.max(...names(e).map((n) => matchName(value, n, exact, !!e.container))) }))
      .filter((f) => f.match > 0);
  }
  return found.sort((a, b) => byRank(engine, a, b));
}

const byRank = (engine, a, b) => b.match - a.match || weight(engine, b.e) - weight(engine, a.e) ||
  (a.e.endedAgo ?? Infinity) - (b.e.endedAgo ?? Infinity) || (a.e.name < b.e.name ? -1 : 1);

// failedEndings mirrors ending.Failed: the services that go by name and are down
// without anyone having asked for it, those called exactly that or else, without
// exact, those that have it as a word, and with containers the ones called that.
export function failedEndings(engine, name, exact, containers) {
  const t = { type: 'name', value: name };
  const services = ranked(engine, t, exact).filter((f) => !f.e.container && f.e.type !== 'unknown' && BAD.has(f.e.state) && f.match >= 2);
  const called = containers ? ranked(engine, t, true).filter((f) => f.e.container && BAD.has(f.e.state) && names(f.e).slice(0, 2).some((n) => matchName(name, n, true) === 3)) : [];
  const whole = services.filter((f) => f.match === 3);
  return [...(whole.length > 0 ? whole : services), ...called].sort((a, b) => byRank(engine, a, b)).map((f) => f.e);
}

// downNamed mirrors ending.DownNamed: everything that one of the names fits and
// that isn't running, what ended badly first, and which names have any.
export function downNamed(engine, list, exact, sinceMs) {
  const found = new Map();
  const known = list.map((name) => {
    const one = ranked(engine, { type: 'name', value: name }, exact);
    for (const f of one) found.set(f.e, { ...f, match: Math.max(f.match, found.has(f.e) ? found.get(f.e).match : 0) });
    return one.length > 0;
  });
  const bad = (f) => (BAD.has(f.e.state) ? 1 : 0);
  const endings = [...found.values()].filter((f) => sinceMs == null || f.e.endedAgo != null && endedAt(engine, f.e) >= sinceMs)
    .sort((a, b) => bad(b) - bad(a) || byRank(engine, a, b)).map((f) => f.e);
  return { endings, known };
}

// anyBad is whether any of list ended without having been asked to.
export const anyBad = (list) => list.some((e) => BAD.has(e.state));

// downEndings mirrors ending.Down: what ended since a time without anyone
// asking for it, the last to end first.
export function downEndings(engine, sinceMs) {
  return (engine.world.endings || [])
    .filter((e) => BAD.has(e.state) && (sinceMs == null || endedAt(engine, e) >= sinceMs))
    .sort((a, b) => a.endedAgo - b.endedAgo);
}

// ---- its last output (internal/ending/words.go) -----------------------------

const COMPLAINT = /\b(?:emerg|alert|crit(?:ical)?|err(?:or)?|errno|fatal|panic|exception|fail(?:ed|ure)?|cannot|can't|could ?n[o']t|unable|denied|refused|invalid|unknown|missing|no such|not found|in use|out of memory|abort(?:ed|ing)?|unexpected|undefined|segmentation)\b|[A-Za-z]Error\b|Exception\b|EADDRINUSE|EACCES|ENOENT/i;
const IN_USE = /address (?:is )?already in use|EADDRINUSE|port is already allocated|port \d+ (?:because it )?(?:was|is) (?:already )?in use|only one usage of each socket address|another postmaster already running on port|another mysqld server running on port/i;
const GIST = /^(?:panic: |fatal error: |Exception in thread |Uncaught |[A-Za-z.]*Error: |thread '.*' panicked at )/;
// A line of a trace, in which a word such as "error" is part of a name.
const TRACED = /^(?:\s|goroutine \d+ |created by |Emitted '|[\w./*()[\]·-]+\(.*\)$)/;

function lastIndex(lines, ...res) {
  for (let i = lines.length - 1; i >= 0; i--) if (res.some((re) => re.test(lines[i]))) return i;
  return -1;
}

function keyLines(lines, n) {
  if (lines.length <= n) return [lines, false];
  const from = lines.length - n;
  const tail = lines.slice(from);
  const gist = lastIndex(lines, GIST, IN_USE);
  if (gist >= 0) return gist >= from ? [tail, false] : [[lines[gist], ...tail.slice(1)], true];
  const plain = lines.map((l) => (TRACED.test(l) ? '' : l));
  for (const ls of [plain, lines]) {
    const said = lastIndex(ls, COMPLAINT);
    if (said >= 0) return said >= from ? [tail, false] : [[lines[said], ...tail.slice(1)], true];
  }
  return [tail, false];
}

// keyOutput is the line that says the most, or for n > 1 all of them.
function keyOutput(lines, n) {
  if (n !== 1 || !lines.length) return lines;
  const [key] = keyLines(lines, LAST_OUTPUT_LINES);
  let i = lastIndex(key, GIST, IN_USE);
  if (i < 0) i = lastIndex(key, COMPLAINT);
  return [key[i < 0 ? key.length - 1 : i]];
}

// ---- rendering (internal/output/ending.go) ----------------------------------

function steps(chain, c) {
  let o = '';
  chain.forEach((s, i) => {
    if (i > 0) o += ` ${c.magenta}→${c.reset} `;
    const bold = i === chain.length - 1 ? c.bold : ''; // how it ended
    if (!s.program) { o += `${bold}${s.what}${c.reset}`; return; }
    o += s.program;
    if (s.pid) o += ` (pid ${s.pid})`;
    if (s.what) o += ` ${bold}${s.what}${c.reset}`;
  });
  return o;
}

// chainText is output.EndChainText.
export const chainText = (e) => steps(e.chain, PLAIN);

// notRunningLines mirrors output.printNotRunning: what goes by name, which was
// looked up, and failed, beside what runs.
export function notRunningLines(engine, name, list, color) {
  if (list.length === 0) return '';
  const c = palette(color);
  let o = '';
  for (const e of list.slice(0, MAX_OTHERS)) {
    o += `${c.blue}Not Running${c.reset} : ${c.bold}${e.name} [${e.state}]${c.reset} ${steps(e.chain, c)}`;
    if (e.endedAgo != null) o += `, ${formatStartedAt(endedAt(engine, e), engine.now())[0]}`;
    o += '\n';
    for (const l of keyOutput(e.lastOutput || [], 1)) o += `              ${c.magenta}│${c.reset} ${l.replaceAll('\t', '  ')}\n`;
  }
  if (list.length > MAX_OTHERS) o += `              and ${list.length - MAX_OTHERS} more\n`;
  return `${o}              see ${withNames('witr down', [name])}\n`;
}

// managerOf is what manages it: "systemd", "docker"; '' for a plain program.
export const managerOf = (e) => (e.type === 'unknown' ? '' : e.manager || e.type);

function spanText(d) {
  const s = d / 1000;
  if (d < 1) return 'less than 1 ms';
  if (s < 1) return `${Math.floor(d)} ms`;
  if (s < 10) return `${s.toFixed(1)} s`;
  if (s < 120) return `${Math.floor(s)} s`;
  if (s < 3600) return `${Math.floor(s / 60)} min`;
  if (s < 48 * 3600) {
    const h = Math.floor(s / 3600);
    const m = Math.floor(s / 60) % 60;
    return m === 0 ? `${h} h` : `${h} h ${m} min`;
  }
  return `${Math.floor(Math.floor(s / 3600) / 24)} days`;
}

const FILE_LABEL = { systemd: 'Unit File', container: 'Compose File' };

const endingLine = (c, col, label, value) => (value ? `${col}${label}${c.reset}${' '.repeat(Math.max(12 - label.length, 1))}: ${value}\n` : '');

// renderEnding explains the first of list, which t finds, and names the others.
export function renderEnding(engine, t, list, color, verbose) {
  const c = palette(color);
  const [e, ...others] = list;
  let o = `${endingLine(c, c.blue, 'Target', String(t.value))}\n${oneEnding(engine, e, color, verbose)}`;
  if (others.length) {
    const shown = verbose ? others : others.slice(0, MAX_OTHERS);
    o += `\n${c.blue}Also Not Running${c.reset} :\n`;
    for (const x of shown) o += `  ${renderEndingShort(x, color)}`;
    const more = others.length - shown.length;
    if (more > 0) o += `  and ${more} more (--verbose lists them)\n`;
    if (t.type === 'name') o += `  see ${withNames('witr down', [String(t.value)])}\n`;
  }
  return o;
}

// oneEnding mirrors output.renderEnding: why one thing isn't running, in full.
function oneEnding(engine, e, color, verbose) {
  const c = palette(color);
  const line = (col, label, value) => endingLine(c, col, label, value);
  const when = (at) => {
    if (at == null) return '';
    const [rel, abs] = formatStartedAt(at, engine.now());
    return `${rel} (${abs})`;
  };
  const started = startedAt(engine, e);
  const ended = endedAt(engine, e);
  let endedText = when(ended);
  if (endedText && started != null && ended >= started) endedText += `, after ${spanText(ended - started)}`;
  let restarts = '';
  if (e.restartPolicy) restarts = `${e.restarts || 0} (policy: ${e.restartPolicy})`;
  else if (e.restarts) restarts = String(e.restarts);

  let o = `${c.blue}Not Running${c.reset} : ${c.bold}${e.name} [${e.state}]${c.reset}\n`;
  o += line(c.blue, 'Description', e.description === e.name ? '' : e.description);
  o += line(c.blue, 'User', e.user);
  o += line(c.blue, 'Command', commandLine(e.cmdline || (e.command !== e.name ? e.command : '')));
  o += line(c.blue, 'Ran Under', e.under);
  o += line(c.magenta, 'Started', when(started));
  o += line(c.magenta, 'Ended', endedText);
  o += line(c.magenta, 'Restarts', restarts);
  o += `\n${c.magenta}Why It Isn't Running${c.reset} :\n  ${steps(e.chain, c)}\n`;
  let source = line(c.cyan, 'Source', e.type === 'unknown' ? '' : `${e.name} (${managerOf(e)})`);
  source += line(c.cyan, FILE_LABEL[e.type] || 'File', e.file);
  const starts = (e.starts || []).join('; ');
  source += line(c.cyan, 'Starts', e.disabled ? (starts ? `${starts} (disabled)` : 'disabled') : starts);
  source += line(c.cyan, 'Logs', e.logs);
  source += line(c.cyan, 'Crash Log', e.report);
  if (source) o += `\n${source}`;
  const all = e.lastOutput || [];
  if (all.length) {
    const [lines, skipped] = verbose ? [all, false] : keyLines(all, LAST_OUTPUT_LINES);
    o += `\n${c.cyan}Last Output${c.reset} :\n`;
    lines.forEach((l, i) => {
      o += `  ${l.replaceAll('\t', '  ')}\n`;
      if (i === 0 && skipped) o += `  …\n`;
    });
  }
  if (e.notes && e.notes.length) o += '\n' + line(c.yellow, 'Notes', e.notes.join(', '));
  return o;
}

export function renderEndingShort(e, color) {
  const c = palette(color);
  return `${c.bold}${e.name} [${e.state}]${c.reset} ${steps(e.chain, c)}\n`;
}

// renderDown is `witr down`'s list.
export function renderDown(engine, list, sinceMs, color, verbose) {
  const c = palette(color);
  const now = engine.now();
  const at = (t) => formatStartedAt(t, now)[1];
  let o = `${c.blue}Down${c.reset}        : ${engine.world.hostname} · ${at(now)}\n`;
  for (const e of list) {
    o += `\n${c.bold}${e.name} [${e.state}]${c.reset}`;
    if (managerOf(e)) o += ` ${managerOf(e)}`;
    if (e.endedAgo != null) o += ` · ${formatStartedAt(endedAt(engine, e), now)[0]}`;
    o += `\n  ${steps(e.chain, c)}\n`;
    if (e.type === 'unknown' && e.cmdline && e.cmdline !== e.name) o += `  ${c.blue}command${c.reset} ${commandLine(e.cmdline)}\n`;
    if (e.under && !(e.chain || []).some((s) => (s.what || '').includes(e.under))) o += `  ${c.blue}ran under${c.reset} ${e.under}\n`;
    for (const l of keyOutput(e.lastOutput || [], verbose ? 2 : 1)) o += `  ${c.magenta}│${c.reset} ${l.replaceAll('\t', '  ')}\n`;
    for (const n of e.notes || []) o += `  ${c.yellow}note${c.reset} ${n}\n`;
  }
  o += '\n';
  if (!list.length) return o + renderNothingDown(engine, sinceMs);
  return `${o}${c.blue}Total${c.reset}       : ${list.length} down ${downSince(engine, sinceMs)}\n`;
}

// renderDownNamed mirrors output.RenderDownNamed: everything of r.names that
// isn't running, in full, and what runs under those names. No world has more of
// them than are explained in full.
export function renderDownNamed(engine, r, color, verbose) {
  const c = palette(color);
  let o = `${c.blue}Down${c.reset}        : ${engine.world.hostname} · ${formatStartedAt(engine.now(), engine.now())[1]}\n\n`;
  if (!r.list.length) return o + renderNothingDown(engine, r.since, r, color) + renderNotKnown(r.errors, color);
  for (const e of r.list) {
    if (r.list.length > 1) o += `${c.cyan}----- [${e.name}] -----${c.reset}\n`;
    o += `${oneEnding(engine, e, color, verbose)}\n`;
  }
  if (r.list.length > 1) {
    const count = new Map();
    for (const e of r.list) count.set(e.state, (count.get(e.state) || 0) + 1);
    o += `${c.blue}Total${c.reset}       : ${r.list.length} not running (${[...count].map(([state, n]) => `${n} ${state}`).join(', ')})\n`;
  }
  return o + runningLine(r, c) + renderNotKnown(r.errors, color);
}

// runningLine mirrors output.printRunning.
function runningLine(r, c) {
  if (!r.running.length) return '';
  const more = r.running.length - MAX_OTHERS;
  const list = r.running.slice(0, MAX_OTHERS).map((m) => `${m.Command} (pid ${m.PID})`).join(', ');
  return `${c.blue}Running${c.reset}     : ${list}${more > 0 ? ` and ${more} more` : ''}, see ${lookupCommand(r.runningNames)}\n`;
}

// renderNotKnown mirrors output.RenderNotKnown: the names that nothing goes by.
export const renderNotKnown = (errors, color) => renderAllErrors({ errors }, color, 'Not found');

// sinceBoot is whether sinceMs is when the machine started. Both are counted
// back from the clock, which moves on between two looks at it.
const sinceBoot = (engine, sinceMs) => sinceMs != null && Math.abs(sinceMs - engine.bootedAt()) < 1000;

function downSince(engine, sinceMs) {
  if (sinceBoot(engine, sinceMs)) return 'since the system started';
  return `since ${formatStartedAt(sinceMs, engine.now())[1].replace(/ \+00:00$/, '')}`;
}

// renderNothingDown says that nothing is down, or nothing of r.names, and which
// of them run.
export function renderNothingDown(engine, sinceMs, r, color) {
  if (r) {
    const what = `Nothing called ${r.names.join(' or ')}`;
    return `${what} ${sinceMs == null ? 'is down' : `has ended ${downSince(engine, sinceMs)} and stayed down`}.\n${runningLine(r, palette(color))}`;
  }
  return `Nothing has failed, crashed or been killed ${downSince(engine, sinceMs)} and stayed down.\n`;
}

// ---- JSON (model.Ending, model.DownReport) ----------------------------------

export function endingObject(engine, e) {
  const at = (t) => (t == null ? undefined : rfc3339(t));
  const o = {
    Type: e.type, Manager: e.manager, Name: e.name, Description: e.description, File: e.file, State: e.state, Under: e.under,
    Chain: e.chain.map((s) => {
      const link = {};
      if (s.program) link.Program = s.program;
      if (s.pid) link.PID = s.pid;
      if (s.what) link.What = s.what;
      return link;
    }),
    PID: e.pid, Command: e.command, Cmdline: e.cmdline, User: e.user,
    StartedAt: at(startedAt(engine, e)), EndedAt: at(endedAt(engine, e)), ExitCode: e.exitCode, Signal: e.signal, OutOfMemory: e.outOfMemory,
    LastOutput: e.lastOutput, Restarts: e.restarts, RestartPolicy: e.restartPolicy, Starts: e.starts, Disabled: e.disabled,
    Logs: e.logs, Report: e.report, Notes: e.notes,
  };
  // An exit code of 0 is a real one, and Chain is always there; the other
  // empty values are left out.
  for (const k of Object.keys(o)) {
    if (o[k] === undefined || k !== 'ExitCode' && k !== 'Chain' && (!o[k] || Array.isArray(o[k]) && !o[k].length)) delete o[k];
  }
  return o;
}

// downJSON is output.DownToJSON; failed, when witr couldn't look, is why, and
// there is no Since then. named is what it says of the names asked for.
export function downJSON(engine, list, sinceMs, version, failed, named = {}) {
  return documentJSON('down', {
    CapturedAt: rfc3339(engine.now()), Hostname: engine.world.hostname, Version: version || '',
    ...(failed ? {} : { BootedAt: rfc3339(sinceBoot(engine, sinceMs) ? sinceMs : engine.bootedAt()), ...(sinceMs == null ? {} : { Since: rfc3339(sinceMs) }) }),
    ...(named.names ? { Names: named.names } : {}),
    Down: list.map((e) => endingObject(engine, e)),
    ...(named.running && named.running.length ? { Running: named.running } : {}),
    ...(named.errors && named.errors.length ? { Errors: named.errors.map(errorObject) } : {}),
    ...failed,
  });
}
