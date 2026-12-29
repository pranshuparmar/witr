// The keys `?` shows in witr -i, a mirror of internal/tui/help.go. The
// fixtures compare the two (docs/fixtures/_keys.json).

const SEARCH = { keys: '/', does: 'search: rows with every word typed; Esc ends typing' };
const ACTIONS = { keys: 'a', does: 'kill, terminate, pause, renice and more; asks first' };
const PANES = 'Tab, ←/→, h/l';

const sorts = (...pairs) => pairs.map(([keys, does]) => ({ keys, does }));

const TAB_HELP = [
  {
    title: 'Processes',
    keys: [
      { keys: 'Enter', does: 'open the report on the process' },
      ACTIONS,
      { keys: PANES, does: 'go to its ancestry beside the list, and back' },
      SEARCH,
    ],
    sorts: sorts(['p', 'PID'], ['n', 'name'], ['u', 'user'], ['c', 'CPU'], ['m', 'memory'], ['t', 'start time']),
  },
  {
    title: 'Ports',
    keys: [
      { keys: 'Enter', does: 'open the report on the process, or container, that has it' },
      { keys: 'a', does: 'show every socket, or only the listening ones' },
      { keys: PANES, does: 'go to the processes beside the list, and back' },
      SEARCH,
    ],
    sorts: sorts(['p', 'port'], ['t', 'protocol'], ['n', 'address'], ['s', 'state']),
  },
  {
    title: 'Containers',
    keys: [{ keys: 'Enter', does: "open the container's details" }, SEARCH],
    sorts: sorts(['i', 'ID'], ['n', 'name'], ['r', 'runtime'], ['g', 'image'], ['s', 'status']),
  },
  {
    title: 'Locks',
    keys: [
      { keys: 'Enter', does: 'open the report on the process that has the file' },
      { keys: 'a', does: 'show every open file, or only the locked ones' },
      SEARCH,
    ],
    sorts: sorts(['p', 'PID'], ['n', 'process'], ['t', 'type'], ['m', 'mode'], ['f', 'path']),
  },
  {
    title: 'Down',
    keys: [{ keys: 'Enter', does: "show why it isn't running, and what would start it" }, SEARCH],
    sorts: sorts(['t', 'time'], ['n', 'name'], ['s', 'state'], ['r', 'source']),
  },
];

const everywhere = (list) => ({
  title: 'Everywhere',
  keys: [
    { keys: '1–5', does: 'go to Processes, Ports, Containers, Locks or Down' },
    { keys: '↑/↓, j/k', does: 'move, or scroll' },
    { keys: 'PgUp/PgDn', does: 'move or scroll by a page' },
    ...(list ? [{ keys: 'Home/End', does: 'go to the first or the last row' }] : []),
    { keys: '?', does: 'open or close this help' },
    { keys: 'Esc, q', does: 'go back; in a list, quit' },
    { keys: 'Ctrl+C', does: 'quit' },
    ...(list ? [{ keys: 'Mouse', does: "click selects, double-click opens, a column's header sorts" }] : []),
  ],
});

// helpSections: the keys of a tab (0-4), of the report on a process
// ('process'), of a container's details ('container') or of what isn't running
// ('ending').
export function helpSections(screen) {
  if (screen === 'container' || screen === 'ending') return [everywhere(false)];
  if (screen === 'process') {
    return [
      { title: 'Process report', keys: [{ keys: PANES, does: 'go to the environment variables, and back' }, ACTIONS] },
      everywhere(false),
    ];
  }
  return [TAB_HELP[screen], everywhere(true)];
}

// helpHtml draws them (helpLines). esc escapes HTML.
export function helpHtml(sections, esc) {
  const key = (k) => `<b class="tui-key">${esc(k)}</b>`;
  const entry = (keys, does) => `<div class="tui-help-row"><span>${key(keys)}</span><span>${does}</span></div>`;
  return sections.map((s) => `<div class="tui-help-group"><span class="tui-sec">${esc(s.title)}</span>` +
    s.keys.map((k) => entry(k.keys, esc(k.does))).join('') +
    (s.sorts ? entry('Sort', s.sorts.map((k) => `${key(k.keys)} ${esc(k.does)}`).join(' · ') + '; again to reverse') : '') +
    '</div>').join('');
}
