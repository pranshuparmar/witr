// hint.js — what a command line that names nothing may have been meant as.
//
// Mirrors internal/hint (hint.go), the name comparison in
// internal/target/similar.go and output.DidYouMean. The System it asks is
// Engine.hintSystem: the same questions witr asks a real machine.

import { fitOf, FIT, matching, nameForms, ownName, scriptRun, withoutVersion, wordEdge } from './engine.js';
import { parseBool } from './parser.js';

const MAX_HINTS = 3;

// SHORT is what each command does, as its help says (cobra's Short), with a
// small first letter.
const SHORT = {
  all: 'explain every running process, or every one that matches',
  down: "explain what isn't running: what failed, crashed or was killed",
  mcp: 'let an AI app ask witr, over the Model Context Protocol (MCP)',
  skill: 'print the guide that teaches an AI agent to use witr',
};

// ONE_VALUE are the flags that take one value, not a list with commas.
const ONE_VALUE = ['file', 'since'];

// commandsOf turns the parser's flag tables into hint.Command: flags sorted by
// name, as pflag visits them.
export function commandsOf(tables) {
  return tables.map(({ name, bools, values, noNames = false }) => {
    const flags = new Map();
    for (const [table, bool] of [[bools, true], [values, false]]) {
      for (const [spelled, key] of Object.entries(table)) {
        const id = `${bool} ${key}`;
        if (!flags.has(id)) flags.set(id, { name: '', shorthand: '', bool });
        if (spelled.startsWith('--')) flags.get(id).name = spelled.slice(2);
        else flags.get(id).shorthand = spelled.slice(1);
      }
    }
    for (const f of flags.values()) f.list = !f.bool && !ONE_VALUE.includes(f.name);
    return { name, short: SHORT[name] || '', noNames, flags: [...flags.values()].sort((a, b) => (a.name < b.name ? -1 : 1)) };
  });
}

// ---- similar.go ---------------------------------------------------------

const wordRune = (c) => /[\p{L}\p{Nd}]/u.test(c);

// similar mirrors target.Similar: the running names, and those of services
// (System.services), that name may be a misspelling of, the closest only, with
// the processes a lookup of them answers. way is target.Way: how the command
// looks names up.
function similar(name, candidates, skip, services, way) {
  let query = name.trim().toLowerCase();
  if (!way.exact) query = query.replace(/^-/, ''); // a login shell's, which no lookup needs
  const found = new Map();
  const add = (n, whole, spelled = misspelt) => {
    const key = n.toLowerCase();
    const d = spelled(query, key);
    if (d === 0) return;
    if (!found.has(key)) found.set(key, { name: n, whole, distance: d });
    const l = found.get(key);
    if ((whole && !l.whole) || (whole === l.whole && n < l.name)) Object.assign(l, { name: n, whole });
  };
  for (const c of candidates) {
    if (skip.has(c.pid)) continue;
    if (way.exact) {
      c.names.forEach((n) => add(n, true));
      continue;
    }
    // plainNames leaves it out: "Claude Helper (Renderer)"
    c.names.filter((n) => n.endsWith(')')).forEach((n) => add(n, true));
    const script = scriptRun(c.cmdline || '');
    for (const n of (script ? [...c.names, script] : c.names).flatMap(plainNames)) {
      add(n, true);
      for (const w of wordsOf(n)) add(w, false);
    }
  }
  const running = services((n) => misspeltService(query, n.toLowerCase()) > 0);
  running.forEach((s) => add(s.name, true, misspeltService));
  const likes = [...found.values()].sort((a, b) => a.distance - b.distance || b.whole - a.whole
    || (a.name.toLowerCase() < b.name.toLowerCase() ? -1 : 1));
  return likes.filter((l) => l.distance === likes[0].distance)
    .map((l) => ({ ...answer(l, candidates, skip, running, way), word: !l.whole && !way.list }));
}

const fitIn = (name, c, way) => {
  if (!way.exact) return fitOf(name, c);
  return c.names.some((n) => n.toLowerCase() === name.toLowerCase()) ? FIT.IS_NAME : 0;
};

// misspeltService mirrors target.MisspeltService: a service's name can be typed
// as systemd's units are called.
function misspeltService(typed, name) {
  return misspelt(typed, name) || (typed.endsWith('.service') ? misspelt(typed.slice(0, -'.service'.length), name) : 0);
}

