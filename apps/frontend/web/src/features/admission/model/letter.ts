import type { ApplicationStatus } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";

import { plainDay } from "~/lib/day-text";

type Decided = {
  /** What a family sees before the office took its form in has no letter. */
  status: ApplicationStatus | "draft" | "waiting" | "returned" | "refused";
  name: string;
  offerUntil?: string | undefined;
  reservePlace?: number | undefined;
};

/** What the letter says, or nothing while there is no decision to write down (0059 FR-020). */
export function letterText({ status, name, offerUntil, reservePlace }: Decided) {
  switch (status) {
    case "offered":
      return offerUntil && m.adm_letter_offered({ name, date: plainDay(offerUntil) });
    case "accepted":
    case "enrolled":
      return m.adm_letter_accepted({ name });
    case "reserve":
      return reservePlace
        ? m.adm_letter_reserve_at({ name, place: reservePlace })
        : m.adm_letter_reserve({ name });
    case "declined":
      return m.adm_letter_declined({ name });
    default:
      return undefined;
  }
}
