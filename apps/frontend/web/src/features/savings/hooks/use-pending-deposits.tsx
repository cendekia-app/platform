import { createContext, type ReactNode, use, useMemo, useRef } from "react";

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

const PendingDepositsContext = createContext<PendingDeposits | null>(null);

/**
 * Holds unconfirmed deposits above the shell's route gate, so they outlive the savings page. A switch to another unit
 * and back brings the sent lines back with their key, even when the page was unmounted for a loading or refusal
 * screen in between, so a deposit the server committed but whose answer was lost is retried as the same deposit,
 * never as different lines under a key the server already used.
 */
export function PendingDepositsProvider({ children }: { children: ReactNode }) {
  const pending = useRef(new Map<string, PendingDeposit>());
  const deposits = useMemo<PendingDeposits>(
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
  return <PendingDepositsContext value={deposits}>{children}</PendingDepositsContext>;
}

/** The unconfirmed deposits of every unit, from the PendingDepositsProvider above the shell. */
export function usePendingDeposits(): PendingDeposits {
  const deposits = use(PendingDepositsContext);
  if (!deposits) throw new Error("usePendingDeposits needs a PendingDepositsProvider");
  return deposits;
}
