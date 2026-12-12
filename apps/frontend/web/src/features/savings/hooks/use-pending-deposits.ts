import { useMemo, useState } from "react";

import type { DepositForm } from "../model/deposit";

/** A deposit sent but not confirmed: the lines that were sent and the idempotency key they were sent under. */
type PendingDeposit = { key: string; lines: DepositForm["lines"] };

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
  /** Forgets the unit's deposit once the server confirmed or refused it, so the next deposit gets a new key. */
  settle: (unit: string) => void;
};

/**
 * Holds unconfirmed deposits above the per-unit form, so a switch to another unit and back brings the sent lines
 * back with their key, and the retry is the same deposit.
 */
export function usePendingDeposits(): PendingDeposits {
  const [pending, setPending] = useState<ReadonlyMap<string, PendingDeposit>>(new Map());
  return useMemo(
    () => ({
      of: (unit) => pending.get(unit),
      begin: (unit, lines) => {
        const existing = pending.get(unit);
        if (existing) return existing;
        const attempt = { key: crypto.randomUUID(), lines };
        setPending((current) => new Map(current).set(unit, attempt));
        return attempt;
      },
      settle: (unit) => {
        setPending((current) => {
          const next = new Map(current);
          next.delete(unit);
          return next;
        });
      },
    }),
    [pending],
  );
}
