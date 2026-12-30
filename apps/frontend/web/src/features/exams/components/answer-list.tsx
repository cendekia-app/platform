import type { ExamItem, ExamPupil } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DataList } from "@cendekia/ui/components/data-list";
import { Input } from "@cendekia/ui/components/input";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { cn } from "@cendekia/ui/lib/utils";
import { useState } from "react";

import { Check } from "~/components/forms/check";
import { RubricScoreButton } from "~/components/rubric/rubric-score-button";

import { isAbsent, levelsOf, missingCount, shown, tapLetter, tapLine } from "../model/answers";
import { canType, isWorking } from "../model/progress";
import { hasKey, letter } from "../model/question";
import type { EntryProps } from "./answer-table";

// A line of an answer is named by its place.
/* oxlint-disable react/no-array-index-key */

/** The same answers on a phone: open one pupil, tap what they chose, and go on to the next. */
export function AnswerList({ items, pupils, answers, editable }: EntryProps) {
  const [open, setOpen] = useState<string>();
  const index = pupils.findIndex(({ studentId }) => studentId === open);
  const pupil = pupils[index];
  const next = pupils[index + 1];
  const about = (one: ExamPupil) => {
    const draft = answers.drafts[one.studentId];
    if (isAbsent(one, draft)) return m.exm_absent();
    if (isWorking(one)) return m.exm_state_working();
    const missing = missingCount(items, one, draft);
    if (missing) return m.exm_missing({ count: missing });
    return draft ? m.exm_unsaved() : m.exm_mark_of({ mark: one.mark ?? 0 });
  };
  return (
    <>
      <DataList
        header={false}
        columns={[
          { label: m.grd_pupil(), main: true },
          { label: m.exm_status(), width: "w-32", align: "right" },
        ]}
        rows={pupils.map((one) => ({
          key: one.studentId,
          onClick: () => setOpen(one.studentId),
          cells: [one.name, about(one)],
        }))}
      />
      {pupil && (
        <Sheet open onOpenChange={(visible) => !visible && setOpen(undefined)}>
          <SheetContent width="md" aria-describedby={undefined}>
            <SheetHeader>
              <SheetTitle>{pupil.name}</SheetTitle>
            </SheetHeader>
            <SheetBody key={pupil.studentId} className="flex flex-col gap-2">
              {!pupil.seat && (
                <Check
                  label={m.exm_absent()}
                  checked={isAbsent(pupil, answers.drafts[pupil.studentId])}
                  onChange={(away) => editable && answers.absent(pupil, away)}
                />
              )}
              {!isAbsent(pupil, answers.drafts[pupil.studentId]) && (
                <ol className="flex flex-col divide-y">
                  {items.map((item) => (
                    <li key={item.number} className="flex gap-3 py-2">
                      <span className="w-6 shrink-0 pt-2.5 text-sm font-semibold tabular">
                        {item.number}
                      </span>
                      {item.rubric ? (
                        <RubricScoreButton
                          className="w-24"
                          title={m.exm_points_for({ number: item.number })}
                          criteria={item.rubric}
                          chosen={levelsOf(item, pupil, answers.drafts[pupil.studentId])}
                          score={shown(item, pupil, answers.drafts[pupil.studentId])}
                          disabled={!editable || !canType(item, pupil)}
                          onPick={(levels) => answers.judge(pupil, item, levels)}
                        />
                      ) : (
                        <TapAnswer
                          item={item}
                          value={shown(item, pupil, answers.drafts[pupil.studentId])}
                          disabled={!editable || !canType(item, pupil)}
                          onChange={(text) => answers.type(pupil, item, text)}
                        />
                      )}
                    </li>
                  ))}
                </ol>
              )}
            </SheetBody>
            <SheetFooter>
              <Button onClick={() => setOpen(undefined)}>{m.exm_done()}</Button>
              {next && (
                <Button variant="primary" onClick={() => setOpen(next.studentId)}>
                  {m.exm_next_pupil()}
                </Button>
              )}
            </SheetFooter>
          </SheetContent>
        </Sheet>
      )}
    </>
  );
}

type TapProps = {
  item: ExamItem;
  value: string;
  disabled: boolean;
  onChange: (value: string) => void;
};

function TapAnswer(props: TapProps) {
  const { item, value, disabled, onChange } = props;
  const { kind, options } = item.question;
  if (!hasKey(kind))
    return (
      <Input
        aria-label={m.exm_points_for({ number: item.number })}
        className="w-24 text-center tabular"
        inputMode="numeric"
        maxLength={3}
        placeholder={m.exm_points_upto({ count: item.maxPoints })}
        value={value}
        disabled={disabled}
        onChange={(event) => onChange(event.target.value)}
      />
    );
  if (kind === "choice" || kind === "multiple")
    return (
      <Letters
        name={m.exm_answer_of({ number: item.number })}
        letters={options.map((_, i) => letter(i))}
        isOn={(one) => value.includes(one)}
        disabled={disabled}
        onTap={(one) => onChange(tapLetter(item, value, one))}
      />
    );
  const letters = kind === "statement" ? ["B", "S"] : options.map((_, i) => letter(i));
  return (
    <div className="flex min-w-0 flex-1 flex-col gap-1.5">
      {options.map((_, line) => (
        <div key={line} className="flex items-start gap-2">
          <span className="w-4 pt-2.5 text-sm text-muted-foreground tabular">{line + 1}</span>
          <Letters
            name={m.exm_answer_line({ number: item.number, line: line + 1 })}
            letters={letters}
            isOn={(one) => value.charAt(line) === one}
            disabled={disabled}
            onTap={(one) => onChange(tapLine(item, value, line, one))}
          />
        </div>
      ))}
    </div>
  );
}

function Letters({
  name,
  letters,
  isOn,
  disabled,
  onTap,
}: {
  name: string;
  letters: string[];
  isOn: (letter: string) => boolean;
  disabled: boolean;
  onTap: (letter: string) => void;
}) {
  return (
    <fieldset aria-label={name} className="flex flex-wrap gap-1.5">
      {letters.map((one) => (
        <button
          key={one}
          type="button"
          aria-pressed={isOn(one)}
          disabled={disabled}
          onClick={() => onTap(one)}
          className={cn(
            "size-11 rounded-md text-sm font-medium shadow-control outline-none focus-visible:shadow-focus disabled:opacity-60",
            isOn(one) ? "bg-primary text-primary-foreground" : "bg-card",
          )}
        >
          {one}
        </button>
      ))}
    </fieldset>
  );
}
