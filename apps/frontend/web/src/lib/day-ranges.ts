/** Consecutive days read as one range, first and last day included. */
export function dateRanges(dates: readonly string[]): { from: string; through: string }[] {
  const ranges: { from: string; through: string }[] = [];
  for (const day of dates.toSorted()) {
    const last = ranges.at(-1);
    if (last && nextDay(last.through) === day) last.through = day;
    else ranges.push({ from: day, through: day });
  }
  return ranges;
}
const nextDay = (day: string) =>
  new Date(Date.parse(`${day}T00:00:00Z`) + 86_400_000).toISOString().slice(0, 10);

/** Every day from the first to the last, both included. */
export function daysBetween(from: string, through: string): string[] {
  const days: string[] = [];
  for (let day = from; day <= through; day = nextDay(day)) days.push(day);
  return days;
}
