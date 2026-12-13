import { createContext, type ReactNode, use, useMemo, useRef } from "react";

import type { DepositForm } from "../model/deposit";

/**
 * A deposit sent but not confirmed: its idempotency key and the exact lines first sent under it. The key is bound to
 * those lines for good: the server may already have recorded them, so nothing else is ever sent under it.
 */
type PendingDeposit = { key: string; lines: DepositForm["lines"] };

/** A deposit the server confirmed: the lines stored with its key, which are the lines it recorded. */
type ConfirmedDeposit = { lines: DepositForm["lines"] };

/** Unconfirmed collective deposits, at most one per unit, each tied to its key until the outcome is known. */
export type PendingDeposits = {
  /** The unit's unconfirmed deposit; while there is one, its form is locked on these lines. */
  of: (unit: string) => PendingDeposit | undefined;
  /**
   * The deposit to send for the unit: the pending one when there is one, unchanged, otherwise `lines` under a new key.
   * A pending payload is never replaced.
   */
  send: (unit: string, lines: DepositForm["lines"]) => PendingDeposit;
  /** Releases the unit's key after a refusal: the server recorded nothing under it, so the lines can be corrected. */
  release: (unit: string) => void;
  /**
   * Confirms the unit's deposit: publishes the lines stored with its key (never a form's values), then forgets it, so
   * the next deposit gets a new key. Every form of the unit holding those lines clears them.
   */
  settle: (unit: string) => void;
  /** The unit's last confirmed deposit, a new object on every confirmation; undefined before the first. */
  settled: (unit: string) => ConfirmedDeposit | undefined;
  /** Calls `listener` after every change; returns the unsubscribe. */
  subscribe: (listener: () => void) => () => void;
};

const PendingDepositsContext = createContext<PendingDeposits | null>(null);

/**
 * Holds unconfirmed deposits above the shell's route gate, so they outlive the savings page. A switch to another unit
 * and back brings the sent lines back with their key, even when the page was unmounted for a loading or refusal
 * screen in between, so a deposit the server committed but whose answer was lost is resent as the same deposit,
 * never as different lines under a key the server already used.
 */
export function PendingDepositsProvider({ children }: { children: ReactNode }) {
  const pending = useRef(new Map<string, PendingDeposit>());
  const confirmed = useRef(new Map<string, ConfirmedDeposit>());
  const listeners = useRef(new Set<() => void>());
  const deposits = useMemo<PendingDeposits>(() => {
    const changed = () => {
      for (const listener of listeners.current) listener();
    };
    return {
      of: (unit) => pending.current.get(unit),
      send: (unit, lines) => {
        const held = pending.current.get(unit);
        if (held) return held;
        const deposit = { key: crypto.randomUUID(), lines };
        pending.current.set(unit, deposit);
        changed();
        return deposit;
      },
      release: (unit) => {
        if (pending.current.delete(unit)) changed();
      },
      settle: (unit) => {
        const held = pending.current.get(unit);
        if (!held) return;
        pending.current.delete(unit);
        confirmed.current.set(unit, { lines: held.lines });
        changed();
      },
      settled: (unit) => confirmed.current.get(unit),
      subscribe: (listener) => {
        listeners.current.add(listener);
        return () => listeners.current.delete(listener);
      },
    };
  }, []);
  return <PendingDepositsContext value={deposits}>{children}</PendingDepositsContext>;
}

/** The unconfirmed deposits of every unit, from the PendingDepositsProvider above the shell. */
export function usePendingDeposits(): PendingDeposits {
  const deposits = use(PendingDepositsContext);
  if (!deposits) throw new Error("usePendingDeposits needs a PendingDepositsProvider");
  return deposits;
}
