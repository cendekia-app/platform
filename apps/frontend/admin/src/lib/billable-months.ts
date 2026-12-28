/** The whole months of an agreement that have ended, as their first days, oldest first: only these can be billed. */
export function billableMonths(
  { startsOn, endsOn }: { startsOn: string; endsOn: string },
  today: string,
): string[] {
  const months: string[] = [];
  const month = new Date(`${startsOn.slice(0, 7)}-01`);
  for (;;) {
    const first = month.toISOString().slice(0, 10);
    if (first > endsOn || first.slice(0, 7) >= today.slice(0, 7)) return months;
    months.push(first);
    month.setUTCMonth(month.getUTCMonth() + 1);
  }
}
