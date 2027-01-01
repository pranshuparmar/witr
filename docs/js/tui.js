// tui.js — a DOM rendition of witr's interactive TUI (`witr -i`, internal/tui).
//
// It mirrors the bubbletea dashboard of witr 0.6.0: the purple "witr" badge
// and the five tabs (Processes / Ports / Containers / Locks / Down), each with
// its own search box, sort keys and header clicks; the side panes (the ancestry
// tree beside the process list, a port's owners beside the port list) that
// Tab, ←/→ and h/l move the focus to; the detail view (witr's verbose output
// beside the environment, or a container's runtime view); and the action
// menu, with its confirmations, renice prompt, self-protection and statuses.
// Comments name the Go function each part mirrors.

import { t } from './i18n.js';
import { ansiToHtml } from './ansi.js';
import { chainText, downEndings, endedAt, managerOf, renderEnding } from './ending.js';
import { helpHtml, helpSections } from './tui-help.js';
import { answersOf, cutName, formatBytes, formatStartedAt, goFixed, listeningSocket, matchesExactToken, matching, sourceName } from './engine.js';

const TABS = ['Processes', 'Ports', 'Containers', 'Locks', 'Down'];
const PROCS = 0;
const PORTS = 1;
const CONTAINERS = 2;
const LOCKS = 3;
const DOWN = 4;
// The playground's note under the TUI, in the visitor's language (i18n.t).
const disclaimer = () => `<div class="tui-disclaimer">${t('A simulated recreation for the playground — the real witr TUI may look and behave slightly differently.')}</div>`;
const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

// InitialModel: the search boxes' placeholders, and the renice prompt's.
const PLACEHOLDERS = [
  'Search PID, Name, User, Command...',
  'Search Port, Protocol, Address, State...',
  'Search ID, Name, Runtime, Image, Status, Ports, Command...',
  'Search PID, Process, Type, Mode, Path...',
  'Search Name, State, Source, Command, Reason...',
];
const NICE_PLACEHOLDER = '−20…19';
const SEARCH_LIMIT = 156;
const NICE_LIMIT = 4;

const STATUS_NAV = 'Mode: Navigation (Press / to search, ? for the keys)';
const STATUS_SEARCH = 'Mode: Searching (↑↓ to navigate, Esc/Enter to stop)';
// update.go selfRefusal.
const SELF_REFUSAL = "witr can't act on itself or what it runs under";

const REFRESH_MS = 3000;        // constants.go refreshInterval
const DOUBLE_CLICK_MS = 500;    // constants.go doubleClickThreshold
const OPEN_FILES_CAP = 100;     // data.go openFilesDisplayCap
const CHILD_LIMIT = 10;         // renderTreeContent's children
const WHEEL_ROW_PX = 40;        // wheel travel that moves a list one row

// handleSortKey: each tab's sort keys and the column each picks.
const SORT_KEYS = [
  { c: 'cpu', p: 'pid', n: 'name', m: 'mem', t: 'time', u: 'user' },
  { p: 'port', t: 'proto', n: 'addr', s: 'state' },
  { i: 'id', n: 'name', r: 'runtime', g: 'image', s: 'status' },
  { p: 'pid', n: 'process', t: 'type', m: 'mode', f: 'path' },
  { t: 'ended', n: 'name', s: 'state', r: 'source' },
];
// handle*HeaderClick: the column a click on each header sorts by.
const HEAD_COLS = [
  ['pid', 'user', 'name', 'cpu', 'mem', 'time', ''],
  ['port', 'proto', 'addr', 'state'],
  ['id', 'name', 'runtime', 'image', 'status', '', ''],
  ['pid', 'process', 'type', 'mode', 'path'],
  ['ended', 'name', 'state', 'source', ''],
];
const DEFAULT_SORT = [
  { col: 'mem', desc: true },
  { col: 'port', desc: false },
  { col: 'name', desc: false },
  { col: 'pid', desc: false },
  { col: 'ended', desc: true },
];

// sendSignal's error names the signal as Go's syscall.Signal prints it on Linux.
const SIGNAL_NAMES = { kill: 'killed', term: 'terminated', hangup: 'hangup', interrupt: 'interrupt', pause: 'stopped (signal)', resume: 'continued' };
// actionFooter's confirmation verbs.
const CONFIRM_VERBS = { kill: 'Kill', term: 'Terminate', hangup: 'Send hangup (SIGHUP) to', interrupt: 'Send interrupt (SIGINT, as Ctrl+C) to', pause: 'Pause', resume: 'Resume' };
// actionMenuSelect.
const MENU_KEYS = { k: 'kill', t: 'term', h: 'hangup', i: 'interrupt', p: 'pause', r: 'resume', n: 'nice' };
// Programs that a hangup or an interrupt doesn't end: a systemd manager reads
// its settings again, and an interactive shell ignores Ctrl+C.
const SURVIVES = { hangup: new Set(['systemd']), interrupt: new Set(['bash', 'zsh', 'fish', 'sh']) };
// isPortForwarder / DockerProxyProto: processes that only publish a container's port.
const PORT_FORWARDERS = new Set(['docker-proxy', 'com.docker.backend', 'vpnkit', 'gvproxy', 'rootlessport', 'slirp4netns']);
// source.Notes' health notes, which a stopped process's warning replaces.
const HEALTH_NOTES = ['over 2h of CPU time used', 'over 1 GB of memory in use'];
const STOPPED_WARNING = 'Process is stopped (T state)';

export class TUI {
  constructor(rootEl) {
    this.root = rootEl;
    this.root.setAttribute('tabindex', '-1');
    this.open = false;
    this.version = '';
    this.shell = null;     // the visitor's shell: selfPids, signalError
    this.onClose = null;
    this.onKill = null;    // (pid) => { removed, adopted }: the process exits
    this.onChange = null;  // a process changed in place (paused, resumed)
    this._scroll = {};
    this._cw = 0;
    this._lastClick = { t: 0, key: '' };
    this._wheelAcc = 0;
    this._tick = null;
    this._keyHandler = (e) => this._onKey(e);
    this._pasteHandler = (e) => this._onPaste(e);
    this.root.addEventListener('click', (e) => this._onClick(e));
    this.root.addEventListener('wheel', (e) => this._onWheel(e), { passive: false });
    this.root.addEventListener('scroll', (e) => this._onScroll(e), true);
    this._reset();
  }

  // InitialModel: every run starts on the process list, sorted by memory.
  _reset() {
    this.state = 'list';          // 'list' | 'detail'
    this.tab = PROCS;
    this.listFocus = 'main';      // 'main' | 'side'
    this.detailFocus = 'detail';  // 'detail' | 'env'
    this.inputs = TABS.map(() => newInput(SEARCH_LIMIT));
    this.sort = DEFAULT_SORT.map((s) => ({ ...s }));
    this.selPid = null;           // the process list's selection
    this.cursor = TABS.map(() => 0);   // the other tables' cursors
    this.selKey = TABS.map(() => null);
    this.ownerKey = '';
    this.ownerCursor = 0;
    this.ownerPid = null;
    this.treeTarget = null;
    this.treeCursor = 0;
    this.treePid = null;
    this.showAllPorts = false;
    this.showAllFiles = false;
    this.exactName = false;
    this.namedPid = null;
    this.exactPort = false;
    this.exactFile = false;
    this.fileArg = '';            // the file exactFile means, as given
    this.procIdx = 0;             // the process list's cursor row, kept when its process goes
    this.statusMsg = '';
    this.doneMsg = '';            // the last status that says what was done
    this.helpOpen = false;
    this.detail = null;
    this.actionMenuOpen = false;
    this.pendingAction = null;    // 'kill' | 'term' | 'pause' | 'resume' | 'nice'
    this.actionTarget = null;
    this.reniceInput = newInput(NICE_LIMIT);
    this._center = false;
    this._revealTree = false;
    this._scroll = {};
  }

  // Start: opts.targets and opts.exact are witr -i's (withTargets).
  show(world, engine, version, opts = {}) {
    this.world = world;
    this.engine = engine;
    if (version) this.version = version;
    this._reset();
    this._withTargets(opts.targets || [], !!opts.exact, opts.cwd);
    this.open = true;
    this._cw = 0;
    this.root.classList.add('tui-open');
    this.root.setAttribute('aria-hidden', 'false');
    // The keyboard is the TUI's now: nothing typed may reach the terminal's
    // prompt behind it.
    const active = document.activeElement;
    if (active && active !== document.body && active.blur) active.blur();
    this.root.focus({ preventScroll: true });
    document.addEventListener('keydown', this._keyHandler, true);
    document.addEventListener('paste', this._pasteHandler, true);
    this.render();
    this._tick = setInterval(() => this._onTick(), REFRESH_MS);
  }

  close() {
    if (!this.open) return;
    this.open = false;
    this.root.classList.remove('tui-open');
    this.root.setAttribute('aria-hidden', 'true');
    this.root.innerHTML = '';
    document.removeEventListener('keydown', this._keyHandler, true);
    document.removeEventListener('paste', this._pasteHandler, true);
    if (this._tick) clearInterval(this._tick);
    this._tick = null;
    if (this.onClose) this.onClose();
  }

  // _namedProcess mirrors namedProcess: the process `witr -i <name>` opens
  // on, the one `witr <name>` explains, or null.
  _namedProcess(rows, name) {
    const found = this.engine.findName(name);
    const answers = answersOf(found);
    const pick = new Map((answers.length > 0 ? answers : matching(found)).map((f) => [f.pid, f]));
    const listed = rows.filter((p) => pick.has(p.pid)).map((p) => pick.get(p.pid));
    if (listed.length === 0) listed.push(...pick.values()); // a service's, whose program is called something else
    if (listed.length === 0) return null;
    return this.engine.groupFound(listed, name)[0].pid;
  }

