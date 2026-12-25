import type { Assignment, AssignmentPupil } from "@cendekia/api-client/learning";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { CheckIcon, FileTextIcon, NotePencilIcon } from "@phosphor-icons/react";
import { useRef, useState, type KeyboardEvent } from "react";

import type { Work } from "../hooks/use-work";
import { isOpen, shown } from "../model/work";
import { ScoreInput, StateSelect } from "./work-controls";
import { WorkSheet } from "./work-sheet";

/** Every pupil of the class with the state of their work and, when it is scored, the score. */
export function WorkList({
  assignment,
  work,
  editable,
}: {
  assignment: Assignment;
  work: Work;
  editable: boolean;
}) {
  const { items, scored } = assignment;
  const [term, search] = useState("");
  // The pupils who were open when the filter was set stay listed while they are filled in.
  const [left, leave] = useState<ReadonlySet<string>>();
  const list = useRef<HTMLUListElement>(null);
  const [reading, read] = useState<string>();
  const open = items.filter((pupil) => isOpen(shown(pupil, work.drafts), scored));
  const blank = items.some((pupil) => !shown(pupil, work.drafts).state);
  const pupils = items.filter(
    ({ studentId, name, nis }) =>
      (!left || left.has(studentId)) &&
      `${name} ${nis}`.toLowerCase().includes(term.trim().toLowerCase()),
  );
  const next = (event: KeyboardEvent<HTMLInputElement>) => {
    if (event.key !== "Enter") return;
    event.preventDefault();
    const cells = [...(list.current?.querySelectorAll<HTMLInputElement>("input") ?? [])];
    const enabled = cells.filter(({ disabled }) => !disabled);
    const step = event.shiftKey ? -1 : 1;
    enabled[enabled.indexOf(event.currentTarget) + step]?.focus();
  };
  if (!items.length)
    return (
      <Card>
        <EmptyState title={m.grd_no_pupils()} />
      </Card>
    );
  return (
    <Card>
      <Toolbar
        inset
        className="border-b"
        search={term}
        onSearch={search}
        placeholder={m.grd_search()}
        status={{
          value: left ? "open" : "all",
          onChange: (value: "all" | "open") =>
            leave(value === "open" ? new Set(open.map((p) => p.studentId)) : undefined),
          options: [
            { value: "all", label: m.grd_everyone() },
            { value: "open", label: m.grd_only_missing(), count: open.length },
          ],
        }}
        actions={
          editable &&
          blank && (
            <Button onClick={work.everybody}>
              <CheckIcon aria-hidden />
              {m.lrn_everybody_in()}
            </Button>
          )
        }
      />
      {pupils.length ? (
        <ul ref={list} className="flex flex-col divide-y px-4 sm:px-5">
          {pupils.map((pupil) => (
            <Row
              key={pupil.studentId}
              {...{ pupil, work, editable, scored }}
              onRead={() => read(pupil.studentId)}
              onKeyDown={next}
            />
          ))}
        </ul>
      ) : (
        <EmptyState title={left && !term ? m.lrn_all_recorded() : m.grd_no_match()} />
      )}
      {reading && (
        <WorkSheet {...{ pupils, work, editable, scored }} open={reading} onOpen={read} />
      )}
    </Card>
  );
}

function Row({
  pupil,
  work,
  editable,
  scored,
  onRead,
  onKeyDown,
}: {
  pupil: AssignmentPupil;
  work: Work;
  editable: boolean;
  scored: boolean;
  onRead: () => void;
  onKeyDown: (event: KeyboardEvent<HTMLInputElement>) => void;
}) {
  const { name, nis, sent } = pupil;
  const { note } = shown(pupil, work.drafts);
  const controls = { pupil, work, editable };
  return (
    <li className="grid grid-cols-[1fr_auto] items-center gap-x-3 gap-y-2 py-3 text-sm sm:flex">
      <div className="col-span-2 flex min-w-0 flex-1 items-center gap-3">
        <div className="min-w-0 flex-1">
          <p className="font-medium">{name}</p>
          <p className="text-muted-foreground tabular">{nis}</p>
        </div>
        <Button
          variant="ghost"
          aria-label={sent ? m.lrn_read_of({ name }) : m.lrn_note_of({ name })}
          onClick={onRead}
        >
          {sent ? <FileTextIcon aria-hidden /> : <NotePencilIcon aria-hidden />}
          {sent ? m.lrn_read() : note ? m.lrn_note_open() : m.lrn_note_add()}
        </Button>
      </div>
      <StateSelect {...controls} className="w-full sm:w-52" />
      {scored && <ScoreInput {...controls} onKeyDown={onKeyDown} />}
    </li>
  );
}
