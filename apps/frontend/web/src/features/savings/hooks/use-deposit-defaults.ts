import { useState } from "react";

import { type DepositForm, emptyLine, sameLines } from "../model/deposit";
import type { PendingDeposits } from "./use-pending-deposits";

/**
 * The lines a unit's deposit form opens with: its unconfirmed deposit's lines, or one empty line. They change only
 * when a confirmation of the lines they hold empties them, so a released key never resets restored lines and a later
 * render can never bring recorded lines back to be sent again under a new key.
 */
export function useDepositDefaults(
  pending: PendingDeposits,
  unit: string | null,
  settled: ReturnType<PendingDeposits["settled"]>,
  restored?: DepositForm["lines"],
): DepositForm {
  const [defaults, setDefaults] = useState<DepositForm>(() => ({
    lines: pending.of(unit)?.lines ?? restored ?? [emptyLine],
  }));
  const [seen, setSeen] = useState(settled);
  if (settled !== seen) {
    setSeen(settled);
    if (settled && sameLines(defaults.lines, settled.lines)) setDefaults({ lines: [emptyLine] });
  }
  return defaults;
}
