// parser.js — parse a `witr ...` command line into { command, targets, flags }.
//
// Mirrors witr's CLI surface (internal/app/app.go and all.go flag sets).
// Targets preserve the order they were typed, matching witr's "results appear
// in the order you typed them" behaviour. Value flags accept comma-separated
// lists (pflag StringSlice) and are repeatable.
//
// Like cobra, the first word that isn't a flag (or a flag's value) picks a
// subcommand: `all`, `down`, `skill`, `mcp`, `help` or `completion`; anything
// else is a process name.

const BOOL_FLAGS = {
  '--short': 'short', '-s': 'short',
  '--tree': 'tree', '-t': 'tree',
  '--json': 'json',
  '--env': 'env',
  '--warnings': 'warnings',
  '--verbose': 'verbose',
  '--exact': 'exact', '-x': 'exact',
  '--no-color': 'noColor',
  '--force-color': 'forceColor',
  '--interactive': 'interactive', '-i': 'interactive',
  '--help': 'help', '-h': 'help',
  '--version': 'version', '-v': 'version',
};

const VALUE_FLAGS = {
  '--pid': 'pid', '-p': 'pid',
  '--port': 'port', '-o': 'port',
  '--file': 'file', '-f': 'file',
  '--container': 'container', '-c': 'container',
};

// witr all: the main command's flags except -i and -v, plus its filters.
const ALL_BOOL_FLAGS = {
  '--short': 'short', '-s': 'short',
  '--tree': 'tree', '-t': 'tree',
  '--json': 'json',
  '--env': 'env',
  '--warnings': 'warnings',
  '--verbose': 'verbose',
  '--exact': 'exact', '-x': 'exact',
  '--no-color': 'noColor',
  '--force-color': 'forceColor',
  '--help': 'help', '-h': 'help',
  '--summary': 'summary',
  '--listening': 'listening',
};

const ALL_VALUE_FLAGS = {
  ...VALUE_FLAGS,
  '--user': 'user', '-u': 'user',
  '--source': 'source',
  '--since': 'since',
  '--parent': 'parent',
};

// witr down: names only.
const DOWN_BOOL_FLAGS = {
  '--exact': 'exact', '-x': 'exact',
  '--short': 'short', '-s': 'short',
  '--json': 'json',
  '--verbose': 'verbose',
  '--no-color': 'noColor',
  '--force-color': 'forceColor',
  '--help': 'help', '-h': 'help',
};

const DOWN_VALUE_FLAGS = { '--since': 'since' };

// help and completion (cobra's own commands), skill and mcp.
const HELP_BOOL_FLAGS = { '--help': 'help', '-h': 'help' };

// COMMAND_FLAGS are the flags of witr itself (named "") and its commands, in
// cobra's order; noNames are those that take nothing but options.
export const COMMAND_FLAGS = [
  { name: '', bools: BOOL_FLAGS, values: VALUE_FLAGS },
  { name: 'all', bools: ALL_BOOL_FLAGS, values: ALL_VALUE_FLAGS },
  { name: 'down', bools: DOWN_BOOL_FLAGS, values: DOWN_VALUE_FLAGS },
  { name: 'mcp', bools: HELP_BOOL_FLAGS, values: {}, noNames: true },
  { name: 'skill', bools: HELP_BOOL_FLAGS, values: {}, noNames: true },
];

// Targets of the main command; the other value flags of witr all are filters.
const TARGET_TYPES = new Set(['pid', 'port', 'file', 'container']);

// Value flags that take one string rather than a comma-separated list.
const STRING_FLAGS = new Set(['since']);

// Shorthands, for pflag's "-s, --short" in flag errors.
const SHORTHAND = { short: 's', tree: 't', exact: 'x', interactive: 'i', help: 'h', version: 'v', pid: 'p', port: 'o', file: 'f', container: 'c', user: 'u' };

// flagName is how pflag names a flag in its errors: "-s, --short" or "--json".
function flagName(long) {
  const key = long.slice(2);
  const short = Object.entries(SHORTHAND).find(([k]) => k === longKey(key));
  return short ? `-${short[1]}, ${long}` : long;
}
function longKey(name) { return { 'no-color': 'noColor', 'force-color': 'forceColor' }[name] || name; }

