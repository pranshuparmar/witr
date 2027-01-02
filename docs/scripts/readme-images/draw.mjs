// Draws the README's pictures, docs/images/report-*.svg and dashboard-*.svg,
// each for a dark and a light page. They show what witr really prints for the
// playground's webbox: the report comes from the playground's engine, the
// dashboard from the Go code (dashboard_test.go). Needs Node.js and Go; run it
// from anywhere, after a change to the report or the dashboard:
//
//	node docs/scripts/readme-images/draw.mjs
import { execFileSync } from 'node:child_process';
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { Shell } from '../../js/shell.js';

const ROOT = fileURLToPath(new URL('../../../', import.meta.url));
const OUT = join(ROOT, 'docs', 'images');
const NOW = Date.parse('2027-01-01T10:15:02Z'); // the time in both pictures

// world is the playground's webbox with its user called pranshu, as in the
// README's examples. dashboard_test.go does the same.
const world = () => JSON.parse(readFileSync(join(ROOT, 'docs', 'worlds', 'webbox.json'), 'utf8').replaceAll('deploy', 'pranshu'));

// run is what the playground's witr prints for a command line on that webbox.
function run(line) {
  const sh = new Shell(world());
  sh.engine.setNow(() => NOW);
  return sh.exec(line);
}

// dashboards has the Go code draw the dashboard in both themes. Its test needs
// the helpers of internal/tui's own tests, so Go is told that it is one of them.
function dashboards() {
  const dir = mkdtempSync(join(tmpdir(), 'witr-readme-'));
  try {
    const overlay = join(dir, 'overlay.json');
    writeFileSync(overlay, JSON.stringify({ Replace: {
      [join(ROOT, 'internal', 'tui', 'readme_dashboard_test.go')]: fileURLToPath(new URL('dashboard_test.go', import.meta.url)),
    } }));
    execFileSync('go', ['test', '-tags', 'readmeimages', '-overlay', overlay, '-run', '^TestReadmeDashboard$', '-count=1', './internal/tui'], {
      cwd: ROOT, stdio: 'inherit',
      env: { ...process.env, README_OUT: dir, README_NOW: String(NOW), README_DARK: THEMES.dark.win, README_LIGHT: THEMES.light.win },
    });
    return Object.fromEntries(Object.keys(THEMES).map((th) => [th, readFileSync(join(dir, `${th}.ansi`), 'utf8')]));
  } finally {
    rmSync(dir, { recursive: true });
  }
}

const MONO = `ui-monospace,SFMono-Regular,'SF Mono',Menlo,'Cascadia Mono','Liberation Mono','DejaVu Sans Mono',Consolas,monospace`;
const SANS = `-apple-system,BlinkMacSystemFont,'Segoe UI','Noto Sans',Helvetica,Arial,sans-serif`;
const X = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
const n = (v) => String(+v.toFixed(2));
// the colors of witr's own text output (256-color codes)
const C256 = { 196: '#ff0000', 28: '#008700', 67: '#5f87af', 31: '#0087af', 134: '#af5fd7', 136: '#af8700' };
const hex = (r, g, b) => '#' + [r, g, b].map((v) => (+v).toString(16).padStart(2, '0')).join('');