// answer mirrors target.Like.answer: l with the processes that a lookup of its
// name explains, or witr all lists. As in a lookup, services count when no
// process is called that.
function answer(l, candidates, skip, services, way) {
  const fits = new Map(candidates.filter((c) => !skip.has(c.pid)).map((c) => [c.pid, fitIn(l.name, c, way)]));
  const own = [...fits.values()].includes(FIT.IS_NAME) ? [] : services.filter((s) => s.name.toLowerCase() === l.name.toLowerCase()).flatMap((s) => s.pids);
  own.forEach((pid) => fits.set(pid, FIT.IS_NAME));
  const found = [...fits].map(([pid, fit]) => ({ pid, fit }))
    .filter((x) => x.fit > 0).sort((a, b) => a.fit - b.fit || a.pid - b.pid);
  const best = way.list ? matching(found) : found.filter((x) => x.fit === found[0].fit);
  return { ...l, service: own.length > 0, pids: best.map((x) => x.pid), whole: l.whole && best.every((x) => x.fit === FIT.IS_NAME) };
}

// calledBy mirrors target.Called; null when nothing goes by that name.
function calledBy(name, candidates, skip, services, way) {
  const running = services((n) => n.toLowerCase() === name.toLowerCase());
  if (running.length === 0 && !candidates.some((c) => !skip.has(c.pid) && fitIn(name, c, way) === FIT.IS_NAME)) return null;
  return answer({ name, whole: true }, candidates, skip, running, way);
}

function plainNames(full) {
  const name = ownName(full);
  const forms = [...new Set(nameForms(name.toLowerCase()))];
  const versioned = forms.length > 1 && withoutVersion(forms.at(-2)) === forms.at(-1);
  return forms.slice(versioned ? -2 : -1).reverse().map((n) => {
    const i = name.toLowerCase().indexOf(n);
    return name.slice(i, i + n.length);
  });
}

function wordsOf(name) {
  const words = [];
  let start = -1;
  let i = 0;
  for (const c of name) {
    if (start >= 0 && (!wordRune(c) || wordEdge(name, i))) { words.push(name.slice(start, i)); start = -1; }
    if (start < 0 && wordRune(c)) start = i;
    i += c.length;
  }
  if (start > 0) words.push(name.slice(start));
  return words;
}

// misspelt and near mirror target.Misspelt and target.Near: how many letters
// differ, 0 for words that aren't alike. Names such as com.example.db are
// compared part by part.
export function misspelt(typed, word) {
  const [a, b] = [typed.split('.'), word.split('.')];
  if (a.length < 3 || a.length !== b.length) return misspeltPart(typed, word);
  let sum = 0;
  for (let i = 0; i < a.length; i++) {
    if (a[i] === b[i]) continue;
    const d = misspeltPart(a[i], b[i]);
    if (d === 0) return 0;
    sum += d;
  }
  return sum <= 2 ? sum : 0;
}

function misspeltPart(typed, word) {
  const [a, b] = [[...typed], [...word]];
  const n = Math.min(a.length, b.length);
  if (typed === word || n < 3 || !/\p{L}/u.test(typed)) return 0;
  if (a[0] !== b[0] && (a[0] !== b[1] || a[1] !== b[0])) return 0;
  if ((a.length === b.length && n <= 5) || n === 3) return a.length === b.length && swapped(a, b) ? 1 : 0;
  return within(a, b);
}

export function near(typed, word) {
  const [a, b] = [[...typed], [...word]];
  return typed === word || Math.min(a.length, b.length) < 3 ? 0 : within(a, b);
}

function within(a, b) {
  const limit = Math.min(a.length, b.length) >= 6 && Math.max(a.length, b.length) >= 7 ? 2 : 1;
  const d = editDistance(a, b);
  return d <= limit ? d : 0;
}

function swapped(a, b) {
  let i = 0;
  while (i < a.length && a[i] === b[i]) i++;
  return i + 1 < a.length && a[i] === b[i + 1] && a[i + 1] === b[i] && a.slice(i + 2).join('') === b.slice(i + 2).join('');
}

function editDistance(a, b) {
  let before = [];
  let row = Array.from({ length: b.length + 1 }, (_, j) => j);
  for (let i = 1; i <= a.length; i++) {
    const next = [i];
    for (let j = 1; j <= b.length; j++) {
      next[j] = Math.min(row[j] + 1, next[j - 1] + 1, row[j - 1] + (a[i - 1] === b[j - 1] ? 0 : 1));
      if (i > 1 && j > 1 && a[i - 1] === b[j - 2] && a[i - 2] === b[j - 1]) next[j] = Math.min(next[j], before[j - 2] + 1);
    }
    [before, row] = [row, next];
  }
  return row[b.length];
}

// ---- the command line (hint.Line) ---------------------------------------

const flagOf = (cmd, name) => (cmd ? cmd.flags.find((f) => f.name === name || (name.length === 1 && f.shorthand === name)) : undefined);
const commandOf = (l, name) => l.commands.find((c) => c.name === name);
const optionsEnd = (l) => { const i = l.args.indexOf('--'); return i >= 0 ? i : l.args.length; };
const replaced = (l, i, n, ...words) => [...l.args.slice(0, i), ...words, ...l.args.slice(i + n)];
const isOption = (arg) => arg.startsWith('-') && arg !== '-';
const isTarget = (f) => ['pid', 'port', 'file', 'container'].includes(f.name);

