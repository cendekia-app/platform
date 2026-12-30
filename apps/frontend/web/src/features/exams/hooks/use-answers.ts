import { ApiError } from "@cendekia/api-client";
import type {
  ExamAnswerChanges,
  ExamItem,
  ExamPupil,
  ExamSitting,
} from "@cendekia/api-client/exam";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import type { Unsaved } from "~/components/forms/save-bar";
import { useWhenChanged } from "~/hooks/use-when-changed";

import {
  invalidCount,
  judgeCell,
  markAbsent,
  toChanges,
  typeCell,
  withoutLevels,
  type Drafts,
} from "../model/answers";
import { examApi, keys } from "./exam-api";

/** What was typed for one class and is still to save. Another device's save never disappears under it. */
export function useAnswers(unit: string, sitting: ExamSitting) {
  const client = useQueryClient();
  const [drafts, setDrafts] = useState<Drafts>({});
  const key = keys.sitting(unit, sitting.id);
  const items = sitting.paper.items;
  useWhenChanged(JSON.stringify(items.map(({ rubric }) => rubric)), () =>
    setDrafts((now) => withoutLevels(now, sitting.items)),
  );
  const reload = () => void client.invalidateQueries({ queryKey: key });
  const replace = (next: ExamSitting) => {
    client.setQueryData(key, next);
    void client.invalidateQueries({ queryKey: keys.paper(unit, next.paper.id) });
    void client.invalidateQueries({ queryKey: keys.papers(unit) });
    void client.invalidateQueries({ queryKey: keys.analysis(unit, next.paper.id).slice(0, 4) });
  };
  const save = useMutation({
    gcTime: 0,
    mutationFn: (changes: ExamAnswerChanges) => examApi.saveAnswers(unit, sitting, changes),
    onSuccess: (next) => {
      replace(next);
      setDrafts({});
      toast.success(m.exm_answers_saved());
    },
    onError: (error) => {
      if (error instanceof ApiError && (error.status === 412 || error.status === 409)) reload();
    },
  });
  const change = (next: (now: Drafts) => Drafts) => {
    if (save.isError) save.reset();
    setDrafts(next);
  };
  const wrong = invalidCount(items, drafts);
  const work: Unsaved = {
    changes: Object.keys(drafts).length,
    invalid: wrong > 0 ? m.exm_answers_wrong({ count: formatNumber(wrong) }) : undefined,
    failure: save.error,
    stale: save.error instanceof ApiError && save.error.status === 412,
    saving: save.isPending,
    save: () => save.mutate(toChanges(items, sitting.items, drafts)),
    undo: () => change(() => ({})),
  };
  return {
    drafts,
    work,
    replace,
    reload,
    type: (pupil: ExamPupil, item: ExamItem, text: string) =>
      change((now) => typeCell(now, pupil, item, text)),
    judge: (pupil: ExamPupil, item: ExamItem, levels: number[] | undefined) =>
      change((now) => judgeCell(now, pupil, item, levels)),
    absent: (pupil: ExamPupil, away: boolean) => change((now) => markAbsent(now, pupil, away)),
    bring: (found: Drafts) => change((now) => ({ ...now, ...found })),
  };
}

export type Answers = ReturnType<typeof useAnswers>;