  // withTargets: the first target of each type picks the tab, the search and
  // the selection the TUI opens on; the status line names the ones in other
  // tabs and any others.
  _withTargets(targets, exact, cwd) {
    const opened = [];
    const skipped = [];
    let initialPid = 0;
    let initialName = '';
    for (const t of targets) {
      const value = String(t.value);
      let used = false;
      const opensIn = (tab) => { opened.push({ t, tab }); used = true; };
      switch (t.type) {
        case 'pid': {
          const pid = atoi(value);
          if (pid !== null && initialPid === 0) { initialPid = pid; opensIn(PROCS); }
          break;
        }
        case 'name': {
          const name = value.trim();
          if (name === '') used = true;
          else if (this.inputs[PROCS].value === '') {
            setInputValue(this.inputs[PROCS], name);
            this.exactName = exact;
            initialName = name;
            opensIn(PROCS);
          }
          break;
        }
        case 'port':
          if (this.inputs[PORTS].value === '') {
            // The port as the CLI reads it: "080" and "+80" are port 80.
            let port = value.trim();
            const n = atoi(port);
            if (n !== null) port = String(n);
            setInputValue(this.inputs[PORTS], port);
            this.exactPort = true;
            this.tab = PORTS;
            opensIn(PORTS);
          }
          break;
        case 'container':
          if (this.inputs[CONTAINERS].value === '') {
            setInputValue(this.inputs[CONTAINERS], value);
            this.tab = CONTAINERS;
            opensIn(CONTAINERS);
          }
          break;
        case 'file':
          // The file's holders, as --file finds them (fileHolders).
          if (this.inputs[LOCKS].value === '') {
            this.fileArg = this.engine.resolveFile(value, cwd).abs;
            setInputValue(this.inputs[LOCKS], this.fileArg);
            this.exactFile = true;
            this.showAllFiles = true;
            this.tab = LOCKS;
            opensIn(LOCKS);
          }
          break;
        default: break;
      }
      if (!used) skipped.push(`${t.type} ${value}`);
    }

    // handleProcessList: the first list opens on the PID, or else on a
    // process of the name, centred.
    const rows = this._procRows();
    // notShown: why the list can't open on the PID.
    let missing = '';
    if (initialPid > 0 && !rows.some((p) => p.pid === initialPid)) {
      missing = this.engine.procByPid.has(initialPid)
        ? `process ${initialPid} doesn't match the search`
        : `process ${initialPid} does not exist`;
    }
    let pid = initialPid > 0 && !missing ? initialPid : null;
    if (initialName && pid == null) {
      pid = this._namedProcess(rows, initialName);
      // namedPID: a container's program, which only the container's conmon
      // names, or a service's is listed until the search is edited.
      if (pid != null && !rows.some((p) => p.pid === pid)) this.namedPid = pid;
    }
    if (pid != null) {
      this.selPid = pid;
      this._center = true;
    }

    // targetNotes.status.
    const parts = missing ? [missing] : [];
    const elsewhere = opened.filter((o) => o.tab !== this.tab && !(missing && o.t.type === 'pid'));
    if (elsewhere.length) parts.push('In other tabs: ' + elsewhere.map((o) => `${o.t.type} ${o.t.value} (${TABS[o.tab]})`).join(', '));
    if (skipped.length) parts.push('Interactive mode shows one target of each type; not shown: ' + skipped.join(', '));
    if (parts.length) this.statusMsg = parts.join(' | ');
  }

  // ---- data ------------------------------------------------------------

  _proc(pid) { return this.engine.procByPid.get(pid); }

  // sortProcesses + filterProcesses.
  _procRows() {
    const { col, desc } = this.sort[PROCS];
    const key = (p) => {
      switch (col) {
        case 'pid': return p.pid;
        case 'name': return (p.command || '').toLowerCase();
        case 'user': return (p.user || '').toLowerCase();
        case 'cpu': return p.cpuPercent || 0;
        case 'time': return p.startedAgo == null ? -Infinity : -p.startedAgo;
        default: return rss(p);
      }
    };
    const list = [...this.world.processes].sort((a, b) => {
      const n = cmp(key(a), key(b)) || cmp(a.pid, b.pid);
      return desc ? -n : n;
    });
    const filter = this.inputs[PROCS].value.toLowerCase();
    if (!filter) return list;
    const matches = this.exactName ? this._exactMatch(filter) : (p) => processMatches(p, searchWords(filter));
    return list.filter((p) => matches(p) || p.pid === this.namedPid);
  }

  // exactMatch: witr -x's choice, by name (whole, or as ps shows it cut), or
  // when no process has the name, by a whole command-line argument, witr's
  // own ancestors left out.
  _exactMatch(name) {
    const named = (p) => { const c = (p.command || '').toLowerCase(); return c === name || cutName(c) === name; };
    if (this.world.processes.some(named)) return named;
    const { skip, nameOnly } = this.engine.callerChain();
    return (p) => !skip.has(p.pid) && !nameOnly.has(p.pid) && matchesExactToken((p.cmdline || '').toLowerCase(), name);
  }

  // ListOpenPorts, sorted (sortPorts): one entry per socket.
  _sortedPorts() {
    const out = [];
    for (const p of this.world.processes) {
      for (const s of p.sockets || []) {
        if (s.ownNetwork) continue; // another network's port, not this machine's
        out.push({ pid: p.pid, port: s.port, protocol: protocolOf(s), address: s.address || '', state: s.state || '', remotePort: s.remotePort || 0 });
      }
    }
    const { col, desc } = this.sort[PORTS];
    return out.sort((a, b) => {
      const n = comparePorts(a, b, col);
      return desc ? -n : n;
    });
  }

  // showsAllSockets: every socket when `a` is on, or for an exact port with
  // no listener, as --port finds it; otherwise the listeners only.
  _showsAllSockets() {
    if (this.showAllPorts) return true;
    if (!this.exactPort) return false;
    const want = this.inputs[PORTS].value.trim();
    return !this._sortedPorts().some((p) => String(p.port) === want && listeningSocket(p));
  }

  // updatePortTable: listening (or open UDP) ports unless `a` shows all,
  // one row per port, protocol, address and state.
  _portRows() {
    const filter = this.inputs[PORTS].value;
    const words = searchWords(filter);
    const showAll = this._showsAllSockets();
    const seen = new Set();
    const rows = [];
    for (const p of this._sortedPorts()) {
      if (filter) {
        const match = this.exactPort
          ? String(p.port) === filter
          : hasWords(words, p.port, p.protocol, p.address, p.state);
        if (!match) continue;
      }
      if (!showAll && !listeningSocket(p)) continue;
      const key = `${p.port}|${p.protocol}|${p.address}|${p.state}`;
      if (seen.has(key)) continue;
      seen.add(key);
      rows.push({ ...p, key });
    }
    return rows;
  }

  // updatePortDetails: the selected port's owners. A refresh keeps the
  // selected owner of the same port; another port starts at its first.
  _owners(row) {
    if (!row) { this.ownerKey = ''; return []; }
    const owners = [];
    const seen = new Set();
    const showAll = this._showsAllSockets();
    for (const p of this._sortedPorts()) {
      if (!showAll && !listeningSocket(p)) continue;
      if (p.port !== row.port || p.protocol !== row.protocol || p.address !== row.address || p.state !== row.state) continue;
      if (seen.has(p.pid)) continue;
      seen.add(p.pid);
      const proc = this._proc(p.pid);
      owners.push(proc
        ? { pid: p.pid, user: proc.user || '', command: proc.command || '', cmdline: proc.cmdline || '' }
        : { pid: p.pid, user: '???', command: '???', cmdline: '???' });
    }
    if (row.key !== this.ownerKey) {
      this.ownerKey = row.key;
      this.ownerCursor = 0;
    } else {
      const i = owners.findIndex((o) => o.pid === this.ownerPid);
      this.ownerCursor = i >= 0 ? i : clamp(this.ownerCursor, 0, Math.max(0, owners.length - 1));
    }
    this.ownerPid = owners[this.ownerCursor] ? owners[this.ownerCursor].pid : null;
    return owners;
  }

  // sortContainers + updateContainerTable.
  _containerRows() {
    const { col, desc } = this.sort[CONTAINERS];
    const lower = (s) => (s || '').toLowerCase();
    const list = [...(this.world.containers || [])].sort((a, b) => {
      let n = 0;
      if (col === 'id') n = cmp(a.id || '', b.id || '');
      else if (col === 'runtime') n = cmp(lower(a.runtime), lower(b.runtime));
      else if (col === 'image') n = cmp(lower(a.image), lower(b.image));
      else if (col === 'status') n = cmp(lower(a.status), lower(b.status));
      n = n || cmp(lower(a.name), lower(b.name)) || cmp(a.id || '', b.id || '');
      return desc ? -n : n;
    });
    const words = searchWords(this.inputs[CONTAINERS].value);
    return list
      .filter((c) => hasWords(words, c.id, c.name, c.runtime, c.image, c.status, c.ports, c.command))
      .map((c) => ({ c, key: shortId(c.id) }));
  }

  // refreshLocks + sortLocks + updateLockTable. With `a` the locks are joined
  // by every open file (ListAllOpenFiles), shown up to a cap until searched.
  // The Locks tab's rows, how many there are in all, and the note under them.
  _lockData() {
    let locks = [...(this.world.locks || [])];
    if (this.showAllFiles) locks = mergeLocksAndOpenFiles(locks, [...programFiles(this.world.processes || []), ...(this.world.openFiles || [])]);
    let note = '';
    if (this.exactFile) [locks, note] = this._fileHolders(locks);
    const { col, desc } = this.sort[LOCKS];
    locks.sort((a, b) => {
      let n = 0;
      if (col === 'process') n = cmp((a.process || '').toLowerCase(), (b.process || '').toLowerCase());
      else if (col === 'type') n = cmp(a.type || '', b.type || '');
      else if (col === 'mode') n = cmp(a.mode || '', b.mode || '');
      else if (col === 'path') n = cmp(a.path || '', b.path || '');
      n = n || cmp(a.pid, b.pid) || cmp(a.path || '', b.path || '') || cmp(a.type || '', b.type || '') || cmp(a.mode || '', b.mode || '');
      return desc ? -n : n;
    });
    const words = this.exactFile ? [] : searchWords(this.inputs[LOCKS].value);
    const limit = this.showAllFiles && !words.length && !this.exactFile ? OPEN_FILES_CAP : 0;
    const rows = [];
    let total = 0;
    for (const l of locks) {
      if (!hasWords(words, l.pid, l.process, l.type, l.mode, l.path)) continue;
      total++;
      if (limit && rows.length >= limit) continue;
      rows.push({ l, key: `${l.pid}|${l.process}|${l.type}|${l.mode}|${l.path}` });
    }
    return { rows, total, note };
  }

  // fileHolders: the processes holding the file witr -i -f was given, as
  // --file finds them, each with its own rows for the file, or a plain one,
  // and why there are none.
  _fileHolders(locks) {
    const { pids, error } = this.engine.resolveFile(this.fileArg);
    const rows = pids.flatMap((pid) => {
      const own = locks.filter((l) => l.pid === pid && l.path === this.fileArg);
      if (own.length || !this.showAllFiles) return own;
      return [{ pid, process: this._proc(pid)?.command || '', type: 'OPEN', mode: '', path: this.fileArg }];
    });
    return [rows, error];
  }

