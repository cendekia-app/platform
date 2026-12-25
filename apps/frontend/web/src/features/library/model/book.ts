import type { LibraryBookSummary, LibraryCopy } from "@cendekia/api-client/library";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import type { ExportTable } from "~/lib/spreadsheet";

export type CopyState = LibraryCopy["state"];
export const copyStates: CopyState[] = ["available", "damaged", "lost", "withdrawn"];
const stateLabel: Record<CopyState, () => string> = {
  available: m.lib_state_available,
  lost: m.lib_state_lost,
  damaged: m.lib_state_damaged,
  withdrawn: m.lib_state_withdrawn,
};
const stateTone: Record<CopyState, BadgeTone> = {
  available: "success",
  lost: "danger",
  damaged: "warning",
  withdrawn: "neutral",
};
export const copyStateLabel = (state: CopyState) => stateLabel[state]();

/** Where a copy is: on loan, else its state. */
export const whereabouts = ({ state, dueOn }: LibraryCopy): { tone: BadgeTone; label: string } =>
  dueOn
    ? { tone: "info", label: m.lib_state_out() }
    : { tone: stateTone[state], label: stateLabel[state]() };

/** How many copies can be taken from the shelf now. */
export function shelfText({ copies, onShelf }: LibraryBookSummary) {
  if (!copies) return m.lib_no_copies();
  return m.lib_on_shelf({ free: formatNumber(onShelf), all: formatNumber(copies) });
}

export const bookTable = (items: readonly LibraryBookSummary[]): ExportTable => ({
  header: [
    m.lib_title(),
    m.lib_authors(),
    m.lib_publisher(),
    m.lib_year(),
    m.lib_isbn(),
    m.lib_call_number(),
    m.lib_subject(),
    m.lib_copies(),
    m.lib_shelf(),
  ],
  rows: items.map((one) => [
    one.title,
    one.authors,
    one.publisher,
    one.year ?? "",
    one.isbn,
    one.callNumber,
    one.subject,
    one.copies,
    one.onShelf,
  ]),
  text: [4, 5],
});

/** A sheet of labels: three beside each other, eight rows on A4. */
const perSheet = 24;
export const labelSheets = <T>(labels: readonly T[]) =>
  Array.from({ length: Math.ceil(labels.length / perSheet) }, (_, index) =>
    labels.slice(index * perSheet, (index + 1) * perSheet),
  );
