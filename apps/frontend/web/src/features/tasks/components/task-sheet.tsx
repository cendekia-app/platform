import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Input } from "@cendekia/ui/components/input";
import { Progress } from "@cendekia/ui/components/progress";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Textarea } from "@cendekia/ui/components/textarea";
import { cn } from "@cendekia/ui/lib/utils";
import {
  ArrowTopRightOnSquareIcon,
  PaperAirplaneIcon,
  PlusIcon,
  TrashIcon,
} from "@heroicons/react/16/solid";
import { useState } from "react";
import { toast } from "sonner";

import { personById } from "../hooks/demo-tasks";
import { checklistDone } from "../model/board";
import type { TaskPerson, WorkTask } from "../model/task";
import { TaskFields } from "./task-fields";

/**
 * The task in full: fields, checklist and discussion. Every change saves at once, so the sheet has
 * no Save button.
 */
export function TaskSheet({
  task,
  people,
  viewer,
  todayIso,
  onOpenChange,
  onUpdate,
  onRemove,
  onRestore,
  onOpenSource,
}: {
  task: WorkTask | null;
  people: readonly TaskPerson[];
  viewer: TaskPerson;
  todayIso: string;
  onOpenChange: (open: boolean) => void;
  onUpdate: (id: string, patch: Partial<WorkTask>) => void;
  onRemove: (id: string) => void;
  onRestore: (task: WorkTask) => void;
  onOpenSource: (route: string) => void;
}) {
  if (!task) {
    return (
      <Sheet open={false} onOpenChange={onOpenChange}>
        <SheetContent width="lg" />
      </Sheet>
    );
  }

  const update = (patch: Partial<WorkTask>) => onUpdate(task.id, patch);

  return (
    <Sheet open onOpenChange={onOpenChange}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle>{task.title}</SheetTitle>
          <SheetDescription>
            {m.tasks_created_by({ name: personById(people, task.creator).name })}
          </SheetDescription>
        </SheetHeader>
        <SheetBody>
          <div className="@container flex flex-col gap-5">
            <TaskFields
              people={people}
              todayIso={todayIso}
              value={task}
              onChange={update}
              lockDone={Boolean(task.source)}
            />

            <section className="flex flex-col gap-2">
              <h3 className="text-sm font-medium text-foreground">{m.tasks_field_note()}</h3>
              <Textarea
                rows={3}
                value={task.note ?? ""}
                placeholder={m.tasks_field_note_placeholder()}
                onChange={(event) => update({ note: event.target.value })}
              />
            </section>

            <TaskChecklistSection task={task} onUpdate={update} />
            <TaskDiscussionSection task={task} people={people} viewer={viewer} onUpdate={update} />
          </div>
        </SheetBody>
        <SheetFooter>
          <div className="flex w-full items-center gap-2">
            {!task.source && (
              <Button
                variant="danger"
                onClick={() => {
                  const snapshot = task;
                  onRemove(task.id);
                  onOpenChange(false);
                  toast.success(m.tasks_deleted(), {
                    action: {
                      label: m.tasks_undo(),
                      onClick: () => onRestore(snapshot),
                    },
                  });
                }}
              >
                <TrashIcon aria-hidden />
                {m.tasks_delete()}
              </Button>
            )}
            {task.source && (
              <Button
                variant="primary"
                className="ml-auto"
                onClick={() => onOpenSource(task.source!.route)}
              >
                <ArrowTopRightOnSquareIcon aria-hidden />
                {m.tasks_open_source({ source: task.source.label })}
              </Button>
            )}
          </div>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}

function TaskChecklistSection({
  task,
  onUpdate,
}: {
  task: WorkTask;
  onUpdate: (patch: Partial<WorkTask>) => void;
}) {
  const [item, setItem] = useState("");
  const done = checklistDone(task);

  const addItem = () => {
    if (!item.trim()) return;
    onUpdate({
      checklist: [...task.checklist, { id: String(Date.now()), text: item.trim(), done: false }],
    });
    setItem("");
  };

  return (
    <section className="flex flex-col gap-2.5">
      <div className="flex items-center gap-3">
        <h3 className="text-sm font-medium text-foreground">{m.tasks_checklist()}</h3>
        {task.checklist.length > 0 && (
          <span className="text-xs text-muted-foreground tabular">
            {done}/{task.checklist.length}
          </span>
        )}
      </div>
      {task.checklist.length > 0 && <Progress value={(done / task.checklist.length) * 100} />}
      <ul className="flex flex-col gap-1">
        {task.checklist.map((entry) => (
          <li key={entry.id}>
            <label
              htmlFor={`chk-${entry.id}`}
              className="flex min-h-9 cursor-pointer items-start gap-2.5 rounded-md px-1.5 py-2 transition-colors hover:bg-subtle"
            >
              <Checkbox
                id={`chk-${entry.id}`}
                className="mt-0.5"
                checked={entry.done}
                onCheckedChange={(checked) =>
                  onUpdate({
                    checklist: task.checklist.map((current) =>
                      current.id === entry.id ? { ...current, done: checked === true } : current,
                    ),
                  })
                }
              />
              <span className={cn("text-sm", entry.done && "text-muted-foreground line-through")}>
                {entry.text}
              </span>
            </label>
          </li>
        ))}
      </ul>
      <form
        className="flex gap-2"
        onSubmit={(event) => {
          event.preventDefault();
          addItem();
        }}
      >
        <Input
          value={item}
          onChange={(event) => setItem(event.target.value)}
          placeholder={m.tasks_checklist_placeholder()}
          aria-label={m.tasks_checklist_label()}
          className="flex-1"
        />
        <Button type="submit" disabled={!item.trim()}>
          <PlusIcon aria-hidden />
          {m.tasks_checklist_add()}
        </Button>
      </form>
    </section>
  );
}

function TaskDiscussionSection({
  task,
  people,
  viewer,
  onUpdate,
}: {
  task: WorkTask;
  people: readonly TaskPerson[];
  viewer: TaskPerson;
  onUpdate: (patch: Partial<WorkTask>) => void;
}) {
  const [comment, setComment] = useState("");

  const sendComment = () => {
    if (!comment.trim()) return;
    onUpdate({ comments: task.comments + 1 });
    setComment("");
    const names = task.assignees
      .map((assigneeId) => personById(people, assigneeId).name.split(" ")[0])
      .join(", ");
    toast.success(m.tasks_comment_sent(), {
      description: names ? m.tasks_comment_notified({ names }) : undefined,
    });
  };

  return (
    <section className="flex flex-col gap-3">
      <h3 className="text-sm font-medium text-foreground">{m.tasks_discussion()}</h3>
      <form
        className="flex items-start gap-2.5"
        onSubmit={(event) => {
          event.preventDefault();
          sendComment();
        }}
      >
        <Avatar name={viewer.name} size="sm" />
        <Textarea
          rows={2}
          value={comment}
          onChange={(event) => setComment(event.target.value)}
          placeholder={m.tasks_comment_placeholder()}
          aria-label={m.tasks_comment_label()}
          className="flex-1"
        />
        <Button
          type="submit"
          variant="primary"
          disabled={!comment.trim()}
          aria-label={m.tasks_comment_send()}
        >
          <PaperAirplaneIcon aria-hidden />
        </Button>
      </form>
      {task.comments > 0 && (
        <p className="text-xs text-muted-foreground">
          {m.tasks_comment_previous({ count: String(task.comments) })}
        </p>
      )}
    </section>
  );
}
