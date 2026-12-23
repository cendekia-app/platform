import { parseAsIsoDate, parseAsString, parseAsStringLiteral, useQueryStates } from "nuqs";
import { useState } from "react";

import { useUnitParameter } from "~/hooks";

export const views = ["harian", "bulanan"] as const;
const parameters = {
  tanggal: parseAsIsoDate,
  // The header's class selector writes the same parameter.
  kelas: parseAsString,
  tampilan: parseAsStringLiteral(views).withDefault("harian"),
};

/**
 * What the URL asks to see: the day, the class and the view. While a class has marks that are not sent, the page keeps
 * showing that class even when the URL moves on, and `moved` asks the person to stay or let the marks go.
 */
export function useHeldView(unit: string | null) {
  const [asked, setAsked] = useQueryStates(parameters, { history: "push" });
  const [unitParameter, setUnitParameter] = useUnitParameter();
  const target = { ...asked, unit, unitParameter };
  const [held, setHeld] = useState<typeof target | null>(null);
  const shown = held ?? target;
  const moved =
    !!held &&
    (held.kelas !== target.kelas ||
      held.tampilan !== target.tampilan ||
      held.unit !== target.unit ||
      held.tanggal?.getTime() !== target.tanggal?.getTime());
  return {
    shown,
    held: !!held,
    moved,
    go: (next: Partial<typeof asked>) => void setAsked(next),
    hold: (dirty: boolean) => setHeld((now) => (dirty ? (now ?? target) : null)),
    leave: () => setHeld(null),
    stay: () => {
      if (!held) return;
      const { tanggal, kelas, tampilan } = held;
      void setAsked({ tanggal, kelas, tampilan });
      if (held.unit !== unit) void setUnitParameter(held.unitParameter);
    },
  };
}
