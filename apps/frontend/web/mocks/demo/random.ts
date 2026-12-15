/**
 * A small seeded pseudo-random generator (mulberry32), so the same seed always yields the same demo records. Both
 * algorithms here are a few lines of 32-bit integer arithmetic, so a Go seeder can reproduce them exactly.
 */
export type Random = {
  /** A number in [0, 1). */
  next(): number;
  /** An integer in [0, max). */
  int(max: number): number;
  pick<T>(items: readonly T[]): T;
  /** A UUID-shaped id (version 4 layout), valid wherever the API expects a uuid. */
  uuid(): string;
  /** An independent stream for one part of the data, so adding a unit leaves the others unchanged. */
  fork(label: string): Random;
};

/** FNV-1a over a seed and a label: the seed of a forked stream. */
function hash(seed: number, label: string): number {
  let h = (2166136261 ^ seed) >>> 0;
  for (let i = 0; i < label.length; i++) h = Math.imul(h ^ label.charCodeAt(i), 16777619) >>> 0;
  return h;
}

export function createRandom(seed: number): Random {
  let state = seed >>> 0;
  const next = () => {
    state = (state + 0x6d2b79f5) >>> 0;
    let t = state;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
  const int = (max: number) => Math.floor(next() * max);
  const hex = (digits: number) =>
    Array.from({ length: digits }, () => int(16).toString(16)).join("");

  return {
    next,
    int,
    pick: (items) => {
      if (items.length === 0) throw new Error("pick from an empty list");
      return items[int(items.length)]!;
    },
    uuid: () => `${hex(8)}-${hex(4)}-4${hex(3)}-${"89ab"[int(4)]}${hex(3)}-${hex(12)}`,
    fork: (label) => createRandom(hash(seed, label)),
  };
}
