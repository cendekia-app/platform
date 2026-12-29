import type {
  FoundationMember,
  FoundationProfile,
  FoundationProfileForm,
} from "@cendekia/api-client/consolidation";
import { formatShortDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import { addDays } from "~/lib/week";

export const organs: readonly { key: FoundationMember["organ"]; label: () => string }[] = [
  { key: "patrons", label: m.gov_organ_patrons },
  { key: "management", label: m.gov_organ_management },
  { key: "supervisors", label: m.gov_organ_supervisors },
];

const soon = 90;

/** Says that a term ended or ends within 90 days (FR-002); undefined while there is nothing to do. */
export function termMark(
  { until }: Pick<FoundationMember, "until">,
  today: string,
): { text: string; tone: BadgeTone } | undefined {
  if (!until || until > addDays(today, soon)) return undefined;
  return until < today
    ? { text: m.gov_term_ended({ day: formatShortDate(until) }), tone: "danger" }
    : { text: m.gov_term_ends({ day: formatShortDate(until) }), tone: "warning" };
}

export const termText = ({ from, until }: Pick<FoundationMember, "from" | "until">) =>
  from && until
    ? m.gov_span({ from: formatShortDate(from), to: formatShortDate(until) })
    : from
      ? m.gov_since({ day: formatShortDate(from) })
      : until
        ? m.gov_until({ day: formatShortDate(until) })
        : "–";

/** The whole profile as the server takes it, with some parts replaced. */
export const formOf = (
  { deed, decree, taxNumber, address, phone, email, website, members }: FoundationProfile,
  change: Partial<FoundationProfileForm>,
): FoundationProfileForm => ({
  deed,
  decree,
  taxNumber,
  address,
  phone,
  email,
  website,
  members,
  ...change,
});

/** A profile without the member at a place, or with another one there; without a place it is added at the end. */
export function withMember(
  members: readonly FoundationMember[],
  place: number | undefined,
  member?: FoundationMember,
): FoundationMember[] {
  if (place === undefined) return member ? [...members, member] : [...members];
  return members.flatMap((one, at) => (at === place ? (member ?? []) : one));
}

export const isEmpty = (p: FoundationProfile) =>
  !p.deed.number &&
  !p.decree.number &&
  !p.taxNumber &&
  !p.address &&
  !p.phone &&
  !p.email &&
  !p.members.length;
