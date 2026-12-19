import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";

import {
  TASK_MODULES,
  TASK_PRIORITY_KEYS,
  TASK_STATUS_KEYS,
  type Priority,
  type TaskPerson,
  type TaskStatus,
  type WorkTask,
} from "../model/task";
import { AssigneePicker } from "./assignee-picker";

export type TaskDraft = Pick<WorkTask, "status" | "priority" | "assignees" | "due" | "module">;

export function statusLabel(status: TaskStatus): string {
  if (status === "todo") return m.tasks_status_todo();
  if (status === "doing") return m.tasks_status_doing();
  if (status === "review") return m.tasks_status_review();
  return m.tasks_status_done();
}

export function statusShortLabel(status: TaskStatus): string {
  if (status === "todo") return m.tasks_status_todo_short();
  if (status === "doing") return m.tasks_status_doing_short();
  if (status === "review") return m.tasks_status_review_short();
  return m.tasks_status_done_short();
}

function priorityLabel(priority: Priority): string {
  if (priority === "high") return m.tasks_priority_high();
  if (priority === "low") return m.tasks_priority_low();
  return m.tasks_priority_normal();
}

/** The fields a task shares between "Tugas baru" and the task sheet, laid out two per row from a medium width. */
export function TaskFields({
  people,
  todayIso,
  value,
  onChange,
  lockDone,
}: {
  people: readonly TaskPerson[];
  todayIso: string;
  value: TaskDraft;
  onChange: (patch: Partial<TaskDraft>) => void;
  lockDone?: boolean;
}) {
  return (
    <div className="grid gap-4 @md:grid-cols-2">
      <Field label={m.tasks_field_status()}>
        <Select
          aria-label={m.tasks_field_status()}
          value={value.status}
          onValueChange={(next) => onChange({ status: next as TaskStatus })}
          options={TASK_STATUS_KEYS.filter((key) => !(lockDone && key === "done")).map((key) => ({
            value: key,
            label: statusLabel(key),
          }))}
        />
      </Field>
      <Field label={m.tasks_field_priority()}>
        <Segmented
          size="sm"
          className="w-full"
          value={value.priority}
          onChange={(next) => onChange({ priority: next })}
          options={TASK_PRIORITY_KEYS.map((priority) => ({
            value: priority,
            label: priorityLabel(priority),
          }))}
        />
      </Field>
      <Field label={m.tasks_field_assignees()} className="@md:col-span-2">
        <AssigneePicker
          people={people}
          value={value.assignees}
          onChange={(assignees) => onChange({ assignees })}
        />
      </Field>
      <Field label={m.tasks_field_due()}>
        <DatePicker
          label={m.tasks_field_due()}
          value={value.due ?? ""}
          onChange={(due) => onChange({ due: due || undefined })}
          today={todayIso}
          clearable
        />
      </Field>
      <Field label={m.tasks_field_module()}>
        <Select
          aria-label={m.tasks_field_module()}
          value={value.module ?? ""}
          onValueChange={(moduleName) => onChange({ module: moduleName })}
          placeholder={m.tasks_field_module_placeholder()}
          options={TASK_MODULES.map((moduleName) => ({ value: moduleName, label: moduleName }))}
        />
      </Field>
    </div>
  );
}
