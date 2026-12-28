import type { RepairJob } from "@cendekia/api-client/procurement";

export function jobStatus(j: RepairJob, today: string) {
  if (j.closed) return "completed";
  if (j.danger) return "danger";
  if (!j.assignment) return "new";
  if (j.assignment.due < today) return "overdue";
  if (j.assignment.urgent) return "urgent";
  return j.planned ? "planned" : "assigned";
}

export function jobList(items: RepairJob[], search: string, filter: string, month: string) {
  const text = search.trim().toLocaleLowerCase("id");
  const rows = items.filter((j) => {
    if (filter === "calendar" && (!j.assignment || (month && !j.assignment.due.startsWith(month))))
      return false;
    if (
      (filter === "done" && !j.closed) ||
      (filter === "open" && j.closed) ||
      (filter === "danger" && (!j.danger || j.closed))
    )
      return false;
    return (
      !text ||
      [j.issue, j.place, j.worker, j.reporter.name].some((value) =>
        value?.toLocaleLowerCase("id").includes(text),
      )
    );
  });
  return filter === "calendar"
    ? rows.toSorted((a, b) => (a.assignment?.due ?? "").localeCompare(b.assignment?.due ?? ""))
    : rows;
}

export function months(items: RepairJob[]) {
  const values = new Set<string>();
  for (const job of items) if (job.assignment) values.add(job.assignment.due.slice(0, 7));
  return [...values].toSorted();
}
