// i18n.js — the playground's own text in the visitor's language.
//
// Only what the playground itself says is translated: the page, the tutorial,
// its notes and the shell's help. What a real machine would print stays in
// English, as it does there: witr's output, help and errors, the TUI, and the
// simulated programs (ls, ps, git, the deploy script).
//
// The English text is the key, gettext style: t('Reset') looks 'Reset' up in
// docs/locales/<code>.json and falls back to the English when a translation
// is missing, so editing the English never breaks a language (the string just
// shows in English until it's translated again). Placeholders are {name}.
// node docs/scripts/check-i18n.mjs lists what each language is missing and
// checks that translations keep their placeholders, tags and code.
//
// Nothing here runs on import, so the engine's Node scripts and tests see
// English.

// LANGS are the playground's languages, in the order of the README's
// language bar: each code with the language's own name.
export const LANGS = [
  ['en', 'English'],
  ['zh-CN', '简体中文'],
  ['ru', 'Русский'],
  ['fr', 'Français'],
  ['zh-TW', '繁體中文'],
  ['es', 'Español'],
  ['ja', '日本語'],
  ['pt-BR', 'Português (Brasil)'],
  ['ko', '한국어'],
  ['de', 'Deutsch'],
  ['uk', 'Українська'],
  ['id', 'Bahasa Indonesia'],
  ['th', 'ไทย'],
  ['he', 'עברית'],
  ['tr', 'Türkçe'],
  ['it', 'Italiano'],
  ['ar', 'العربية'],
];
const CODES = LANGS.map(([code]) => code);
const RTL = new Set(['he', 'ar']);
const STORE_KEY = 'witr-lang';

let current = 'en';
let strings = {};
let meta = {};

// t returns text in the current language, with each {name} replaced by
// vars[name]. Values go in as given: callers escape HTML.
export function t(text, vars) {
  let s = Object.prototype.hasOwnProperty.call(strings, text) && strings[text] ? strings[text] : text;
  if (vars) s = s.replace(/\{(\w+)\}/g, (m, k) => (Object.prototype.hasOwnProperty.call(vars, k) ? String(vars[k]) : m));
  return s;
}

export function lang() { return current; }

// bidi wraps text the playground prints into a left-to-right area, such as
// the terminal, so that a right-to-left language still reads in order there.
// A right-to-left isolate (U+2067 … U+2069) lays the text out right to left
// without moving the rest of the line, such as the help's command column.
// Other languages get the text unchanged.
export function bidi(s) { return RTL.has(current) ? `\u2067${s}\u2069` : s; }
export function isRTL() { return RTL.has(current); }
// localeMeta is a language file's other fields (readme: its README's link).
export function localeMeta() { return meta; }

// supported maps a language tag to a playground language, or ''. Chinese
// goes by script or region, Portuguese to Brazil's, and the old codes iw and
// in to Hebrew and Indonesian.
export function supported(tag) {
  if (!tag) return '';
  const t0 = String(tag).trim().replace(/_/g, '-').toLowerCase();
  const exact = CODES.find((c) => c.toLowerCase() === t0);
  if (exact) return exact;
  const [primary, ...rest] = t0.split('-');
  if (primary === 'zh') return rest.some((p) => ['hant', 'tw', 'hk', 'mo'].includes(p)) ? 'zh-TW' : 'zh-CN';
  if (primary === 'pt') return 'pt-BR';
  if (primary === 'iw') return 'he';
  if (primary === 'in') return 'id';
  return CODES.find((c) => c === primary) || '';
}

// pickLanguage chooses the language: ?lang= in the address, then the one the
// visitor picked before, then the browser's languages in order, then English.
export function pickLanguage(search, stored, browserLangs) {
  let fromURL = '';
  try { fromURL = new URLSearchParams(search || '').get('lang') || ''; } catch (_) {}
  const candidates = [fromURL, stored, ...(browserLangs || [])];
  for (const c of candidates) {
    const code = supported(c);
    if (code) return code;
  }
  return 'en';
}

// loadLanguage fetches a language's strings. English needs none, and a file
// that can't be loaded leaves the page in English.
export async function loadLanguage(code) {
  current = 'en';
  strings = {};
  meta = {};
  if (!code || code === 'en') return;
  try {
    const res = await fetch(`./locales/${code}.json`);
    if (!res.ok) return;
    const data = await res.json();
    strings = data.strings || {};
    meta = { readme: data.readme || '' };
    current = code;
  } catch (_) { /* offline or file:// — stay in English */ }
}

// rememberLanguage keeps the visitor's pick for their next visit.
export function rememberLanguage(code) {
  try { localStorage.setItem(STORE_KEY, code); } catch (_) {}
}
export function storedLanguage() {
  try { return localStorage.getItem(STORE_KEY) || ''; } catch (_) { return ''; }
}

// translatePage translates the static page: an element marked data-i18n by
// its text, one marked data-i18n-html by its HTML (for text with a link or
// emphasis in it), and the attributes data-i18n-attr names (title,
// aria-label). The English is read from the element itself, whitespace
// collapsed, so the HTML stays the source of truth.
export function translatePage(root) {
  const norm = (s) => s.replace(/\s+/g, ' ').trim();
  root.querySelectorAll('[data-i18n]').forEach((el) => {
    const en = norm(el.textContent);
    const tr = t(en);
    if (tr !== en) el.textContent = tr;
  });
  root.querySelectorAll('[data-i18n-html]').forEach((el) => {
    const en = norm(el.innerHTML);
    const tr = t(en);
    if (tr !== en) el.innerHTML = tr;
  });
  root.querySelectorAll('[data-i18n-attr]').forEach((el) => {
    for (const name of el.getAttribute('data-i18n-attr').split(/[\s,]+/).filter(Boolean)) {
      const en = el.getAttribute(name);
      if (en) el.setAttribute(name, t(norm(en)));
    }
  });
}