// cutFlag splits an option into its name and "=value" (attached).
function cutFlag(arg) {
  const bare = arg.replace(/^-+/, '');
  const eq = bare.indexOf('=');
  return eq < 0 ? { name: bare, value: '', attached: false } : { name: bare.slice(0, eq), value: bare.slice(eq + 1), attached: true };
}

// readOption mirrors hint.Command.option: a long flag, or one or more letters;
// null when cmd has no such option.
function readOption(cmd, arg) {
  const option = (flags, before, value, attached) => ({ flags, before, value, attached, last: flags.at(-1), takesNext: !flags.at(-1).bool && !attached });
  if (arg.startsWith('--')) {
    const eq = arg.indexOf('=');
    const name = arg.slice(2, eq < 0 ? undefined : eq);
    const f = cmd ? cmd.flags.find((x) => x.name === name) : undefined;
    return f ? option([f], '', eq < 0 ? '' : arg.slice(eq + 1), eq >= 0) : null;
  }
  const flags = [];
  let before = '';
  for (let i = 1; i < arg.length; i++) {
    const f = cmd ? cmd.flags.find((x) => x.shorthand === arg[i]) : undefined;
    if (!f) return null;
    flags.push(f);
    if (i > 1) before = arg.slice(0, i);
    const rest = arg.slice(i + 1);
    if (rest !== '' && (!f.bool || rest[0] === '=')) return option(flags, before, rest.replace(/^=/, ''), true);
  }
  return flags.length > 0 ? option(flags, before, '', false) : null;
}

// commandAt mirrors hint.Line.commandAt: the place of the word that cobra
// takes for a command, or -1.
function commandAt(l) {
  const root = commandOf(l, '');
  for (let i = 0; i < l.args.length; i++) {
    const arg = l.args[i];
    if (arg === '--') break;
    if (arg === '' || arg === '-' || (arg.startsWith('-') && arg.includes('='))) continue;
    if (arg[0] !== '-') return i;
    const long = arg.startsWith('--');
    if (!long && arg.length !== 2) continue;
    // cobra adds --help and --version later.
    if (!root.flags.some((f) => f.bool && !['help', 'version'].includes(f.name) && (long ? f.name === arg.slice(2) : f.shorthand === arg.slice(1)))) i++;
  }
  return -1;
}

// commandFirst mirrors hint.Line.commandFirst.
function commandFirst(l) {
  const i = l.command !== '' ? commandAt(l) : -1;
  return i > 0 && l.args[i] === l.command ? { ...l, args: [l.command, ...replaced(l, i, 1)] } : l;
}

// own mirrors hint.Line.own: args, a line for witr itself, with the names
// after -- when cobra would take one of them for a command.
function own(l, args) {
  const line = { args, command: '', commands: l.commands };
  const at = l.command === '' ? commandAt(line) : -1;
  if (at < 0 || !isCommand(line, args[at])) return args;
  const cmd = commandOf(line, '');
  const end = optionsEnd(line);
  const options = [];
  const names = [];
  for (let i = 0; i < end; i++) {
    if (!isOption(args[i])) { names.push(args[i]); continue; }
    const o = readOption(cmd, args[i]);
    if (!o || !o.takesNext || i + 1 === end) { options.push(args[i]); continue; }
    if (o.before && isCommand(line, args[i + 1])) options.push(o.before, `-${o.last.shorthand}`, args[i + 1]);
    else options.push(args[i], args[i + 1]);
    i++;
  }
  names.push(...args.slice(end + 1));
  return names.length === 0 ? options : [...options, '--', ...names];
}

// isExact mirrors hint.Line.exact.
const isExact = (l) => isOn(l, 'exact');

// explainsEnded mirrors hint.Line.explainsEnded: whether what l runs says why
// something isn't running.
const explainsEnded = (l) => l.command === 'down' || l.command === '' && !['tree', 'env', 'warnings', 'interactive'].some((name) => isOn(l, name));

// containersOf mirrors hint.Line.containers, and idleOf hint.Line.idle.
const containersOf = (l, sys) => sys.containers().filter((c) => (c.down ? explainsEnded(l) : l.command !== 'down'));
const idleOf = (l, sys, alike) => (explainsEnded(l) ? sys.idle(alike) : []);

