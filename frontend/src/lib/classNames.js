/**
 * Tiny className joiner. Filters out falsy entries.
 *   cx('a', condition && 'b', other ? 'c' : null)
 */
export function cx(...parts) {
  let out = '';
  for (const p of parts) {
    if (!p) continue;
    out += (out ? ' ' : '') + p;
  }
  return out;
}
