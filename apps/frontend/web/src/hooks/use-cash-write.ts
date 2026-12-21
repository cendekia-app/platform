import { ApiError } from "@cendekia/api-client";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useRef, useState } from "react";

type Request<T> = (headers: Record<string, string>) => Promise<T>;
type Submission<T> = { request: Request<T>; headers: Record<string, string>; retrying: boolean };

function unresolved(error: Error, retrying: boolean) {
  return retrying || !(error instanceof ApiError) || (error.status >= 500 && error.status !== 501);
}

/** Keep the submitted version mounted even when an open-only read drops the row. */
export function useCashRows<T extends { id: string }>(rows: readonly T[]) {
  const [held, setHeld] = useState(new Map<string, T>());
  const visible = new Map(rows.map((row) => [row.id, row]));
  for (const [id, row] of held) visible.set(id, row);
  function hold(row: T, busy: boolean) {
    setHeld((previous) => {
      const next = new Map(previous);
      if (busy) next.set(row.id, row);
      else next.delete(row.id);
      return next;
    });
  }
  return { rows: Array.from(visible.values()), hold };
}

/** A retry repeats the exact body, unit, version and key of the uncertain request. */
export function useCashWrite<T>(
  unit: string,
  onSaved?: (data: T) => void,
  onHold?: (busy: boolean) => void,
) {
  const client = useQueryClient();
  const phase = useRef<"ready" | "sending" | "uncertain">("ready");
  const mutation = useMutation({
    mutationFn: ({ request, headers }: Submission<T>) => request(headers),
    retry: false,
    onSuccess: async (data) => {
      onSaved?.(data);
      await Promise.all([
        client.invalidateQueries({ queryKey: ["cash", unit] }),
        client.invalidateQueries({ queryKey: ["savings", "accounts", unit] }),
        client.invalidateQueries({ queryKey: ["savings-accounts", "live", unit] }),
      ]);
    },
    onSettled: (_, error, submission) => {
      if (error && unresolved(error, submission.retrying)) {
        phase.current = "uncertain";
      } else {
        phase.current = "ready";
        onHold?.(false);
      }
    },
  });
  const uncertain = mutation.isError && unresolved(mutation.error, mutation.variables.retrying);
  async function cancel() {
    if (phase.current !== "uncertain") return;
    phase.current = "sending";
    try {
      await client.invalidateQueries({ queryKey: ["cash", unit] }, { throwOnError: true });
    } catch {
      phase.current = "uncertain";
      return;
    }
    mutation.reset();
    phase.current = "ready";
    onHold?.(false);
  }
  function retry() {
    if (phase.current !== "uncertain" || !mutation.variables) return;
    phase.current = "sending";
    mutation.mutate({ ...mutation.variables, retrying: true });
  }
  return {
    data: mutation.data,
    error: mutation.error,
    busy: mutation.isPending || uncertain,
    cancel:
      uncertain &&
      mutation.variables.retrying &&
      mutation.error instanceof ApiError &&
      mutation.error.status >= 500
        ? cancel
        : undefined,
    retry: uncertain ? retry : undefined,
    send(request: Request<T>, version?: number) {
      if (phase.current !== "ready") return;
      phase.current = "sending";
      onHold?.(true);
      mutation.mutate({
        request,
        retrying: false,
        headers: {
          "X-Unit-ID": unit,
          "Idempotency-Key": crypto.randomUUID(),
          ...(version !== undefined && { "If-Match": `"${version}"` }),
        },
      });
    },
  };
}
