import { createContext, type ReactNode, use, useMemo, useRef } from "react";

import type { DepositForm } from "../model/deposit";

/** A deposit sent but not confirmed: the lines that were sent and the idempotency key they were sent under. */
type PendingDeposit = { key: string; lines: DepositForm["lines"] };

/** A deposit the server confirmed: the lines it recorded. */
type ConfirmedDeposit = { lines: DepositForm["lines"] };

/** Unconfirmed collective deposits, at most one per unit, kept until the server confirms it. */
export type PendingDeposits = {
  /** The unit's unconfirmed deposit, so its form can show the lines again instead of starting empty. */
  of: (unit: string) => PendingDeposit | undefined;
  /**
   * Records the lines about to be sent and returns their key. The key stays while the deposit is unconfirmed, even
   * when the lines are edited, because the first attempt may already be recorded and a new key could record it twice.
   */
  send: (unit: string, lines: DepositForm["lines"]) => string;
  /**
   * Forgets the unit's deposit once the server confirmed it, so the next deposit gets a new key, and tells every form
   * of the unit, also one mounted after the deposit was sent, so a form still holding the confirmed lines clears them.
   */
  settle: (unit: string) => void;
  /** The unit's last confirmed deposit, a new object on every confirmation; undefined before the first. */
  settled: (unit: string) => ConfirmedDeposit | undefined;
  /** Calls `listener` after every confirmation; returns the unsubscribe. */
  subscribe: (listener: () => void) => () => void;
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
  const confirmed = useRef(new Map<string, ConfirmedDeposit>());
  const listeners = useRef(new Set<() => void>());
  const deposits = useMemo<PendingDeposits>(
    () => ({
      of: (unit) => pending.current.get(unit),
      send: (unit, lines) => {
        const key = pending.current.get(unit)?.key ?? crypto.randomUUID();
        pending.current.set(unit, { key, lines });
        return key;
      },
      settle: (unit) => {
        const lines = pending.current.get(unit)?.lines;
        pending.current.delete(unit);
        if (lines) confirmed.current.set(unit, { lines });
        for (const listener of listeners.current) listener();
      },
      settled: (unit) => confirmed.current.get(unit),
      subscribe: (listener) => {
        listeners.current.add(listener);
        return () => listeners.current.delete(listener);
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