  // sortDown + updateDownTable: what `witr down` lists.
  _downRows() {
    const { col, desc } = this.sort[DOWN];
    const list = [...downEndings(this.engine)].sort((a, b) => {
      let n = 0;
      if (col === 'ended') n = b.endedAgo - a.endedAgo;
      else if (col === 'state') n = cmp(a.state, b.state);
      else if (col === 'source') n = cmp(managerOf(a), managerOf(b));
      n = n || cmp(a.name.toLowerCase(), b.name.toLowerCase()) || cmp(a.pid || 0, b.pid || 0);
      return desc ? -n : n;
    });
    const words = searchWords(this.inputs[DOWN].value);
    return list
      .filter((e) => hasWords(words, e.name, e.description, e.state, managerOf(e), e.cmdline, chainText(e)))
      .map((e) => ({ e, key: `${e.type}|${e.name}|${e.pid}|${e.endedAgo}` }));
  }

  _rows(t) {
    switch (t) {
      case DOWN: return this._downRows();
      case PORTS: return this._portRows();
      case CONTAINERS: return this._containerRows();
      case LOCKS: return this._lockData().rows;
      default: return this._procRows();
    }
  }

  // The selected row of tab t. The process list keeps its process selected
  // across refreshes and re-sorts, and when it's gone the cursor stays where
  // it was (handleProcessList); the other tables keep their row by its
  // cells, the same one of rows that are alike, or the cursor stays where it
  // was (setRowsKeepingSelection).
  _cursorOf(t, rows) {
    if (!rows.length) {
      if (t === PROCS) this.selPid = null;
      else { this.cursor[t] = 0; this.selKey[t] = null; }
      return -1;
    }
    if (t === PROCS) {
      let i = rows.findIndex((p) => p.pid === this.selPid);
      if (i < 0) i = this.selPid == null ? 0 : clamp(this.procIdx, 0, rows.length - 1);
      this.selPid = rows[i].pid;
      this.procIdx = i;
      return i;
    }
    let i = this.selKey[t] == null ? -1 : this.cursor[t] < rows.length && rows[this.cursor[t]].key === this.selKey[t] ? this.cursor[t] : rows.findIndex((r) => r.key === this.selKey[t]);
    if (i < 0) i = clamp(this.cursor[t], 0, rows.length - 1);
    this.cursor[t] = i;
    this.selKey[t] = rows[i].key;
    return i;
  }

  _setCursor(t, rows, i) {
    if (!rows[i]) return;
    if (t === PROCS) { this.selPid = rows[i].pid; this.procIdx = i; }
    else { this.cursor[t] = i; this.selKey[t] = rows[i].key; }
  }

  _selectedProc() {
    const rows = this._procRows();
    const i = this._cursorOf(PROCS, rows);
    return i >= 0 ? rows[i] : null;
  }

  _selectedPort() {
    const rows = this._portRows();
    const i = this._cursorOf(PORTS, rows);
    return i >= 0 ? rows[i] : null;
  }

  // fetchTree + updateTreeViewport: the ancestry and first children of the
  // selected process. A refresh keeps the tree cursor on its process; another
  // process's tree starts on that process, scrolled to the top.
  _tree(sel) {
    if (!sel) { this.treeTarget = null; return null; }
    const ancestry = this.engine.ancestryOf(sel);
    const children = this.engine.childrenOf(sel.pid);
    const pids = [...ancestry.map((p) => p.pid), ...children.slice(0, CHILD_LIMIT).map((c) => c.pid)];
    let i = this.treeTarget === sel.pid ? pids.indexOf(this.treePid) : -1;
    if (this.treeTarget !== sel.pid) {
      this.treeTarget = sel.pid;
      this._scroll.tree = 0;
      this._revealTree = true;
    }
    if (i < 0) i = Math.max(0, ancestry.length - 1);
    this.treeCursor = i;
    this.treePid = pids[i];
    return { sel, ancestry, children, pids };
  }

  // ---- keys ------------------------------------------------------------

  // handleKey. Every key clears a transient status; Ctrl+C quits from
  // anywhere; an open action menu or prompt takes every other key.
  _onKey(e) {
    if (!this.open) return;
    e.stopPropagation();
    if (e.metaKey) return; // the browser's own shortcuts (copy, reload)
    const k = keyName(e);
    if (!k) return;
    // Ctrl+V (and Ctrl+Shift+V) pastes where there's no Cmd key: left to the
    // browser, it arrives as a paste event (_onPaste), as the real TUI's
    // terminal sends it.
    if (k === 'ctrl+v') return;
    e.preventDefault();
    if (this.helpOpen && k !== 'ctrl+c') { this._helpKey(k); this.render(); return; }
    this.statusMsg = '';
    if (k === 'ctrl+c') { this.close(); return; }
    if (this._acting()) this._actionKey(k);
    else if (k === 'up' || k === 'down') this._pressArrows(k === 'up' ? -1 : 1);
    else if (/^[1-5]$/.test(k) && !this._searchFocused()) this._switchTab(+k - 1);
    else if (k === '?' && (this.state === 'detail' || !this._searchFocused())) { this.helpOpen = true; this._scroll.help = 0; }
    else if (this.state === 'list') this._listKey(k);
    else this._detailKey(k);
    if (this.open) this.render();
  }

  // handleHelpKey: the help scrolls, closes, or gives way to a tab.
  _helpKey(k) {
    if (['?', 'esc', 'q', 'Q', 'enter', 'backspace'].includes(k)) this.helpOpen = false;
    else if (/^[1-5]$/.test(k)) { this.helpOpen = false; this._switchTab(+k - 1); }
    else if (k === 'home' || k === 'g') this._scroll.help = 0;
    else if (k === 'end' || k === 'G') this._scroll.help = 1e6;
    else this._scrollPane('help', k);
  }

  // handlePaste: a paste types into the renice prompt or the search box that
  // has the keyboard.
  _onPaste(e) {
    if (!this.open) return;
    e.stopPropagation();
    e.preventDefault();
    const text = (e.clipboardData && e.clipboardData.getData('text')) || '';
    this.statusMsg = '';
    if (this._acting()) {
      if (this.pendingAction === 'nice') insertText(this.reniceInput, text);
    } else if (this.state === 'list' && this.inputs[this.tab].focus) {
      const before = this.inputs[this.tab].value;
      insertText(this.inputs[this.tab], text);
      if (this.inputs[this.tab].value !== before) this._searchEdited();
    }
    this.render();
  }

  _onTick() {
    // handleTick: the list refreshes, unless a menu or the search is open.
    if (!this.open || this.state !== 'list' || this._acting() || this._searchFocused()) return;
    this.render();
  }

  // pressArrows: the arrows move the focused list's selection (leaving the
  // search box), or scroll the focused detail pane.
  _pressArrows(step) {
    if (this.state === 'list') {
      this.inputs[this.tab].focus = false;
      this._moveSelection(step);
    } else {
      this._scrollPane(this._detailPane(), step < 0 ? 'up' : 'down');
    }
  }

  // moveSelection.
  _moveSelection(steps) {
    if (this.listFocus === 'main' || this.tab >= CONTAINERS) this._moveCursor(this.tab, steps);
    else if (this.tab === PORTS) this._moveOwner(steps);
    else this._stepTree(steps);
  }

  _moveCursor(t, d) {
    const rows = this._rows(t);
    if (!rows.length) return;
    const cur = Math.max(0, this._cursorOf(t, rows));
    const i = d === 'top' ? 0 : d === 'bottom' ? rows.length - 1 : cur + d;
    this._setCursor(t, rows, clamp(i, 0, rows.length - 1));
  }

  _moveOwner(d) {
    const owners = this._owners(this._selectedPort());
    if (!owners.length) return;
    const i = d === 'top' ? 0 : d === 'bottom' ? owners.length - 1 : this.ownerCursor + d;
    this.ownerCursor = clamp(i, 0, owners.length - 1);
    this.ownerPid = owners[this.ownerCursor].pid;
  }

  // stepTree: the highlight moves from process to process; past the last one
  // the pane scrolls on through the command below, and back up before the
  // highlight moves again.
  _stepTree(steps) {
    const tree = this._tree(this._selectedProc());
    if (!tree) return;
    const box = this.root.querySelector('[data-scroll="tree"]');
    const lh = box ? lineHeight(box) : 0;
    const max = box ? box.scrollHeight - box.clientHeight : 0;
    let top = this._scroll.tree || 0;
    for (; steps > 0; steps--) {
      if (this.treeCursor < tree.pids.length - 1) { this.treeCursor++; this._revealTree = true; }
      else top = Math.min(max, top + lh);
    }
    for (; steps < 0; steps++) {
      if (box && top > this._treeEnd(box)) top = Math.max(0, top - lh);
      else if (this.treeCursor > 0) { this.treeCursor--; this._revealTree = true; }
    }
    this._scroll.tree = top;
    this.treePid = tree.pids[this.treeCursor];
  }

  // treeEnd: the tree pane's offset with the tree's last line at its foot.
  _treeEnd(box) {
    const lines = box.querySelectorAll('.tui-tl');
    const last = lines[lines.length - 1];
    return last ? Math.max(0, last.offsetTop + last.offsetHeight - box.clientHeight) : 0;
  }

  // handleListKey.
  _listKey(k) {
    // handleListFilterInput: the focused search box takes the keys; Enter
    // and Esc leave it.
    const inp = this.inputs[this.tab];
    if (inp.focus) {
      if (k === 'enter' || k === 'esc') inp.focus = false;
      else {
        // A key that only moves the box's cursor leaves the search as it is.
        const before = inp.value;
        applyInputKey(inp, k);
        if (inp.value !== before) this._searchEdited();
      }
      return;
    }
    if (k === '/') { inp.focus = true; return; }

    switch (k) {
      case 'q': case 'Q': case 'esc':
        this.close();
        return;
      case 'enter':
        this._listEnter();
        return;
      // Focus switching, on the tabs with a side pane.
      case 'tab': case 'shift+tab': case 'right': case 'left': case 'l': case 'L': case 'h': case 'H':
        if (this.tab === PROCS || this.tab === PORTS) this.listFocus = this.listFocus === 'main' ? 'side' : 'main';
        return;
      // Process actions / Toggle All Ports / Toggle Open Files.
      case 'a': case 'A':
        if (this.tab === PROCS && this.listFocus === 'main') {
          const p = this._selectedProc();
          if (p) this._openActionMenu(p);
          return;
        }
        if (this.tab === PORTS) { this.showAllPorts = !this.showAllPorts; return; }
        if (this.tab === LOCKS) {
          this.showAllFiles = !this.showAllFiles;
          this.cursor[LOCKS] = 0;
          this.selKey[LOCKS] = null;
          return;
        }
        break;
      default: {
        const col = k.length === 1 ? SORT_KEYS[this.tab][k.toLowerCase()] : null;
        if (col) { this._setSort(this.tab, col); return; }
      }
    }
    this._navKey(k);
  }

