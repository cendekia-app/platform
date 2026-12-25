import { ApiError } from "@cendekia/api-client";
import type { ClassDiary, DiaryNote } from "@cendekia/api-client/preschool";
import { m } from "@cendekia/i18n/messages";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import type { Unsaved } from "~/components/forms/save-bar";

import { activityOf, changeCount, diaryForm, type Edits, noEdits } from "../model/diary";
import { keys, preschoolApi } from "./preschool-api";

/** What a teacher typed about one day and is still to save. */
export function useDiary(unit: string, diary: ClassDiary) {
  const client = useQueryClient();
  const [edits, setEdits] = useState<Edits>(noEdits);
  const key = keys.diary(unit, diary.classGroupId, diary.day);
  const saved = (next: ClassDiary) => {
    client.setQueryData(key, next);
    setEdits(noEdits);
  };
  const save = useMutation({
    gcTime: 0,
    mutationFn: () => preschoolApi.saveDiary(unit, diary, diaryForm(diary, edits, false)),
    onSuccess: (next) => {
      saved(next);
      toast.success(m.note_saved());
    },
    onError: (error) => {
      if (error instanceof ApiError && error.status === 412)
        void client.invalidateQueries({ queryKey: key });
    },
  });
  const edit = (next: (now: Edits) => Edits) => {
    if (save.isError) save.reset();
    setEdits(next);
  };
  const empty = !activityOf(diary, edits).trim();
  const work: Unsaved = {
    changes: changeCount(diary, edits),
    invalid: diary.sentAt && empty ? m.note_send_needs() : undefined,
    failure: save.error,
    stale: save.error instanceof ApiError && save.error.status === 412,
    saving: save.isPending,
    save: () => save.mutate(),
    undo: () => edit(() => noEdits),
  };
  return {
    edits,
    work,
    empty,
    writeActivity: (activity: string) => edit((now) => ({ ...now, activity })),
    writeNote: (note: DiaryNote) =>
      edit((now) => ({ ...now, notes: { ...now.notes, [note.studentId]: note } })),
    /** Sends the day with everything typed so far. */
    send: () => preschoolApi.saveDiary(unit, diary, diaryForm(diary, edits, true)),
    saved,
  };
}
