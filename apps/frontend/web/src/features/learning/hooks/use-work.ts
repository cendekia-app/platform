import { ApiError } from "@cendekia/api-client";
import type { Assignment, AssignmentPupil } from "@cendekia/api-client/learning";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import type { Unsaved } from "~/components/forms/save-bar";
import { useWhenChanged } from "~/hooks/use-when-changed";

import {
  allHandedIn,
  isScore,
  setLevels,
  setNote,
  setScore,
  setState,
  toChanges,
  withoutLevels,
  type Drafts,
  type State,
} from "../model/work";
import { keys, learningApi } from "./learning-api";

/** What was ticked and typed for one class and is still to save. */
export function useWork(unit: string, assignment: Assignment) {
  const client = useQueryClient();
  const [drafts, setDrafts] = useState<Drafts>({});
  useWhenChanged(JSON.stringify(assignment.rubric), () =>
    setDrafts((now) => withoutLevels(now, assignment.items)),
  );
  const key = keys.assignment(unit, assignment.id);
  const reload = () => void client.invalidateQueries({ queryKey: key });
  const replace = (next: Assignment) => {
    client.setQueryData(key, next);
    void client.invalidateQueries({ queryKey: keys.assignments(unit) });
  };
  const save = useMutation({
    gcTime: 0,
    mutationFn: () => learningApi.saveWork(unit, assignment, toChanges(drafts)),
    onSuccess: (next) => {
      replace(next);
      setDrafts({});
      toast.success(m.lrn_work_saved());
    },
    onError: (error) => {
      if (error instanceof ApiError && (error.status === 412 || error.status === 409)) reload();
    },
  });
  const change = (next: (now: Drafts) => Drafts) => {
    if (save.isError) save.reset();
    setDrafts(next);
  };
  const wrong = Object.values(drafts).filter(({ score }) => !isScore(score)).length;
  const work: Unsaved = {
    changes: Object.keys(drafts).length,
    invalid: wrong > 0 ? m.lrn_scores_wrong({ count: formatNumber(wrong) }) : undefined,
    failure: save.error,
    stale: save.error instanceof ApiError && save.error.status === 412,
    saving: save.isPending,
    save: () => save.mutate(),
    undo: () => change(() => ({})),
  };
  return {
    drafts,
    work,
    replace,
    reload,
    state: (pupil: AssignmentPupil, state: State | undefined) =>
      change((now) => setState(now, pupil, state)),
    score: (pupil: AssignmentPupil, text: string) => change((now) => setScore(now, pupil, text)),
    note: (pupil: AssignmentPupil, text: string) => change((now) => setNote(now, pupil, text)),
    judge: (pupil: AssignmentPupil, levels: number[] | undefined) =>
      change((now) => setLevels(now, pupil, assignment.rubric ?? [], levels)),
    rubric: assignment.rubric,
    everybody: () => change((now) => allHandedIn(now, assignment.items)),
    bring: (found: Drafts) => change((now) => ({ ...now, ...found })),
  };
}

export type Work = ReturnType<typeof useWork>;