  _listEnter() {
    if (this.tab === LOCKS) {
      const rows = this._rows(LOCKS);
      const r = rows[this._cursorOf(LOCKS, rows)];
      if (r && r.l.pid > 0) this._openProcess(r.l.pid);
      return;
    }
    if (this.tab === DOWN) {
      const rows = this._rows(DOWN);
      const r = rows[this._cursorOf(DOWN, rows)];
      if (r) this._openDown(r.e);
      return;
    }
    if (this.tab === CONTAINERS) {
      const rows = this._rows(CONTAINERS);
      const r = rows[this._cursorOf(CONTAINERS, rows)];
      if (r) this._openContainer(r.c);
      return;
    }
    if (this.tab === PROCS) {
      if (this.listFocus === 'main') {
        const p = this._selectedProc();
        if (p && p.pid > 0) this._openProcess(p.pid);
      } else {
        const tree = this._tree(this._selectedProc());
        const pid = tree ? tree.pids[this.treeCursor] : 0;
        if (pid > 0) this._openProcess(pid);
      }
      return;
    }
    if (this.listFocus === 'main') this._openPort();
    else this._openPortOwner();
  }

  // handleListNavKey: the focused table's keys (bubbles' table KeyMap), or
  // the tree pane's cursor (j/k) and viewport keys.
  _navKey(k) {
    if (this.listFocus === 'main' || this.tab >= CONTAINERS) {
      const d = tableMove(k, this._pageRows(`list-${this.tab}`));
      if (d != null) this._moveCursor(this.tab, d);
    } else if (this.tab === PORTS) {
      const d = tableMove(k, this._pageRows('owners'));
      if (d != null) this._moveOwner(d);
    } else if (k === 'k' || k === 'j') {
      this._stepTree(k === 'k' ? -1 : 1);
    } else {
      this._scrollPane('tree', k);
    }
  }

  // editSearch: the list is filtered by the new text, from its first row.
  _searchEdited() {
    if (this.tab === PROCS) {
      this.exactName = false;
      this.namedPid = null;
      const rows = this._procRows();
      this.selPid = rows.length ? rows[0].pid : null;
      return;
    }
    if (this.tab === PORTS) this.exactPort = false;
    if (this.tab === LOCKS) this.exactFile = false;
    this.cursor[this.tab] = 0;
    this.selKey[this.tab] = null;
  }

  // handleSortKey / handle*HeaderClick: a new column sorts descending on
  // Processes and ascending elsewhere; the same column again reverses it.
  _setSort(t, col) {
    const s = this.sort[t];
    if (s.col === col) s.desc = !s.desc;
    else { s.col = col; s.desc = t === PROCS || col === 'ended'; }
  }

  // handleDetailKey.
  _detailKey(k) {
    const d = this.detail;
    switch (k) {
      case 'esc': case 'q': case 'Q': case 'backspace':
        this.state = 'list';
        this.detail = null;
        this.detailFocus = 'detail';
        return;
      case 'a': case 'A':
        if (d && d.kind === 'process' && d.proc) this._openActionMenu(d.proc);
        return;
      case 'left': case 'h': case 'H':
        this.detailFocus = 'detail';
        return;
      case 'right': case 'l': case 'L':
        // A container's runtime view has no environment pane to focus.
        if (d && d.kind === 'process') this.detailFocus = 'env';
        return;
      case 'tab': case 'shift+tab':
        if (d && d.kind === 'process') this.detailFocus = this.detailFocus === 'detail' ? 'env' : 'detail';
        return;
      default:
        this._scrollPane(this._detailPane(), k);
    }
  }

  _detailPane() {
    return this.detail && this.detail.kind === 'process' && this.detailFocus === 'env' ? 'env' : 'detail';
  }

  // viewport.Update: the keys that scroll a pane.
  _scrollPane(key, k) {
    const box = this.root.querySelector(`[data-scroll="${key}"]`);
    if (!box) return;
    const lh = lineHeight(box);
    const rows = Math.max(1, Math.floor(box.clientHeight / lh));
    const page = rows * lh;
    const half = Math.max(1, Math.floor(rows / 2)) * lh;
    const delta = {
      up: -lh, down: lh, k: -lh, j: lh,
      pgdown: page, space: page, f: page, pgup: -page, b: -page,
      u: -half, 'ctrl+u': -half, d: half, 'ctrl+d': half,
    }[k];
    if (!delta) return;
    this._scroll[key] = clamp((this._scroll[key] || 0) + delta, 0, Math.max(0, box.scrollHeight - box.clientHeight));
  }

  _pageRows(key) {
    const box = this.root.querySelector(`[data-scroll="${key}"]`);
    const row = box && box.querySelector('.tui-r:not(.head)');
    if (!box || !row) return 10;
    const head = box.querySelector('.tui-r.head');
    return Math.max(1, Math.floor((box.clientHeight - (head ? head.offsetHeight : 0)) / row.offsetHeight));
  }

  _searchFocused() { return this.inputs.some((i) => i.focus); }
  _blurSearch() { for (const i of this.inputs) i.focus = false; }

  // switchTab: 1-4 show a tab from a detail view too, closing it.
  _switchTab(t) {
    if (this.state === 'detail') {
      this.state = 'list';
      this.detail = null;
      this.detailFocus = 'detail';
    }
    this._showTab(t);
  }

  // showTab: the tab's main list takes the focus. The lock list is dropped
  // on leaving its tab and read again on coming back, from its first row.
  _showTab(t) {
    if (this.tab === LOCKS && t !== LOCKS) { this.cursor[LOCKS] = 0; this.selKey[LOCKS] = null; }
    this.tab = t;
    this.listFocus = 'main';
  }

  // ---- actions ---------------------------------------------------------

  _acting() { return this.actionMenuOpen || this.pendingAction != null; }

  // isSelf: the visitor's shell and what it runs under.
  _isSelf(t) { return !!(this.shell && this.shell.selfPids().has(t.pid)); }

  // targetChanged: the process exited, or its PID now names another one.
  _targetChanged(t) {
    const cur = this._proc(t.pid);
    return !cur || cur.startedAgo !== t.startedAgo;
  }

  // openActionMenu: the menu acts on a snapshot of p, so it hits that
  // process even if the list re-sorts underneath; witr won't act on itself.
  _openActionMenu(p) {
    if (this._isSelf(p)) { this.statusMsg = SELF_REFUSAL; return; }
    this.actionTarget = snapshot(p);
    this.actionMenuOpen = true;
  }

  // done: what an action did, which isn't drawn as an error.
  _done(msg) { this.statusMsg = msg; this.doneMsg = msg; }

  _statusClass() { return this.statusMsg === this.doneMsg ? 'done' : 'err'; }

  // closeAction.
  _closeAction() {
    this.actionMenuOpen = false;
    this.pendingAction = null;
    this.actionTarget = null;
    this.reniceInput = newInput(NICE_LIMIT);
  }

  // handleActionKey.
  _actionKey(k) {
    const t = this.actionTarget;
    if (!t) { this._closeAction(); return; }
    if (this._isSelf(t)) { this._closeAction(); this.statusMsg = SELF_REFUSAL; return; }

    if (this.pendingAction === 'nice') {
      if (k === 'esc') this._closeAction();
      else if (k === 'enter') this._renice(t);
      else applyInputKey(this.reniceInput, k);
      return;
    }
    if (this.pendingAction) {
      // confirmKey.
      if (k === 'y' || k === 'Y') this._execute(this.pendingAction, t);
      else if (k === 'n' || k === 'N' || k === 'esc') this._closeAction();
      return;
    }
    // actionMenuSelect.
    const pick = k.length === 1 ? MENU_KEYS[k.toLowerCase()] : null;
    if (pick) {
      this.actionMenuOpen = false;
      this.pendingAction = pick;
      if (pick === 'nice') this.reniceInput.focus = true;
    } else if (k === 'esc' || k === 'q' || k === 'Q') {
      this._closeAction();
    }
  }

  // The kernel's answer to a signal or renice from the visitor, who isn't
  // root: Go's errno text, or ''.
  _permissionError(pid) {
    const err = this.shell ? this.shell.signalError(pid) : '';
    if (!err) return '';
    return err === 'No such process' ? 'os: process already finished' : err.toLowerCase();
  }

  // executeAction.
  _execute(action, t) {
    this._closeAction();
    if (this._targetChanged(t)) { this.statusMsg = `PID ${t.pid} changed since selected — refresh and retry`; return; }
    const err = this._permissionError(t.pid);
    if (err) { this.statusMsg = `Error: signal ${SIGNAL_NAMES[action]} to PID ${t.pid} failed: ${err}`; return; }
    const p = this._proc(t.pid);
    // A zombie has exited already. A stopped process holds a signal other than
    // SIGKILL until it's continued, and then dies of it.
    const stopped = p.health === 'stopped';
    const ends = action === 'term' || (SURVIVES[action] && !SURVIVES[action].has(p.command));
    let exits = false;
    if (p.health !== 'zombie') {
      if (action === 'kill') exits = true;
      else if (ends) exits = !stopped;
      else if (action === 'resume') exits = stopped && !!p._termHeld;
    }
    if (ends && stopped && !exits) Object.defineProperty(p, '_termHeld', { value: true, configurable: true, enumerable: false });
    this._done(`Signal sent to ${targetLabel(t)}`);
    if (exits) {
      // refreshDetailAfterAction finds the process gone (exitedError).
      const d = this.detail;
      if (action !== 'kill' && action !== 'term' && this.state === 'detail' && d && d.kind === 'process' && d.pid === t.pid) this._done(`${targetLabel(t)} has exited`);
      this._exit(t.pid);
    } else if (action === 'pause' || action === 'resume') {
      setStopped(p, action === 'pause');
      if (this.onChange) this.onChange();
    }
    if (action === 'kill' || action === 'term' || exits) {
      // The process is gone, so leave its detail view for the list.
      this.state = 'list';
      this.detail = null;
    } else {
      this._refreshDetail(t.pid);
    }
  }

  // The renice prompt's Enter: validateNiceValue, then setNice.
  _renice(t) {
    const { val, err } = validateNiceValue(this.reniceInput.value);
    if (err) {
      this.statusMsg = 'Invalid nice value: ' + err;
    } else if (this._targetChanged(t)) {
      this.statusMsg = `PID ${t.pid} changed since selected — refresh and retry`;
    } else {
      // setpriority: another user's process refuses (EPERM), and without
      // privilege a nice value can only go up (EACCES).
      const p = this._proc(t.pid);
      const perr = this._permissionError(t.pid) || (val < (p.nice || 0) ? 'permission denied' : '');
      if (perr) {
        this.statusMsg = `Renice failed: renice PID ${t.pid} to ${val} failed: ${perr}`;
      } else {
        p.nice = val;
        this._done(`${targetLabel(t)} reniced to ${val}`);
        this._closeAction();
        this._refreshDetail(t.pid);
        return;
      }
    }
    this._closeAction();
  }

