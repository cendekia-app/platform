import type {
  CompetencyMark,
  CompetencyMarkOutcome,
  CompetencyTestPattern,
  InternshipAssessment,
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
  `${shortPlainDay(starts)} – ${shortPlainDay(ends)}`;

export const assessmentFacts = (assessment: InternshipAssessment) => [
  { label: m.pkl_attitude(), value: formatNumber(assessment.attitude) },
  { label: m.pkl_knowledge(), value: formatNumber(assessment.knowledge) },
  { label: m.pkl_skill(), value: formatNumber(assessment.skill) },
  { label: m.pkl_assessor(), value: assessment.mentor },
  { label: m.pkl_assessed_on(), value: shortPlainDay(assessment.on) },
  ...(assessment.certificate
    ? [{ label: m.pkl_certificate(), value: assessment.certificate }]
    : []),
  ...(assessment.note ? [{ label: m.pkl_note(), value: assessment.note }] : []),
];

export const markFacts = ({ score, certificate }: CompetencyMark) => [
  ...(score === undefined ? [] : [{ label: m.pkl_score(), value: formatNumber(score) }]),
  ...(certificate ? [{ label: m.pkl_certificate(), value: certificate }] : []),
];
