import type { GradebookAssessment, GradebookPupil } from "@cendekia/api-client/grading";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Input } from "@cendekia/ui/components/input";
import { cn } from "@cendekia/ui/lib/utils";
import type { KeyboardEventHandler } from "react";

import { markOf, parseScore, shownText, type PupilDraft } from "../model/scores";

/** A score from a rubric is not typed: the cell opens the levels. */
function JudgedScore({
  title,
  text,
  low,
  cell,
  onKeyDown,
  onScore,
}: {
  title: string;
  text: string;
  low: boolean;
  cell: string;
  onKeyDown: KeyboardEventHandler<HTMLElement>;
  onScore: () => void;
}) {
  return (
    <Button
      data-cell={cell}
      className="w-16 tabular"
      onKeyDown={onKeyDown}
      aria-label={m.rub_cell({ title, score: text || m.rub_score_none() })}
      onClick={onScore}
    >
      <span className={cn(low && "text-warning-ink")}>{text || m.rub_cell_empty()}</span>
    </Button>
  );
}

/** One score: a field while the subject is open, otherwise the number. Below the score to reach it is amber. */
export function ScoreCell({
  pupil,
  assessment,
  passing,
  draft,
  editable,
  cell,
  onType,
  onKeyDown,
  onScore,
}: {
  pupil: GradebookPupil;
  assessment: GradebookAssessment;
  passing: number;
  draft?: PupilDraft;
  editable: boolean;
  /** Its place, for moving with the keyboard. */
  cell: string;
  onType: (text: string) => void;
  onKeyDown: KeyboardEventHandler<HTMLElement>;
  /** Opens the rubric of the column, whose levels give the score. */
  onScore: () => void;
}) {
  const mark = markOf(pupil, assessment.id);
  if (mark?.excused)
    return <span className="text-xs text-muted-foreground">{m.grd_excused()}</span>;
  const text = shownText(pupil, assessment.id, draft);
  const score = parseScore(text);
  const low = typeof score === "number" && Math.max(score, mark?.remedial ?? 0) < passing;
  return (
    <span className="inline-flex flex-col items-center gap-0.5">
      {editable && assessment.rubric ? (
        <JudgedScore
          title={m.grd_cell({ title: assessment.title, name: pupil.name })}
          text={text}
          low={low}
          cell={cell}
          onKeyDown={onKeyDown}
          onScore={onScore}
        />
      ) : editable ? (
        <Input
          data-cell={cell}
          aria-label={m.grd_cell({ title: assessment.title, name: pupil.name })}
          aria-invalid={score === null || undefined}
          inputMode="numeric"
          enterKeyHint="next"
          autoComplete="off"
          maxLength={3}
          value={text}
          onFocus={(event) => event.currentTarget.select()}
          onKeyDown={onKeyDown}
          onChange={(event) => onType(event.target.value)}
          cell
          low={low}
          changed={draft?.[assessment.id] !== undefined}
          className="w-16"
        />
      ) : (
        <span className={cn("tabular", low && "text-warning-ink")}>{text || "–"}</span>
      )}
      {mark?.remedial !== undefined && (
        <span className="text-xs text-muted-foreground tabular">
          {m.grd_cell_remedial({ score: mark.remedial })}
        </span>
      )}
    </span>
  );
}