// isOn mirrors hint.Line.on: whether l has a flag that takes no value.
function isOn(l, name) {
  const cmd = commandOf(l, l.command);
  let on = false;
  for (let i = 0; i < optionsEnd(l); i++) {
    const o = isOption(l.args[i]) ? readOption(cmd, l.args[i]) : null;
    if (!o) continue;
    if (o.last.name === name && o.attached) on = parseBool(o.value) === true;
    else if (o.flags.some((f) => f.name === name)) on = true;
    if (o.takesNext) i++;
  }
  return on;
}

const wayOf = (l) => ({ exact: isExact(l), list: l.command === 'all' });

// spread mirrors hint.Line.spread: l with value, given to the flag typ, in
// words of its own.
function spread(l, typ, value) {
  const cmd = commandOf(l, l.command);
  for (let i = 0; i < optionsEnd(l); i++) {
    const o = isOption(l.args[i]) ? readOption(cmd, l.args[i]) : null;
    if (!o || o.last.bool) continue;
    const n = o.takesNext ? 2 : 1;
    if (i + n > l.args.length) break;
    const given = o.takesNext ? l.args[i + 1] : o.value;
    const values = (o.last.list ? given.split(',') : [given]).map((v) => v.trim()); // "1, x"
    const at = values.indexOf(value.trim());
    if (o.last.name !== typ || at < 0) {
      i += n - 1;
      continue;
    }
    const flag = l.args[i].startsWith('--') ? `--${o.last.name}` : `-${o.last.shorthand}`;
    values.splice(at, 1);
    const words = [...(o.before ? [o.before] : []), ...(values.length > 0 ? [flag, values.join(',')] : []), flag, value];
    return { ...l, args: replaced(l, i, n, ...words) };
  }
  return l;
}

// valueAt mirrors hint.Line.value: the words that give value as typ, or null.
function valueAt(l, typ, value) {
  const cmd = commandOf(l, l.command);
  const given = (arg) => arg.trim() === value.trim();
  const end = optionsEnd(l);
  const command = l.command !== '' ? l.args.indexOf(l.command) : -1;
  for (let i = 0; i < l.args.length; i++) {
    const arg = l.args[i];
    if (i >= end || !isOption(arg)) {
      if (typ === 'name' && given(arg) && i !== end && i !== command) return { i, n: 1 };
      continue;
    }
    const o = readOption(cmd, arg);
    if (!o || o.last.bool) continue;
    const mine = o.last.name === typ;
    if (o.attached) {
      if (mine && given(o.value)) return { i, n: 1 };
      continue;
    }
    if (i + 1 < l.args.length && mine && given(l.args[i + 1])) return { i, n: 2 };
    i++;
  }
  return null;
}

// only mirrors hint.Line.only: the line about nothing but one of its targets.
function only(l, typ, value) {
  if (!l.several) return l;
  const cmd = commandOf(l, l.command);
  const args = l.command !== '' ? [l.command] : [];
  for (let i = 0; i < optionsEnd(l); i++) {
    const o = isOption(l.args[i]) ? readOption(cmd, l.args[i]) : null;
    if (!o) continue;
    const words = [l.args[i]];
    if (o.takesNext) {
      if (++i === l.args.length) break; // it has no value
      words.push(l.args[i]);
    }
    if (!isTarget(o.last)) args.push(...words);
    else if (o.before) args.push(o.before);
  }
  args.push(...(typ === 'name' ? asName(l, value) : [`--${typ}`, value]));
  return { args, command: l.command, commands: l.commands, several: false };
}

// say mirrors hint.Line.say: l with words in place of value given as typ.
function say(l, typ, value, ...words) {
  let at = valueAt(l, typ, value);
  if (!at) {
    l = only({ ...l, several: true }, typ, value);
    at = valueAt(l, typ, value);
    if (!at) return words;
  }
  const end = optionsEnd(l);
  const options = l.args.slice(0, end);
  const names = l.args.slice(end + 1);
  if (at.i > end && words[0] !== '--' && words[0].startsWith('--')) {
    names.splice(at.i - end - 1, 1);
    options.push(...words);
  } else if (at.i > end) {
    names[at.i - end - 1] = words.at(-1);
  } else if (words[0] === '--') {
    options.splice(at.i, at.n);
    names.push(words.at(-1));
  } else {
    options.splice(at.i, at.n, ...words);
  }
  return own(l, names.length === 0 ? options : [...options, '--', ...names]);
}

const isCommand = (l, name) => ['help', 'completion'].includes(name) || (name !== '' && commandOf(l, name) !== undefined);
const asName = (l, name) => (name.startsWith('-') || (l.command === '' && isCommand(l, name)) ? ['--', name] : [name]);

