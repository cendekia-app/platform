import { m } from "@cendekia/i18n/messages";
import { Select } from "@cendekia/ui/components/select";
import { cn } from "@cendekia/ui/lib/utils";
import { useRef, useState, type KeyboardEvent } from "react";

import { finalScore } from "../model/scores";
import { ScoreCell } from "./score-cell";
import { FinalScore, PupilName, type EntryProps } from "./score-table";

const final = "final";

/** The same scores on a phone: one assessment at a time, filled in from top to bottom. */
export function ScoreColumn({ book, scores, editable, pupils, onPupil, onScore }: EntryProps) {
  const list = useRef<HTMLUListElement>(null);
  const [picked, pick] = useState<string>();
  const assessment = book.plan.find(({ id }) => id === picked) ?? book.plan[0];
  const next = (event: KeyboardEvent<HTMLElement>) => {
    // Enter on the button of a rubric opens its levels.
    if (event.key !== "Enter" || !(event.currentTarget instanceof HTMLInputElement)) return;
    event.preventDefault();
    const inputs = [...(list.current?.querySelectorAll<HTMLInputElement>("[data-cell]") ?? [])];
    const after = inputs[inputs.indexOf(event.currentTarget) + 1];
    if (after) after.focus();
    else event.currentTarget.blur();
  };
  const showFinal = picked === final || !assessment;
  return (
    <>
      <div className="border-b px-4 py-3">
        <Select
          aria-label={m.grd_assessment()}
          value={showFinal ? final : assessment.id}
          onValueChange={pick}
          options={[
            ...book.plan.map(({ id, title }) => ({ value: id, label: title })),
            { value: final, label: m.grd_final() },
          ]}
        />
      </div>
      <ul ref={list} className="flex flex-col divide-y">
        {pupils.map((pupil, row) => {
          const draft = scores.drafts[pupil.studentId];
          const total = finalScore(book, pupil, draft);
          return (
            <li
              key={pupil.studentId}
              className="flex min-h-14 items-center gap-3 px-4 py-2 text-sm"
            >
              <span className="min-w-0 flex-1 font-medium">
                <PupilName pupil={pupil} onOpen={onPupil} />
              </span>
              {showFinal ? (
                <span
                  className={cn(
                    "text-base font-semibold tabular",
                    total !== undefined && total < book.passing && "text-warning-ink",
                  )}
                >
                  <FinalScore book={book} score={total} />
                </span>
              ) : (
                <ScoreCell
                  pupil={pupil}
                  assessment={assessment}
                  passing={book.passing}
                  draft={draft}
                  editable={editable}
                  cell={`${row}:0`}
                  onType={(text) => scores.type(pupil, assessment.id, text)}
                  onKeyDown={next}
                  onScore={() => onScore(pupil, assessment)}
                />
              )}
            </li>
          );
        })}
      </ul>
      {editable && (
        <p className="border-t px-4 py-3 text-sm text-muted-foreground">{m.grd_column_hint()}</p>
      )}
    </>
  );
}
