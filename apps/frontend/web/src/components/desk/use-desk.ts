import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { useInfiniteQuery, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRef, useState } from "react";

import type { DeskKind, DeskPort, DeskRequest } from "./desk-request";

export function useDeskList(unit: string, kind: DeskKind, port: DeskPort) {
  const query = useInfiniteQuery({
    queryKey: ["cash", unit, "desk", kind],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) => port.list(unit, pageParam),
    getNextPageParam: (page) => page.nextCursor,
  });
  return { rows: query.data?.pages.flatMap((page) => page.items) ?? [], query };
}

export function useGuardians(unit: string, studentId: string, port: Pick<DeskPort, "guardians">) {
  return useQuery({
    queryKey: ["cash", unit, "guardians", studentId],
    queryFn: () => port.guardians(unit, studentId),
  });
}

export type DeskState =
  | { kind: "idle" }
  | { kind: "sending" }
  | { kind: "refused"; message: string; locked: boolean; lockedUntil?: string | undefined }
  | { kind: "unknown" };

function refusalState(error: ApiError): DeskState {
  const message =
    error.type?.endsWith("/pin-incorrect") && typeof error.attemptsLeft === "number"
      ? m.withdrawal_pin_wrong({ left: error.attemptsLeft })
      : error.title;
  return {
    kind: "refused",
    message,
    locked: !!error.type?.endsWith("/pin-locked"),
    lockedUntil: error.lockedUntil,
  };
}

/**
 * The guardian's decision at the desk. The PIN goes straight to the request, never into a query or mutation cache.
 * After a lost answer the same Idempotency-Key is sent again, and the request is read to see whether it went through.
 */
export function useDeskDecision(unit: string, port: Pick<DeskPort, "get" | "decide">) {
  const client = useQueryClient();
  const attempt = useRef<{ id: string; approve: boolean; guardianId: string; key: string } | null>(
    null,
  );
  const [state, setState] = useState<DeskState>({ kind: "idle" });

  const settled = async (done: DeskRequest) => {
    attempt.current = null;
    setState({ kind: "idle" });
    await client.invalidateQueries({ queryKey: ["cash", unit] });
    return done;
  };

  /** Reads the request after an unknown outcome; null while it is still waiting or cannot be read. */
  const check = async (id: string) => {
    try {
      const current = await port.get(unit, id);
      if (current.status !== "pending") return settled(current);
    } catch {
      // Still unknown: the person can check again.
    }
    return null;
  };

  async function decide(
    request: DeskRequest,
    approve: boolean,
    guardianId: string,
    pin: string,
  ): Promise<DeskRequest | null> {
    if (state.kind === "sending") return null;
    if (!navigator.onLine) {
      setState({ kind: "refused", message: m.withdrawal_offline(), locked: false });
      return null;
    }
    const last = attempt.current;
    if (last?.id !== request.id || last.approve !== approve || last.guardianId !== guardianId)
      attempt.current = { id: request.id, approve, guardianId, key: crypto.randomUUID() };
    setState({ kind: "sending" });
    try {
      const done = await port.decide(
        request.id,
        { approve, guardianId, pin },
        {
          "X-Unit-ID": unit,
          "If-Match": `"${request.version}"`,
          "Idempotency-Key": attempt.current!.key,
        },
      );
      return await settled(done);
    } catch (error) {
      if (error instanceof ApiError && error.status < 500) {
        attempt.current = null;
        // Someone else may have decided it, or our earlier lost attempt did.
        if (error.status === 409 || error.status === 412) {
          const current = await check(request.id);
          if (current) return current;
        }
        setState(refusalState(error));
        await client.invalidateQueries({ queryKey: ["cash", unit] });
        return null;
      }
      const current = await check(request.id);
      if (current) return current;
      setState({ kind: "unknown" });
      return null;
    }
  }

  return {
    state,
    decide,
    check,
    reset: () => setState({ kind: "idle" }),
  };
}
