import type { Graduation } from "@cendekia/api-client/administration";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { useCallback } from "react";

import { PasteTableSheet, type TableFound } from "~/components/data-transfer/paste-table-sheet";

import { readMarks, type GraduateDrafts } from "../model/marks";

function marksIn(text: string, g: Graduation): TableFound<GraduateDrafts> | undefined {
  const found = readMarks(text, g);
  if (!found) return undefined;
  const { drafts, pupils, columns, unknown, invalid } = found;
  return {
    ...(Object.keys(drafts).length ? { value: drafts } : {}),
    summary: m.ofc_import_found({ pupils: formatNumber(pupils), columns: formatNumber(columns) }),
    unknown,
    ...(invalid ? { skipped: m.ofc_import_invalid({ count: formatNumber(invalid) }) } : {}),
  };
}

/** Marks from a spreadsheet. They land in the table to look over before saving. */
export function MarksImport({
  g,
  onBring,
  onClose,
}: {
  g: Graduation;
  onBring: (drafts: GraduateDrafts) => void;
  onClose: () => void;
}) {
  const read = useCallback((text: string) => marksIn(text, g), [g]);
  return (
    <PasteTableSheet
      title={m.ofc_marks_import()}
      example={m.ofc_marks_example({ subject: g.subjects[0] ?? "" })}
      hint={m.ofc_marks_hint()}
      noHeader={m.ofc_marks_no_header()}
      read={read}
      onBring={onBring}
      onClose={onClose}
    />
  );
}
