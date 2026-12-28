import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { useRef, useState } from "react";

import { isClientError } from "~/api/errors";

import type { PolicyChange } from "../model/settings-repository";

/**
 * Sends one write from a sheet. Without an answer the outcome is unknown, not failed; `settled` hears
 * whether the server answered, so the caller keeps its key until it has.
 */
export function useSubmission(refresh: () => Promise<unknown>) {
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState("");
  const [unknown, setUnknown] = useState(false);
  const body = useRef<HTMLDivElement>(null);

  async function run(send: () => Promise<PolicyChange>, done: (change: PolicyChange) => void) {
    setBusy(true);
    setFailure("");
    try {
      const change = await send();
      setUnknown(false);
      done(change);
      void refresh();
      return true;
    } catch (error) {
      const answered = isClientError(error);
      setUnknown(!answered);
      if (answered) {
        setFailure(error instanceof ApiError ? error.title : m.error_unexpected());
        void refresh();
      }
      return answered;
    } finally {
      setBusy(false);
    }
  }

  function focusProblem() {
    requestAnimationFrame(() =>
      body.current
        ?.querySelector<HTMLElement>(
          "[aria-invalid=true] input, [aria-invalid=true] button, [aria-invalid=true]",
        )
        ?.focus(),
    );
  }

  return { busy, failure, unknown, body, run, focusProblem };
}
