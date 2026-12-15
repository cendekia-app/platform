import { useMemo, useState } from "react";

import type { DepositForm } from "../model/deposit";

/**
 * A deposit sent but not confirmed: the lines that were sent, the idempotency key they were sent under, and whether
 * an attempt ended without an answer, after which the server may hold the deposit whatever a later attempt says.
 */
type PendingDeposit = { key: string; lines: DepositForm["lines"]; unanswered: boolean };

/** Unconfirmed collective deposits, at most one per unit, kept until the server confirms or refuses it. */
export type PendingDeposits = {
  /** The unit's unconfirmed deposit, so its form shows those lines, locked, instead of starting empty. */
  of: (unit: string) => PendingDeposit | undefined;
  /**
   * The attempt to send for the unit: its unconfirmed deposit if there is one, else these lines under a new key.
   * An unconfirmed deposit is always retried with its original lines, because the server may already have recorded
   * them, and other lines under the same key would be answered as saved without being recorded.
   */
  begin: (unit: string, lines: DepositForm["lines"]) => PendingDeposit;
  /**
   * How many of the unit's deposits were confirmed. The page keys the unit's form on it, so a confirmation clears
   * whichever form shows the unit, also one remounted after a switch while the request was in flight.
   */
  confirmed: (unit: string) => number;
  /** Forgets the unit's deposit once the server confirmed it, so the next deposit gets a new key. */
  settle: (unit: string) => void;
  /**
   * Records a failed attempt. A refusal frees the lines only while no attempt went unanswered: once one did, the
   * deposit may already be recorded, and a later refusal (access revoked, say) can come before the server's
   * idempotency check, so the deposit stays pending under its key until the server confirms it.
   */
  fail: (unit: string, refused: boolean) => void;
};

/**
 * Holds unconfirmed deposits above the per-unit form, so a switch to another unit and back brings the sent lines
 * back with their key, and the retry is the same deposit.
 */
export function usePendingDeposits(): PendingDeposits {
  const [pending, setPending] = useState<ReadonlyMap<string, PendingDeposit>>(new Map());
  const [confirmations, setConfirmations] = useState<ReadonlyMap<string, number>>(new Map());
  return useMemo(
    () => ({
      of: (unit) => pending.get(unit),
      confirmed: (unit) => confirmations.get(unit) ?? 0,
      begin: (unit, lines) => {
        const existing = pending.get(unit);
        if (existing) return existing;
        const attempt = { key: crypto.randomUUID(), lines, unanswered: false };
        setPending((current) => new Map(current).set(unit, attempt));
        return attempt;
      },
      settle: (unit) => {
        setPending((current) => {
          const next = new Map(current);
          next.delete(unit);
          return next;
        });
        setConfirmations((current) => new Map(current).set(unit, (current.get(unit) ?? 0) + 1));
      },
      fail: (unit, refused) => {
        setPending((current) => {
          const attempt = current.get(unit);
          if (!attempt) return current;
          const next = new Map(current);
          if (refused && !attempt.unanswered) next.delete(unit);
          else next.set(unit, { ...attempt, unanswered: true });
          return next;
        });
      },
    }),
    [pending, confirmations],
  );
}