// cells of one line: [{ch, fg, bg, bold}]
function cells(line) {
  const out = []; let st = {};
  const re = /\x1b\[([0-9;:]*)m/g; let last = 0, m;
  const put = (s) => { for (const ch of s) out.push({ ch, ...st }); };
  while ((m = re.exec(line))) {
    put(line.slice(last, m.index)); last = re.lastIndex;
    const p = m[1].split(/[;:]/).map(Number);
    for (let i = 0; i < p.length; i++) {
      if (!p[i]) st = {}; else if (p[i] === 1) st = { ...st, bold: true };
      else if (p[i] === 38 || p[i] === 48) {
        const k = p[i] === 38 ? 'fg' : 'bg';
        if (p[i + 1] === 2) { st = { ...st, [k]: hex(p[i + 2], p[i + 3], p[i + 4]) }; i += 4; } else { st = { ...st, [k]: C256[p[i + 2]] }; i += 2; }
      } else throw new Error('SGR ' + m[1]);
    }
  }
  put(line.slice(last)); return out;
}
const ARMS = { '─': 'lr', '│': 'ud', '┌': 'rd', '┐': 'ld', '└': 'ru', '┘': 'lu', '├': 'udr', '┤': 'udl', '┬': 'lrd', '┴': 'lru' };

// screen draws lines of cells at (x, y): backgrounds, line-drawing characters as lines, then the text.
function screen(lines, { x, y, cw, lh, fs, cls = () => '' }) {
  let bg = '', fg = ''; const paths = {};
  lines.forEach((line, r) => {
    const cs = Array.isArray(line) ? line : cells(line); const top = y + r * lh; const base = top + lh / 2 + fs * 0.35;
    let t = '';
    for (let i = 0; i < cs.length;) {
      if (cs[i].bg) { let j = i; while (j < cs.length && cs[j].bg === cs[i].bg) j++; bg += `<rect x="${n(x + i * cw)}" y="${n(top)}" width="${n((j - i) * cw)}" height="${lh}" fill="${cs[i].bg}"/>`; i = j; } else i++;
    }
    for (let i = 0; i < cs.length;) {
      const c = cs[i];
      if (ARMS[c.ch]) {
        const cx = x + (i + 0.5) * cw, cy = top + lh / 2; const k = c.fg || 'fg'; paths[k] ??= ''; 
        const a = ARMS[c.ch];
        if (c.ch === '─') { let j = i; while (cs[j]?.ch === '─' && cs[j].fg === c.fg) j++; paths[k] += `M${n(x + i * cw)} ${n(cy)}h${n((j - i) * cw)}`; i = j; continue; }
        if (a.includes('u') && a.includes('d')) paths[k] += `M${n(cx)} ${n(top)}v${lh}`; else if (a.includes('u')) paths[k] += `M${n(cx)} ${n(top)}v${n(lh / 2)}`; else if (a.includes('d')) paths[k] += `M${n(cx)} ${n(cy)}v${n(lh / 2)}`;
        if (a.includes('l')) paths[k] += `M${n(x + i * cw)} ${n(cy)}h${n(cw / 2)}`; if (a.includes('r')) paths[k] += `M${n(cx)} ${n(cy)}h${n(cw / 2)}`;
        i++; continue;
      }
      if (c.ch === ' ') { i++; continue; }
      let j = i, s = '';
      while (j < cs.length && !ARMS[cs[j].ch] && cs[j].fg === c.fg && !!cs[j].bold === !!c.bold && !(cs[j].ch === ' ' && (!cs[j + 1] || cs[j + 1].ch === ' '))) s += cs[j++].ch;
      const len = j - i;
      t += `<text x="${n(x + i * cw)}" y="${n(base)}"${len > 1 ? ` textLength="${n(len * cw)}"` : ''}${c.fg ? ` fill="${c.fg}"` : ''}${c.bold ? ' font-weight="700"' : ''}>${X(s)}</text>`;
      i = j;
    }
    if (t) { const k = cls(r); fg += k ? `<g ${k}>${t}</g>` : t; }
  });
  const lns = Object.entries(paths).map(([k, d]) => `<path d="${d}" fill="none" stroke="${k === 'fg' ? 'currentColor' : k}"/>`).join('');
  return bg + lns + fg;
}
const THEMES = {
  dark: { win: '#0d1117', bar: '#161b22', edge: '#30363d', text: '#d1d7e0', dim: '#8b949e', note: '#3fb950', strong: '#f0f6fc' },
  light: { win: '#ffffff', bar: '#f6f8fa', edge: '#d1d9e0', text: '#1f2328', dim: '#59636e', note: '#1a7f37', strong: '#1f2328' },
};
function frame({ w, h, t, title, desc, body, css = '' }) {
  return `<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}" viewBox="0 0 ${w} ${h}" role="img" aria-label="${X(desc)}">
<style>text{white-space:pre;font-variant-ligatures:none}.m{font-family:${MONO}}.s{font-family:${SANS}}${css}</style>
<rect x=".5" y=".5" width="${w - 1}" height="${h - 1}" rx="10" fill="${t.win}" stroke="${t.edge}"/>
<path d="M1 34V10.5A9.5 9.5 0 0 1 10.5 1h${w - 21}A9.5 9.5 0 0 1 ${w - 1} 10.5V34z" fill="${t.bar}"/><path d="M1 34.5h${w - 2}" stroke="${t.edge}"/>
<circle cx="20" cy="17.5" r="5.5" fill="#ff5f57"/><circle cx="39" cy="17.5" r="5.5" fill="#febc2e"/><circle cx="58" cy="17.5" r="5.5" fill="#28c840"/>
<text class="s" x="${w / 2}" y="22" font-size="12.5" text-anchor="middle" fill="${t.dim}">${X(title)}</text>
${body}
</svg>
`;
}

// 1. The report, with what each part answers beside it.
function report(name) {
  const t = THEMES[name]; const W = 1000, fs = 13, cw = 7.8, lh = 20, x = 22, y = 48;
  const cmd = 'witr --port 5000';
  const r = run(cmd); if (r.exit !== 0) throw new Error(r.output);
  const lines = r.output.replace(/\n+$/, '').split('\n').map(cells);
  const rows = lines.length + 1; const h = y + rows * lh + 16;
  const at = (f) => lines.findIndex((l) => l.map((c) => c.ch).join('').startsWith(f)) + 1;
  const notes = [
    [at('Process'), at('Started'), 'What it is', 'the program, its user and its age'],
    [at('Why It Exists'), at('Why It Exists') + 1, 'What started it', 'the whole chain, back to the first process'],
    [at('Source'), at('Description'), 'What manages it', 'and what manages that'],
    [at('Logs'), at('Logs'), 'Where its logs are', ''],
    [at('Working Dir'), at('Git Repo'), 'Where it runs', 'its folder, repository and branch'],
    [at('Sockets'), at('Sockets') + 1, 'Who it talks to', 'open ports and live connections'],
  ];
  const typed = 0.045, t0 = 0.5, after = t0 + cmd.length * typed + 0.25;
  let css = `@media (prefers-reduced-motion:no-preference){.r,.c,.n{animation:in .01s both}.n{animation:up .45s both ease-out}}@keyframes in{from{opacity:0}}@keyframes up{from{opacity:0;transform:translateX(-8px)}}`;
  const ps = `<text x="${x}" y="${n(y + lh / 2 + fs * .35)}" textLength="${cw * 2 - 7.8}" fill="${t.note}" font-weight="700">$</text>`;
  const type = [...cmd].map((ch, i) => ch === ' ' ? '' : `<text class="c" style="animation-delay:${n(t0 + i * typed)}s" x="${n(x + (i + 2) * cw)}" y="${n(y + lh / 2 + fs * .35)}" fill="${t.strong}" font-weight="700">${ch}</text>`).join('');
  const out = screen(lines, { x, y: y + lh, cw, lh, fs, cls: (r) => `class="r" style="animation-delay:${n(after + r * 0.035)}s"` });
  const nx = 704;
  const side = notes.map(([a, b, head, sub], i) => {
    const y1 = y + a * lh + 3, y2 = y + (b + 1) * lh - 3, mid = (y1 + y2) / 2;
    return `<g class="n" style="animation-delay:${n(after + 0.9 + i * 0.16)}s"><path d="M${nx} ${n(y1)}V${n(y2)}" stroke="${t.note}" stroke-width="2.5" stroke-linecap="round"/>` +
      `<text x="${nx + 14}" y="${n(sub ? mid - 3.5 : mid + 5)}" font-size="14.5" font-weight="600" fill="${t.strong}">${head}</text>` +
      (sub ? `<text x="${nx + 14}" y="${n(mid + 14)}" font-size="12.5" fill="${t.dim}">${sub}</text>` : '') + '</g>';
  }).join('\n');
  return frame({ w: W, h, t, title: 'pranshu@webbox: ~', css, desc: 'witr --port 5000 explains that systemd started PM2, which started the Node.js server on port 5000',
    body: `<g class="m" font-size="${fs}" fill="${t.text}" color="${t.text}">${ps}${type}\n${out}</g>\n<g class="s">${side}</g>` });
}

// 2. The dashboard, as the real one draws it.
function dashboard(name, ansi) {
  const t = THEMES[name]; const fs = 12, cw = 7.2, lh = 18;
  let lines = ansi.split('\n').map(cells);
  lines = lines.slice(1, -1).map((l) => l.slice(1, -1)); // without its frame: the window is one
  const x = 10, y = 44, w = Math.round(lines[0].length * cw + 2 * x), h = y + lines.length * lh + 10;
  return frame({ w, h, t, title: 'witr', desc: "witr's dashboard: the process list, and beside it what started the selected process",
    body: `<g class="m" font-size="${fs}" fill="${t.text}" color="${t.text}">${screen(lines, { x, y, cw, lh, fs })}</g>` });
}

const drawn = dashboards();
for (const th of Object.keys(THEMES)) {
  writeFileSync(join(OUT, `report-${th}.svg`), report(th));
  writeFileSync(join(OUT, `dashboard-${th}.svg`), dashboard(th, drawn[th]));
}
