/** The most a count badge spells out; anything above shows as this number with a plus. */
export const badgeMax = 99;

/** What a count badge reads: the count itself, or "99+" once it passes the most the badge spells out. */
export function badgeCount(count: number, max = badgeMax): string {
  return count > max ? `${max}+` : String(count);
}
