import type { Assignment, AssignmentPupil } from "@cendekia/api-client/learning";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { cn } from "@cendekia/ui/lib/utils";
import { CheckIcon } from "@phosphor-icons/react";
import { useRef, useState, type KeyboardEvent } from "react";

import type { Work } from "../hooks/use-work";
import { isOpen, isScore, shown, stateName, states, type State } from "../model/work";

const none = "none";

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
            <Row key={pupil.studentId} {...{ pupil, work, editable, scored }} onKeyDown={next} />
          ))}
        </ul>
      ) : (
        <EmptyState title={left && !term ? m.lrn_all_recorded() : m.grd_no_match()} />
      )}
    </Card>
  );
}

function Row({
  pupil,
  work,
  editable,
  scored,
  onKeyDown,
}: {
  pupil: AssignmentPupil;
  work: Work;
  editable: boolean;
  scored: boolean;
  onKeyDown: (event: KeyboardEvent<HTMLInputElement>) => void;
}) {
  const { state, score } = shown(pupil, work.drafts);
  const { name, nis } = pupil;
  return (
    <li className="grid grid-cols-[1fr_auto] items-center gap-x-3 gap-y-2 py-3 text-sm sm:flex">
      <div className="col-span-2 min-w-0 flex-1">
        <p className="font-medium">{name}</p>
        <p className="text-muted-foreground tabular">{nis}</p>
      </div>
      <Select
        aria-label={m.lrn_state_of({ name })}
        className="w-full sm:w-52"
        disabled={!editable}
        value={state ?? none}
        onValueChange={(value) => work.state(pupil, value === none ? undefined : (value as State))}
        options={[
          { value: none, label: m.lrn_state_none() },
          ...states.map((value) => ({ value, label: stateName(value) })),
        ]}
      />
      {scored && (
        <Input
          aria-label={m.lrn_score_of({ name })}
          aria-invalid={!isScore(score)}
          className={cn("w-20 text-center tabular", state === "excused" && "invisible")}
          inputMode="numeric"
          maxLength={3}
          placeholder="–"
          disabled={!editable || state === "excused"}
          value={score}
          onChange={(event) => work.score(pupil, event.target.value.trim())}
          onKeyDown={onKeyDown}
        />
      )}
    </li>
  );
}
