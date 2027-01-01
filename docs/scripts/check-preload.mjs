// check-preload.mjs — index.html must preload the modules js/app.js imports,
// directly or through others, and no more: one that's missing loads late, and
// map.js, imported when its view opens, would bring three.js with it.
//
//   node docs/scripts/check-preload.mjs

import { readFileSync } from 'node:fs';
import { dirname, join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';

const docs = join(dirname(fileURLToPath(import.meta.url)), '..');

const imported = new Set();
const read = (file) => {
  for (const m of readFileSync(file, 'utf8').matchAll(/^import\s[^;]*?from\s+'(\.[^']+)';/gm)) {
    const path = join(dirname(file), m[1]);
    if (imported.has(path)) continue;
    imported.add(path);
    read(path);
  }
};
read(join(docs, 'js/app.js'));

const html = readFileSync(join(docs, 'index.html'), 'utf8');
const listed = [...html.matchAll(/<link rel="modulepreload" href="([^"]+)"/g)].map((m) => join(docs, m[1]));

const missing = [...imported].filter((path) => !listed.includes(path));
const extra = listed.filter((path) => !imported.has(path));
for (const path of missing) console.error(`index.html doesn't preload ${relative(docs, path)}`);
for (const path of extra) console.error(`index.html preloads ${relative(docs, path)}, which js/app.js doesn't import`);
if (missing.length || extra.length) process.exit(1);
console.log(`✓ index.html preloads the ${listed.length} modules js/app.js imports`);
