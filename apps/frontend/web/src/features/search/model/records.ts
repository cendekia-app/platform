import type { FollowUpTask, TimelineEntry } from "@cendekia/api-client/search";

// Routine attendance can fill most of the ninety-day view. Keep other facts on the same date.
export function conversation(records: readonly TimelineEntry[], showPresent: boolean) {
  const facts = records.filter((entry) => entry.kind !== "hadir");
  return {
    present: records.length - facts.length,
    hasBills: facts.some((entry) => entry.kind === "due"),
    dates: datedRecords(showPresent ? records : facts),
  };
}

// Preserve the source order, including multiple facts of the same kind on one day.
export function datedRecords(records: readonly TimelineEntry[]) {
  const dates = new Map<string, TimelineEntry[]>();
  for (const item of records) {
    const entries = dates.get(item.day);
    if (entries) entries.push(item);
    else dates.set(item.day, [item]);
  }
  return Array.from(dates, ([day, entries]) => ({ day, entries }));
}

export function matchingTasks(
  rows: readonly FollowUpTask[],
  query: string,
  kind: string,
  status: string,
) {
  const term = query.trim().toLocaleLowerCase("id");
  return rows.filter(
    (row) =>
      (kind === "all" || row.kind === kind) &&
      (status === "all" || row.done === (status === "done")) &&
      (row.name.toLocaleLowerCase("id").includes(term) ||
        (row.className ?? "").toLocaleLowerCase("id").includes(term)),
  );
}
