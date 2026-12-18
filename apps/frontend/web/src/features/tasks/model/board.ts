import { TASK_STATUS_KEYS, type TaskScope, type TaskStatus, type WorkTask } from "./task";

/** Tasks a person sees under a scope: assigned to them, given by them, or the whole team's. */
export function inScope(
  tasks: readonly WorkTask[],
  personId: string,
  scope: TaskScope,
): WorkTask[] {
  if (scope === "mine") return tasks.filter((task) => task.assignees.includes(personId));
  if (scope === "given") {
    return tasks.filter((task) => task.creator === personId && !task.assignees.includes(personId));
  }
  return [...tasks];
}

export function matches(task: WorkTask, query: string): boolean {
  const q = query.trim().toLowerCase();
  return !q || `${task.title} ${task.note ?? ""} ${task.module ?? ""}`.toLowerCase().includes(q);
}

/** Columns in board order, each sorted by its own order. */
export function columns(tasks: readonly WorkTask[]): Record<TaskStatus, WorkTask[]> {
  const out: Record<TaskStatus, WorkTask[]> = {
    todo: [],
    doing: [],
    review: [],
    done: [],
  };
  for (const task of tasks) out[task.status].push(task);
  for (const key of TASK_STATUS_KEYS) out[key].sort((a, b) => a.order - b.order);
  return out;
}

/**
 * Moves a task to a column, before the task it was dropped on (or to the end), and renumbers that
 * column. A module task never moves to Done by hand; the move is refused and the list comes back
 * unchanged.
 */
export function moveTask(
  tasks: readonly WorkTask[],
  id: string,
  to: TaskStatus,
  beforeId?: string,
): WorkTask[] {
  const task = tasks.find((item) => item.id === id);
  if (!task || (task.source && to === "done")) return [...tasks];
  const target = columns(tasks.filter((item) => item.id !== id))[to];
  const at = beforeId ? target.findIndex((item) => item.id === beforeId) : -1;
  const next = [...target];
  next.splice(at < 0 ? next.length : at, 0, { ...task, status: to });
  const order = new Map(next.map((item, index) => [item.id, index]));
  return tasks.map((item) =>
    order.has(item.id)
      ? { ...item, status: item.id === id ? to : item.status, order: order.get(item.id)! }
      : item,
  );
}

const DAY_MS = 86_400_000;
const daysBetween = (from: string, to: string) =>
  Math.round((Date.parse(to) - Date.parse(from)) / DAY_MS);

export type DueInfo =
  | { kind: "late"; days: number; late: true; soon: false }
  | { kind: "today"; time?: string; late: false; soon: true }
  | { kind: "tomorrow"; time?: string; late: false; soon: true }
  | { kind: "date"; iso: string; late: false; soon: false };

/** Computes due state relative to today so UI can format it in the active locale. */
export function dueInfo(task: WorkTask, todayIso: string): DueInfo | null {
  if (!task.due) return null;
  const diff = daysBetween(todayIso, task.due);
  if (task.status !== "done" && diff < 0) {
    return { kind: "late", days: -diff, late: true, soon: false };
  }
  if (diff === 0) return { kind: "today", time: task.dueTime, late: false, soon: true };
  if (diff === 1) return { kind: "tomorrow", time: task.dueTime, late: false, soon: true };
  return { kind: "date", iso: task.due, late: false, soon: false };
}

export function checklistDone(task: WorkTask): number {
  return task.checklist.filter((item) => item.done).length;
}