// valid mirrors hint.Line.valid: whether command c has every option of l, and
// takes names if l has any.
function valid(l, c, skip) {
  if (c.noNames) {
    const bare = { ...l, args: skip >= 0 ? replaced(l, skip, 1) : l.args };
    if (firstName(bare, c) >= 0 || optionsEnd(bare) + 1 < bare.args.length) return false;
  }
  return l.args.slice(0, optionsEnd(l)).every((arg, i) => i === skip || !isOption(arg) || readOption(c, arg) !== null);
}

// itself mirrors hint.Line.itself: l asked of witr rather than of the command it
// starts with, or null when witr doesn't take all of it.
function itself(l, skip) {
  const line = { ...l, args: replaced(l, 0, 1), command: '' };
  return valid(line, commandOf(l, ''), skip) ? line : null;
}

// apart mirrors hint.Command.apart: the commands that aren't about what runs.
const apart = (c) => !['', 'all'].includes(c.name);

// ---- what a target may have meant (hint.go) -------------------------------

const TYPE_WORDS = { pid: 'pid', port: 'port', file: 'file', container: 'container', process: '', name: '', service: '' };
const typeOf = (word) => (Object.hasOwn(TYPE_WORDS, word.toLowerCase()) ? TYPE_WORDS[word.toLowerCase()] : null);
const isPort = (n) => n >= 1 && n <= 65535;

// atoi mirrors strconv.Atoi; null for what isn't a number.
const atoi = (s) => (/^[+-]?[0-9]+$/.test(s) && Number.isSafeInteger(Number(s)) ? Number(s) : null);

const hint = (args, reason = '') => ({ args, reason });

// failed mirrors hint.Failed.
export function failed(l, t, sys) {
  const given = String(t.value);
  const value = given.trim();
  if (value === '') return [];
  l = commandFirst(l);
  if (t.type !== 'name') {
    const dashed = oneDash(l, value);
    if (dashed) return dashed;
    l = only(spread(l, t.type, given), t.type, given);
  }
  const out = {
    name: failedName, port: failedPort, pid: failedPID, container: failedContainer, file: () => [],
  }[t.type](l, given, value, sys);
  return out.slice(0, MAX_HINTS);
}

// unclear mirrors hint.Unclear, and with asFlag hint.NotAName: for a name that
// something only has as an argument.
export function unclear(l, t, sys, asFlag = false) {
  if (t.type !== 'name') return [];
  l = commandFirst(l);
  const at = valueAt(l, 'name', t.value);
  if (at && at.i < optionsEnd(l)) {
    if (asFlag && isTypeWord(l, at.i) && typeOf(l.args[at.i]) === '') return [];
    const out = typeWord(l, at.i, sys);
    if (out) return out;
    const after = afterTypeWord(l, at.i, sys);
    if (after) return after;
  }
  const n = atoi(t.value.trim());
  return n === null ? [] : number(only(l, 'name', t.value), t.value, n, sys);
}

// saysType mirrors hint.SaysType: whether the name t only says what the next
// word is, as port does in "port 22".
export function saysType(l, t, sys) {
  if (t.type !== 'name') return false;
  l = commandFirst(l);
  const at = valueAt(l, 'name', t.value);
  return !!at && at.i < optionsEnd(l) && (typeWord(l, at.i, sys) || []).length > 0;
}

function failedName(l, given, value, sys) {
  let out = [];
  const at = valueAt(l, 'name', given);
  if (at && at.i < optionsEnd(l)) {
    const typed = typeWord(l, at.i, sys) || afterTypeWord(l, at.i, sys);
    if (typed) return typed;
    if (l.command === '' && at.i === firstName(l)) out = commandHint(l, at.i);
  }
  l = only(l, 'name', given);
  const n = atoi(value);
  const port = address(value, sys);
  if (l.command === 'down') { // which takes nothing but names
    const line = itself(l, -1);
    if (n !== null || port !== null) return line ? failedName(line, given, value, sys) : [];
    const up = sys.containers().find((c) => !c.down && c.name.toLowerCase() === value.toLowerCase());
    if (line && up) return [hint(say(line, 'name', given, '--container', up.name), containerText(up))]; // it isn't down
    return similarNames(l, 'name', given, value, sys, containersOf(l, sys));
  }
  if (n !== null) return number(l, given, n, sys);
  if (port !== null) return portHint(l, 'name', given, port, sys);
  const kind = sys.pathKind(value);
  if (kind === 'file' || (kind !== '' && /[/\\]/.test(value))) return [hint(say(l, 'name', given, '--file', value), `that ${kind} exists`)];
  let containers = containersOf(l, sys);
  const c = containers.find((x) => x.name.toLowerCase() === value.toLowerCase());
  if (c) {
    out.push(hint(say(l, 'name', given, '--container', c.name), containerText(c)));
    containers = []; // so it's no misspelling of another's
  }
  return [...out, ...similarNames(l, 'name', given, value, sys, containers)];
}

