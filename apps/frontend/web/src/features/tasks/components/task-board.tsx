import { m } from "@cendekia/i18n/messages";
import { Count } from "@cendekia/ui/components/badge";
import { Segmented } from "@cendekia/ui/components/segmented";
import { cn } from "@cendekia/ui/lib/utils";
import { PlusIcon } from "@heroicons/react/16/solid";
import { useState } from "react";
import { toast } from "sonner";

import { columns } from "../model/board";
import { TASK_STATUS_KEYS, type TaskPerson, type TaskStatus, type WorkTask } from "../model/task";
import { TaskCard } from "./task-card";
import { statusLabel, statusShortLabel } from "./task-fields";

type Handlers = {
  onOpen: (id: string) => void;
  onMove: (id: string, to: TaskStatus, beforeId?: string) => void;
  onAdd: (status: TaskStatus) => void;
};

/**
 * Kanban board: four columns from a medium container (scrolling sideways with snap until all four
 * fit); below that one column at a time, picked with the status switch, so a phone never scrolls a
 * board sideways. Cards drag between columns and also move from each card's menu (WCAG 2.5.7).
 */
export function TaskBoard({
  tasks,
  people,
  todayIso,
  onOpen,
  onMove,
  onAdd,
}: {
  tasks: WorkTask[];
  people: readonly TaskPerson[];
  todayIso: string;
} & Handlers) {
  const cols = columns(tasks);
  const [draggingId, setDraggingId] = useState<string | null>(null);
  const [overColumn, setOverColumn] = useState<TaskStatus | null>(null);
  const [shown, setShown] = useState<TaskStatus>(
    () => TASK_STATUS_KEYS.find((key) => cols[key].length > 0) ?? "todo",
  );

  const draggingTask = draggingId ? (tasks.find((item) => item.id === draggingId) ?? null) : null;

  const commitDrop = (taskId: string, to: TaskStatus, beforeId?: string) => {
    setDraggingId(null);
    setOverColumn(null);
    const task = tasks.find((item) => item.id === taskId);
    if (!task) return;
    if (task.source && to === "done") {
      toast.info(m.tasks_module_lock_title({ source: task.source.label }), {
        description: m.tasks_module_lock_desc(),
      });
      return;
    }
    onMove(task.id, to, beforeId === task.id ? undefined : beforeId);
  };

  return (
    <div className="flex flex-1 flex-col">
      <Segmented
        size="sm"
        fill
        className="mb-3 @xl:hidden"
        value={shown}
        onChange={setShown}
        options={TASK_STATUS_KEYS.map((key) => ({
          value: key,
          label: statusShortLabel(key),
          count: cols[key].length,
        }))}
      />
      <div className="grid flex-1 gap-3 @xl:snap-x @xl:auto-cols-[minmax(16rem,1fr)] @xl:grid-flow-col @xl:overflow-x-auto @xl:pb-1">
        {TASK_STATUS_KEYS.map((key) => (
          <Column
            key={key}
            status={key}
            label={statusLabel(key)}
            tasks={cols[key]}
            people={people}
            todayIso={todayIso}
            draggingId={draggingId}
            highlight={overColumn === key && draggingTask?.status !== key}
            className={cn("@xl:snap-start", key !== shown && "hidden @xl:flex")}
            onOpen={onOpen}
            onMove={onMove}
            onAdd={onAdd}
            onDragStartCard={setDraggingId}
            onDragEndCard={() => {
              setDraggingId(null);
              setOverColumn(null);
            }}
            onDragOverColumn={() => setOverColumn(key)}
            onDropCard={(beforeId) => {
              if (draggingId) commitDrop(draggingId, key, beforeId);
            }}
          />
        ))}
      </div>
    </div>
  );
}

function Column({
  status,
  label,
  tasks,
  people,
  todayIso,
  draggingId,
  highlight,
  className,
  onOpen,
  onMove,
  onAdd,
  onDragStartCard,
  onDragEndCard,
  onDragOverColumn,
  onDropCard,
}: {
  status: TaskStatus;
  label: string;
  tasks: WorkTask[];
  people: readonly TaskPerson[];
  todayIso: string;
  draggingId: string | null;
  highlight: boolean;
  className?: string;
  onDragStartCard: (id: string) => void;
  onDragEndCard: () => void;
  onDragOverColumn: () => void;
  onDropCard: (beforeId?: string) => void;
} & Handlers) {
  return (
    <section
      aria-label={label}
      className={cn(
        "flex min-w-0 flex-col rounded-2xl bg-subtle p-1.5 transition-shadow",
        highlight && "shadow-ring",
        className,
      )}
    >
      <div
        className="flex min-w-0 flex-1 flex-col"
        onDragOver={(event) => {
          event.preventDefault();
          onDragOverColumn();
        }}
        onDrop={(event) => {
          event.preventDefault();
          onDropCard();
        }}
      >
        <header className="hidden h-9 items-center gap-1.5 pr-1 pl-2.5 @xl:flex">
          <h2 className="text-sm font-medium text-foreground">{label}</h2>
          <Count>{tasks.length}</Count>
          {status !== "done" && (
            <button
              type="button"
              onClick={() => onAdd(status)}
              aria-label={m.tasks_add_in_column({ column: label })}
              className="ml-auto grid size-7 place-items-center rounded-md text-muted-foreground transition-colors outline-none hover:bg-muted hover:text-foreground focus-visible:shadow-focus"
            >
              <PlusIcon className="size-4" aria-hidden />
            </button>
          )}
        </header>
        <ol className="flex min-h-40 flex-1 flex-col gap-1.5">
          {tasks.map((task) => (
            <li key={task.id}>
              <div
                className="contents"
                onDragOver={(event) => {
                  event.preventDefault();
                  event.stopPropagation();
                  onDragOverColumn();
                }}
                onDrop={(event) => {
                  event.preventDefault();
                  event.stopPropagation();
                  onDropCard(task.id);
                }}
              >
                <TaskCard
                  task={task}
                  people={people}
                  todayIso={todayIso}
                  onOpen={onOpen}
                  onMove={onMove}
                  dragging={draggingId === task.id}
                  draggable
                  onDragStart={(event) => {
                    event.dataTransfer.setData("text/plain", task.id);
                    event.dataTransfer.effectAllowed = "move";
                    onDragStartCard(task.id);
                  }}
                  onDragEnd={onDragEndCard}
                  className="cursor-grab active:cursor-grabbing"
                />
              </div>
            </li>
          ))}
          {tasks.length === 0 && (
            <li className="grid flex-1 place-items-center rounded-xl border border-dashed border-border-strong px-4 py-6 text-center text-xs text-faint-foreground">
              <span className="@xl:hidden">{m.tasks_empty_mobile()}</span>
              <span className="hidden @xl:inline">{m.tasks_empty_desktop()}</span>
            </li>
          )}
        </ol>
      </div>
    </section>
  );
}