  _exit(pid) {
    if (this.onKill) { this.onKill(pid); return; }
    this.world.processes = this.world.processes.filter((p) => p.pid !== pid);
    this.engine.reindex();
  }

  // refreshDetailAfterAction: the open detail view of pid shows the state the
  // action left the process in.
  _refreshDetail(pid) {
    const d = this.detail;
    if (this.state === 'detail' && d && d.kind === 'process' && d.pid === pid) this._loadDetail();
  }

  // ---- detail ----------------------------------------------------------

  // fetchProcessDetail / analyzeDetail; handleError when it's gone.
  _openProcess(pid, target) {
    if (!this._proc(pid)) { this.statusMsg = `Error: process ${pid} does not exist`; return; }
    this._enterDetail({ kind: 'process', pid, target: target || null });
  }

  // fetchContainerDetail: the main process's detail when it's visible here,
  // else the runtime's view of the container.
  _openContainer(c) {
    const pid = this.engine.containerMainPID ? this.engine.containerMainPID(c) : (this._proc(c.pid) ? c.pid : 0);
    this._enterDetail({ kind: pid ? 'process' : 'container', pid, container: c });
  }

  // openDown: the report of what isn't running.
  _openDown(e) { this._enterDetail({ kind: 'ending', ending: e }); }

  // openPort: a port's only owner opens; several get the focus, to pick one.
  _openPort() {
    if (this._owners(this._selectedPort()).length === 1) this._openPortOwner();
    if (this.state !== 'detail') this.listFocus = 'side';
  }

  // openPortOwner / fetchPortOwnerDetail: the container whose port a
  // forwarder publishes, or else the owner analysed for the port, as --port
  // does.
  _openPortOwner() {
    const row = this._selectedPort();
    const owner = this._owners(row)[this.ownerCursor];
    if (!row || !owner) return;
    if (owner.pid > 0) {
      const c = PORT_FORWARDERS.has(owner.command) ? this.engine.resolveContainerByPort(row.port) : null;
      if (c) this._openContainer(c);
      else this._openProcess(owner.pid, { type: 'port', value: String(row.port) });
    }
  }

  // openDetail: the view opens at the top of both panes.
  _enterDetail(d) {
    this.state = 'detail';
    this.detail = d;
    this.detailFocus = 'detail';
    this._scroll.detail = 0;
    this._scroll.env = 0;
    this._loadDetail();
  }

  // The detail view's read (analyzeDetail, fetchContainerDetail) and its
  // render (updateDetailViewport, updateEnvViewport). A process that has
  // exited since keeps what it showed.
  _loadDetail() {
    const d = this.detail;
    const eng = this.engine;
    const flags = { color: true, verbose: true, exact: true };
    let text = '';
    if (d.kind === 'ending') {
      text = renderEnding(eng, d.ending.name, [d.ending], true, true);
    } else if (d.kind === 'container') {
      text = eng.run({ targets: [{ type: 'container', value: d.container.id || d.container.name }], flags }).text;
    } else {
      const proc = this._proc(d.pid);
      if (!proc) return;
      d.proc = snapshot(proc);
      if (d.container) {
        text = eng.run({ targets: [{ type: 'container', value: d.container.id || d.container.name }], flags }).text;
      } else if (d.target && d.target.type === 'port') {
        const port = parseInt(d.target.value, 10);
        const pids = eng.resolvePorts ? eng.resolvePorts(port) : [];
        if (pids.length === 1 && pids[0] === d.pid) {
          text = eng.run({ targets: [d.target], flags }).text;
        } else if (eng.buildResult && eng.socketState && eng.renderStandard) {
          // One of several owners: analysed for the port all the same.
          const r = eng.buildResult(d.pid, { verbose: true, tree: true, target: d.target });
          r.socketInfo = eng.socketState(port);
          text = eng.renderStandard(r, true, true);
        }
      }
      if (!text) text = eng.run({ targets: [{ type: 'pid', value: String(d.pid) }], flags }).text;
      // An environment witr can't read is not an empty one.
      const readable = eng.envReadable ? eng.envReadable(proc) : true;
      d.env = readable ? (proc.env || []) : null;
    }
    d.html = ansiToHtml((text || '').replace(/\n$/, ''));
  }

  // ---- mouse -----------------------------------------------------------

  // handleMouse.
  _onClick(e) {
    if (!this.open) return;
    const el0 = e.target;
    // The backdrop, the disclaimer and the ✕ are the playground's: they close.
    if (el0 === this.root || el0.classList.contains('tui-disclaimer') || el0.closest('[data-close]')) { this.close(); return; }
    if (!el0.closest('.tui-window')) return;
    // An open action menu or prompt must be answered from the keyboard, and
    // the help covers what a click would be on.
    if (this._acting() || this.helpOpen) return;
    this.statusMsg = '';
    const el = el0.closest('[data-act]');
    const act = el ? el.dataset.act : '';
    const i = el && el.dataset.i != null ? +el.dataset.i : -1;
    const now = Date.now();
    const key = `${this.state}:${this.tab}:${act}:${i}`;
    const dbl = i >= 0 && key === this._lastClick.key && now - this._lastClick.t < DOUBLE_CLICK_MS;
    this._lastClick = { t: now, key };

    if (act === 'home') {
      // The "witr" title: back to the process list.
      this._blurSearch();
      this.state = 'list';
      this.detail = null;
      this._showTab(PROCS);
    } else if (this.state === 'detail') {
      // handleDetailMouse: a click picks the pane the keys scroll.
      if (act === 'pane' && this.detail && this.detail.kind === 'process') this.detailFocus = el.dataset.pane;
    } else {
      if (act !== 'input') this._blurSearch();
      switch (act) {
        case 'tab': if (+el.dataset.tab !== this.tab) this._showTab(+el.dataset.tab); break;
        case 'input': this.inputs[this.tab].focus = true; break;
        case 'head': this._headClick(el0); break;
        case 'row': this._rowClick(i, dbl); break;
        case 'owner': this._ownerClick(i, dbl); break;
        case 'tree': this._treeClick(i, dbl); break;
        case 'pane': this.listFocus = el.dataset.pane === 'side' ? 'side' : 'main'; break;
        default: break;
      }
    }
    this.render();
  }

  _headClick(el) {
    this.listFocus = 'main';
    const c = el.closest('[data-col]');
    const col = c ? HEAD_COLS[this.tab][+c.dataset.col] : '';
    if (col) this._setSort(this.tab, col);
  }

  // A click selects the row; a double-click opens it.
  _rowClick(i, dbl) {
    this.listFocus = 'main';
    const rows = this._rows(this.tab);
    const r = rows[i];
    if (!r) return;
    this._setCursor(this.tab, rows, i);
    if (!dbl) return;
    if (this.tab === PROCS && r.pid > 0) this._openProcess(r.pid);
    else if (this.tab === PORTS) this._openPort();
    else if (this.tab === CONTAINERS) this._openContainer(r.c);
    else if (this.tab === LOCKS && r.l.pid > 0) this._openProcess(r.l.pid);
    else if (this.tab === DOWN) this._openDown(r.e);
  }

  _ownerClick(i, dbl) {
    this.listFocus = 'side';
    const owners = this._owners(this._selectedPort());
    if (!owners[i]) return;
    this.ownerCursor = i;
    this.ownerPid = owners[i].pid;
    if (dbl) this._openPortOwner();
  }

  _treeClick(i, dbl) {
    this.listFocus = 'side';
    const tree = this._tree(this._selectedProc());
    if (!tree || tree.pids[i] == null) return;
    this.treeCursor = i;
    this.treePid = tree.pids[i];
    if (dbl && this.treePid > 0) this._openProcess(this.treePid);
  }

  // handleWheel: a wheel turn over a list moves its selection, as the arrow
  // keys do (moveByWheel); the panes scroll as they are.
  _onWheel(e) {
    if (!this.open || !e.target.closest) return;
    if (!e.target.closest('.tui-window')) return;
    if (this._acting()) { e.preventDefault(); return; }
    const pane = e.target.closest('[data-wheel]');
    if (!pane || this.state !== 'list') return;
    e.preventDefault();
    this._wheelAcc += e.deltaMode === 1 ? e.deltaY * 19 : e.deltaY;
    const steps = Math.trunc(this._wheelAcc / WHEEL_ROW_PX);
    if (!steps) return;
    this._wheelAcc -= steps * WHEEL_ROW_PX;
    this.statusMsg = '';
    this._moveCursor(this.tab, steps);
    this.render();
  }

  _onScroll(e) {
    const el = e.target;
    if (!el || !el.dataset || !el.dataset.scroll) return;
    this._scroll[el.dataset.scroll] = el.scrollTop;
    this._updateArrows();
  }

  // ---- render ----------------------------------------------------------

  render() {
    if (!this.open) return;
    const detail = this.state === 'detail' && this.detail;
    const html = this.helpOpen ? this._helpView() : detail ? this._detailView() : this._listView();
    this.root.innerHTML = html + disclaimer();
    this._afterPaint();
  }

  // After drawing: the panes keep their scroll, the tables keep their cursor
  // in view, cells are cut to fit and the scroll arrows are set.
  _afterPaint() {
    const boxes = {};
    this.root.querySelectorAll('[data-scroll]').forEach((box) => {
      boxes[box.dataset.scroll] = box;
      box.scrollTop = this._scroll[box.dataset.scroll] || 0;
    });
    for (const [key, box] of Object.entries(boxes)) {
      const sel = box.classList.contains('tui-rows') && box.querySelector('.tui-r.sel');
      if (!sel) continue;
      const head = box.querySelector('.tui-r.head');
      const top = head ? head.offsetHeight : 0;
      // centerCursor: the target witr -i opened on sits mid-table.
      if (this._center && key.startsWith('list')) box.scrollTop = sel.offsetTop - (box.clientHeight + top) / 2;
      else reveal(box, sel, top);
    }
    this._center = false;
    if (this._revealTree && boxes.tree) {
      // showTreeCursor: the highlighted process in view, the lines above the tree too for the first.
      const line = boxes.tree.querySelector(`[data-act="tree"][data-i="${this.treeCursor}"]`);
      if (line) reveal(boxes.tree, line, 0, this.treeCursor === 0 ? 0 : undefined);
    }
    this._revealTree = false;
    for (const [key, box] of Object.entries(boxes)) this._scroll[key] = box.scrollTop;
    this._fitText();
    this._updateArrows();
  }

