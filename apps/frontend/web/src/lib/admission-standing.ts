import type { OwnApplication } from "@cendekia/api-client/admission";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

const day = (iso: string) => formatDate(new Date(iso));

type Standing = { title: string; text?: string | undefined; tone: BadgeTone };
type Own = Pick<OwnApplication, "state" | "reason" | "offerUntil" | "reservePlace" | "later">;

const standings: Record<OwnApplication["state"], (own: Own) => Standing> = {
  draft: () => ({ title: m.apply_draft(), text: m.apply_draft_about(), tone: "warning" }),
  waiting: () => ({ title: m.apply_waiting(), text: m.apply_waiting_about(), tone: "info" }),
  returned: ({ reason }) => ({ title: m.apply_returned(), text: reason, tone: "warning" }),
  refused: ({ reason }) => ({ title: m.apply_refused(), text: reason, tone: "neutral" }),
  registered: () => ({
    title: m.apply_registered(),
    text: m.apply_registered_about(),
    tone: "info",
  }),
  offered: ({ offerUntil }) => ({
    title: m.apply_offered(),
    text: offerUntil && m.apply_offered_about({ date: day(offerUntil) }),
    tone: "warning",
  }),
  reserve: ({ reservePlace }) => ({
    title: reservePlace ? m.apply_reserve_at({ place: reservePlace }) : m.apply_reserve(),
    text: m.apply_reserve_about(),
    tone: "neutral",
  }),
  accepted: ({ later }) => ({
    title: m.apply_accepted(),
    // The list of schools in the portal does not know what is still asked; the page behind the code does.
    text: later
      ? owes(later)
        ? m.apply_accepted_todo()
        : m.apply_accepted_about()
      : m.apply_accepted_code(),
    tone: "success",
  }),
  enrolled: () => ({ title: m.apply_enrolled(), text: m.apply_enrolled_about(), tone: "success" }),
  declined: () => ({ title: m.apply_refused(), text: m.apply_ask_school(), tone: "neutral" }),
  withdrawn: () => ({ title: m.apply_withdrawn(), text: m.apply_again(), tone: "neutral" }),
  expired: () => ({ title: m.apply_expired(), text: m.apply_ask_school(), tone: "neutral" }),
};

/** What is happening and what the family has to do, in one sentence each. */
export const standingOf = (own: Own): Standing => standings[own.state](own);

/** What the family may do now. The server checks each step again. */
export function ownMoves({ state }: Pick<OwnApplication, "state">) {
  return {
    /** The form is filled in step by step and ends with sending it. */
    fill: state === "draft" || state === "returned",
    correct: state === "waiting",
    accept: state === "offered",
    withdraw: ["waiting", "returned", "registered", "offered", "reserve", "accepted"].includes(
      state,
    ),
  };
}

const owes = ({ missing, statements }: NonNullable<OwnApplication["later"]>) =>
  missing.length > 0 || statements.some(({ agreedAt }) => !agreedAt);

export const missingPhotos = (
  documents: readonly OwnApplication["photos"][number][],
  photos: readonly OwnApplication["photos"][number][],
) => documents.filter((document) => !photos.includes(document)).length;
