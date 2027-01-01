// check-i18n.mjs — checks the playground's translations against its English.
//
//   node docs/scripts/check-i18n.mjs                  check every language
//   node docs/scripts/check-i18n.mjs --strict         untranslated text fails too
//   node docs/scripts/check-i18n.mjs --missing ja     ja's untranslated English, as JSON
//
// The English is read from the source, so there's no English file to keep in
// step: t('…') calls in docs/js, the elements docs/index.html marks data-i18n,
// data-i18n-html or data-i18n-attr, and the tutorial's text in
// docs/js/tutorial.js. Each language is docs/locales/<code>.json:
//
//   { "language": "ja", "readme": "i18n/README.ja.md#インストール", "strings": { "<English>": "<translation>" } }
//
// Errors (exit 1): a file that isn't valid or names another language, an empty
// translation, one whose {placeholders}, HTML tags or <code> commands differ
// from the English, and a readme link to a missing file or heading.
// Warnings: English with no translation (it shows in English) and
// translations of English that's gone (edited or removed).

import { readFileSync, readdirSync, existsSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { INCIDENTS } from '../js/tutorial.js';
import { LANGS } from '../js/i18n.js';

const docs = join(dirname(fileURLToPath(import.meta.url)), '..');
const repo = join(docs, '..');

// ---- the English ------------------------------------------------------------

const english = new Map(); // text -> where it's used
const add = (text, where) => {
  if (!text) return;
  if (!english.has(text)) english.set(text, where);
};

const decode = (s) => s
  .replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&quot;/g, '"').replace(/&#39;/g, "'")
  .replace(/&nbsp;/g, ' ').replace(/&amp;/g, '&');
const norm = (s) => s.replace(/\s+/g, ' ').trim();

// t('…') and t("…") calls with a literal, one per string, outside comments.
const CALL = /(?<![\w$.])t\(\s*('(?:[^'\\\n]|\\.)*'|"(?:[^"\\\n]|\\.)*")\s*[,)]/g;
function jsString(lit) {
  const body = lit.slice(1, -1);
  if (lit[0] === '"') return JSON.parse(lit);
  return JSON.parse('"' + body.replace(/\\'/g, "'").replace(/"/g, '\\"') + '"');
}
for (const f of readdirSync(join(docs, 'js')).filter((n) => n.endsWith('.js')).sort()) {
  const lines = readFileSync(join(docs, 'js', f), 'utf8').split('\n');
  lines.forEach((line, i) => {
    if (/^\s*(\/\/|\*)/.test(line)) return;
    for (const m of line.matchAll(CALL)) add(jsString(m[1]), `js/${f}:${i + 1}`);
  });
}

// index.html: the text of data-i18n elements, the HTML of data-i18n-html ones,
// and the attributes data-i18n-attr names, as i18n.translatePage reads them.
const html = readFileSync(join(docs, 'index.html'), 'utf8');
const lineOf = (idx) => html.slice(0, idx).split('\n').length;
for (const m of html.matchAll(/<(\w+)\b([^>]*\sdata-i18n(?![-\w])[^>]*)>([\s\S]*?)<\/\1>/g)) {
  add(norm(decode(m[3].replace(/<[^>]*>/g, ''))), `index.html:${lineOf(m.index)}`);
}
for (const m of html.matchAll(/<(\w+)\b([^>]*\sdata-i18n-html(?![-\w])[^>]*)>([\s\S]*?)<\/\1>/g)) {
  add(norm(m[3]), `index.html:${lineOf(m.index)}`);
}
for (const m of html.matchAll(/<\w+\b[^>]*\sdata-i18n-attr="([^"]*)"[^>]*>/g)) {
  for (const name of m[1].split(/[\s,]+/).filter(Boolean)) {
    const a = m[0].match(new RegExp(`\\s${name}="([^"]*)"`));
    if (a) add(norm(decode(a[1])), `index.html:${lineOf(m.index)} (${name})`);
  }
}

// The tutorial's text: what app.js passes through t().
for (const [world, def] of Object.entries(INCIDENTS)) {
  add(def.briefing, `tutorial ${world} briefing`);
  for (const step of def.coldOpen || []) if (step.type === 'note') add(step.html, `tutorial ${world} cold open note`);
  for (const is of def.issues || []) {
    for (const k of ['title', 'blurb', 'foundBlurb', 'done', 'fixLabel']) add(is[k], `tutorial ${world} task ${is.id} ${k}`);
    if (is.autoResolve) for (const k of ['waiting', 'done']) add(is.autoResolve[k], `tutorial ${world} task ${is.id} ${k}`);
  }
  for (const q of def.sideQuests || []) {
    add(q.label, `tutorial ${world} side quest ${q.id} label`);
    add(q.note, `tutorial ${world} side quest ${q.id} note`);
  }
}

