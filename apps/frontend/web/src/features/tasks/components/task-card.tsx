import { m } from "@cendekia/i18n/messages";
import { AvatarStack } from "@cendekia/ui/components/avatar";
import { Badge } from "@cendekia/ui/components/badge";
import { Menu, MenuContent, MenuItem, MenuLabel, MenuTrigger } from "@cendekia/ui/components/menu";
import { Tag } from "@cendekia/ui/components/tag";
import { cn } from "@cendekia/ui/lib/utils";
import {
  CalendarIcon,
  ChatBubbleLeftIcon,
  CheckCircleIcon,
  EllipsisHorizontalIcon,
  LinkIcon,
} from "@heroicons/react/16/solid";
import type { ComponentProps } from "react";

import { personById } from "../hooks/demo-tasks";
import { checklistDone, dueInfo } from "../model/board";
import { TASK_STATUS_KEYS, type TaskPerson, type TaskStatus, type WorkTask } from "../model/task";
import { statusLabel } from "./task-fields";

const SHORT_DATE = new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short" });

function formatDueText(
  task: WorkTask,
  todayIso: string,
): {
  text: string;
  late: boolean;
  soon: boolean;
} | null {
  const info = dueInfo(task, todayIso);
  if (!info) return null;
  if (info.kind === "late") {
    return { text: m.tasks_due_late({ days: String(info.days) }), late: true, soon: false };
  }
  if (info.kind === "today") {
    const suffix = info.time ? ` ${info.time}` : "";
    return { text: `${m.tasks_due_today()}${suffix}`, late: false, soon: true };
  }
  if (info.kind === "tomorrow") {
    const suffix = info.time ? ` ${info.time}` : "";
    return { text: `${m.tasks_due_tomorrow()}${suffix}`, late: false, soon: true };
  }
  return { text: SHORT_DATE.format(new Date(info.iso)), late: false, soon: false };
}

type TaskCardProps = Omit<ComponentProps<"article">, "onSelect"> & {
  task: WorkTask;
  people: readonly TaskPerson[];
  todayIso: string;
  onOpen: (id: string) => void;
  onMove: (id: string, to: TaskStatus) => void;
  dragging?: boolean;
};

/**
 * One task on the board. The whole card opens the task; the menu moves it without dragging
 * (WCAG 2.5.7), so every move a drag can make is also two taps or keystrokes away.
 */
export function TaskCard({
  task,
  people,
  todayIso,
  onOpen,
  onMove,
  dragging,
  className,
  ...props
}: TaskCardProps) {
  const due = formatDueText(task, todayIso);
  const done = checklistDone(task);
  const names = task.assignees.map((id) => personById(people, id).name);

  return (
    <article
      aria-label={task.title}
      className={cn(
        "group @container relative flex touch-manipulation flex-col gap-2.5 rounded-xl bg-card p-3 shadow-card transition-shadow outline-none focus-visible:shadow-focus",
        dragging && "opacity-40",
        className,
      )}
      {...props}
    >
      <div className="flex items-start gap-2">
        <div className="flex min-w-0 flex-1 flex-wrap items-center gap-1.5">
          {task.module && <Tag>{task.module}</Tag>}
          {task.priority === "high" && <Badge tone="danger">{m.tasks_priority_high()}</Badge>}
        </div>
        <Menu>
          <MenuTrigger asChild>
            <button
              type="button"
              aria-label={m.tasks_move_card({ title: task.title })}
              onPointerDown={(event) => event.stopPropagation()}
              onKeyDown={(event) => event.stopPropagation()}
              className="relative z-10 -m-1 grid size-7 shrink-0 place-items-center rounded-md text-faint-foreground transition-colors outline-none hover:bg-muted hover:text-foreground focus-visible:shadow-focus data-[state=open]:opacity-100 pointer-fine:opacity-0 pointer-fine:group-focus-within:opacity-100 pointer-fine:group-hover:opacity-100"
            >
              <EllipsisHorizontalIcon className="size-4" aria-hidden />
            </button>
          </MenuTrigger>
          <MenuContent align="end" className="w-52">
            <MenuLabel>{m.tasks_move_to()}</MenuLabel>
            {TASK_STATUS_KEYS.filter(
              (key) => key !== task.status && !(task.source && key === "done"),
            ).map((key) => (
              <MenuItem key={key} onSelect={() => onMove(task.id, key)}>
                {statusLabel(key)}
              </MenuItem>
            ))}
          </MenuContent>
        </Menu>
      </div>

      <button
        type="button"
        onClick={() => onOpen(task.id)}
        className="text-left text-sm leading-snug font-medium text-foreground outline-none after:absolute after:inset-0 after:rounded-xl after:transition-shadow focus-visible:after:shadow-focus"
      >
        <span
          className={cn(
            "line-clamp-2",
            task.status === "done" &&
              "text-muted-foreground line-through decoration-faint-foreground",
          )}
        >
          {task.title}
        </span>
      </button>

      <div className="flex items-center gap-3 text-xs text-muted-foreground">
        {due && (
          <span
            className={cn(
              "inline-flex shrink-0 items-center gap-1 whitespace-nowrap tabular",
              due.late && "font-medium text-destructive-ink",
              due.soon && !due.late && "text-foreground",
            )}
          >
            <CalendarIcon className="size-3.5" aria-hidden />
            {due.text}
          </span>
        )}
        {task.checklist.length > 0 && (
          <span
            className={cn(
              "inline-flex items-center gap-1 tabular",
              done === task.checklist.length && "text-success-ink",
            )}
          >
            <CheckCircleIcon className="size-3.5" aria-hidden />
            {done}/{task.checklist.length}
          </span>
        )}
        {task.comments > 0 && (
          <span className="inline-flex items-center gap-1 tabular">
            <ChatBubbleLeftIcon className="size-3.5" aria-hidden />
            {task.comments}
          </span>
        )}
        {task.source && (
          <span className="hidden min-w-0 items-center gap-1 truncate @3xs:inline-flex">
            <LinkIcon className="size-3.5 shrink-0" aria-hidden />
            {task.source.label}
          </span>
        )}
        <span className="ml-auto shrink-0">
          {names.length > 0 ? (
            <AvatarStack names={names} size="xs" max={3} />
          ) : (
            <span
              className="grid size-5 place-items-center rounded-full border border-dashed border-border-strong text-xs text-faint-foreground"
              title={m.tasks_unassigned()}
            >
              ?
            </span>
          )}
        </span>
      </div>
    </article>
  );
}
