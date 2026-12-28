import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { admissionApi } from "./admission-api";

/** Children who applied to the waves that are open. Null while none is. */
export async function intakeFigure(unit: string) {
  const waves = (await admissionApi.waves(unit)).filter(({ status }) => status === "open");
  if (waves.length === 0) return null;
  const sum = (read: (wave: (typeof waves)[number]) => number) =>
    waves.reduce((all, wave) => all + read(wave), 0);
  const taken = sum(({ counts }) => counts.accepted + counts.enrolled);
  const waiting = sum(({ counts }) => counts.registered + counts.offered + counts.reserve);
  return {
    value: formatNumber(taken + waiting),
    of: m.dashboard_quota({ count: formatNumber(sum(({ seats }) => seats)) }),
    facts: [
      { label: m.adm_state_accepted(), value: formatNumber(taken) },
      { label: m.adm_free_seats(), value: formatNumber(sum(({ freeSeats }) => freeSeats)) },
    ],
  };
}
