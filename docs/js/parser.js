// parser.js — parse a `witr ...` command line into { command, targets, flags }.
//
// Mirrors witr's CLI surface (internal/app/app.go and all.go flag sets).
// Targets preserve the order they were typed, matching witr's "results appear
// in the order you typed them" behaviour. Value flags accept comma-separated
// lists (pflag StringSlice) and are repeatable.
//
// Like cobra, the first word that isn't a flag (or a flag's value) picks a
// subcommand: `all`, `help` or `completion`; anything else is a process name.

const BOOL_FLAGS = {
  '--short': 'short', '-s': 'short',
  '--tree': 'tree', '-t': 'tree',
  '--json': 'json',
  '--env': 'env',
  '--warnings': 'warnings',
  '--verbose': 'verbose',
  '--exact': 'exact', '-x': 'exact',
  '--no-color': 'noColor',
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

// Targets of the main command; the other value flags of witr all are filters.
const TARGET_TYPES = new Set(['pid', 'port', 'file', 'container']);

// Value flags that take one string rather than a comma-separated list.
const STRING_FLAGS = new Set(['since']);

const SUBCOMMANDS = new Set(['all', 'help', 'completion']);

// Tokenize respecting single/double quotes.
export function tokenize(line) {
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
    } else {
      cur += ch;
      has = true;
    }
  }
  if (has) tokens.push(cur);
  return tokens;
}

// subcommandAt finds the word that names a subcommand, the way cobra does:
// the first token that is neither a flag nor the value of one. A flag that
// isn't a known boolean of the main command is taken to have a value, and
// "--" ends the search. Returns its index, or -1.
function subcommandAt(tokens) {
  for (let i = 0; i < tokens.length; i++) {
    const tok = tokens[i];
    if (tok === '--') return -1;
    if (tok.startsWith('-') && tok !== '-') {
      const long = tok.startsWith('--') && !tok.includes('=');
      const short = !tok.startsWith('--') && tok.length === 2;
      if ((long || short) && BOOL_FLAGS[tok] === undefined) i++;
      continue;
    }
    return SUBCOMMANDS.has(tok) ? i : -1;
  }
  return -1;
}

export function parse(tokens) {
  const at = subcommandAt(tokens);
  const command = at >= 0 ? tokens[at] : 'witr';
  const rest = at >= 0 ? [...tokens.slice(0, at), ...tokens.slice(at + 1)] : tokens;
  if (command === 'all') return parseWith(rest, ALL_BOOL_FLAGS, ALL_VALUE_FLAGS, 'all');
  const parsed = parseWith(rest, BOOL_FLAGS, VALUE_FLAGS, command);
  if (command !== 'witr') parsed.args = parsed.targets.map((t) => t.value);
  return parsed;
}

function parseWith(tokens, boolFlags, valueFlags, command) {
  const flags = {
    short: false, tree: false, json: false, env: false, warnings: false,
    verbose: false, exact: false, noColor: false, interactive: false,
    help: false, version: false, summary: false, listening: false, color: true,
  };
  const targets = [];
  const filters = { user: [], source: [], since: '', parent: [] };
  const errors = [];

  // witr all keeps empty values for allSpec to reject (app.stringsFlag); the
  // main command drops them. A --file value is one path, as given
  // (app.pathsValue); the other lists split on commas.
  const pushValue = (kind, raw) => {
    if (STRING_FLAGS.has(kind)) { filters[kind] = String(raw); filters[`${kind}Given`] = true; return; }
    const values = kind === 'file' ? [String(raw)] : String(raw).split(',');
    for (const v of values) {
      const val = kind === 'file' ? v : v.trim();
      if (val === '' && command !== 'all') continue;
      if (TARGET_TYPES.has(kind)) targets.push({ type: kind, value: val });
      else filters[kind].push(val);
    }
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
      if (valueFlags[name]) { pushValue(valueFlags[name], val); continue; }
      if (boolFlags[name]) { flags[boolFlags[name]] = true; continue; }
      errors.push(`unknown flag: ${name}`); continue;
    }

    if (boolFlags[tok] !== undefined) { flags[boolFlags[tok]] = true; continue; }

    if (valueFlags[tok] !== undefined) {
      const next = tokens[i + 1];
      if (next === undefined) { errors.push(`flag needs an argument: ${tok}`); break; }
      pushValue(valueFlags[tok], next);
      i++;
      continue;
    }

    // -pVALUE / -p=VALUE (short value flag with attached value)
    if (tok.length > 2 && tok[0] === '-' && tok[1] !== '-' && valueFlags[tok.slice(0, 2)]) {
      let val = tok.slice(2);
      if (val.startsWith('=')) val = val.slice(1);
      pushValue(valueFlags[tok.slice(0, 2)], val);
      continue;
    }

    // Grouped short flags, as witr splits them (expandShortFlags) before
    // pflag reads them: booleans, then at most one value flag, which takes
    // the rest of the token (-sp1, -sp=1) or the next one (-sp 1).
    if (tok.length > 2 && tok[0] === '-' && tok[1] !== '-') {
      let stop = false;
      for (let j = 1; j < tok.length && !stop; j++) {
        const c = '-' + tok[j];
        if (boolFlags[c] !== undefined) { flags[boolFlags[c]] = true; continue; }
        stop = true;
        if (valueFlags[c] === undefined) { errors.push(`unknown shorthand flag: '${tok[j]}' in ${c}`); break; }
        let val = tok.slice(j + 1);
        if (val.startsWith('=')) val = val.slice(1);
        else if (val === '') {
          if (tokens[i + 1] === undefined) { errors.push(`flag needs an argument: '${tok[j]}' in ${c}`); break; }
          val = tokens[++i];
        }
        pushValue(valueFlags[c], val);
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
