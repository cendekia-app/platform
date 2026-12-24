import type { AssignmentPupil } from "@cendekia/api-client/learning";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { useCallback } from "react";

import { PasteTableSheet, type TableFound } from "~/components/data-transfer/paste-table-sheet";

import { readScores, type Drafts } from "../model/work";

function scoresIn(text: string, items: readonly AssignmentPupil[]): TableFound<Drafts> | undefined {
  const found = readScores(text, items);
  if (!found) return undefined;
  const { drafts, pupils, unknown, invalid } = found;
  return {
    ...(Object.keys(drafts).length ? { value: drafts } : {}),
    summary: m.lrn_import_found({ count: formatNumber(pupils) }),
    unknown,
    ...(invalid ? { skipped: m.lrn_import_invalid({ count: formatNumber(invalid) }) } : {}),
  };
}

/** Scores from a spreadsheet. They land in the list to look over before saving. */
export function ImportSheet({
  pupils,
  onBring,
  onClose,
}: {
  pupils: readonly AssignmentPupil[];
  onBring: (drafts: Drafts) => void;
  onClose: () => void;
}) {
  const read = useCallback((text: string) => scoresIn(text, pupils), [pupils]);
  return (
    <PasteTableSheet
      title={m.lrn_import()}
      example={m.lrn_import_example()}
      hint={m.lrn_import_hint()}
      noHeader={m.lrn_import_no_header()}
      read={read}
      onBring={onBring}
      onClose={onClose}
    />
  );
}
