import type { Criterion } from "@cendekia/api-client/grading";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { cn } from "@cendekia/ui/lib/utils";
import { useState, type KeyboardEventHandler } from "react";

import { RubricScoreDialog } from "./rubric-score-dialog";

/** A score that is still to save and comes from a rubric: a button in place of the number field. */
export function RubricScoreButton({
  title,
  criteria,
  chosen,
  score,
  disabled,
  onPick,
  onKeyDown,
  className,
  "data-cell": cell,
}: {
  /** Names the work and the pupil. */
  title: string;
  criteria: readonly Criterion[];
  chosen?: readonly number[];
  /** As shown now, empty without one. */
  score: string;
  disabled?: boolean;
  onPick: (levels: number[] | undefined) => void;
  /** Moves between the cells of a table; Enter keeps opening the levels. */
  onKeyDown?: KeyboardEventHandler<HTMLElement>;
  className?: string;
  "data-cell"?: string;
}) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button
        data-cell={cell}
        className={cn("w-20 tabular", className)}
        aria-label={m.rub_cell({ title, score: score || m.rub_score_none() })}
        disabled={disabled}
        onKeyDown={onKeyDown}
        onClick={() => setOpen(true)}
      >
        {score || m.rub_cell_empty()}
      </Button>
      {open && (
        <RubricScoreDialog
          title={title}
          submit={m.rub_score_use()}
          criteria={criteria}
          chosen={chosen}
          send={(levels) => Promise.resolve(levels)}
          onSaved={(levels) => {
            onPick(levels);
            setOpen(false);
          }}
          onClose={() => setOpen(false)}
        />
      )}
    </>
  );
}