  // truncateMiddle and actionTargetLine need the cells' widths in columns.
  _fitText() {
    const cw = this._charWidth();
    if (!cw) return;
    const mids = [...this.root.querySelectorAll('[data-mid]')];
    const widths = mids.map((el) => el.clientWidth);
    mids.forEach((el, i) => { el.textContent = truncateMiddle(el.dataset.mid, Math.floor(widths[i] / cw)); });
    const tl = this.root.querySelector('[data-target-line]');
    if (tl) {
      const width = Math.floor((tl.clientWidth - 8) / cw);
      let line = tl.dataset.base;
      const cmd = tl.dataset.cmd;
      const room = width - [...line].length - 3;
      if (cmd && room >= 10) line += ' · ' + truncateMiddle(cmd, room);
      tl.textContent = truncateMiddle(line, width);
    }
  }

  _charWidth() {
    if (this._cw) return this._cw;
    const win = this.root.querySelector('.tui-window');
    if (!win) return 0;
    const probe = document.createElement('span');
    probe.style.cssText = 'position:absolute;visibility:hidden;white-space:pre';
    probe.textContent = 'M'.repeat(40);
    win.appendChild(probe);
    this._cw = probe.getBoundingClientRect().width / 40;
    probe.remove();
    return this._cw;
  }

  // The ↓/↑/↕ on a pane's title says which way it scrolls.
  _updateArrows() {
    this.root.querySelectorAll('[data-arrows]').forEach((h) => {
      const box = this.root.querySelector(`[data-scroll="${h.dataset.arrows}"]`);
      let arrow = '';
      if (box && box.scrollHeight > box.clientHeight + 1) {
        const atTop = box.scrollTop <= 1;
        const atBottom = box.scrollTop + box.clientHeight >= box.scrollHeight - 1;
        arrow = !atTop && !atBottom ? ' ↕' : !atTop ? ' ↑' : ' ↓';
      }
      h.textContent = h.dataset.base + arrow;
    });
  }

  // viewHelp.
  _helpView() {
    const screen = this.state === 'detail' && this.detail ? this.detail.kind : this.tab;
    return `
      <div class="tui-window" role="dialog" aria-label="witr keys">
        <div class="tui-top">
          <span class="tui-brand">witr</span><span class="tui-pidbadge">Keys</span>
          <button class="tui-x" data-close title="Quit (Ctrl+C)">✕</button>
        </div>
        <div class="tui-spacer"></div>
        <div class="tui-main"><div class="tui-pane tui-pane-full"><div class="tui-body-scroll" data-scroll="help">${helpHtml(helpSections(screen), esc)}</div></div></div>
        <div class="tui-foot">${this._listFooter('?/Esc/q: Close')}</div>
      </div>`;
  }

  // viewList.
  _listView() {
    const t = this.tab;
    const tabs = TABS.map((name, i) =>
      `<span class="tui-tab${i === t ? ' active' : ''}" data-act="tab" data-tab="${i}">${i + 1}. ${name}</span>`).join('');

    let status = STATUS_NAV;
    let statusClass = '';
    if (this.statusMsg) { status = this.statusMsg; statusClass = ` ${this._statusClass()}`; }
    if (this.inputs[t].focus) { status = STATUS_SEARCH; statusClass = ''; }

    let main;
    let footer;
    let above = '';
    if (t === PORTS) {
      const rows = this._portRows();
      main = this._portsView(rows);
      footer = this._listFooter(`Total: ${rows.length} [${this._showsAllSockets() ? 'ALL' : 'LISTEN'}] | p/t/n/s: Sort | a: Toggle All | Esc/q: Quit | Tab: Focus | Up/Down: Scroll`);
    } else if (t === CONTAINERS) {
      const rows = this._containerRows();
      main = this._containersView(rows);
      footer = this._listFooter(`Total: ${rows.length} | Enter: Detail | i/n/r/g/s: Sort | /: Search | Esc/q: Quit | Up/Down: Scroll`);
    } else if (t === LOCKS) {
      const { rows, total, note } = this._lockData();
      main = this._locksView(rows);
      if (note) above = `<div class="tui-note">${esc(note)}</div>`;
      const count = rows.length < total ? `${rows.length} of ${total}` : `Total: ${total}`;
      footer = this._listFooter(`${count} [${this.showAllFiles ? 'OPEN' : 'LOCKED'}] | Enter: Detail | a: Toggle Open Files | p/n/t/m/f: Sort | /: Search | Esc/q: Quit | Up/Down: Scroll`);
    } else if (t === DOWN) {
      const rows = this._downRows();
      main = this._downView(rows);
      if (!downEndings(this.engine).length) above = '<div class="tui-note">Nothing has failed, crashed or been killed since the system started and stayed down.</div>';
      footer = this._listFooter(`Total: ${rows.length} | Enter: Why | t/n/s/r: Sort | /: Search | Esc/q: Quit | Up/Down: Scroll`);
    } else {
      const rows = this._procRows();
      main = this._procsView(rows);
      footer = this._listFooter(`Total: ${rows.length} | Enter: Detail | a: Actions | p/n/u/c/m/t: Sort | Esc/q: Quit | Tab: Focus`);
    }

    let footClass = '';
    if (this._acting() && this.actionTarget) {
      [footClass, footer] = this._actionFooter();
      above = this._actionTargetHtml();
    }

    return `
      <div class="tui-window" role="dialog" aria-label="witr interactive dashboard">
        <div class="tui-top">
          <span class="tui-brand" data-act="home" title="Back to processes">witr</span>${tabs}
          <button class="tui-x" data-close title="Quit (Ctrl+C)">✕</button>
        </div>
        <div class="tui-spacer"></div>
        <div class="tui-status${statusClass}">${esc(status)}</div>
        <div class="tui-input" data-act="input">${inputHtml(this.inputs[t], PLACEHOLDERS[t])}</div>
        <div class="tui-main">${main}</div>
        ${above}
        <div class="tui-foot ${footClass}">${footer}</div>
      </div>`;
  }

  _listFooter(help) {
    return `<span class="tui-help">${esc(help)}</span>${this.version ? `<span class="tui-ver">${esc(this.version)}</span>` : ''}`;
  }

  // A table's header: the sorted column carries its arrow; the focused
  // table's underline is the accent.
  _head(cls, cols, sort, active, act = 'head') {
    const cells = cols.map(([title, col, num], i) => {
      const arrow = col && sort && sort.col === col ? (sort.desc ? ' ↓' : ' ↑') : '';
      return `<span class="${num ? 'tui-c' : ''}" data-col="${i}">${title}${arrow}</span>`;
    }).join('');
    return `<div class="tui-r ${cls} head${active ? ' active' : ''}" data-act="${act}"${act === 'pane' ? ' data-pane="side"' : ''}>${cells}</div>`;
  }

  _procsView(rows) {
    const sel = this._cursorOf(PROCS, rows);
    const now = this.engine.now();
    const total = this.world.memTotalBytes || 8 * 1024 * 1024 * 1024;
    const head = this._head('t-procs', [['PID', 'pid', 1], ['User', 'user'], ['Name', 'name'], ['Avg CPU', 'cpu', 1], ['Mem', 'mem', 1], ['Started', 'time'], ['Command', '']],
      this.sort[PROCS], this.listFocus === 'main');
    const body = rows.map((p, i) => {
      const started = p.startedAgo == null ? '' : fmtStarted(now - p.startedAgo * 1000);
      const mem = `${formatBytes(rss(p))} (${goFixed(rss(p) / total * 100, 1)}%)`;
      return `<div class="tui-r t-procs${i === sel ? ' sel' : ''}" data-act="row" data-i="${i}">` +
        `<span class="tui-num">${p.pid}</span><span>${esc(p.user || '')}</span>${midCell(p.command)}` +
        `<span class="tui-num">${goFixed(p.cpuPercent || 0, 1)}%</span><span class="tui-num">${esc(mem)}</span>` +
        `<span>${esc(started)}</span>${midCell(p.cmdline || '')}</div>`;
    }).join('');
    return `<div class="tui-pane tui-pane-list" data-act="pane" data-pane="main"><div class="tui-rows" data-scroll="list-0" data-wheel>${head}${body}</div></div>` +
      this._treePane(sel >= 0 ? rows[sel] : null);
  }

  // The tree pane (renderTreeContent): the ancestry down to the selected
  // process, its first children, and its command line.
  _treePane(sel) {
    const focus = this.listFocus === 'side';
    const title = sel ? `PID ${sel.pid}` : 'Details';
    let body = '';
    const tree = this._tree(sel);
    if (tree) {
      const { ancestry, children } = tree;
      const line = (html, i) => `<div class="tui-tl"${i != null ? ` data-act="tree" data-i="${i}"` : ''}>${html}</div>`;
      const label = (p) => esc(`${chainName(p)} (pid ${p.pid})`);
      body += `<div class="tui-src"><span class="tui-sec">Source:</span> ${esc(sourceName(this.engine.resolveSource(sel, ancestry)))}</div>`;
      body += line('<span class="tui-sec">Ancestry Tree:</span>');
      if (!ancestry.length) body += line('  <span class="tui-muted">No ancestry found</span>');
      let idx = 0;
      let depth = 0;
      const branch = () => {
        const prefix = depth > 0 ? `${'  '.repeat(depth)}<span class="tui-conn">└─</span> ` : '';
        depth++;
        return prefix;
      };
      ancestry.forEach((p, i) => {
        const gap = parentGap(ancestry, i);
        if (gap) body += line(`${branch()}<span class="tui-muted">${esc(gap)}</span>`);
        const prefix = branch();
        let text = label(p);
        if (idx === this.treeCursor) text = `<span class="tui-hl">${text}</span>`;
        else if (i === ancestry.length - 1) text = `<span class="tui-target">${text}</span>`;
        body += line(prefix + text, idx);
        idx++;
      });
      const base = '  '.repeat(depth);
      for (let i = 0; i < children.length; i++) {
        if (i >= CHILD_LIMIT) {
          body += line(`${base}<span class="tui-conn">└─</span> ... and ${children.length - CHILD_LIMIT} more`);
          break;
        }
        const last = i === children.length - 1;
        let text = label(children[i]);
        if (idx === this.treeCursor) text = `<span class="tui-hl">${text}</span>`;
        body += line(`${base}<span class="tui-conn">${last ? '└─' : '├─'}</span> ${text}`, idx);
        idx++;
      }
      if (sel.cmdline) body += `<div class="tui-cmd">\n<span class="tui-sec">Command:</span>\n${esc(sel.cmdline)}</div>`;
    }
    return `<div class="tui-pane tui-pane-side divider${focus ? ' focus' : ''}" data-act="pane" data-pane="side">` +
      `<div class="tui-hdr${focus ? ' accent' : ''}" data-arrows="tree" data-base="${escAttr(title)}">${esc(title)}</div>` +
      `<div class="tui-side-body" data-scroll="tree">${body}</div></div>`;
  }

