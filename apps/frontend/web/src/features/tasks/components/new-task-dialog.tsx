import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Textarea } from "@cendekia/ui/components/textarea";
import { PlusIcon } from "@heroicons/react/16/solid";
import { useState } from "react";
import { toast } from "sonner";

import type { NewWorkTask, TaskPerson, TaskStatus } from "../model/task";
import { TaskFields, type TaskDraft } from "./task-fields";

/**
 * Creates a task in the column it was opened from; the title is the only required field. Render
 * with key={status} so a new column resets the draft.
 */
export function NewTaskDialog({
  status,
  people,
  creatorId,
  todayIso,
  onClose,
  onCreate,
}: {
  status: TaskStatus | null;
  people: readonly TaskPerson[];
  creatorId: string;
  todayIso: string;
  onClose: () => void;
  onCreate: (task: NewWorkTask) => void;
}) {
  const [title, setTitle] = useState("");
  const [note, setNote] = useState("");
  const [draft, setDraft] = useState<TaskDraft>({
    status: status ?? "todo",
    priority: "normal",
    assignees: [],
    due: undefined,
    module: undefined,
  });
  const [tried, setTried] = useState(false);

  const reset = () => {
    setTitle("");
    setNote("");
    setTried(false);
    setDraft({
      status: status ?? "todo",
      priority: "normal",
      assignees: [],
      due: undefined,
      module: undefined,
    });
  };

  const create = () => {
    setTried(true);
    if (!title.trim()) return;
    onCreate({
      ...draft,
      title: title.trim(),
      note: note.trim() || undefined,
      creator: creatorId,
      checklist: [],
      comments: 0,
    });
    toast.success(m.tasks_created(), {
      description: draft.assignees.length
        ? m.tasks_created_notified()
        : m.tasks_created_unassigned(),
    });
    reset();
    onClose();
  };

  const handleClose = (open: boolean) => {
    if (!open) {
      reset();
      onClose();
    }
  };

  return (
    <Dialog open={status !== null} onOpenChange={handleClose}>
      <DialogContent size="lg">
        <DialogHeader>
          <DialogTitle>{m.tasks_new()}</DialogTitle>
        </DialogHeader>
        <DialogBody>
          <form
            id="new-task-form"
            className="@container flex flex-col gap-4"
            onSubmit={(event) => {
              event.preventDefault();
              create();
            }}
          >
            <Field
              label={m.tasks_field_title()}
              error={tried && !title.trim() ? m.tasks_field_title_error() : undefined}
            >
              <Input
                value={title}
                onChange={(event) => setTitle(event.target.value)}
                placeholder={m.tasks_field_title_placeholder()}
                aria-invalid={tried && !title.trim() ? true : undefined}
              />
            </Field>
            <Field label={m.tasks_field_note()} hint={m.tasks_field_note_optional()}>
              <Textarea rows={2} value={note} onChange={(event) => setNote(event.target.value)} />
            </Field>
            <TaskFields
              people={people}
              todayIso={todayIso}
              value={draft}
              onChange={(patch) => setDraft((current) => ({ ...current, ...patch }))}
            />
          </form>
        </DialogBody>
        <DialogFooter>
          <Button onClick={() => handleClose(false)}>{m.tasks_cancel()}</Button>
          <Button variant="primary" onClick={create}>
            <PlusIcon aria-hidden />
            {m.tasks_create()}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
