import type { ExamItem, ExamPupil } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Input } from "@cendekia/ui/components/input";
import { cn } from "@cendekia/ui/lib/utils";
import { useRef, type KeyboardEvent } from "react";

import { RubricScoreButton } from "~/components/rubric/rubric-score-button";
import { leaves } from "~/hooks/use-cell-keys";

import type { Answers } from "../hooks/use-answers";
import { isAbsent, isFull, levelsOf, readAnswer, shown, type Draft } from "../model/answers";
import { canType, isWorking } from "../model/progress";
import { hasKey, perLine } from "../model/question";

export type EntryProps = {
  items: ExamItem[];
  pupils: ExamPupil[];
  answers: Answers;
  editable: boolean;
};

const steps: Record<string, [row: number, column: number]> = {
  Enter: [1, 0],
  ArrowDown: [1, 0],
  ArrowUp: [-1, 0],
  ArrowRight: [0, 1],
  ArrowLeft: [0, -1],
};

/** Every answer of every pupil. A whole answer moves on to the next question by itself, so a sheet is typed blind. */
export function AnswerTable({ items, pupils, answers, editable }: EntryProps) {
  const table = useRef<HTMLTableElement>(null);
  const focus = (row: number, column: number) => {
    const next = table.current?.querySelector<HTMLInputElement>(`[data-cell="${row}:${column}"]`);
    next?.focus();
    return !!next;
  };
  function move(event: KeyboardEvent<HTMLElement>, row: number, column: number) {
    const step = steps[event.key];
    if (!step || event.nativeEvent.isComposing) return;
    // Enter on the button of a rubric opens its levels.
    if (event.key === "Enter" && !(event.currentTarget instanceof HTMLInputElement)) return;
    const [down, across] = step;
    if (across && !leaves(event.currentTarget, across)) return;
    event.preventDefault();
    // Absent pupils have no cells: go past them.
    if (across) focus(row, column + across);
    else
      for (let r = row + down; r >= 0 && r < pupils.length; r += down) if (focus(r, column)) return;
  }
  return (
    <>
      <section aria-label={m.exm_answers()} className="overflow-x-auto">
        <table ref={table} className="w-full border-separate border-spacing-0 text-sm">
          <thead>
            <tr className="text-xs text-muted-foreground *:border-b *:px-1 *:py-2.5 *:font-medium">
              <th scope="col" className="sticky left-0 z-10 min-w-48 bg-card ps-4! text-left">
                {m.grd_pupil()}
              </th>
              <th scope="col">{m.exm_present()}</th>
              {items.map(({ number }) => (
                <th key={number} scope="col" className="text-center tabular">
                  {number}
                </th>
              ))}
              <th scope="col" className="pe-4! text-center">
                {m.exm_mark()}
              </th>
            </tr>
          </thead>
          <tbody>
            {pupils.map((pupil, row) => {
              const draft = answers.drafts[pupil.studentId];
              const away = isAbsent(pupil, draft);
              const instead = away
                ? m.exm_absent()
                : isWorking(pupil)
                  ? m.exm_state_working()
                  : undefined;
              return (
                <tr key={pupil.studentId} className="*:border-b *:px-1 *:py-1.5 last:*:border-b-0">
                  <th
                    scope="row"
                    className="sticky left-0 z-10 bg-card ps-4! text-left font-medium"
                  >
                    {pupil.name}
                  </th>
                  <td className="text-center">
                    <Checkbox
                      className="mx-auto"
                      aria-label={m.exm_present_of({ name: pupil.name })}
                      disabled={!editable || !!pupil.seat}
                      checked={!away}
                      onCheckedChange={(here) => answers.absent(pupil, here !== true)}
                    />
                  </td>
                  {instead ? (
                    <td colSpan={items.length} className="text-muted-foreground">
                      {instead}
                    </td>
                  ) : (
                    items.map((item, column) => (
                      <td key={item.number} className="text-center">
                        <AnswerCell
                          {...{ item, pupil, draft }}
                          onJudge={(levels) => answers.judge(pupil, item, levels)}
                          editable={editable && canType(item, pupil)}
                          cell={`${row}:${column}`}
                          onKeyDown={(event) => move(event, row, column)}
                          onType={(text) => {
                            answers.type(pupil, item, text);
                            if (isFull(item, text)) focus(row, column + 1);
                          }}
                        />
                      </td>
                    ))
                  )}
                  <td className="pe-4! text-center text-base font-semibold tabular">
                    {draft ? "…" : (pupil.mark ?? "–")}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </section>
      {editable && (
        <p className="border-t px-4 py-3 text-sm text-muted-foreground">{m.exm_table_hint()}</p>
      )}
    </>
  );
}

function AnswerCell({
  item,
  pupil,
  draft,
  editable,
  cell,
  onType,
  onJudge,
  onKeyDown,
}: {
  item: ExamItem;
  pupil: ExamPupil;
  draft?: Draft;
  onJudge: (levels: number[] | undefined) => void;
  editable: boolean;
  cell: string;
  onType: (text: string) => void;
  onKeyDown: (event: KeyboardEvent<HTMLElement>) => void;
}) {
  const text = shown(item, pupil, draft);
  const { kind, options, key } = item.question;
  const keyed = hasKey(kind);
  const wrong = keyed && text !== "" && readAnswer(item, text) !== key;
  if (!editable)
    return <span className={cn("tabular", wrong && "text-warning-ink")}>{text || "–"}</span>;
  if (item.rubric)
    return (
      <RubricScoreButton
        data-cell={cell}
        className="w-14"
        title={m.exm_cell({ number: item.number, name: pupil.name })}
        criteria={item.rubric}
        chosen={levelsOf(item, pupil, draft)}
        score={text}
        onPick={onJudge}
        onKeyDown={onKeyDown}
      />
    );
  return (
    <Input
      data-cell={cell}
      aria-label={m.exm_cell({ number: item.number, name: pupil.name })}
      aria-invalid={(text !== "" && readAnswer(item, text) === undefined) || undefined}
      inputMode={keyed ? "text" : "numeric"}
      autoCapitalize="characters"
      autoComplete="off"
      spellCheck={false}
      maxLength={keyed ? 20 : 3}
      value={text}
      onFocus={(event) => event.currentTarget.select()}
      onKeyDown={onKeyDown}
      onChange={(event) => onType(event.target.value.toUpperCase())}
      cell
      changed={draft?.cells[item.number] !== undefined}
      className={cn(
        "mx-auto",
        perLine(kind) && options.length > 3 ? "w-24" : kind === "choice" ? "w-10" : "w-14",
      )}
    />
  );
}
