import type { Correction, RegisterPreview } from "@cendekia/api-client/attendance";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useEffect, useEffectEvent, useState } from "react";

import { isClientError } from "~/api/errors";

import {
  draftOf,
  fillPresent,
  isChanged,
  marksOf,
  proposedBy,
  type Choice,
  type Draft,
} from "../model/marks";
import { send, type Command } from "./attendance-api";

export type Problem = "missing" | "reason" | "unchanged";
type Target = { unit: string; classGroup: string; day: string };

/**
 * One class's marks for one day, held in this tab only. A submission keeps its key until the server answers, so a lost
 * connection is retried by itself and can never record the class twice.
 */
export function useRegister(
  { unit, classGroup, day }: Target,
  data: RegisterPreview,
  onSent: (corrected: boolean) => void,
) {
  const cache = useQueryClient();
  const accepted = data.accepted ? draftOf(data.accepted.marks) : {};
  const [draft, setDraft] = useState<Draft>({});
  const [correcting, setCorrecting] = useState(false);
  const [reason, setReason] = useState<Correction["reason"]>();
  const [problem, setProblem] = useState<Problem>();

  const submission = useMutation({
    gcTime: 0,
    // The browser may report itself online on a dead school network, so every attempt goes out and fails here.
    networkMode: "always",
    mutationFn: (command: Command) => send(unit, command),
    onSuccess: async (_, command) => {
      await refresh();
      setDraft({});
      setCorrecting(false);
      setReason(undefined);
      onSent(!!command.register);
    },
  });
  const refresh = () =>
    Promise.all([
      cache.invalidateQueries({ queryKey: ["attendance-register", unit, classGroup, day] }),
      cache.invalidateQueries({ queryKey: ["attendance-classes", unit] }),
      cache.invalidateQueries({ queryKey: ["attendance-month", unit, classGroup] }),
    ]);

  // Without an answer from the server the class may or may not be recorded; the same command settles it.
  const unanswered = submission.isError && !isClientError(submission.error);
  const locked = submission.isPending || unanswered;
  const resend = () => submission.variables && submission.mutate(submission.variables);
  const resume = useEffectEvent(() => unanswered && resend());
  useEffect(() => {
    window.addEventListener("online", resume);
    return () => window.removeEventListener("online", resume);
  }, []);

  const editing = data.editable && (!data.accepted || correcting);
  // Everyone starts present unless a guardian wrote. A correction assumes nothing about a pupil without a mark.
  const start = data.accepted ? accepted : fillPresent(data.pupils, proposedBy(data.pupils));
  const shown: Draft = { ...start, ...draft };
  const changed = isChanged(data.pupils, draft, start);

  function edit(next: Draft) {
    if (locked) return;
    setProblem(undefined);
    submission.reset();
    setDraft(next);
  }
  function submit() {
    if (locked) return;
    const marks = marksOf(data.pupils, shown);
    if (!marks) {
      setProblem("missing");
      return;
    }
    const body = { classGroupId: classGroup, day, basis: data.basis, marks };
    const key = crypto.randomUUID();
    if (!data.accepted) {
      submission.mutate({ key, body });
      return;
    }
    if (!changed) {
      setProblem("unchanged");
      return;
    }
    if (!reason) {
      setProblem("reason");
      return;
    }
    const { id, version } = data.accepted;
    submission.mutate({ key, body, register: { id, version }, reason });
  }
  return {
    accepted,
    shown,
    editing,
    locked,
    problem,
    reason,
    changed,
    dirty: locked || changed,
    sending: submission.isPending,
    unanswered,
    refusal: unanswered ? null : submission.error,
    pick: (id: string, choice: Choice) => edit({ ...draft, [id]: choice }),
    /** Everyone back to present; what guardians wrote stays. */
    reset: () => edit({}),
    submit,
    resend,
    pickReason: (next: Correction["reason"]) => {
      setProblem(undefined);
      setReason(next);
    },
    correct: () => setCorrecting(true),
    cancel: () => {
      edit({});
      setCorrecting(false);
      setReason(undefined);
    },
    /** After a conflict: today's roster and marks, with this person's own still on top to compare. */
    reload: async () => {
      await refresh();
      submission.reset();
      setCorrecting(true);
    },
  };
}
