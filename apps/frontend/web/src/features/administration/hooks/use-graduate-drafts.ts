import { ApiError } from "@cendekia/api-client";
import type { Graduate, Graduation, GraduationForm } from "@cendekia/api-client/administration";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";

import type { Unsaved } from "~/components/forms/save-bar";

import {
  decide,
  draftCount,
  graduateRest,
  invalidMarks,
  toForm,
  typeMark,
  type GraduateDrafts,
} from "../model/marks";
import { officeApi } from "./office-api";

/** Decisions and marks that were typed and are still to save. Somebody else's save never disappears under them. */
export function useGraduateDrafts(
  unit: string,
  g: Graduation,
  onSaved: (next: Graduation) => void,
  reload: () => void,
) {
  const [drafts, set] = useState<GraduateDrafts>({});
  const save = useMutation({
    gcTime: 0,
    mutationFn: (form: GraduationForm) => officeApi.saveGraduation(unit, g, form),
    onSuccess: (next) => {
      set({});
      onSaved(next);
    },
    onError: (error) => {
      if (error instanceof ApiError && (error.status === 412 || error.status === 409)) reload();
    },
  });
  const change = (next: (now: GraduateDrafts) => GraduateDrafts) => {
    if (save.isError) save.reset();
    set(next);
  };
  const invalid = invalidMarks(drafts);
  const work: Unsaved = {
    changes: draftCount(drafts),
    invalid: invalid ? m.ofc_marks_invalid({ count: formatNumber(invalid) }) : undefined,
    failure: save.error,
    stale: save.error instanceof ApiError && save.error.status === 412,
    saving: save.isPending,
    undo: () => change(() => ({})),
    save: () => save.mutate(toForm(g, drafts)),
  };
  return {
    drafts,
    work,
    bring: (next: GraduateDrafts) => change(() => next),
    type: (one: Graduate, column: number, text: string) =>
      change((now) => typeMark(now, one, column, text)),
    decide: (one: Graduate, graduated: boolean) => change((now) => decide(now, one, graduated)),
    graduateRest: (pupils: readonly Graduate[]) => change((now) => graduateRest(now, pupils)),
  };
}

export type Entry = ReturnType<typeof useGraduateDrafts>;
