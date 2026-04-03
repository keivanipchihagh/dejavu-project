export function getUniqueCats(items) { return [...new Set(items.map(i => i.category).filter(Boolean))].sort(); }
export function getUniqueTags(items) { const s = new Set(); items.forEach(i => i.tags?.forEach(t => s.add(t))); return [...s].sort(); }
export function filterItems(items, q, cat, tag) {
  return items.filter(i => {
    if (q && !i.name.toLowerCase().includes(q.toLowerCase())) return false;
    if (cat && i.category !== cat) return false;
    if (tag && !i.tags?.includes(tag)) return false;
    return true;
  });
}
