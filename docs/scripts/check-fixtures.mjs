// check-fixtures.mjs — verify the playground reproduces witr's real output.
//
// Fixtures under docs/fixtures/ are generated with witr's own code (see
// fixtures/gen): each is a command line on one of the playground's worlds,
// what witr prints for it and its exit code. This types every command line
// into the playground's shell, on the same world with the same pinned clock,
// and asserts the same bytes and the same exit code: the guarantee that the
// playground never lies about what `witr` prints.
//
//   node docs/scripts/check-fixtures.mjs
//
// Exit 0 on match, 1 on any drift.

import { readFileSync, existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';
import { Shell } from '../js/shell.js';
import { helpSections } from '../js/tui-help.js';
import { FIT_NAMES, fitOf, formatBytes } from '../js/engine.js';

const here = dirname(fileURLToPath(import.meta.url));
const fixturesDir = join(here, '..', 'fixtures');
const worlds = Object.fromEntries(['webbox', 'devbox'].map((name) =>
  [name, JSON.parse(readFileSync(join(here, '..', 'worlds', `${name}.json`), 'utf8'))]));
const meta = JSON.parse(readFileSync(join(fixturesDir, '_meta.json'), 'utf8'));
// The playground shows the version witr's VERSION file names, as the live
// site reads it from main.
const version = 'v' + readFileSync(join(here, '..', '..', 'internal', 'version', 'VERSION'), 'utf8').trim().replace(/^v/, '');

const NOW = meta.generatedAtMs;

// shell is a fresh playground shell on the world, at the pinned time.
function shell(world) {
  const sh = new Shell(structuredClone(worlds[world]));
  sh.setVersion(version);
  sh.engine.setNow(() => NOW);
  return sh;
}

// withNoColor adds --no-color as an option, before any "--".
function withNoColor(line) {
  const i = line.indexOf(' -- ');
  return i >= 0 ? `${line.slice(0, i)} --no-color${line.slice(i)}` : `${line} --no-color`;
}

let failed = 0;
let passed = 0;

function check(label, golden, got, wantExit, gotExit, action) {
  if (got === golden && gotExit === wantExit && !action) {
    passed++;
    return;
  }
  failed++;
  console.error(`\n✗ MISMATCH ${label}: exit ${gotExit}${action ? ` (${action})` : ''}, want ${wantExit}`);
  printDiff(golden, got);
}

for (const c of meta.cases) {
  for (const ext of c.exts) {
    const path = join(fixturesDir, c.name + ext);
    if (!existsSync(path)) { console.error(`✗ ${c.name}${ext}: golden file missing`); failed++; continue; }
    const golden = readFileSync(path, 'utf8');
    // .txt is witr without colour (usage cases: without a terminal, as they
    // were run); .ansi with; .json needs neither.
    const line = ext === '.txt' && c.kind !== 'usage' ? withNoColor(c.line) : c.line;
    const r = shell(c.world).exec(line);
    check(`${c.name}${ext} (${line})`, golden, r.output, c.exit, r.exit, r.action);
  }
}

// How closely a name fits a process, as witr's own ranking has it.
{
  const { names, candidates, fits } = JSON.parse(readFileSync(join(fixturesDir, '_fits.json'), 'utf8'));
  candidates.forEach((c, i) => names.forEach((name, j) => {
    const [want, got] = [fits[i][j], fitOf(name, c)];
    check(`how "${name}" fits ${JSON.stringify(c)}`, `${want} ${FIT_NAMES[want]}`, `${got} ${FIT_NAMES[got]}`, 0, 0);
  }));
}

// What a command line that names nothing may have been meant as.
for (const { world, line, want } of JSON.parse(readFileSync(join(fixturesDir, '_hints.json'), 'utf8'))) {
  const out = shell(world).exec(line).output;
  const got = [...out.matchAll(/^ *Did you mean:(?:\n +witr .*)+/gm)].map((m) => m[0]);
  check(`hints of ${line}`, want.join('\n'), got.join('\n'), 0, 0);
}

// The keys the interactive view's help shows.
const keyScreens = { Processes: 0, Ports: 1, Containers: 2, Locks: 3, Down: 4, process: 'process', container: 'container', ending: 'ending' };
const goldenKeys = JSON.parse(readFileSync(join(fixturesDir, '_keys.json'), 'utf8'));
for (const [name, screen] of Object.entries(keyScreens)) {
  check(`keys of ${name}`, JSON.stringify(goldenKeys[name], null, 1), JSON.stringify(helpSections(screen), null, 1), 0, 0);
}

// Sizes read as witr writes them, in the report and the interactive view.
for (const [n, golden] of Object.entries(meta.sizes)) check(`size of ${n} bytes`, golden, formatBytes(Number(n)), 0, 0);

// The playground's help texts are cobra's own.
for (const [name, line] of [['help_witr', 'witr --help'], ['help_witr', 'witr help'], ['help_witr_all', 'witr all --help'], ['help_witr_all', 'witr help all'], ['help_witr_down', 'witr down --help'], ['help_witr_down', 'witr help down']]) {
  const golden = readFileSync(join(fixturesDir, name + '.txt'), 'utf8');
  const r = shell('webbox').exec(line);
  check(`${name}.txt (${line})`, golden, r.output, 0, r.exit, r.action);
}

// Grouped short flags read as the real CLI splits them.
for (const [grouped, spelled] of [
  ['witr -sp 2010', 'witr --short --pid 2010'],
  ['witr -sp2010', 'witr --short --pid 2010'],
  ['witr -tp=8123', 'witr --tree --pid 8123'],
  ['witr all -sp 2010,8123', 'witr all --short --pid 2010,8123'],
  ['witr -sz', 'witr -s -z'],
  ['witr -s=false --pid 2010', 'witr --pid 2010'],
  ['witr --json=0 --tree=T --pid 2010', 'witr --tree --pid 2010'],
]) {
  const a = shell('webbox').exec(grouped);
  const b = shell('webbox').exec(spelled);
  check(`${grouped} vs ${spelled}`, b.output, a.output, b.exit, a.exit, a.action);
}

// After --, a word that is also one of witr's commands is a name.
for (const name of ['all', 'skill', 'mcp', 'completion', 'help']) {
  const golden = shell('webbox').exec('witr nosuchname');
  const r = shell('webbox').exec(`witr -- ${name}`);
  check(`witr -- ${name}`, golden.output.replaceAll('nosuchname', name), r.output, golden.exit, r.exit, r.action);
}

// The page's clock moves on while an answer is made, and the pinned one doesn't:
// what witr says may not depend on it.
for (const c of meta.cases.filter((x) => x.kind !== 'usage')) {
  const at = Math.floor(NOW / 1000) * 1000;
  const pinned = shell(c.world);
  pinned.engine.setNow(() => at);
  const moving = shell(c.world);
  let looks = 0;
  moving.engine.setNow(() => at + looks++ / 100);
  const want = pinned.exec(c.line);
  const r = moving.exec(c.line);
  check(`${c.line} while the clock moves`, want.output, r.output, want.exit, r.exit);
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