const containerText = (c) => `container ${c.name} (${c.runtime}${c.state ? `, ${c.state.toLowerCase()}` : ''})`;

function firstName(l, cmd = commandOf(l, l.command)) {
  for (let i = 0; i < optionsEnd(l); i++) {
    if (!isOption(l.args[i])) return i;
    const o = readOption(cmd, l.args[i]);
    if (o && o.takesNext) i++;
  }
  return -1;
}

function isTypeWord(l, i) {
  return typeOf(l.args[i]) !== null && i + 1 < optionsEnd(l) && !l.args[i + 1].startsWith('-');
}

// typeWord reads "port 22" as --port 22; null when the word at i isn't one
// that says what the next is.
function typeWord(l, i, sys) {
  if (!isTypeWord(l, i)) return null;
  const flag = typeOf(l.args[i]);
  const next = l.args[i + 1];
  if (l.command === 'down' && flag !== '') { // which has no such option
    const line = itself(l, i - 1);
    return line ? typeWord(line, i - 1, sys) : [];
  }
  if (flag === '') {
    l = { ...l, args: replaced(l, i, 1) };
    return [hint(say(l, 'name', next, ...asName(l, next)))];
  }
  const n = atoi(next);
  if (flag === 'port') return n !== null && isPort(n) ? [hint(own(l, replaced(l, i, 1, '--port')), sys.portUse(n))] : [];
  if (flag === 'pid') return n !== null && n > 0 ? [hint(own(l, replaced(l, i, 1, '--pid')), hasPID(n, sys))] : [];
  return [hint(own(l, replaced(l, i, 1, `--${flag}`)))];
}

// afterTypeWord is typeWord for the word after it: 22 in "port 22".
function afterTypeWord(l, i, sys) {
  return i > 0 && isTypeWord(l, i - 1) && typeOf(l.args[i - 1]) !== '' ? typeWord(l, i - 1, sys) : null;
}

function hasPID(n, sys) {
  const c = sys.processes().candidates.find((x) => x.pid === n);
  return c ? `process ${n} is ${c.names[0]}` : '';
}

function number(l, given, n, sys) {
  const out = isPort(n) ? portHint(l, 'name', given, n, sys) : [];
  const why = hasPID(n, sys);
  if (why) out.push(hint(say(l, 'name', given, '--pid', String(n)), why));
  return out;
}

function portHint(l, typ, given, port, sys) {
  const why = sys.portUse(port);
  return why ? [hint(say(l, typ, given, '--port', String(port)), why)] : [];
}

