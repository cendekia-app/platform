import type { GradebookAssessment, GradebookPupil } from "@cendekia/api-client/grading";
import { m } from "@cendekia/i18n/messages";
import { Input } from "@cendekia/ui/components/input";
import { cn } from "@cendekia/ui/lib/utils";
import type { KeyboardEventHandler } from "react";

import { markOf, parseScore, shownText, type PupilDraft } from "../model/scores";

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
}: {
  pupil: GradebookPupil;
  assessment: GradebookAssessment;
  passing: number;
  draft?: PupilDraft;
  editable: boolean;
  /** Its place, for moving with the keyboard. */
  cell: string;
  onType: (text: string) => void;
  onKeyDown: KeyboardEventHandler<HTMLInputElement>;
}) {
  const mark = markOf(pupil, assessment.id);
  if (mark?.excused)
    return <span className="text-xs text-muted-foreground">{m.grd_excused()}</span>;
  const text = shownText(pupil, assessment.id, draft);
  const score = parseScore(text);
  const low = typeof score === "number" && Math.max(score, mark?.remedial ?? 0) < passing;
  return (
    <span className="inline-flex flex-col items-center gap-0.5">
      {editable ? (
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
          className={cn(
            "w-16 px-1 text-center tabular",
            low && "text-warning-ink",
            draft?.[assessment.id] !== undefined && "bg-primary-soft/60",
          )}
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
