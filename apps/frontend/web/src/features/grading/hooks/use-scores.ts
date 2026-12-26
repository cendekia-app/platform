import { ApiError } from "@cendekia/api-client";
import type { Gradebook, GradebookPupil, ScoreChanges } from "@cendekia/api-client/grading";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import {
  changeCount,
  invalidCount,
  toChanges,
  typeScore,
  writeWords,
  type Drafts,
  type Words,
} from "../model/scores";
import { gradingApi, keys } from "./grading-api";

/** What a teacher typed in one subject and is still to save. Another device's save never disappears under it. */
export function useScores(unit: string, book: Gradebook) {
  const client = useQueryClient();
  const [drafts, setDrafts] = useState<Drafts>({});
  const [words, setWords] = useState<Words>({});
  const key = keys.book(unit, book.semesterId, book.teachingId);
  const replace = (next: Gradebook) => {
    client.setQueryData(key, next);
    void client.invalidateQueries({ queryKey: ["grading", unit, "books"] });
    void client.invalidateQueries({ queryKey: ["grading", unit, "report"] });
    void client.invalidateQueries({ queryKey: ["grading", unit, "reports"] });
  };
  const reload = () => void client.invalidateQueries({ queryKey: key });
  const save = useMutation({
    gcTime: 0,
    mutationFn: (changes: ScoreChanges) => gradingApi.saveScores(unit, book, changes),
    onSuccess: (next) => {
      replace(next);
      setDrafts({});
      setWords({});
      toast.success(m.grd_saved());
    },
    onError: (error) => {
      if (error instanceof ApiError && (error.status === 412 || error.status === 409)) reload();
    },
  });
  const stale = save.error instanceof ApiError && save.error.status === 412;
  const invalid = invalidCount(drafts);
  const edited = () => {
    if (save.isError) save.reset();
  };
  return {
    drafts,
    words,
    changes: changeCount(drafts, words),
    invalid: invalid > 0 ? m.grd_invalid({ count: formatNumber(invalid) }) : undefined,
    saving: save.isPending,
    failure: save.error,
    stale,
    type: (pupil: GradebookPupil, assessment: string, text: string) => {
      edited();
      setDrafts((now) => typeScore(now, pupil, assessment, text));
    },
    write: (pupil: GradebookPupil, text: string) => {
      edited();
      setWords((now) => writeWords(now, pupil, text));
    },
    save: () => save.mutate(toChanges(book.items, drafts, words)),
    undo: () => {
      save.reset();
      setDrafts({});
      setWords({});
    },
    /** One pupil was saved on their own: what was typed for them is part of it. */
    settled: (pupil: string, next: Gradebook) => {
      replace(next);
      setDrafts(({ [pupil]: _, ...rest }) => rest);
    },
    replace,
    reload,
  };
}

export type Scores = ReturnType<typeof useScores>;
