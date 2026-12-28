import type {
  CompetencyTest,
  InternshipEntryMark,
  VocationalPartner,
  VocationalPlacement,
  VocationalPlacementPage,
  VocationalVacancy,
} from "@cendekia/api-client/vocational";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

type Standing = { name: () => string; tone: BadgeTone };
type Placement = Pick<
  VocationalPlacement,
  "assessed" | "cancelReason" | "ends" | "needs" | "starts"
>;

/** What is missing, the most pressing first: only the last one closes the placement. */
export const needsOf = ({ needs }: Pick<VocationalPlacement, "needs">) => [
  ...(needs.assessment ? [m.voc_needs_assessment] : []),
  ...(needs.visit ? [m.voc_needs_visit] : []),
  ...(needs.reading ? [m.voc_needs_reading] : []),
];

export function placementStanding(placement: Placement, today: string): Standing {
  if (placement.cancelReason !== undefined) return { name: m.voc_cancelled, tone: "neutral" };
  if (placement.assessed) return { name: m.voc_assessed, tone: "success" };
  const [first] = needsOf(placement);
  if (first) return { name: first, tone: "warning" };
  if (placement.starts > today) return { name: m.voc_coming, tone: "neutral" };
  return { name: m.voc_running, tone: "info" };
}

/** The placement still takes changes. */
export const isOpen = ({
  assessed,
  cancelReason,
}: Pick<VocationalPlacement, "assessed" | "cancelReason">) =>
  !assessed && cancelReason === undefined;

export const placementViews = ["perlu", "berjalan", "semua"] as const;
export type PlacementView = (typeof placementViews)[number];

const words = (text: string) => text.toLocaleLowerCase("id").split(/\s+/).filter(Boolean);

/** The placements of one view whose pupil, partner or supervisor holds every word. */
export function placementsIn(
  items: readonly VocationalPlacement[],
  view: PlacementView,
  search: string,
) {
  const asked = words(search);
  return items.filter((placement) => {
    if (view === "perlu" && needsOf(placement).length === 0) return false;
    if (view === "berjalan" && !isOpen(placement)) return false;
    const text = `${placement.name} ${placement.partner} ${placement.supervisor}`.toLocaleLowerCase(
      "id",
    );
    return asked.every((word) => text.includes(word));
  });
}

/** The entries as this page shows them, so one that changed meanwhile is not marked (0066 FR-007). */
export const unreadOf = ({
  journal,
}: Pick<VocationalPlacementPage, "journal">): InternshipEntryMark[] =>
  journal.filter(({ read }) => !read).map(({ day, version }) => ({ day, version }));

/** A unit of the school itself needs no agreement. */
const takesPupils = ({ kind, agreementUntil }: VocationalPartner, on: string) =>
  kind === "school" || (agreementUntil !== undefined && agreementUntil >= on);

export function partnerStanding(partner: VocationalPartner, today: string): Standing {
  if (partner.archived) return { name: m.voc_archived, tone: "neutral" };
  return takesPupils(partner, today)
    ? { name: partner.kind === "school" ? m.voc_own_unit : m.voc_agreement_valid, tone: "success" }
    : { name: m.voc_agreement_none, tone: "warning" };
}

/** Partners that may receive pupils from today on. */
export const openPartners = (partners: readonly VocationalPartner[], today: string) =>
  partners.filter((partner) => !partner.archived && takesPupils(partner, today));

export const vacancyStanding = ({ closed, until }: VocationalVacancy, today: string): Standing =>
  closed || until < today
    ? { name: m.voc_vacancy_closed, tone: "neutral" }
    : { name: m.voc_vacancy_open, tone: "success" };

export function testStanding(
  { cancelReason, judged, on }: Pick<CompetencyTest, "cancelReason" | "judged" | "on">,
  today: string,
): Standing {
  if (cancelReason !== undefined) return { name: m.voc_cancelled, tone: "neutral" };
  if (judged) return { name: m.voc_test_judged, tone: "success" };
  return on > today
    ? { name: m.voc_test_planned, tone: "info" }
    : { name: m.voc_test_due, tone: "warning" };
}