  _portsView(rows) {
    const sel = this._cursorOf(PORTS, rows);
    const focus = this.listFocus === 'side';
    const head = this._head('t-ports', [['Port', 'port', 1], ['Protocol', 'proto'], ['Address', 'addr'], ['State', 'state']], this.sort[PORTS], !focus);
    const body = rows.map((r, i) =>
      `<div class="tui-r t-ports${i === sel ? ' sel' : ''}" data-act="row" data-i="${i}">` +
      `<span class="tui-num">${r.port}</span><span>${esc(r.protocol)}</span><span>${esc(r.address)}</span><span>${esc(r.state)}</span></div>`).join('');
    const owners = this._owners(sel >= 0 ? rows[sel] : null);
    const ohead = this._head('t-attached', [['PID', '', 1], ['User'], ['Name'], ['Command']], null, focus, 'pane');
    const obody = owners.map((o, i) =>
      `<div class="tui-r t-attached${i === this.ownerCursor ? ' sel' : ''}" data-act="owner" data-i="${i}">` +
      `<span class="tui-num">${o.pid}</span><span>${esc(o.user)}</span><span>${esc(o.command)}</span><span>${esc(o.cmdline)}</span></div>`).join('');
    return `<div class="tui-pane tui-pane-list" data-act="pane" data-pane="main"><div class="tui-rows" data-scroll="list-1" data-wheel>${head}${body}</div></div>` +
      `<div class="tui-pane tui-pane-portside divider${focus ? ' focus' : ''}" data-act="pane" data-pane="side">` +
      `<div class="tui-hdr${focus ? ' accent' : ''}">Attached Processes</div>` +
      `<div class="tui-rows" data-scroll="owners">${ohead}${obody}</div></div>`;
  }

  _containersView(rows) {
    const sel = this._cursorOf(CONTAINERS, rows);
    const head = this._head('t-containers', [['ID', 'id'], ['Name', 'name'], ['Runtime', 'runtime'], ['Image', 'image'], ['Status', 'status'], ['Ports', ''], ['Command', '']],
      this.sort[CONTAINERS], true);
    const body = rows.map(({ c }, i) =>
      `<div class="tui-r t-containers${i === sel ? ' sel' : ''}" data-act="row" data-i="${i}">` +
      `<span>${esc(shortId(c.id))}</span><span>${esc(c.name || '')}</span><span>${esc(c.runtime || '')}</span>` +
      `${midCell(c.image || '')}<span>${esc(c.status || '')}</span><span>${esc(c.ports || '')}</span>${midCell(c.command || '')}</div>`).join('');
    return `<div class="tui-pane tui-pane-list" data-act="pane" data-pane="main"><div class="tui-rows" data-scroll="list-2" data-wheel>${head}${body}</div></div>`;
  }

  _locksView(rows) {
    const sel = this._cursorOf(LOCKS, rows);
    const head = this._head('t-locks', [['PID', 'pid', 1], ['Process', 'process'], ['Type', 'type'], ['Mode', 'mode'], ['Path', 'path']], this.sort[LOCKS], true);
    const body = rows.map(({ l }, i) =>
      `<div class="tui-r t-locks${i === sel ? ' sel' : ''}" data-act="row" data-i="${i}">` +
      `<span class="tui-num">${l.pid}</span><span>${esc(l.process || '')}</span><span>${esc(l.type || '')}</span>` +
      `<span>${esc(l.mode || '')}</span>${midCell(l.path || '')}</div>`).join('');
    return `<div class="tui-pane tui-pane-list" data-act="pane" data-pane="main"><div class="tui-rows" data-scroll="list-3" data-wheel>${head}${body}</div></div>`;
  }

  _downView(rows) {
    const sel = this._cursorOf(DOWN, rows);
    const now = this.engine.now();
    const head = this._head('t-down', [['Ended', 'ended'], ['Name', 'name'], ['State', 'state'], ['Source', 'source'], ["Why It Isn't Running", '']], this.sort[DOWN], true);
    const body = rows.map(({ e }, i) =>
      `<div class="tui-r t-down${i === sel ? ' sel' : ''}" data-act="row" data-i="${i}">` +
      `<span>${esc(e.endedAgo == null ? '' : formatStartedAt(endedAt(this.engine, e), now)[0])}</span>${midCell(e.name)}<span>${esc(e.state)}</span>` +
      `<span>${esc(managerOf(e))}</span><span>${esc(chainText(e))}</span></div>`).join('');
    return `<div class="tui-pane tui-pane-list" data-act="pane" data-pane="main"><div class="tui-rows" data-scroll="list-4" data-wheel>${head}${body}</div></div>`;
  }

  // actionFooter: the menu, a confirmation, or the renice prompt.
  _actionFooter() {
    const label = esc(targetLabel(this.actionTarget));
    const p = this.pendingAction;
    if (p === 'nice') {
      return ['confirm', `Nice value for ${label} (−20…19): <span class="tui-plain">${inputHtml(this.reniceInput, NICE_PLACEHOLDER, true)}</span>`];
    }
    if (p) return ['confirm', `${CONFIRM_VERBS[p]} ${label}? [y]es / [n]o`];
    return ['actions', `${label} → [k]ill [t]erm [h]up [i]nt [p]ause [r]esume [n]ice | Esc/q: cancel`];
  }

  // actionTargetLine: in the list, which re-sorts as it refreshes, the
  // target is spelled out above the prompt.
  _actionTargetHtml() {
    const t = this.actionTarget;
    const [rel] = relStarted(t.startedAgo);
    const base = `Target: ${targetLabel(t)} · user ${t.user || ''} · started ${rel}`;
    return `<div class="tui-status tui-action-target" data-target-line data-base="${escAttr(base)}" data-cmd="${escAttr(t.cmdline || '')}">${esc(base)}</div>`;
  }

  // viewProcessDetail / viewContainerDetail.
  _detailView() {
    const d = this.detail;
    let badge = '';
    let main;
    let foot;
    let footClass = '';
    if (d.kind === 'ending') {
      badge = `<span class="tui-pidbadge">${esc(d.ending.name)}</span>`;
      main = `<div class="tui-pane tui-pane-full"><div class="tui-hdr accent" data-arrows="detail" data-base="Why It Isn't Running">Why It Isn't Running</div>` +
        `<div class="tui-body-scroll" data-scroll="detail"><pre>${d.html}</pre></div></div>`;
      foot = this._listFooter('Esc/q: Back | Up/Down: Scroll | ?: Keys');
    } else if (d.kind === 'container') {
      const id = shortId(d.container.id);
      if (id) badge = `<span class="tui-pidbadge">ID ${esc(id)}</span>`;
      main = `<div class="tui-pane tui-pane-full"><div class="tui-hdr accent" data-arrows="detail" data-base="Container Detail">Container Detail</div>` +
        `<div class="tui-body-scroll" data-scroll="detail"><pre>${d.html}</pre></div></div>`;
      foot = this._listFooter('Esc/q: Back | Up/Down: Scroll | ?: Keys');
    } else {
      badge = `<span class="tui-pidbadge">PID ${d.pid}</span>`;
      const envFocus = this.detailFocus === 'env';
      let env;
      if (d.env == null) env = '<span class="tui-muted">Can\'t read the environment (insufficient permissions).</span>';
      else if (!d.env.length) env = '<span class="tui-muted">No environment variables found.</span>';
      else env = d.env.map((v) => esc(v)).join('\n');
      main =
        `<div class="tui-pane tui-pane-detail" data-act="pane" data-pane="detail"><div class="tui-hdr${envFocus ? '' : ' accent'}" data-arrows="detail" data-base="Process Detail">Process Detail</div>` +
        `<div class="tui-body-scroll" data-scroll="detail"><pre>${d.html}</pre></div></div>` +
        `<div class="tui-pane tui-pane-env divider${envFocus ? ' focus' : ''}" data-act="pane" data-pane="env"><div class="tui-hdr${envFocus ? ' accent' : ''}" data-arrows="env" data-base="Environment Variables">Environment Variables</div>` +
        `<div class="tui-body-scroll" data-scroll="env"><pre>${env}</pre></div></div>`;
      if (this._acting() && this.actionTarget) [footClass, foot] = this._actionFooter();
      else if (this.statusMsg) { footClass = this._statusClass(); foot = esc(this.statusMsg); }
      else foot = this._listFooter('a: Actions | Esc/q: Back | Tab: Focus | Up/Down: Scroll | ?: Keys');
    }
    return `
      <div class="tui-window" role="dialog" aria-label="witr detail">
        <div class="tui-top">
          <span class="tui-brand" data-act="home" title="Back to processes">witr</span>${badge}
          <button class="tui-x" data-close title="Quit (Ctrl+C)">✕</button>
        </div>
        <div class="tui-spacer"></div>
        <div class="tui-main">${main}</div>
        <div class="tui-foot ${footClass}">${foot}</div>
      </div>`;
  }
}

// ---- keys ------------------------------------------------------------------

const NAMED_KEYS = {
  ArrowUp: 'up', ArrowDown: 'down', ArrowLeft: 'left', ArrowRight: 'right',
  Enter: 'enter', Escape: 'esc', Backspace: 'backspace', Delete: 'delete',
  Home: 'home', End: 'end', PageUp: 'pgup', PageDown: 'pgdown', Tab: 'tab', ' ': 'space',
};

// keyName names a key press as bubbletea's KeyPressMsg.String() does:
// "up", "enter", "shift+tab", "ctrl+c", "a", "G", or '' for one the TUI
// never sees (a bare modifier, a function key).
function keyName(e) {
  let base = NAMED_KEYS[e.key];
  if (!base) {
    if ([...e.key].length !== 1) return '';
    base = e.key;
  }
  let mods = '';
  if (e.ctrlKey) mods += 'ctrl+';
  if (e.altKey) mods += 'alt+';
  if (mods) {
    // Alt changes the letter a Mac types; the key's place doesn't change.
    if (/^Key[A-Z]$/.test(e.code || '')) base = e.code.slice(3).toLowerCase();
    return mods + base;
  }
  if (e.shiftKey && NAMED_KEYS[e.key] && base !== 'space') return 'shift+' + base;
  return base;
}

// tableMove: what bubbles' table KeyMap does with k, as a row delta or an
// end; null for a key it doesn't bind.
function tableMove(k, page) {
  switch (k) {
    case 'k': return -1;
    case 'j': return 1;
    case 'b': case 'pgup': return -page;
    case 'f': case 'pgdown': case 'space': return page;
    case 'u': case 'ctrl+u': return -Math.floor(page / 2);
    case 'd': case 'ctrl+d': return Math.floor(page / 2);
    case 'home': case 'g': return 'top';
    case 'end': case 'G': return 'bottom';
    default: return null;
  }
}

