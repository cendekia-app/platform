import type { NewWorkTask, TaskPerson, TaskStatus, WorkTask } from "./task";

export type TaskRepository = {
  todayIso: string;
  people: readonly TaskPerson[];
  list: () => WorkTask[];
  move: (id: string, to: TaskStatus, beforeId?: string) => WorkTask[];
  update: (id: string, patch: Partial<WorkTask>) => WorkTask[];
  add: (task: NewWorkTask) => WorkTask;
  restore: (task: WorkTask) => WorkTask[];
  remove: (id: string) => WorkTask[];
};
