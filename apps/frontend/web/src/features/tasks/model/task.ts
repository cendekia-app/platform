export type TaskStatus = "todo" | "doing" | "review" | "done";
export type Priority = "high" | "normal" | "low";
export type TaskScope = "mine" | "given" | "team";

type ChecklistItem = {
  id: string;
  text: string;
  done: boolean;
};

type TaskSource = {
  route: string;
  label: string;
};

export type TaskPerson = {
  id: string;
  name: string;
  roleLabel: string;
};

export type WorkTask = {
  id: string;
  title: string;
  note?: string;
  status: TaskStatus;
  priority: Priority;
  /** Person ids. */
  assignees: string[];
  creator: string;
  /** ISO date (YYYY-MM-DD). */
  due?: string;
  dueTime?: string;
  /** Module label the task belongs to, shown as a tag. */
  module?: string;
  checklist: ChecklistItem[];
  comments: number;
  /** Raised by a module: opens there and closes there, so it cannot be moved to Done by hand. */
  source?: TaskSource;
  /** Sort order inside its column. */
  order: number;
};

export type NewWorkTask = Omit<WorkTask, "id" | "order">;

export const TASK_STATUS_KEYS: readonly TaskStatus[] = ["todo", "doing", "review", "done"];
export const TASK_PRIORITY_KEYS: readonly Priority[] = ["high", "normal", "low"];

export const TASK_MODULES: readonly string[] = [
  "Akademik",
  "Penilaian",
  "Kurikulum",
  "Kesiswaan",
  "Bimbingan",
  "Tagihan",
  "Tabungan",
  "Dana BOS",
  "Kepegawaian",
  "Sarpras",
  "Perpustakaan",
  "Persuratan",
  "Data induk",
  "Buku kas",
];
