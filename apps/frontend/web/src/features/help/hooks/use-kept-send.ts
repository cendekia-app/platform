import { useMutation } from "@tanstack/react-query";
import { useState } from "react";

import { isClientError } from "~/api/errors";
import { readTextDraft, saveTextDraft, type TextDraft } from "~/lib/text-draft";

import { refusalText } from "../model/question";

/** Refusals given before the server looks for an earlier request with the same key, so they say nothing about it. */
const beforeLookup = new Set([401, 403, 429]);

/**
 * Sends a text and keeps it until the server has it: closing the form, a refusal or a reload loses nothing. While nobody
 * knows whether it arrived (`unsure`) it cannot change, and sending it again only asks what happened to it.
 */
export function useKeptSend<Fields extends Record<string, string>, Output>({
  scope,
  empty,
  send,
  done,
}: {
  scope: string;
  empty: Fields;
  send: (key: string, fields: Fields) => Promise<Output>;
  /** Not called when the person has left the screen meanwhile. */
  done: (output: Output) => void;
}) {
  const [draft, setDraft] = useState(() => readTextDraft(scope, empty));
  const keep = (next: TextDraft<Fields>) => {
    setDraft(next);
    saveTextDraft(scope, next);
  };
  const mutation = useMutation({
    gcTime: 0,
    // The form shows why it was refused, so no toast repeats it.
    meta: { toldInPlace: true },
    mutationFn: (sent: TextDraft<Fields>) => send(sent.key, sent.fields),
    onSuccess: () => {
      saveTextDraft(scope, null);
      setDraft({ key: crypto.randomUUID(), unsure: false, fields: empty });
    },
    onError: (error, sent) => {
      if (!isClientError(error) || (sent.unsure && beforeLookup.has(error.status))) return;
      const next = { key: crypto.randomUUID(), unsure: false, fields: sent.fields };
      // The session ended and took the drafts of this device with it; the text stays on the screen only.
      if (error.status === 401) setDraft(next);
      else keep(next);
    },
  });
  const unsure = draft.unsure && !mutation.isPending;
  return {
    fields: draft.fields,
    busy: mutation.isPending,
    unsure,
    failure: isClientError(mutation.error) ? refusalText(mutation.error) : undefined,
    change: (fields: Partial<Fields>) => {
      if (draft.unsure) return;
      mutation.reset();
      keep({ ...draft, fields: { ...draft.fields, ...fields } });
    },
    send: () => {
      if (mutation.isPending) return;
      // Kept as unsure before it leaves, so a tab closed halfway still asks instead of sending twice.
      keep({ ...draft, unsure: true });
      mutation.mutate(draft, { onSuccess: done });
    },
  };
}
