import type {
  CompetencyMark,
  CompetencyMarkOutcome,
  CompetencyTestPattern,
  InternshipEntry,
  InternshipEntryStatus,
  PlacementVisitWay,
  VocationalPlacementMode,
} from "@cendekia/api-client/vocational";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import { shortPlainDay } from "./day-text";

type Named = { name: () => string; tone: BadgeTone };

export const workModes: Record<VocationalPlacementMode, () => string> = {
  onsite: m.pkl_mode_onsite,
  online: m.pkl_mode_online,
  both: m.pkl_mode_both,
};

export const entryStatuses: Record<InternshipEntryStatus, Named> = {
  present: { name: m.pkl_present, tone: "success" },
  sick: { name: m.pkl_sick, tone: "warning" },
  excused: { name: m.pkl_excused, tone: "info" },
};

export const visitWays: Record<PlacementVisitWay, () => string> = {
  visit: m.pkl_way_visit,
  call: m.pkl_way_call,
  online: m.pkl_way_online,
};

export const testPatterns: Record<CompetencyTestPattern, () => string> = {
  lsp: m.pkl_pattern_lsp,
  industry: m.pkl_pattern_industry,
};

export const outcomes: Record<CompetencyMarkOutcome, Named> = {
  competent: { name: m.pkl_competent, tone: "success" },
  not_yet: { name: m.pkl_not_yet, tone: "warning" },
  absent: { name: m.pkl_absent, tone: "neutral" },
};

export const periodText = ({ starts, ends }: { starts: string; ends: string }) =>
  starts === ends ? shortPlainDay(starts) : `${shortPlainDay(starts)} – ${shortPlainDay(ends)}`;

/** The days a pupil wrote down as sick or excused. */
export const daysOff = (journal: readonly InternshipEntry[]) => ({
  sick: journal.filter(({ status }) => status === "sick").length,
  excused: journal.filter(({ status }) => status === "excused").length,
});

export function daysOffText(journal: readonly InternshipEntry[], absent: number) {
  const { sick, excused } = daysOff(journal);
  return m.pkl_days_off_of({
    sick: formatNumber(sick),
    excused: formatNumber(excused),
    absent: formatNumber(absent),
  });
}

export const markFacts = ({ score, certificate }: CompetencyMark) => [
  ...(score === undefined ? [] : [{ label: m.pkl_score(), value: formatNumber(score) }]),
  ...(certificate ? [{ label: m.pkl_certificate(), value: certificate }] : []),
];