// parseBool mirrors strconv.ParseBool, which pflag uses for --flag=value.
export function parseBool(v) {
  if (['1', 't', 'T', 'TRUE', 'true', 'True'].includes(v)) return true;
  if (['0', 'f', 'F', 'FALSE', 'false', 'False'].includes(v)) return false;
  return null;
}

// goQuote mirrors Go's %q (strconv.Quote).
export function goQuote(s) {
  let o = '"';
  for (const ch of String(s)) {
    const c = ch.codePointAt(0);
    if (ch === '"' || ch === '\\') o += '\\' + ch;
    else if (ch === '\n') o += '\\n';
    else if (ch === '\t') o += '\\t';
    else if (ch === '\r') o += '\\r';
    else if (c === 7) o += '\\a';
    else if (c === 8) o += '\\b';
    else if (c === 12) o += '\\f';
    else if (c === 11) o += '\\v';
    else if (c < 0x20 || c === 0x7f) o += '\\x' + c.toString(16).padStart(2, '0');
    else if (c < 0x80 || /[\p{L}\p{M}\p{N}\p{P}\p{S}]/u.test(ch)) o += ch;
    else if (c <= 0xffff) o += '\\u' + c.toString(16).padStart(4, '0');
    else o += '\\U' + c.toString(16).padStart(8, '0');
  }
  return o + '"';
}

// readCSV mirrors pflag's readAsCSV, which reads a list flag's value with
// encoding/csv: one record, quotes allowed around a field. Returns the fields,
// or throws csv's ParseError text.
function readCSV(val) {
  const fields = [];
  let i = 0;
  const err = (col, what) => { throw new Error(`parse error on line 1, column ${col}: ${what}`); };
  const bytes = (str) => new TextEncoder().encode(str).length;
  for (;;) {
    if (val[i] === '"') {
      let f = '';
      let j = i + 1;
      for (;;) {
        if (j >= val.length) err(bytes(val.slice(0, j)) + 1, 'extraneous or missing " in quoted-field');
        if (val[j] === '"') {
          if (val[j + 1] === '"') { f += '"'; j += 2; continue; }
          j++;
          break;
        }
        f += val[j++];
      }
      if (j < val.length && val[j] !== ',') err(bytes(val.slice(0, j)) + 1, 'extraneous or missing " in quoted-field');
      fields.push(f);
      if (j >= val.length) return fields;
      i = j + 1;
      continue;
    }
    const end = val.indexOf(',', i);
    const f = end < 0 ? val.slice(i) : val.slice(i, end);
    const q = f.indexOf('"');
    if (q >= 0) err(bytes(val.slice(0, i + q)) + 1, 'bare " in non-quoted-field');
    fields.push(f);
    if (end < 0) return fields;
    i = end + 1;
  }
}

export const SUBCOMMANDS = new Set(['all', 'down', 'skill', 'mcp', 'help', 'completion']);

// tokenize splits a command line into words as a shell does, with quotes.
// Given home, a word's unquoted leading ~ (alone or before /) becomes home,
// as the shell expands it before witr sees it.
export function tokenize(line, home) {
  const tokens = [];
  let cur = '';
  let quote = null;
  let has = false;
  for (let i = 0; i < line.length; i++) {
    const ch = line[i];
    if (quote) {
      if (ch === quote) quote = null;
      else cur += ch;
    } else if (ch === '"' || ch === "'") {
      quote = ch;
      has = true;
    } else if (ch === ' ' || ch === '\t') {
      if (has) { tokens.push(cur); cur = ''; has = false; }
    } else if (ch === '~' && !has && home && (i + 1 === line.length || ' \t/'.includes(line[i + 1]))) {
      cur = home;
      has = true;
    } else {
      cur += ch;
      has = true;
    }
  }
  if (has) tokens.push(cur);
  return tokens;
}

// LATE_FLAGS are cobra's own -h/--help and -v/--version, which it adds only
// when a command runs, after it has found the subcommand: until then they're
// unknown flags, which take the next word as their value (witr -h all is
// witr's help, witr -v all its version).
const LATE_FLAGS = new Set(['-h', '--help', '-v', '--version']);

