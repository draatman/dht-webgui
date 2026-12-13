export function mergeNewestById<T extends { id: number }>(
  current: T[],
  incoming: T[],
  limit: number,
): T[] {
  const entries = new Map<number, T>();
  for (const item of current) entries.set(item.id, item);
  for (const item of incoming) entries.set(item.id, item);
  return [...entries.values()].sort((a, b) => b.id - a.id).slice(0, limit);
}
