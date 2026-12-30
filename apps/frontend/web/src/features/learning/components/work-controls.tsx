import type { AssignmentPupil } from "@cendekia/api-client/learning";
import { m } from "@cendekia/i18n/messages";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { cn } from "@cendekia/ui/lib/utils";
import type { KeyboardEvent } from "react";

import { RubricScoreButton } from "~/components/rubric/rubric-score-button";

import type { Work } from "../hooks/use-work";
import { isScore, shown, stateName, states, type State } from "../model/work";

const none = "none";

type Props = { pupil: AssignmentPupil; work: Work; editable: boolean };

export function StateSelect({ pupil, work, editable, className }: Props & { className?: string }) {
  return (
    <Select
      aria-label={m.lrn_state_of({ name: pupil.name })}
      className={className}
      disabled={!editable}
      value={shown(pupil, work.drafts).state ?? none}
      onValueChange={(value) => work.state(pupil, value === none ? undefined : (value as State))}
      options={[
        { value: none, label: m.lrn_state_none() },
        ...states.map((value) => ({ value, label: stateName(value) })),
      ]}
    />
  );
}

/** An excused pupil gets no score; the space stays, so the column does not jump. */
export function ScoreInput({
  pupil,
  work,
  editable,
  onKeyDown,
}: Props & { onKeyDown?: (event: KeyboardEvent<HTMLInputElement>) => void }) {
  const { state, score, levels } = shown(pupil, work.drafts);
  if (work.rubric)
    return (
      <RubricScoreButton
        title={m.lrn_score_of({ name: pupil.name })}
        className={cn(state === "excused" && "invisible")}
        criteria={work.rubric}
        chosen={levels}
        score={score}
        disabled={!editable || state === "excused"}
        onPick={(next) => work.judge(pupil, next)}
      />
    );
  return (
    <Input
      aria-label={m.lrn_score_of({ name: pupil.name })}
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
  );
}