// subcommandAt finds the word that names a subcommand, the way cobra does:
// the first token that is neither a flag nor the value of one. A flag that
// isn't a known boolean of the command (bools) is taken to have a value, and
// "--" ends the search. Returns its index if that word is one of names, or -1.
function subcommandAt(tokens, names = SUBCOMMANDS, bools = BOOL_FLAGS) {
  for (let i = 0; i < tokens.length; i++) {
    const tok = tokens[i];
    if (tok === '--') return -1;
    if (tok.startsWith('-') && tok !== '-') {
      const long = tok.startsWith('--') && !tok.includes('=');
      const short = !tok.startsWith('--') && tok.length === 2;
      if ((long || short) && (bools[tok] === undefined || LATE_FLAGS.has(tok))) i++;
      continue;
    }
    return names.has(tok) ? i : -1;
  }
  return -1;
}

// The completion command's shells, each a subcommand of its own whose script
// takes --no-descriptions.
const SHELLS = new Set(['bash', 'zsh', 'fish', 'powershell']);
const SHELL_BOOL_FLAGS = { ...HELP_BOOL_FLAGS, '--no-descriptions': 'noDescriptions' };

// parse reads the words after "witr"; the result has them as words too.
export function parse(tokens) {
  return { ...parseCommand(tokens), words: tokens };
}

function parseCommand(tokens) {
  const at = subcommandAt(tokens);
  const command = at >= 0 ? tokens[at] : 'witr';
  const rest = at >= 0 ? [...tokens.slice(0, at), ...tokens.slice(at + 1)] : tokens;
  if (command === 'all') return parseWith(rest, ALL_BOOL_FLAGS, ALL_VALUE_FLAGS, 'all');
  if (command === 'down') return parseWith(rest, DOWN_BOOL_FLAGS, DOWN_VALUE_FLAGS, 'down');
  // completion finds its shell as cobra finds a subcommand, where it knows no
  // flags yet: witr completion -h bash is completion's help. A shell found so
  // is parsed.shell, and its script takes --no-descriptions.
  if (command === 'completion') {
    const at2 = subcommandAt(rest, SHELLS, {});
    const shell = at2 >= 0 ? rest[at2] : '';
    const words = at2 >= 0 ? [...rest.slice(0, at2), ...rest.slice(at2 + 1)] : rest;
    const parsed = parseWith(words, shell ? SHELL_BOOL_FLAGS : HELP_BOOL_FLAGS, {}, command);
    parsed.shell = shell;
    parsed.args = [...(shell ? [shell] : []), ...parsed.targets.map((t) => t.value)];
    return parsed;
  }
  // witr's flags are its commands' own, none persistent: help, skill and mcp
  // know only --help.
  const own = command !== 'witr';
  const parsed = parseWith(rest, own ? HELP_BOOL_FLAGS : BOOL_FLAGS, own ? {} : VALUE_FLAGS, command);
  if (command !== 'witr') parsed.args = parsed.targets.map((t) => t.value);
  return parsed;
}

