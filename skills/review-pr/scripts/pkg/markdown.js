'use strict';

// Code spans render nothing as HTML, links, or mentions, so quotes stay readable.
function codeSpan(value, max = 300) {
  let text = String(value ?? '').replace(/\s+/g, ' ').trim().replace(/`/g, "'");
  if (text.length > max) text = `${text.slice(0, max)}…`;
  return `\`${text || ' '}\``;
}

module.exports = { codeSpan };