// ---- checks -----------------------------------------------------------------

const args = process.argv.slice(2);
const strict = args.includes('--strict');
const mi = args.indexOf('--missing');
const placeholders = (s) => [...s.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort();
const tags = (s) => [...s.matchAll(/<\/?[a-zA-Z][^>]*>/g)].map((m) => m[0]).sort();
const codes = (s) => [...s.matchAll(/<code>([\s\S]*?)<\/code>/g)].map((m) => m[1]).sort();
const same = (a, b) => a.length === b.length && a.every((x, i) => x === b[i]);

function load(code) {
  const f = join(docs, 'locales', `${code}.json`);
  if (!existsSync(f)) return null;
  return JSON.parse(readFileSync(f, 'utf8'));
}

if (mi >= 0) {
  const code = args[mi + 1];
  const data = (code && code !== 'en' && load(code)) || { strings: {} };
  const out = [...english].filter(([text]) => !data.strings[text]).map(([text, where]) => ({ text, where }));
  process.stdout.write(JSON.stringify(out, null, 2) + '\n');
  process.exit(0);
}

// GitHub's heading slugs, for the readme links.
const slug = (s) => [...s.toLowerCase()].filter((ch) => /[\p{L}\p{N}\p{Mn}\p{Mc} _-]/u.test(ch)).join('').replace(/ /g, '-');
function headingSlugs(file) {
  const out = new Set();
  const seen = new Map();
  let fence = false;
  for (const line of readFileSync(file, 'utf8').split('\n')) {
    if (/^\s*```/.test(line)) { fence = !fence; continue; }
    const m = !fence && line.match(/^#{1,6}\s+(.*)$/);
    if (!m) continue;
    const text = m[1].replace(/\[([^\]]*)\]\([^)]*\)/g, '$1').replace(/<[^>]+>/g, '').replace(/\*\*|`/g, '').trim();
    let s = slug(text);
    const n = seen.get(s) || 0;
    seen.set(s, n + 1);
    if (n) s = `${s}-${n}`;
    out.add(s);
  }
  return out;
}

let errors = 0;
let warnings = 0;
const err = (code, msg) => { errors++; console.log(`ERROR ${code}: ${msg}`); };
const warn = (code, msg) => { warnings++; console.log(`WARN  ${code}: ${msg}`); };
const known = new Set(LANGS.map(([c]) => c));

for (const f of existsSync(join(docs, 'locales')) ? readdirSync(join(docs, 'locales')).sort() : []) {
  if (!f.endsWith('.json')) continue;
  const code = f.slice(0, -5);
  if (!known.has(code) || code === 'en') { err(code, `${f} isn't one of i18n.js's LANGS`); continue; }
}

for (const [code] of LANGS) {
  if (code === 'en') continue;
  let data;
  try { data = load(code); } catch (e) { err(code, `docs/locales/${code}.json: ${e.message}`); continue; }
  if (!data) { warn(code, `no docs/locales/${code}.json: the playground shows English`); continue; }
  if (data.language !== code) err(code, `"language" is ${JSON.stringify(data.language)}, want ${JSON.stringify(code)}`);
  const strs = data.strings || {};
  let done = 0;
  for (const [en, where] of english) {
    const tr = strs[en];
    if (tr === undefined) { (strict ? err : warn)(code, `untranslated (${where}): ${JSON.stringify(en.slice(0, 70))}`); continue; }
    if (typeof tr !== 'string' || tr.trim() === '') { err(code, `empty translation (${where}): ${JSON.stringify(en.slice(0, 70))}`); continue; }
    done++;
    if (!same(placeholders(en), placeholders(tr))) err(code, `placeholders ${placeholders(tr).join(',') || 'none'}, English has ${placeholders(en).join(',') || 'none'} (${where})`);
    if (!same(tags(en), tags(tr))) err(code, `HTML tags differ from the English (${where}): ${JSON.stringify(tr.slice(0, 90))}`);
    if (!same(codes(en), codes(tr))) err(code, `a <code> command differs from the English (${where}): ${JSON.stringify(codes(tr))}`);
  }
  for (const en of Object.keys(strs)) if (!english.has(en)) warn(code, `translates English that's no longer used: ${JSON.stringify(en.slice(0, 70))}`);
  if (data.readme) {
    const [file, anchor] = data.readme.split('#');
    const abs = join(repo, file);
    if (!existsSync(abs)) err(code, `readme ${file} doesn't exist`);
    else if (anchor && !headingSlugs(abs).has(decodeURIComponent(anchor))) err(code, `readme anchor #${anchor} matches no heading in ${file}`);
  }
  console.log(`${code}: ${done} / ${english.size} translated`);
}
console.log(`${english.size} English strings; ${errors} errors, ${warnings} warnings`);
process.exit(errors ? 1 : 0);
