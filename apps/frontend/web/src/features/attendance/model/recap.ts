import type { PupilRecap, SemesterRecap } from "@cendekia/api-client/attendance";
import { m } from "@cendekia/i18n/messages";

import type { ExportTable } from "~/lib/spreadsheet";

/** Why a pupil has no official totals yet; empty for a complete recap. */
export function shortfall({ expected, missing, held, complete }: PupilRecap): string {
  if (complete) return "";
  if (!expected) return m.recap_no_days();
  return [missing && m.recap_missing({ count: missing }), held && m.recap_held({ count: held })]
    .filter(Boolean)
    .join(", ");
}

const total = (pupil: PupilRecap, value: number) => (pupil.complete ? value : "");

/**
 * The numbers to copy into e-Rapor. A pupil with missing or held days keeps blank totals (spec 0022 BR-009), and a
 * second sheet says who and why.
 */
export function recapWorkbook({ items }: SemesterRecap): ExportTable {
  return {
    header: [
      m.recap_no(),
      m.recap_name(),
      "NISN",
      "NIS",
      m.presence_sakit(),
      m.presence_izin(),
      m.presence_unexcused(),
    ],
    rows: items.map((pupil, index) => [
      index + 1,
      pupil.name,
      pupil.nisn ?? "",
      pupil.nis ?? "",
      total(pupil, pupil.sakit),
      total(pupil, pupil.izin),
      total(pupil, pupil.alpa),
    ]),
    text: [2, 3],
    more: {
      name: m.recap_incomplete_sheet(),
      header: [m.recap_name(), m.recap_why()],
      rows: items.flatMap((pupil) =>
        pupil.complete ? [] : [[pupil.name, shortfall(pupil)] satisfies string[]],
      ),
    },
  };
}
