import { m } from "@cendekia/i18n/messages";
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage, FormError, isClientError } from "~/api/errors";

/** A refusal in the server's words; without an answer nobody knows yet whether the change was saved. */
function refusalText(error: unknown) {
  if (error instanceof FormError) return error.message;
  return isClientError(error) ? errorMessage(error) : m.fee_unconfirmed();
}

/**
 * Sends one change. A retry after a lost answer carries the same key, so money is never recorded twice; `changed` takes a
 * new key once the person edits something.
 */
export function useCommand<Input, Output>({
  send,
  done,
}: {
  send: (key: string, input: Input) => Promise<Output>;
  done: (output: Output) => void;
}) {
  const [key, setKey] = useState(() => crypto.randomUUID());
  const mutation = useMutation({
    gcTime: 0,
    // Every caller shows `failure` where the person works, so no toast repeats it.
    meta: { toldInPlace: true },
    mutationFn: (input: Input) => send(key, input),
    onSuccess: (output) => {
      setKey(crypto.randomUUID());
      done(output);
    },
  });
  return {
    busy: mutation.isPending,
    failure: mutation.error ? refusalText(mutation.error) : undefined,
    run: (input: Input) => {
      if (!mutation.isPending) mutation.mutate(input);
    },
    changed: () => {
      mutation.reset();
      setKey(crypto.randomUUID());
    },
  };
}
