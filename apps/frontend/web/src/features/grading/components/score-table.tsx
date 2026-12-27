import type { Gradebook, GradebookPupil } from "@cendekia/api-client/grading";
import { m } from "@cendekia/i18n/messages";
import { cn } from "@cendekia/ui/lib/utils";
import { useRef, type KeyboardEvent } from "react";

import type { Scores } from "../hooks/use-scores";
import { finalScore } from "../model/scores";
import { ScoreCell } from "./score-cell";

export type EntryProps = {
  book: Gradebook;
  scores: Scores;
  editable: boolean;
  pupils: GradebookPupil[];
  /** Opens one pupil for remedial scores, excusing and the description. */
  onPupil?: (pupil: GradebookPupil) => void;
};

const steps: Record<string, [row: number, column: number]> = {
  ArrowDown: [1, 0],
  ArrowUp: [-1, 0],
  ArrowRight: [0, 1],
  ArrowLeft: [0, -1],
};

const stepOf = ({ key, shiftKey }: KeyboardEvent) =>
  key === "Enter" ? (shiftKey ? steps.ArrowUp : steps.ArrowDown) : steps[key];

/** Inside a number the side arrows move the caret; at its edge, or with all of it selected, they change cell. */
function leaves(
  { selectionStart: from, selectionEnd: to, value }: HTMLInputElement,
  across: number,
) {
  const whole = from === 0 && to === value.length;
  return whole || (from === to && from === (across > 0 ? value.length : 0));
}

/** Every assessment of every pupil. Enter and the arrow keys move between cells, as in a spreadsheet. */
export function ScoreTable({ book, scores, editable, pupils, onPupil }: EntryProps) {
  const table = useRef<HTMLTableElement>(null);
  const weighted = book.method === "weighted";

  function move(event: KeyboardEvent<HTMLInputElement>) {
    const input = event.currentTarget;
    const step = stepOf(event);
    if (!step || event.nativeEvent.isComposing) return;
    const [down, across] = step;
    if (across && !leaves(input, across)) return;
    event.preventDefault();
    let [row = 0, column = 0] = (input.dataset.cell ?? "").split(":").map(Number);
    while (row >= 0 && row < pupils.length && column >= 0 && column < book.plan.length) {
      row += down;
      column += across;
      const next = table.current?.querySelector<HTMLInputElement>(`[data-cell="${row}:${column}"]`);
      if (next) return next.focus();
    }
  }

  return (
    <>
      {/* The pupil's name stays in view while the assessments scroll sideways. */}
      <section aria-label={book.subjectName} className="overflow-x-auto">
        <table ref={table} className="w-full border-separate border-spacing-0 text-sm">
          <thead>
            <tr className="text-xs text-muted-foreground *:border-b *:px-3 *:py-2.5 *:align-bottom *:font-medium">
              <th scope="col" className="sticky left-0 z-10 min-w-52 bg-card text-left">
                {m.grd_pupil()}
              </th>
              {book.plan.map((a) => (
                <th key={a.id} scope="col" className="w-28 min-w-24 text-center" title={a.topic}>
                  <span className="line-clamp-2">{a.title}</span>
                  {weighted && (
                    <span className="block font-normal text-faint-foreground">
                      {m.grd_weight_of({ weight: a.weight })}
                    </span>
                  )}
                </th>
              ))}
              <th scope="col" className="w-28 min-w-24 text-center">
                {m.grd_final()}
              </th>
            </tr>
          </thead>
          <tbody>
            {pupils.map((pupil, row) => {
              const draft = scores.drafts[pupil.studentId];
              const final = finalScore(book, pupil, draft);
              return (
                <tr key={pupil.studentId} className="*:border-b *:px-3 *:py-1.5 last:*:border-b-0">
                  <th scope="row" className="sticky left-0 z-10 bg-card text-left font-medium">
                    <PupilName pupil={pupil} onOpen={onPupil} />
                  </th>
                  {book.plan.map((assessment, column) => (
                    <td key={assessment.id} className="text-center">
                      <ScoreCell
                        pupil={pupil}
                        assessment={assessment}
                        passing={book.passing}
                        draft={draft}
                        editable={editable}
                        cell={`${row}:${column}`}
                        onType={(text) => scores.type(pupil, assessment.id, text)}
                        onKeyDown={move}
                      />
                    </td>
                  ))}
                  <td
                    className={cn(
                      "text-center text-base font-semibold tabular",
                      final !== undefined && final < book.passing && "text-warning-ink",
                    )}
                  >
                    {final ?? "–"}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </section>
      {editable && (
        <p className="border-t px-5 py-3 text-sm text-muted-foreground">{m.grd_table_hint()}</p>
      )}
    </>
  );
}

export function PupilName({
  pupil,
  onOpen,
}: {
  pupil: GradebookPupil;
  onOpen?: (pupil: GradebookPupil) => void;
}) {
  if (!onOpen) return pupil.name;
  return (
    <button
      type="button"
      onClick={() => onOpen(pupil)}
      className="-mx-1.5 min-h-9 rounded-sm px-1.5 text-left font-medium outline-none hover:underline focus-visible:shadow-focus pointer-coarse:min-h-11"
    >
      {pupil.name}
    </button>
  );
}
