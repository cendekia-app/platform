import { parseAsIsoDate, parseAsString, parseAsStringLiteral, useQueryStates } from "nuqs";

import { useUnitParameter } from "~/hooks";
import { useHeld } from "~/hooks/use-held";

export const views = ["harian", "bulanan", "semester", "tinjauan"] as const;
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
  const { shown, held, moved, hold, leave } = useHeld(
    target,
    (a, b) =>
      a.kelas === b.kelas &&
      a.tampilan === b.tampilan &&
      a.unit === b.unit &&
      a.tanggal?.getTime() === b.tanggal?.getTime(),
  );
  return {
    shown,
    held: !!held,
    moved,
    go: (next: Partial<typeof asked>) => void setAsked(next),
    hold,
    leave,
    stay: () => {
      if (!held) return;
      const { tanggal, kelas, tampilan } = held;
      void setAsked({ tanggal, kelas, tampilan });
      if (held.unit !== unit) void setUnitParameter(held.unitParameter);
    },
  };
}