// address mirrors hint.address: the port of an address of this machine, or
// null.
function address(s, sys) {
  if (s.includes('://')) {
    const m = /^([a-z][a-z0-9+.-]*):\/\/(?:[^/?#@]*@)?(\[[^\]]*\]|[^/?#:]*)(?::([0-9]*))?(?:[/?#].*)?$/i.exec(s);
    if (!m || !sys.isHere(m[2].replace(/^\[|\]$/g, ''))) return null;
    if (!m[3]) return sys.portOf(m[1].toLowerCase()) || null;
    s = `:${m[3]}`;
  }
  const i = s.lastIndexOf(':');
  if (i < 0) return null;
  const host = s.slice(0, i).replace(/^\[/, '').replace(/\]$/, '');
  const port = atoi(s.slice(i + 1));
  if (port === null || !isPort(port) || s[i + 1] === '+') return null;
  return ['', '*', '0.0.0.0', '::'].includes(host) || sys.isHere(host) ? port : null;
}

function commandHint(l, at) {
  const word = l.args[at].toLowerCase();
  const c = l.commands.find((x) => x.name !== '' && nearCommand(word, x) && valid(l, x, at));
  return c ? [hint([c.name, ...replaced(l, at, 1)], c.short)] : [];
}

// nearCommand mirrors hint.nearCommand: a command that isn't about what runs has
// to be as near as a name does.
function nearCommand(word, c) {
  if (word.length >= 3 && c.name.startsWith(word)) return true;
  return (apart(c) ? misspelt : near)(word, c.name) > 0 || (c.name === 'all' && ['al', 'ls', 'ps', 'list'].includes(word));
}

const NOT_RUNNING = "that service isn't running";

// similarNames mirrors hint.similarNames: the closest names among those of what
// runs, the services that don't, and the containers, or for witr down what runs
// last.
function similarNames(l, typ, given, value, sys, containers) {
  const found = new Map();
  const add = (name, distance, args, why) => {
    const key = name.toLowerCase();
    if (!found.has(key)) found.set(key, { distance, hint: hint(say(l, typ, given, ...args), why) });
  };
  const query = value.toLowerCase();
  const running = () => {
    const { candidates, skip } = sys.processes();
    for (const like of similar(value, candidates, skip, sys.services, wayOf(l))) {
      let why = howMany(like);
      if (like.pids.length === 1) why = `${processName(candidates, like.pids[0])} ${like.service ? 'runs as that service' : 'is running'}`;
      add(like.name, like.distance, asName(l, like.name), why);
    }
  };
  const down = l.command === 'down';
  if (!down) running();
  for (const name of idleOf(l, sys, (n) => misspeltService(query, n.toLowerCase()) > 0)) add(name, misspeltService(query, name.toLowerCase()), asName(l, name), NOT_RUNNING);
  for (const c of containers) {
    const d = misspelt(query, c.name.toLowerCase());
    if (d > 0) add(c.name, d, down ? asName(l, c.name) : ['--container', c.name], containerText(c));
  }
  if (down) running();
  const closest = Math.min(...[...found.values()].map((f) => f.distance));
  return [...found.values()].filter((f) => f.distance === closest).map((f) => f.hint);
}

const processName = (candidates, pid) => `${candidates.find((c) => c.pid === pid).names[0]} (pid ${pid})`;

function howMany(like) {
  const n = like.pids.length;
  if (like.service) return `${n} processes run as that service`;
  if (like.whole) return `${n} processes have that name`;
  return like.word ? `${n} processes have that word in their name` : `${n} processes match that name`;
}

function called(l, typ, given, value, sys) {
  const { candidates, skip } = sys.processes();
  const like = calledBy(value, candidates, skip, sys.services, wayOf(l));
  if (!like) {
    const idle = idleOf(l, sys, (n) => n.toLowerCase() === value.toLowerCase());
    return idle.length > 0 ? [hint(say(l, typ, given, ...asName(l, value)), NOT_RUNNING)] : [];
  }
  let why = howMany(like);
  if (like.pids.length === 1) why = like.service ? `${processName(candidates, like.pids[0])} runs as that service` : `process ${like.pids[0]} has that name`;
  return [hint(say(l, typ, given, ...asName(l, value)), why)];
}

function failedPort(l, given, value, sys) {
  if (atoi(value) !== null) return [];
  const port = address(value, sys);
  if (port !== null) return [hint(say(l, 'port', given, '--port', String(port)), sys.portUse(port))];
  const known = sys.portOf(value.toLowerCase());
  const out = known > 0 ? [hint(say(l, 'port', given, '--port', String(known)), `${value} is port ${known}`)] : [];
  return [...out, ...called(l, 'port', given, value, sys)];
}

function failedPID(l, given, value, sys) {
  const n = atoi(value);
  if (n !== null) return isPort(n) ? portHint(l, 'pid', given, n, sys) : [];
  return called(l, 'pid', given, value, sys);
}

function failedContainer(l, given, value, sys) {
  const near = containersOf(l, sys).map((c) => ({ c, distance: misspelt(value.toLowerCase(), c.name.toLowerCase()) })).filter((x) => x.distance > 0);
  const closest = Math.min(...near.map((x) => x.distance));
  const out = near.filter((x) => x.distance === closest).map(({ c }) => hint(say(l, 'container', given, '--container', c.name), containerText(c)));
  return [...out, ...called(l, 'container', given, value, sys)];
}

// oneDash mirrors hint.oneDash: a flag written with one dash; null for none.
function oneDash(l, value) {
  const cmd = commandOf(l, l.command);
  for (const [i, arg] of l.args.slice(0, optionsEnd(l)).entries()) {
    if (arg.length < 3 || arg[0] !== '-' || arg[1] === '-' || (value !== '' && arg.slice(2) !== value)) continue;
    const name = arg.slice(1).split('=')[0];
    if (name.length > 1 && flagOf(cmd, name)) return [hint(replaced(l, i, 1, `-${arg}`))];
  }
  return null;
}

// ---- what an unknown option may have meant ----------------------------------

// badFlag mirrors hint.BadFlag for pflag's message about an unknown option.
export function badFlag(l, message) {
  const m = /^unknown flag: --([^]*)$/.exec(message) || /^unknown shorthand flag: '([^]*?)' in -/.exec(message);
  const cmd = commandOf(l, l.command);
  if (!m || !cmd) return [];
  l = commandFirst(l);
  const name = m[1];
  const dashed = oneDash(l, '');
  if (dashed) return dashed;
  const end = optionsEnd(l);
  const at = l.args.slice(0, end).findIndex((arg) => arg.startsWith('-') && cutFlag(arg).name === name);
  if (at < 0) return [];
  const exact = flagOf(commandOf(l, ''), name);
  if (exact && cmd.noNames && exact.name === 'exact') return [hint(own({ ...l, command: '' }, l.args), `a process called ${l.command}`)];
  const { value: given, attached } = cutFlag(l.args[at]);
  const value = attached ? `=${given}` : '';
  const low = name.toLowerCase();

  const other = otherCommand(l, at, name, name, value);
  if (other) return other;
  const c = low !== '' && l.command === '' ? commandOf(l, low) : null;
  if (c) {
    const moved = { ...l, args: replaced(l, at, 1) };
    if (valid(moved, c, -1)) return [hint([low, ...moved.args], c.short)];
  }
  if (!cmd.noNames && (typeOf(low) === '' || low === 'n') && !attached && at + 1 < end && !l.args[at + 1].startsWith('-')) return [hint(own(l, replaced(l, at, 1)))];
  const next = at + 1 < end && !isOption(l.args[at + 1]) ? l.args[at + 1] : null;
  const has = attached ? given : next;
  let out = nearFlags(cmd, low, has).map((f) => hint(replaced(l, at, 1, `--${f}${value}`)));
  if (out.length === 0) {
    for (const x of l.commands) {
      if (x.name === l.command) continue;
      out = nearFlags(x, low, has).flatMap((f) => otherCommand(l, at, name, f, value) || []);
      if (out.length > 0) break;
    }
  }
  return out.slice(0, MAX_HINTS);
}

// takes mirrors hint.Flag.takes: whether value, null for none, can be flag f's:
// a port and a PID are numbers.
function takes(f, value) {
  if (value === null || !['port', 'pid'].includes(f.name)) return true;
  return value.split(',').map((v) => atoi(v.trim())).every((n) => n !== null && (f.name === 'port' ? isPort(n) : n > 0));
}

function nearFlags(cmd, name, value) {
  const flags = cmd.flags.filter((f) => takes(f, value));
  const starts = name.length >= 3 ? flags.filter((f) => f.name.startsWith(name)) : [];
  if (starts.length > 0) return starts.map((f) => f.name);
  const alike = flags.map((f) => ({ name: f.name, d: near(name, f.name) })).filter((f) => f.d > 0);
  const best = Math.min(...alike.map((f) => f.d));
  return alike.filter((f) => f.d === best).map((f) => f.name);
}

// otherCommand mirrors hint.otherCommand: l for the command that has the flag;
// null when none does.
function otherCommand(l, at, given, flag, value) {
  const cmd = commandOf(l, l.command);
  if (flagOf(cmd, flag)) return null;
  let found = null;
  for (const c of l.commands) {
    const f = c.name !== l.command && flagOf(c, flag);
    if (!f || (apart(cmd) && (c.name !== '' || !isTarget(f)))) continue;
    const moved = { ...l, args: [...l.args] };
    if (flag !== given) moved.args[at] = `--${flag}${value}`;
    if (l.command !== '') {
      const i = moved.args.indexOf(l.command);
      if (i < 0) return null;
      moved.args.splice(i, 1);
    }
    const i = c.name === '' ? -1 : firstName(moved, c);
    const named = i >= 0 && nearCommand(moved.args[i].toLowerCase(), c);
    if (named) moved.args = replaced(moved, i, 1);
    if (!valid(moved, c, -1)) continue;
    if (c.name === '') return [hint(own({ ...moved, command: '' }, moved.args))];
    if (named) return [hint([c.name, ...moved.args])];
    found = found || [hint([c.name, ...moved.args])];
  }
  return found;
}

// closestValue mirrors hint.Value: the one among known that given may be a
// misspelling of, or ''.
export function closestValue(given, known, alike) {
  const found = [...new Set(known)].map((k) => ({ k, d: alike(given.toLowerCase(), k.toLowerCase()) })).filter((x) => x.d > 0);
  const best = Math.min(...found.map((x) => x.d));
  const closest = found.filter((x) => x.d === best);
  return closest.length === 1 ? closest[0].k : '';
}

// ---- output.DidYouMean ------------------------------------------------------

// shellQuote mirrors output.ShellQuote.
export function shellQuote(s) {
  if (/^[A-Za-z0-9._/:@%+=,-]+$/.test(s) && !s.startsWith('=')) return s;
  return `'${s.replaceAll("'", "'\\''")}'`;
}

// didYouMean mirrors output.DidYouMean; the playground's names are all one
// column a letter.
export function didYouMean(hints, indent = '') {
  const commands = hints.map((h) => ['witr', ...h.args.map(shellQuote)].join(' '));
  const width = Math.max(...commands.map((c) => c.length));
  return `${indent}Did you mean:${hints.map((h, i) => `\n${indent}  ${h.reason ? `${commands[i].padEnd(width)}    ${h.reason}` : commands[i]}`).join('')}`;
}

// suggestionsJSON is the hints as JSON's Suggestions has them.
export const suggestionsJSON = (hints) => hints.map((h) => (h.reason ? { Args: h.args, Reason: h.reason } : { Args: h.args }));
