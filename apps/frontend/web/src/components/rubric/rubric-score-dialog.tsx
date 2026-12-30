import type { Criterion } from "@cendekia/api-client/grading";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { rubricMost, rubricScore } from "~/lib/rubric";

/** One pupil scored by choosing a level for each criterion. The score is their sum and is never typed. */
export function RubricScoreDialog<T>({
  title,
  criteria,
  chosen,
  submit = m.rub_score_save(),
  send,
  onSaved,
  onClose,
}: {
  title: string;
  criteria: readonly Criterion[];
  /** The levels saved now. */
  chosen?: readonly number[];
  /** What the button says when the levels are saved later, with the page. */
  submit?: string;
  /** Without levels the score is taken away. */
  send: (levels: number[] | undefined) => Promise<T>;
  onSaved: (saved: T) => void;
  onClose: () => void;
}) {
  const [picked, setPicked] = useState<(number | undefined)[]>(() =>
    criteria.map((_, at) => chosen?.[at]),
  );
  const [clearing, clear] = useState(false);
  return (
    <FormDialog
      wide
      title={title}
      submit={clearing ? m.rub_score_remove() : submit}
      send={() => {
        if (clearing) return send(undefined);
        const levels = picked.filter((level) => level !== undefined);
        return levels.length === criteria.length
          ? send(levels)
          : Promise.reject(new FormError(m.rub_pick_all()));
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => (
        <>
          {criteria.map((criterion, at) => (
            <fieldset key={criterion.name} className="flex min-w-0 flex-col gap-2">
              <legend className="mb-2 text-sm font-medium wrap-anywhere">{criterion.name}</legend>
              <ChoiceGroup
                aria-label={criterion.name}
                value={clearing ? "" : String(picked[at] ?? "")}
                onValueChange={(value) => {
                  changed();
                  clear(false);
                  setPicked((now) => now.with(at, Number(value)));
                }}
              >
                {criterion.levels.map((level, index) => (
                  <ChoiceItem key={level.name} value={String(index)}>
                    <span className="flex justify-between gap-3 font-medium">
                      <span className="wrap-anywhere">{level.name}</span>
                      <span className="tabular">{formatNumber(level.points)}</span>
                    </span>
                    {level.description && (
                      <span className="block wrap-anywhere text-muted-foreground">
                        {level.description}
                      </span>
                    )}
                  </ChoiceItem>
                ))}
              </ChoiceGroup>
            </fieldset>
          ))}
          <output className="block text-base font-semibold tabular">
            {clearing
              ? m.rub_score_none()
              : m.rub_score_of({
                  score: formatNumber(rubricScore(criteria, picked)),
                  most: formatNumber(rubricMost(criteria)),
                })}
          </output>
          {chosen && !clearing && (
            <Button
              variant="ghost"
              className="self-start"
              onClick={() => {
                changed();
                clear(true);
              }}
            >
              {m.rub_score_remove()}
            </Button>
          )}
        </>
      )}
    </FormDialog>
  );
}