function parseWith(tokens, bools, values, command) {
  // Without what every object inherits: a process can be called "constructor".
  const boolFlags = Object.assign(Object.create(null), bools);
  const valueFlags = Object.assign(Object.create(null), values);
  const flags = {
    short: false, tree: false, json: false, env: false, warnings: false,
    verbose: false, exact: false, noColor: false, forceColor: false, interactive: false,
    help: false, version: false, summary: false, listening: false, color: true,
  };
  const targets = [];
  const filters = { user: [], source: [], since: '', parent: [] };
  const errors = [];

  // Empty values are kept, for witr all's allSpec and the main command's
  // targetValueError to reject (app.stringsFlag, app.appendTargetValues). A
  // --file value is one path, as given (app.pathsValue); the other lists
  // split on commas.
  const pushValue = (kind, raw, name) => {
    if (STRING_FLAGS.has(kind)) { filters[kind] = String(raw); filters[`${kind}Given`] = true; return true; }
    let values = kind === 'file' ? [String(raw)] : String(raw).split(',').map((v) => v.trim());
    if (kind !== 'file' && raw !== '') {
      let fields;
      try {
        fields = readCSV(String(raw));
      } catch (e) {
        errors.push(`invalid argument ${goQuote(raw)} for ${goQuote(flagName(name))} flag: ${e.message}`);
        return false;
      }
      fields = fields.map((v) => v.trim());
      if (fields.join('\x00') !== values.join('\x00')) values = fields;
    }
    for (const val of values) {
      if (TARGET_TYPES.has(kind)) targets.push({ type: kind, value: val });
      else filters[kind].push(val);
    }
    return true;
  };
  const longOf = (kind) => Object.keys(valueFlags).find((k) => k.startsWith('--') && valueFlags[k] === kind);
  const setBool = (name, key, raw) => {
    const v = parseBool(raw);
    if (v === null) { errors.push(`invalid argument ${goQuote(raw)} for ${goQuote(flagName(name))} flag: strconv.ParseBool: parsing ${goQuote(raw)}: invalid syntax`); return; }
    flags[key] = v;
  };

  for (let i = 0; i < tokens.length; i++) {
    const tok = tokens[i];

    // "--" ends option parsing: everything after it is a name.
    if (tok === '--') {
      for (const name of tokens.slice(i + 1)) targets.push({ type: 'name', value: name });
      break;
    }

    // --flag=value
    if (tok.startsWith('--') && tok.includes('=')) {
      const eq = tok.indexOf('=');
      const name = tok.slice(0, eq);
      const val = tok.slice(eq + 1);
      if (valueFlags[name]) { pushValue(valueFlags[name], val, name); continue; }
      if (boolFlags[name]) { setBool(name, boolFlags[name], val); continue; }
      errors.push(`unknown flag: ${name}`); continue;
    }

    if (boolFlags[tok] !== undefined) { flags[boolFlags[tok]] = true; continue; }

    if (valueFlags[tok] !== undefined) {
      const next = tokens[i + 1];
      if (next === undefined) {
        // pflag names a shorthand by its letter: "'p' in -p".
        errors.push(tok.startsWith('--') ? `flag needs an argument: ${tok}` : `flag needs an argument: '${tok[1]}' in ${tok}`);
        break;
      }
      pushValue(valueFlags[tok], next, longOf(valueFlags[tok]));
      i++;
      continue;
    }

    // -pVALUE / -p=VALUE (short value flag with attached value)
    if (tok.length > 2 && tok[0] === '-' && tok[1] !== '-' && valueFlags[tok.slice(0, 2)]) {
      let val = tok.slice(2);
      if (val.startsWith('=')) val = val.slice(1);
      pushValue(valueFlags[tok.slice(0, 2)], val, longOf(valueFlags[tok.slice(0, 2)]));
      continue;
    }

    // Grouped short flags, as witr splits them (expandShortFlags) before
    // pflag reads them: booleans, then at most one value flag, which takes
    // the rest of the token (-sp1, -sp=1) or the next one (-sp 1).
    if (tok.length > 2 && tok[0] === '-' && tok[1] !== '-') {
      let stop = false;
      for (let j = 1; j < tok.length && !stop; j++) {
        const c = '-' + tok[j];
        if (boolFlags[c] !== undefined && tok[j + 1] === '=') {
          // -s=false: the rest is the boolean's value.
          setBool(Object.keys(boolFlags).find((k) => k.startsWith('--') && boolFlags[k] === boolFlags[c]), boolFlags[c], tok.slice(j + 2));
          break;
        }
        if (boolFlags[c] !== undefined) { flags[boolFlags[c]] = true; continue; }
        stop = true;
        if (valueFlags[c] === undefined) { errors.push(`unknown shorthand flag: '${tok[j]}' in -${tok.slice(j)}`); break; }
        let val = tok.slice(j + 1);
        if (val.startsWith('=')) val = val.slice(1);
        else if (val === '') {
          if (tokens[i + 1] === undefined) { errors.push(`flag needs an argument: '${tok[j]}' in ${c}`); break; }
          val = tokens[++i];
        }
        pushValue(valueFlags[c], val, longOf(valueFlags[c]));
      }
      continue;
    }

    if (tok.startsWith('--')) { errors.push(`unknown flag: ${tok}`); continue; }
    if (tok.startsWith('-') && tok !== '-') {
      const bad = [...tok.slice(1)].find((c) => !boolFlags['-' + c] && !valueFlags['-' + c]) || tok[1];
      errors.push(`unknown shorthand flag: '${bad}' in ${tok}`);
      continue;
    }

    // Positional → name target.
    targets.push({ type: 'name', value: tok });
  }

  flags.color = !flags.noColor;
  return { command, targets, flags, filters, errors };
}

// colorConflict mirrors setUpColor: the error for --force-color together with
// --no-color, or ''. The playground is a terminal, where --force-color
// changes nothing.
export function colorConflict(flags) {
  return flags.forceColor && flags.noColor ? "--force-color can't be used with --no-color" : '';
}
