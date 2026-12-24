import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { useCallback } from "react";

import { PasteTableSheet, type TableFound } from "~/components/data-transfer/paste-table-sheet";

import { readRules, type RuleDraft } from "../model/policy";

const nobody: readonly string[] = [];

function rulesIn(text: string, known: readonly RuleDraft[]): TableFound<RuleDraft[]> | undefined {
  const found = readRules(text, known);
  if (!found) return undefined;
  const { rules, skipped } = found;
  return {
    ...(rules.length ? { value: rules } : {}),
    summary: m.aff_rules_import_found({ count: formatNumber(rules.length) }),
    unknown: nobody,
    ...(skipped ? { skipped: m.aff_rules_import_skipped({ count: formatNumber(skipped) }) } : {}),
  };
}

/** Rules from a spreadsheet. They land in the form to look over before saving. */
export function RulesImport({
  known,
  onBring,
  onClose,
}: {
  known: readonly RuleDraft[];
  onBring: (rules: RuleDraft[]) => void;
  onClose: () => void;
}) {
  const read = useCallback((text: string) => rulesIn(text, known), [known]);
  return (
    <PasteTableSheet
      title={m.aff_rules_import()}
      example={m.aff_rules_import_example()}
      hint={m.aff_rules_import_hint()}
      noHeader={m.aff_rules_import_no_header()}
      read={read}
      onBring={onBring}
      onClose={onClose}
    />
  );
}
