import type { Graduate } from "@cendekia/api-client/administration";
import { m } from "@cendekia/i18n/messages";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { cn } from "@cendekia/ui/lib/utils";
import type { KeyboardEventHandler } from "react";

import type { Entry } from "../hooks/use-graduate-drafts";
import { decisionOf, markText, parseMark } from "../model/marks";

const options = () => [
  { value: "yes", label: m.ofc_graduated() },
  { value: "no", label: m.ofc_not_graduated() },
];

/** Whether one pupil graduated. */
export function DecisionField({ one, entry }: { one: Graduate; entry: Entry }) {
  const graduated = decisionOf(one, entry.drafts[one.pupil.id]);
  return (
    <Select
      aria-label={m.ofc_decision_of({ name: one.pupil.name })}
      className="w-full"
      placeholder={m.ofc_pick()}
      value={graduated === undefined ? "" : graduated ? "yes" : "no"}
      onValueChange={(value) => entry.decide(one, value === "yes")}
      options={options()}
    />
  );
}

/** One mark of one pupil, as text until it is saved. */
export function MarkField({
  one,
  column,
  subject,
  entry,
  className,
  cell,
  onKeyDown,
}: {
  one: Graduate;
  column: number;
  subject: string;
  entry: Entry;
  className?: string;
  /** Its place in a table, for moving with the keyboard. */
  cell?: string;
  onKeyDown?: KeyboardEventHandler<HTMLInputElement>;
}) {
  const draft = entry.drafts[one.pupil.id];
  const text = markText(one, column, draft);
  return (
    <Input
      data-cell={cell}
      aria-label={m.grd_cell({ title: subject, name: one.pupil.name })}
      aria-invalid={parseMark(text) === null || undefined}
      inputMode="decimal"
      enterKeyHint="next"
      autoComplete="off"
      maxLength={6}
      value={text}
      onFocus={(event) => event.currentTarget.select()}
      onKeyDown={onKeyDown}
      onChange={(event) => entry.type(one, column, event.target.value)}
      className={cn(
        "px-1 text-center tabular",
        draft?.marks[column] !== undefined && "bg-primary-soft/60",
        className,
      )}
    />
  );
}
