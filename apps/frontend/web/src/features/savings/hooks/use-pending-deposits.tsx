import { createContext, type ReactNode, use, useMemo, useRef } from "react";

import type { DepositForm } from "../model/deposit";
import type { OfflineDepositReceipt } from "../model/savings-repository";

/**
 * A deposit sent but not confirmed: its idempotency key, the exact lines first sent under it and the unit it went to.
 * The key is bound to those lines and that unit for good: the server may already have recorded them, so nothing else
 * is ever sent under it, and never to another unit.
 */
type PendingDeposit = { key: string; lines: DepositForm["lines"]; unit: Unit };

/** A unit's ID, or null for the active unit before the shell has chosen one. */
type Unit = string | null;

/** A deposit the server confirmed: the lines stored with its key, which are the lines it recorded. */
type ConfirmedDeposit = {
  lines: DepositForm["lines"];
  unclearedDemoReceipt?: OfflineDepositReceipt;
};

/** Unconfirmed collective deposits, at most one per unit, each tied to its key until the outcome is known. */
export type PendingDeposits = {
  /** The unit's unconfirmed deposit; while there is one, its form is locked on these lines. */
  of: (unit: Unit) => PendingDeposit | undefined;
  /**
   * The deposit to send for the unit: the pending one when there is one, unchanged, otherwise `lines` under a new key.
   * A pending payload is never replaced.
   */
  send: (unit: Unit, lines: DepositForm["lines"]) => PendingDeposit;
  /** Releases the unit's key after a refusal: the server recorded nothing under it, so the lines can be corrected. */
  release: (unit: Unit) => void;
  /**
   * Confirms the unit's deposit: publishes the lines stored with its key (never a form's values), then forgets it, so
   * the next deposit gets a new key. Every form of the unit holding those lines clears them.
   */
  settle: (unit: Unit) => void;
  /** Notifies forms of a confirmed submission held by a separate demo intent, without dropping any pending key. */
  rememberConfirmation: (
    unit: Unit,
    lines: DepositForm["lines"],
    unclearedDemoReceipt?: OfflineDepositReceipt,
  ) => void;
  /** The unit's last confirmed deposit, a new object on every confirmation; undefined before the first. */
  settled: (unit: Unit) => ConfirmedDeposit | undefined;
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
  const pending = useRef(new Map<Unit, PendingDeposit>());
  const confirmed = useRef(new Map<Unit, ConfirmedDeposit>());
  const listeners = useRef(new Set<() => void>());
  const deposits = useMemo<PendingDeposits>(() => {
    const changed = () => {
      for (const listener of listeners.current) listener();
    };
    const rememberConfirmation: PendingDeposits["rememberConfirmation"] = (
      unit,
      lines,
      unclearedDemoReceipt,
    ) => {
      confirmed.current.set(unit, { lines, unclearedDemoReceipt });
      changed();
    };
    return {
      of: (unit) => pending.current.get(unit),
      send: (unit, lines) => {
        const held = pending.current.get(unit);
        if (held) return held;
        const deposit = { key: crypto.randomUUID(), lines, unit };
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
        rememberConfirmation(unit, held.lines);
      },
      rememberConfirmation,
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
