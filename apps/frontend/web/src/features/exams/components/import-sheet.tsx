import type { ExamSitting } from "@cendekia/api-client/exam";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { useCallback } from "react";

import { PasteTableSheet, type TableFound } from "~/components/data-transfer/paste-table-sheet";

import { readTable, type Drafts } from "../model/answers";

function answersIn(text: string, sitting: ExamSitting): TableFound<Drafts> | undefined {
  const { drafts, columns, pupils, unknown, invalid } = readTable(
    text,
    sitting.paper.items,
    sitting.items,
  );
  if (!columns) return undefined;
  return {
    ...(Object.keys(drafts).length ? { value: drafts } : {}),
    summary: m.exm_import_found({ pupils: formatNumber(pupils), columns: formatNumber(columns) }),
    unknown,
    ...(invalid ? { skipped: m.exm_import_invalid({ count: formatNumber(invalid) }) } : {}),
  };
}

/** Answers from a spreadsheet or a scanner's file. They land in the table to look over before saving. */
export function ImportSheet({
  sitting,
  onBring,
  onClose,
}: {
  sitting: ExamSitting;
  onBring: (drafts: Drafts) => void;
  onClose: () => void;
}) {
  const read = useCallback((text: string) => answersIn(text, sitting), [sitting]);
  return (
    <PasteTableSheet
      title={m.exm_import()}
      example={m.exm_import_example()}
      fileHint={m.exm_import_file_hint()}
      hint={m.exm_import_hint()}
      noHeader={m.exm_import_no_header()}
      read={read}
      onBring={onBring}
      onClose={onClose}
    />
  );
}
