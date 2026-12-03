// check-fixtures.mjs — verify the browser engine reproduces witr's real output.
//
// Fixtures under docs/fixtures/ are generated from witr's actual output
// package (see fixtures/gen). This runs the JS engine over the same world with
// the same pinned clock and asserts byte-for-byte equality — the guarantee that
// the playground never lies about what `witr` prints.
//
//   node docs/scripts/check-fixtures.mjs
//
// Exit 0 on match, 1 on any drift.

import { readFileSync, existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';
import { Engine } from '../js/engine.js';
import { Shell } from '../js/shell.js';

const here = dirname(fileURLToPath(import.meta.url));
const fixturesDir = join(here, '..', 'fixtures');
const world = JSON.parse(readFileSync(join(here, '..', 'worlds', 'webbox.json'), 'utf8'));
const meta = JSON.parse(readFileSync(join(fixturesDir, '_meta.json'), 'utf8'));

const NOW = meta.generatedAtMs;

function flagsFor(mode, color) {
  const f = {
    short: mode === 'short', tree: mode === 'tree', json: false,
    env: mode === 'env', warnings: mode === 'warnings',
    verbose: mode === 'verbose', exact: false, color,
  };
  return f;
}

function runCase(c, color) {
  if (c.kind === 'all') {
    // Through the shell, so parsing and routing are checked too.
    const shell = new Shell(structuredClone(world));
    shell.engine.setNow(() => NOW);
    return shell.exec(`witr all ${c.args}${color ? '' : ' --no-color'}`).output;
  }
  const eng = new Engine(world);
  eng.setNow(() => NOW);
  const target = { type: c.kind, value: c.value };
  const { text } = eng.run({ targets: [target], flags: flagsFor(c.mode, color) });
  return text;
}

let failed = 0;
let passed = 0;

for (const c of meta.cases) {
  if (c.kind === 'usage') continue;
  for (const [color, ext] of [[false, '.txt'], [true, '.ansi']]) {
    const path = join(fixturesDir, c.name + ext);
    if (!existsSync(path)) { console.error(`✗ ${c.name}${ext}: golden file missing`); failed++; continue; }
    const golden = readFileSync(path, 'utf8');
    const got = runCase(c, color);
    if (got === golden) {
      passed++;
    } else {
      failed++;
      console.error(`\n✗ MISMATCH ${c.name}${ext} (${c.mode} ${c.kind} ${c.value})`);
      printDiff(golden, got);
    }
  }
}

// Command lines witr rejects before looking at the machine print the same
// text and exit with the same code in the playground.
for (const c of meta.cases.filter((x) => x.kind === 'usage')) {
  const golden = readFileSync(join(fixturesDir, c.name + '.txt'), 'utf8');
  const r = new Shell(structuredClone(world)).exec(c.args);
  if (r.output === golden && String(r.exit) === c.exit && !r.action) {
    passed++;
  } else {
    failed++;
    console.error(`\n✗ MISMATCH ${c.name}.txt (${c.args}): exit ${r.exit}${r.action ? ` (${r.action})` : ''}, want ${c.exit}`);
    printDiff(golden, r.output);
  }
}

// The playground's help texts are cobra's own.
for (const [name, line] of [['help_witr', 'witr --help'], ['help_witr', 'witr help'], ['help_witr_all', 'witr all --help'], ['help_witr_all', 'witr help all']]) {
  const golden = readFileSync(join(fixturesDir, name + '.txt'), 'utf8');
  const got = new Shell(structuredClone(world)).exec(line).output;
  if (got === golden) {
    passed++;
  } else {
    failed++;
    console.error(`\n✗ MISMATCH ${name}.txt (${line})`);
    printDiff(golden, got);
  }
}

// Grouped short flags read as the real CLI splits them.
for (const [grouped, spelled] of [
  ['witr -sp 2010', 'witr --short --pid 2010'],
  ['witr -sp2010', 'witr --short --pid 2010'],
  ['witr -tp=8123', 'witr --tree --pid 8123'],
  ['witr all -sp 2010,8123', 'witr all --short --pid 2010,8123'],
  ['witr -sz', 'witr -s -z'],
]) {
  const a = new Shell(structuredClone(world)).exec(grouped).output;
  const b = new Shell(structuredClone(world)).exec(spelled).output;
  if (a === b) {
    passed++;
  } else {
    failed++;
    console.error(`\n✗ MISMATCH ${grouped} vs ${spelled}`);
    printDiff(b, a);
  }
}

console.log(`\n${failed === 0 ? '✓' : '✗'} fixtures: ${passed} passed, ${failed} failed`);
process.exit(failed === 0 ? 0 : 1);

function printDiff(want, got) {
  const w = want.split('\n');
  const g = got.split('\n');
  const n = Math.max(w.length, g.length);
  for (let i = 0; i < n; i++) {
    if (w[i] !== g[i]) {
      console.error(`  line ${i + 1}:`);
      console.error(`    want: ${JSON.stringify(w[i] ?? '<none>')}`);
      console.error(`    got:  ${JSON.stringify(g[i] ?? '<none>')}`);
    }
  }
}
