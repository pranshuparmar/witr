// ANSI helpers.
//
// The engine reproduces witr's output *including its ANSI escape codes*, so the
// colored output is byte-for-byte identical to the real binary. The terminal
// renderer then converts those escape codes into styled HTML spans. Keeping the
// escapes in the engine (rather than emitting HTML directly) is what lets the
// fixture check diff engine output against the real `witr` binary.

// The exact SGR codes witr uses with 256 colors (internal/output/colors.go):
// labels, arrows and tree lines are colored, names and other values that stand
// out are bold. dim is the playground's own, for what its machine says.
export const ESC = {
  reset: '\x1b[0m',
  bold: '\x1b[1m',
  red: '\x1b[38;5;196m',
  green: '\x1b[38;5;28m',
  blue: '\x1b[38;5;67m',
  cyan: '\x1b[38;5;31m',
  magenta: '\x1b[38;5;134m',
  yellow: '\x1b[38;5;136m',
  dim: '\x1b[90m',
};

// Map each SGR code witr emits to a CSS class consumed by styles.css.
const CODE_CLASS = {
  '1': 'a-bold',
  '38;5;196': 'a-red',
  '38;5;28': 'a-green',
  '38;5;67': 'a-blue',
  '38;5;31': 'a-cyan',
  '38;5;134': 'a-magenta',
  '38;5;136': 'a-yellow',
  '90': 'a-dim',
};

function escapeHtml(s) {
  return s
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;');
}

// Convert a string containing witr's ANSI escapes into HTML. witr always resets
// after each colored token, so a single "current class" model is sufficient —
// no nesting stack required.
export function ansiToHtml(input) {
  const re = /\x1b\[([0-9;]*)m/g;
  let html = '';
  let last = 0;
  let openClass = null;
  let m;

  const closeSpan = () => {
    if (openClass) {
      html += '</span>';
      openClass = null;
    }
  };

  while ((m = re.exec(input)) !== null) {
    html += escapeHtml(input.slice(last, m.index));
    last = re.lastIndex;
    const code = m[1] === '' ? '0' : m[1];
    if (code === '0') {
      closeSpan();
    } else if (CODE_CLASS[code]) {
      closeSpan();
      openClass = CODE_CLASS[code];
      html += `<span class="${openClass}">`;
    }
    // Unknown codes are simply dropped.
  }
  html += escapeHtml(input.slice(last));
  closeSpan();
  return html;
}

// Strip ANSI escapes entirely (used for width math and copy-to-clipboard).
export function stripAnsi(input) {
  return input.replace(/\x1b\[[0-9;]*m/g, '');
}
