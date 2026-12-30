import type { ChildAssignment, ChildAssignments } from "@cendekia/api-client/learning";
import { formatDate, formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";
import { ClipboardTextIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { FormDialog } from "~/components/forms/form-sheet";
import { RubricLevels } from "~/components/rubric/rubric-levels";
import { formText } from "~/lib/form-text";
import { deviceZone } from "~/lib/zoned-time";

import { childTasksQuery, handIn } from "../hooks/child-api";
import type { Part } from "../model/part";
import { PartCard } from "./part-card";
import { ReaderRow, RowText, rowClass } from "./reader-row";

const recentTasks = 4;

const states: Record<
  NonNullable<ChildAssignment["state"]>,
  { tone: BadgeTone; label: () => string }
> = {
  handed_in: { tone: "success", label: m.tsk_handed_in },
  late: { tone: "warning", label: m.lrn_state_late },
  missing: { tone: "danger", label: m.lrn_state_missing },
  excused: { tone: "neutral", label: m.lrn_state_excused },
};

/** Without an assignment there is no card. */
const orNothing = (part: Part<ChildAssignments>): Part<ChildAssignments> =>
  "absent" in part || part.items.length ? part : { absent: "" };

/** The child's assignments, the next one due first (0047 FR-002). Only the student hands in. */
export function ChildTasks({ child, self }: { child: string; self: boolean }) {
  const query = useQuery({ ...childTasksQuery(child), select: orNothing });
  const [all, showAll] = useState(false);
  return (
    <PartCard title={m.nav_assignments()} icon={<ClipboardTextIcon />} query={query} only>
      {({ items }) => (
        <>
          <ul className="divide-y divide-border">
            {items.slice(0, all ? undefined : recentTasks).map((task) =>
              self && task.open ? (
                <OpenTask key={task.id} child={child} task={task} />
              ) : (
                <ReaderRow
                  key={task.id}
                  title={task.title}
                  about={aboutTask(task)}
                  badge={<TaskBadge task={task} />}
                >
                  <TaskText task={task} />
                </ReaderRow>
              ),
            )}
          </ul>
          {!all && items.length > recentTasks && (
            <Button className="mt-3 min-h-11 self-start" onClick={() => showAll(true)}>
              {m.deposit_more()}
            </Button>
          )}
        </>
      )}
    </PartCard>
  );
}

const aboutTask = ({ subjectName, dueOn }: ChildAssignment) =>
  m.tsk_due_line({ subject: subjectName, day: formatDate(new Date(dueOn), { month: "short" }) });

function TaskBadge({ task: { state, score } }: { task: ChildAssignment }) {
  if (score !== undefined) return <Badge tone="success">{m.exm_mark_of({ mark: score })}</Badge>;
  if (!state) return null;
  const { tone, label } = states[state];
  return <Badge tone={tone}>{label()}</Badge>;
}

const Told = ({ name, text }: { name: string; text: string }) => (
  <section className="flex flex-col gap-1">
    <h3 className="font-medium">{name}</h3>
    <p className="wrap-anywhere whitespace-pre-line">{text}</p>
  </section>
);

function TaskText({ task }: { task: ChildAssignment }) {
  const { instructions, sent, note, topic, rubric } = task;
  return (
    <div className="flex flex-col gap-5 text-sm">
      {rubric && <RubricLevels criteria={rubric} />}
      {note && <Told name={m.lrn_note()} text={note} />}
      <Told name={m.lrn_instructions()} text={instructions || topic} />
      {sent && <Told name={m.tsk_answer()} text={sent.text} />}
    </div>
  );
}

function OpenTask({ child, task }: { child: string; task: ChildAssignment }) {
  const client = useQueryClient();
  const [writing, write] = useState(false);
  const { title, instructions, topic, sent } = task;
  return (
    <li>
      <button type="button" className={rowClass} onClick={() => write(true)}>
        <RowText title={title} about={aboutTask(task)} badge={<TaskBadge task={task} />} />
      </button>
      {writing && (
        <FormDialog
          wide
          title={title}
          description={
            sent &&
            m.tsk_sent_at({ time: formatDateTime(new Date(sent.at), { timeZone: deviceZone() }) })
          }
          submit={sent ? m.tsk_hand_in_again() : m.tsk_hand_in()}
          send={(_, form) => handIn(child, task.id, formText(form, "text"))}
          onSaved={() => {
            write(false);
            toast.success(m.tsk_handed_in_told());
            void client.invalidateQueries({ queryKey: childTasksQuery(child).queryKey });
          }}
          onClose={() => write(false)}
        >
          {(errors) => (
            <>
              <p className="text-sm wrap-anywhere whitespace-pre-line">{instructions || topic}</p>
              <Field label={m.tsk_answer()} error={errors.text}>
                <Textarea
                  name="text"
                  required
                  maxLength={10_000}
                  className="min-h-48"
                  defaultValue={sent?.text}
                />
              </Field>
            </>
          )}
        </FormDialog>
      )}
    </li>
  );
}