// ---- textInput (input.go) --------------------------------------------------

function newInput(limit) { return { value: '', pos: 0, focus: false, limit }; }

// sanitizeInput: one line, without control characters.
function sanitizeInput(s) {
  return [...s].map((c) => (c === '\t' || c === '\r' || c === '\n' ? ' ' : c))
    .filter((c) => !/[\u0000-\u001f\u007f-\u009f�]/.test(c)).join('');
}

function setInputValue(inp, s) {
  const v = [...sanitizeInput(s)].slice(0, inp.limit);
  inp.value = v.join('');
  inp.pos = v.length;
}

function insertText(inp, s) {
  const v = [...inp.value];
  const add = [...sanitizeInput(s)].slice(0, Math.max(0, inp.limit - v.length));
  v.splice(inp.pos, 0, ...add);
  inp.value = v.join('');
  inp.pos += add.length;
}

const isSpace = (c) => /\s/.test(c);

// applyKey: shell-style editing keys, or the key's text.
function applyInputKey(inp, k) {
  const v = [...inp.value];
  let pos = inp.pos;
  const back = () => { let i = pos; while (i > 0 && isSpace(v[i - 1])) i--; while (i > 0 && !isSpace(v[i - 1])) i--; return i; };
  const fwd = () => { let i = pos; while (i < v.length && isSpace(v[i])) i++; while (i < v.length && !isSpace(v[i])) i++; return i; };
  switch (k) {
    case 'alt+backspace': case 'ctrl+w': { const i = back(); v.splice(i, pos - i); pos = i; break; }
    case 'backspace': case 'ctrl+h': if (pos > 0) { v.splice(pos - 1, 1); pos--; } break;
    case 'alt+left': case 'ctrl+left': case 'alt+b': pos = back(); break;
    case 'left': case 'ctrl+b': pos = Math.max(0, pos - 1); break;
    case 'alt+right': case 'ctrl+right': case 'alt+f': pos = fwd(); break;
    case 'right': case 'ctrl+f': pos = Math.min(v.length, pos + 1); break;
    case 'home': case 'ctrl+a': pos = 0; break;
    case 'end': case 'ctrl+e': pos = v.length; break;
    case 'delete': case 'ctrl+d': if (pos < v.length) v.splice(pos, 1); break;
    case 'ctrl+k': v.length = pos; break;
    case 'ctrl+u': v.splice(0, pos); pos = 0; break;
    case 'alt+delete': case 'alt+d': { const i = fwd(); v.splice(pos, i - pos); break; }
    default:
      if (k === 'space' || [...k].length === 1) { insertText(inp, k === 'space' ? ' ' : k); return; }
      return;
  }
  inp.value = v.join('');
  inp.pos = pos;
}

// View: the prompt, then the text with a block cursor while focused, or the
// placeholder, its first character under the cursor.
function inputHtml(inp, placeholder, plainPrompt) {
  const prompt = `<span class="${plainPrompt ? 'tui-plain' : 'tui-prompt'}">&gt; </span>`;
  const cursor = (c, cls) => (inp.focus ? `<span class="tui-cursor">${esc(c)}</span>` : cls ? `<span class="${cls}">${esc(c)}</span>` : esc(c));
  if (!inp.value && placeholder) {
    const [first, ...rest] = [...placeholder];
    return prompt + cursor(first, 'tui-muted') + `<span class="tui-muted">${esc(rest.join(''))}</span>`;
  }
  const v = [...inp.value];
  return prompt + esc(v.slice(0, inp.pos).join('')) + cursor(v[inp.pos] || ' ') + esc(v.slice(inp.pos + 1).join(''));
}

// validateNiceValue: strconv.Atoi of the trimmed text, within −20…19.
function validateNiceValue(s) {
  const n = atoi(s.trim());
  if (n === null) return { err: 'not a number' };
  if (n < -20 || n > 19) return { err: 'out of range (−20…19)' };
  return { val: n };
}

// atoi is strconv.Atoi: an optional sign and decimal digits, or null.
function atoi(s) {
  if (!/^[+-]?\d+$/.test(s)) return null;
  const n = parseInt(s, 10);
  return Number.isSafeInteger(n) ? n : null;
}

// ---- data helpers ----------------------------------------------------------

function cmp(a, b) { return a < b ? -1 : a > b ? 1 : 0; }
function clamp(n, lo, hi) { return Math.max(lo, Math.min(hi, n)); }
function rss(p) { return (p.memory && p.memory.rss) || 0; }
function shortId(id) { return (id || '').slice(0, 12); }

// searchWords: what a search box holds, as the words a row must have.
function searchWords(search) { return search.toLowerCase().split(/\s+/).filter(Boolean); }

// hasWords: every word is in one of the fields, in any order.
function hasWords(words, ...fields) {
  const low = fields.map((f) => String(f == null ? '' : f).toLowerCase());
  return words.every((w) => low.some((f) => f.includes(w)));
}

// processMatches: name, PID, user or command line.
function processMatches(p, words) { return hasWords(words, p.command, p.pid, p.user, p.cmdline); }

// comparePorts: by the column, then port, protocol, address, state and PID.
function comparePorts(a, b, col) {
  const low = (s) => s.toLowerCase();
  let n = 0;
  if (col === 'proto') n = cmp(low(a.protocol), low(b.protocol));
  else if (col === 'addr') n = cmp(low(a.address), low(b.address));
  else if (col === 'state') n = cmp(low(a.state), low(b.state));
  return n || cmp(a.port, b.port) || cmp(low(a.protocol), low(b.protocol)) ||
    cmp(low(a.address), low(b.address)) || cmp(low(a.state), low(b.state)) || cmp(a.pid, b.pid);
}

// The protocol as Linux's ListOpenPorts names it: an IPv6 socket comes from
// /proc/net/tcp6 or udp6.
function protocolOf(s) {
  const p = (s.protocol || 'TCP').toUpperCase();
  return (s.address || '').includes(':') && !p.endsWith('6') ? p + '6' : p;
}

// programFiles: each process's program among its open files, as Linux lists
// /proc/PID/exe (for the processes whose program the user can read).
function programFiles(processes) {
  return processes.filter((p) => p.exe).map((p) => ({ pid: p.pid, process: p.command, path: p.exe + (p.exeDeleted ? ' (deleted)' : ''), type: 'OPEN', mode: '' }));
}

// mergeLocksAndOpenFiles: a lock wins over an open file of the same PID and path.
function mergeLocksAndOpenFiles(locks, opens) {
  const seen = new Set(locks.map((l) => `${l.pid}\u0000${l.path}`));
  return [...locks, ...opens.filter((o) => !seen.has(`${o.pid}\u0000${o.path}`)).map((o) => ({ type: 'OPEN', ...o }))];
}

// output.ParentGap.
function parentGap(chain, i) {
  const p = chain[i];
  if (!p.parentExited) return '';
  if (i === 0 && p.ppid > 1) return `? (parent pid ${p.ppid} exited)`;
  return '? (original parent exited)';
}

// output.ChainName.
function chainName(p) { return p.command || p.cmdline || '(unknown)'; }

function snapshot(p) {
  return { pid: p.pid, command: p.command || '', user: p.user || '', cmdline: p.cmdline || '', startedAgo: p.startedAgo };
}

// actionTargetLabel.
function targetLabel(t) { return `${t.command} (PID ${t.pid})`; }

// A stopped process as the kernel shows it (proc health "stopped", and
// source.Warnings' "Process is stopped (T state)"), until SIGCONT. A zombie
// stays a zombie.
function setStopped(p, on) {
  if (!p || p.health === 'zombie') return;
  if (on) {
    if (p.health === 'stopped') return;
    Object.defineProperty(p, '_running', { value: { health: p.health, warnings: p.warnings, notes: p.notes }, configurable: true, enumerable: false });
    const w = [...(p.warnings || [])];
    w.splice(w.filter((x) => / has restarted \d+ times$/.test(x)).length, 0, STOPPED_WARNING);
    p.health = 'stopped';
    p.warnings = w;
    if (p.notes) p.notes = p.notes.filter((x) => !HEALTH_NOTES.includes(x));
  } else if (p.health === 'stopped') {
    const was = p._running || {};
    if (was.health === undefined) delete p.health; else p.health = was.health;
    if (was.warnings === undefined) delete p.warnings; else p.warnings = was.warnings;
    if (was.notes === undefined) delete p.notes; else p.notes = was.notes;
    delete p._running;
  }
}

// output.FormatStartedAt's relative half.
function relStarted(startedAgo) {
  if (startedAgo == null) return ['unknown'];
  const hours = startedAgo / 3600;
  if (hours >= 48) return [`${Math.floor(Math.floor(hours) / 24)} days ago`];
  if (hours >= 24) return ['1 day ago'];
  if (hours >= 2) return [`${Math.floor(hours)} hours ago`];
  if (startedAgo >= 3600) return ['1 hour ago'];
  const mins = Math.floor(startedAgo / 60);
  return [mins > 0 ? `${mins} min ago` : 'just now'];
}

// The Started column's "Jan 02 15:04:05" (the playground's box runs in UTC).
function fmtStarted(ms) {
  const d = new Date(ms);
  const pad = (n) => String(n).padStart(2, '0');
  return `${MONTHS[d.getUTCMonth()]} ${pad(d.getUTCDate())} ${pad(d.getUTCHours())}:${pad(d.getUTCMinutes())}:${pad(d.getUTCSeconds())}`;
}

// truncateMiddle: the head and tail of s around an ellipsis, when it's wider
// than n columns.
function truncateMiddle(s, n) {
  const c = [...s];
  if (c.length <= n) return s;
  if (n <= 1) return '…';
  if (n < 8) return c.slice(0, n - 1).join('') + '…';
  const keep = n - 1;
  const head = Math.floor(keep / 2);
  return c.slice(0, head).join('') + '…' + c.slice(c.length - (keep - head)).join('');
}

// A cell whose text is cut in the middle to fit (truncateMiddle).
function midCell(s) { return `<span data-mid="${escAttr(s)}">${esc(s)}</span>`; }

// reveal scrolls box as little as it takes to show el below a header of top
// pixels (or from the line at from, when given).
function reveal(box, el, top, from) {
  const y = from != null && from < el.offsetTop ? from : el.offsetTop;
  const bottom = el.offsetTop + el.offsetHeight;
  if (y - top < box.scrollTop) box.scrollTop = y - top;
  else if (bottom > box.scrollTop + box.clientHeight) box.scrollTop = bottom - box.clientHeight;
}

function lineHeight(el) { return parseFloat(getComputedStyle(el).lineHeight) || 18.75; }

function esc(s) {
  return String(s == null ? '' : s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
}
function escAttr(s) { return esc(s).replace(/"/g, '&quot;'); }
