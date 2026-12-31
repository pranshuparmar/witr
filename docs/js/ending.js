// ending.js — why something isn't running, and `witr down`, as witr explains
// them (internal/ending, internal/output/ending.go, internal/app/down.go).
//
// A world's `endings` are what such a machine would have on record: how each
// service, container or program that isn't running ended. The rendering is
// witr's own, byte for byte; scripts/check-fixtures.mjs holds it to that.

import { ESC } from './ansi.js';
import { FIT, commandLine, documentJSON, formatStartedAt, nameFit, rfc3339 } from './engine.js';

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
  found.sort((a, b) => b.match - a.match || weight(engine, b.e) - weight(engine, a.e) ||
    (a.e.endedAgo ?? Infinity) - (b.e.endedAgo ?? Infinity) || (a.e.name < b.e.name ? -1 : 1));
  return Object.assign(found.map((f) => f.e), { named: found.length > 0 && found[0].match === 3 });
}

// failedEndings mirrors ending.Failed: what is called exactly name and is down
// without anyone having asked for it, with containers also those.
export function failedEndings(engine, name, containers) {
  const called = (e) => (e.container ? names(e).slice(0, 2) : names(e));
  return findEndings(engine, { type: 'name', value: name }, true)
    .filter((e) => (e.container ? containers : e.type !== 'unknown') && BAD.has(e.state) && called(e).some((n) => matchName(name, n, true) === 3));
}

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

// notRunningLines mirrors output.printNotRunning: what is called what was
// looked up and failed, when the process shown isn't.
export function notRunningLines(engine, list, color) {
  const c = palette(color);
  let o = '';
  for (const e of list.slice(0, MAX_OTHERS)) {
    o += `${c.blue}Not Running${c.reset} : ${c.bold}${e.name} [${e.state}]${c.reset} ${steps(e.chain, c)}`;
    if (e.endedAgo != null) o += `, ${formatStartedAt(endedAt(engine, e), engine.now())[0]}`;
    o += '\n';
    for (const l of keyOutput(e.lastOutput || [], 1)) o += `              ${c.magenta}│${c.reset} ${l.replaceAll('\t', '  ')}\n`;
  }
  if (list.length > MAX_OTHERS) o += `              and ${list.length - MAX_OTHERS} more\n`;
  return o;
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

// renderEnding explains the first of list, and names the others.
export function renderEnding(engine, target, list, color, verbose) {
  const c = palette(color);
  const [e, ...others] = list;
  const line = (col, label, value) => (value ? `${col}${label}${c.reset}${' '.repeat(Math.max(12 - label.length, 1))}: ${value}\n` : '');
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

  let o = line(c.blue, 'Target', target) + '\n';
  o += `${c.blue}Not Running${c.reset} : ${c.bold}${e.name} [${e.state}]${c.reset}\n`;
  o += line(c.blue, 'Description', e.description === e.name ? '' : e.description);
  o += line(c.blue, 'User', e.user);
  o += line(c.blue, 'Command', commandLine(e.cmdline || (e.command !== e.name ? e.command : '')));
  o += line(c.blue, 'Ran Under', e.under);
  o += line(c.magenta, 'Started', when(started));
  o += line(c.magenta, 'Ended', endedText);
  o += line(c.magenta, 'Restarts', restarts);
  o += `\n${c.magenta}Why It Isn't Running${c.reset} :\n  ${steps(e.chain, c)}\n\n`;
  o += line(c.cyan, 'Source', e.type === 'unknown' ? '' : `${e.name} (${managerOf(e)})`);
  o += line(c.cyan, FILE_LABEL[e.type] || 'File', e.file);
  const starts = (e.starts || []).join('; ');
  o += line(c.cyan, 'Starts', e.disabled ? (starts ? `${starts} (disabled)` : 'disabled') : starts);
  o += line(c.cyan, 'Logs', e.logs);
  o += line(c.cyan, 'Crash Log', e.report);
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
  if (others.length) {
    const shown = verbose ? others : others.slice(0, MAX_OTHERS);
    o += `\n${c.blue}Also Not Running${c.reset} :\n`;
    for (const x of shown) o += `  ${renderEndingShort(x, color)}`;
    const more = others.length - shown.length;
    if (more > 0) o += `  and ${more} more (--verbose lists them)\n`;
  }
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
  const boot = engine.bootedAt();
  const at = (t) => formatStartedAt(t, now)[1];
  const since = sinceMs === boot ? 'since the system started' : `since ${at(sinceMs).replace(/ \+00:00$/, '')}`;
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
  if (!list.length) return `${o}Nothing has failed, crashed or been killed ${since} and stayed down.\n`;
  return `${o}${c.blue}Total${c.reset}       : ${list.length} down ${since}\n`;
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
// there is no Since then.
export function downJSON(engine, list, sinceMs, version, failed) {
  return documentJSON('down', {
    CapturedAt: rfc3339(engine.now()), Hostname: engine.world.hostname, Version: version || '',
    ...(failed ? {} : { BootedAt: rfc3339(engine.bootedAt()), Since: rfc3339(sinceMs) }),
    Down: list.map((e) => endingObject(engine, e)), ...failed,
  });
}
