# witr playground

An interactive, zero-install, in-browser playground for [witr](../README.md). It
runs a **simulated Linux box** and lets visitors investigate it with real witr
commands — as a guided tutorial and as a free-form sandbox.

Nothing here touches the visitor's machine. Every process, port, container, and
lock is authored data; the terminal simulates witr, not a real shell.

**Live:** this folder *is* the site — GitHub Pages serves it directly (see
[Deployment](#deployment)) at <https://pranshuparmar.github.io/witr/>.

For the real witr there's a [real Linux machine in a browser tab](https://pranshuparmar.github.io/tabserver/?machine=witr),
from the [tabserver](https://github.com/pranshuparmar/tabserver) project. The
playground links to it from the scenario picker and the welcome text.

> This directory also holds `cli/`, the generated witr man pages and markdown
> reference (produced by `make docs`), `schema/`, the JSON schemas of witr's
> `--json` output (`make schema`), [`reference.md`](reference.md), the README's
> fine print, [`install.md`](install.md), every way to install witr, and
> `images/`, the README's pictures. None of them is part of the playground.

---

## What it does

- **Terminal-first.** A dependency-free terminal widget runs `witr …` against
  the simulated world and renders witr's real ANSI output. A handful of flavour
  commands (`ls`, `cat`, `ps`, `top`, `neofetch`, …) make the box feel real to
  poke at.
- **The incident (tutorial).** Each scenario opens with a cold open that plays
  itself, then hands the visitor a briefing and a tracker that counts
  down as each task is resolved. On **webbox** the tasks are *informational* — a
  deploy dies with `EADDRINUSE`, and the visitor traces what's holding `:8000`,
  what else is running on the box, and who owns the `dpkg` lock. witr supplies
  the **why**; the fix stays the operator's call (nothing is forced — the
  squatter is a teammate's `http.server`, the lock is a scheduled
  `unattended-upgrade`). On **devbox** the tasks are *fix-by-kill* — a
  `git index.lock` blocks every commit, a `python3` zombie needs reaping through
  its parent, and a stray `ffmpeg` is pinning the CPU; here `kill` actually
  removes the process and the tracker, constellation and TUI all reflect it live.
  Clearing all three is the finale, with the install command. Feature coverage
  (`--port`, `witr all --summary --tree`, `--file`, `--pid`, the causal chain)
  falls out of the investigation; `--tree`, `--short`, `--json`, `--verbose`,
  `--env`, `--container`, `witr all --warnings` and `witr down` (webbox) or
  `witr all --summary` (devbox) and the TUI are optional side quests that tick
  off as they're tried.
- **Reactive world.** The loaded world is a mutable clone: `kill`/`pkill` make a
  process exit as on Linux, closing its files and dropping its locks. Its
  zombie children are reaped and the others are adopted by the nearest
  `systemd` above it. The visitor isn't root, so other users' processes refuse
  the signal, and their own shell is off limits. The engine, the
  constellation, the TUI and the incident tracker all reflect this live.
  **Reset** restores the pristine box.
- **Playground mode.** Free rein to type any witr command against the box, or
  switch scenarios (a production web box, a messy dev laptop).
- **Process constellation.** A three.js view of the machine. When a query
  resolves, the causal chain (`systemd → … → target`) lights up while everything
  else dims — the text says the chain, the map shows it. Nodes and the legend
  (pid 1 / listener / process / warning) are both clickable.
- **Interactive TUI.** `witr` with no arguments opens a live dashboard
  (Processes / Ports / Containers / Locks, where `a` adds open files, and Down)
  with an ancestry side-panel — the same shape as witr's real bubbletea TUI.
- **In 17 languages.** The playground's own text (the page, the tutorial, the
  help list and its notes) follows the browser's language, with a picker in
  the top bar. What a real machine prints stays in English. See
  [Translations](#translations).

## Fidelity

The whole point is that the playground never lies about what witr prints.

- `js/engine.js` is a faithful port of witr's output layer
  (`internal/output/*.go`), its app routing (`internal/app/app.go`, and
  `internal/app/all.go` for `witr all`), and its lookups as they answer on
  Linux for a user who isn't root, with one deliberate exception: every
  process's ports and open files are visible, as root would see them, so each
  story can be traced to its owner.
- `js/ending.js` is the same for what isn't running: `witr down`, and a lookup
  of something that has ended. A world's `endings` are what the system would
  have on record of it.
- `fixtures/gen/` is a small Go program that renders **golden fixtures with
  witr's own code** for both worlds: text, colour and `--json` for every view,
  `witr all`, and exit codes. Help texts and usage errors come from running
  witr itself. `scripts/check-fixtures.mjs` types each fixture's command line
  into the playground's shell, on the same world with a pinned clock, and
  asserts the same bytes and the same exit code. CI runs this on every change:
  if the playground drifts from witr, the build fails.

## Run it locally

Any static file server works (ES modules need `http://`, not `file://`):

```bash
cd docs
python3 -m http.server 8099
# open http://localhost:8099/
```

## Project layout

```
docs/
  index.html            page shell
  css/styles.css        terminal-first theme (dark + light)
  js/
    analytics.js        optional GoatCounter wrapper (no-ops when blocked)
    i18n.js             the playground's own text in the visitor's language
    ansi.js             ANSI escape → HTML
    engine.js           faithful witr output engine  ← fidelity-critical
    parser.js           witr command-line parser
    shell.js            command routing + flavour commands
    ending.js           what isn't running: `witr down`, and a lookup of it
    hint.js             suggested commands after a lookup that finds nothing
    terminal.js         dependency-free terminal widget
    map.js              three.js process constellation, loaded when its view opens
    tree.js             the same view as an indented process tree
    tui.js              interactive TUI dashboard
    tui-help.js         the keys that `?` shows in it
    tutorial.js         mission definitions + progression
    app.js              wires it all together
  locales/              translations, one <code>.json per language
  worlds/               the simulated machines (single source of truth)
    webbox.json         production box
    devbox.json         dev laptop
  fixtures/             golden output rendered with witr's own code
    gen/main.go         generator (build-tagged: `-tags fixtures`)
  scripts/
    check-fixtures.mjs  playground ⇄ golden fixture diff
    check-i18n.mjs      translations ⇄ the English in the source
    check-preload.mjs   the modules index.html preloads ⇄ those js/app.js imports
    readme-images/      draws the pictures of witr's README into images/
  vendor/
    three.module.min.js three.js r160 (vendored, MIT)
  cli/                  generated witr man pages + markdown (from `make docs`)
  schema/               generated JSON schemas of the `--json` output (from `make schema`); their addresses are in that output, so don't move them
  install.md            every way to install witr, and how to check, complete and remove it
  images/               the README's pictures, light and dark
  reference.md          the README's details: matching rules, JSON shapes, permissions
  llms.txt              copy of the root llms.txt, made on push to main by update-docs.yml (edit the root one)
  .nojekyll             serve files as-is (no Jekyll processing)
```

## Regenerating fixtures

Regenerate after changing a world file or witr's output format. The generator
is build-tagged, so it never affects the normal `go build ./...`:

```bash
# from the repo root
go run -tags fixtures ./docs/fixtures/gen
node docs/scripts/check-fixtures.mjs
```

Fixtures embed absolute timestamps and a pinned clock (`_meta.json`), so every
regeneration changes the timestamps — that's expected. The check uses the pinned
clock, so it stays deterministic.

## Analytics

The site counts visits and a handful of anonymous events (tutorial started /
completed, tasks resolved, side quests tried, free play entered, scenario
switched, TUI opened, install dialog opened, install command copied, GitHub
star, repo and real-machine links clicked, language picked) via
[GoatCounter](https://www.goatcounter.com/) — cookieless, no identifier stored
in the browser, and the dashboard is public:
<https://witr.goatcounter.com>. `js/analytics.js` is a thin wrapper that
silently no-ops when the counter script is blocked or unavailable, so the
playground never depends on it. A note in the page footer discloses this to
visitors.

## Adding a scenario

1. Add `worlds/<id>.json` (see the schema the existing worlds follow).
2. Add the id to `WORLD_IDS` in `js/app.js` and a card in `index.html`.
3. Optionally add its tutorial to `js/tutorial.js`, and fixtures for it in
   `fixtures/gen/main.go`.

A new module in `js/` needs a `modulepreload` line in `index.html` too, unless
it's loaded only when needed, as `map.js` is:
`node docs/scripts/check-preload.mjs` says when one is missing.

## Translations

The playground's own words are translated: the page, the tutorial (briefings,
tasks, side quests), the welcome and finale, the `help` list and the `[sim]`
notes the shell prints. What a real machine would print stays in English, as
it does there: witr's output, help and errors, the TUI, and the simulated
programs (`ls`, `ps`, `git`, `deploy.sh`). Languages are listed in `LANGS` in
`js/i18n.js`, in the order of the README's language bar.

- **Which language:** `?lang=<code>` in the address, then the visitor's last
  pick (`localStorage`, like the theme), then the browser's languages in order,
  then English. Picking a language reloads the page with `?lang=` set, so the
  link can be shared.
- **The English is the key** (gettext style). Scripts wrap text in
  `t('…')`; `index.html` marks elements `data-i18n` (their text),
  `data-i18n-html` (their HTML) or `data-i18n-attr="title aria-label"`. There's
  no English file: a string with no translation shows in English, so editing
  the English never breaks a language. It just shows in English until it's
  translated again. Placeholders are `{name}`, filled by the caller, which
  escapes HTML.
- **A language** is `locales/<code>.json`:
  `{ "language", "readme", "strings": { "<English>": "<translation>" } }`.
  `readme` is the translated README's install section, where the install
  dialog's "more methods" link goes.
- **Hebrew and Arabic** lay the page out right to left (`<html dir="rtl">`).
  The terminal, the process views, the TUI and every command stay left to
  right. Translated text printed into the terminal goes through `bidi()`,
  which wraps it in a right-to-left isolate so that it reads in order there.
- **Lengths differ by language.** The top bar keeps every button on one line
  and drops its least important parts when it's full (`fitTopbar` in
  `js/app.js`).

Check the translations after changing any text:

```bash
node docs/scripts/check-i18n.mjs                 # errors fail; missing text warns
node docs/scripts/check-i18n.mjs --missing ja    # ja's untranslated English, as JSON
```

It fails on a translation whose `{placeholders}`, HTML tags or `<code>`
commands differ from the English, and on a `readme` link to a missing heading.
English with no translation is a warning, so an English edit never blocks CI.
To translate new text, give a translator the `--missing` list and merge the
result into the language's file, keyed by the exact English.

## The README's pictures

`images/` has the pictures of the repository's README, not of the playground.
They show what witr really prints for `webbox`, so draw them again after a
change to the report, the dashboard or that world. It needs Go and Node.js:

```bash
node docs/scripts/readme-images/draw.mjs
```

The name at the top, `images/witr.svg`, comes from `wordmark.py` beside it.

## Deployment

The playground is served straight from this folder by GitHub Pages. Enable it
once:

**Settings → Pages → Build and deployment → Source: Deploy from a branch →
Branch: `main` / `/docs`.**

Every push to `main` then publishes automatically — no build step, no workflow.
`.nojekyll` is present so files (including `fixtures/_meta.json`) are served
verbatim. CI (`.github/workflows/playground.yml`) only runs the fidelity,
translation and preload checks.

## Credits

[three.js](https://threejs.org/) (r160, MIT) is vendored under `vendor/`. All
other code is part of witr and shares its license.
