import { useMemo, useRef } from "react";

/** Idempotency keys for collective deposits, one per unit, kept until that unit's deposit is recorded. */
export type DepositKeys = {
  /** The key for the unit's next attempt: the same key until a deposit succeeds, so a retry is never recorded twice. */
  current: (unit: string) => string;
  /** Start a new key after the unit's deposit was recorded. */
  rotate: (unit: string) => void;
};

/**
 * Holds the keys above the per-unit form, so switching units and back keeps an unconfirmed attempt's key: a deposit
 * the server committed but whose answer was lost is answered from the idempotency record instead of posted again.
 */
export function useDepositKeys(): DepositKeys {
  const keys = useRef(new Map<string, string>());
  return useMemo(
    () => ({
      current: (unit) => {
        const existing = keys.current.get(unit);
        if (existing) return existing;
        const key = crypto.randomUUID();
        keys.current.set(unit, key);
        return key;
      },
      rotate: (unit) => {
        keys.current.delete(unit);
      },
    }),
    [],
  );
}
