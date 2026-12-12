import { useMemo, useRef } from "react";

import type { DepositForm } from "../model/deposit";

/** A deposit sent but not confirmed: the lines that were sent and the idempotency key they were sent under. */
type PendingDeposit = { key: string; lines: DepositForm["lines"] };

/** Unconfirmed collective deposits, at most one per unit, kept until the server confirms it. */
export type PendingDeposits = {
  /** The unit's unconfirmed deposit, so its form can show the lines again instead of starting empty. */
  of: (unit: string) => PendingDeposit | undefined;
  /**
   * Records the lines about to be sent and returns their key. The key stays while the deposit is unconfirmed, even
   * when the lines are edited, because the first attempt may already be recorded and a new key could record it twice.
   */
  send: (unit: string, lines: DepositForm["lines"]) => string;
  /** Forgets the unit's deposit once the server confirmed it, so the next deposit gets a new key. */
  settle: (unit: string) => void;
};

/**
 * Holds unconfirmed deposits above the per-unit form. A switch to another unit and back brings the sent lines back
 * with their key, so a deposit the server committed but whose answer was lost is retried as the same deposit, never
 * as different lines under a key the server already used.
 */
export function usePendingDeposits(): PendingDeposits {
  const pending = useRef(new Map<string, PendingDeposit>());
  return useMemo(
    () => ({
      of: (unit) => pending.current.get(unit),
      send: (unit, lines) => {
        const key = pending.current.get(unit)?.key ?? crypto.randomUUID();
        pending.current.set(unit, { key, lines });
        return key;
      },
      settle: (unit) => {
        pending.current.delete(unit);
      },
    }),
    [],
  );
}
