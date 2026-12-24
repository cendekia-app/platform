import type { IdentityCard } from "@cendekia/api-client/people";
import type { SchoolYear } from "@cendekia/api-client/roster";
import { m } from "@cendekia/i18n/messages";
import encodeQR from "qr";

export type HolderKind = IdentityCard["holderKind"];
export type StopReason = Exclude<NonNullable<IdentityCard["blockedReason"]>, "holder_left">;
/** Somebody who can carry a card, with the number printed under their name. */
export type Holder = { id: string; name: string; number?: string; card?: IdentityCard };

/** One request names at most this many holders. */
const BATCH = 100;
export const batches = <T>(items: readonly T[]) =>
  Array.from({ length: Math.ceil(items.length / BATCH) }, (_, i) =>
    items.slice(i * BATCH, (i + 1) * BATCH),
  );

/** Ten cards fit on one A4 sheet. */
const PER_SHEET = 10;
export const sheetsOf = <T>(items: readonly T[]) =>
  Array.from({ length: Math.ceil(items.length / PER_SHEET) }, (_, i) =>
    items.slice(i * PER_SHEET, (i + 1) * PER_SHEET),
  );

const reasons = {
  lost: m.card_lost,
  damaged: m.card_damaged,
  misuse: m.card_misuse,
  holder_left: m.card_left,
};
export const stopReasons = ["lost", "damaged", "misuse"] as const;
export const reasonLabel = (reason: keyof typeof reasons) => reasons[reason]();

export const cardState = (card?: IdentityCard) => {
  if (!card) return { tone: "neutral" as const, label: m.card_none() };
  return card.blockedReason
    ? {
        tone: "warning" as const,
        label: m.card_blocked_as({ reason: reasonLabel(card.blockedReason) }),
      }
    : { tone: "success" as const, label: m.card_active() };
};

/** The semester that is on, or the first of the running year. */
export function currentSemester(years: readonly SchoolYear[], today: string) {
  const year = years.find(({ status }) => status === "active");
  const semester =
    year?.semesters.find(({ startsOn, endsOn }) => startsOn <= today && today <= endsOn) ??
    year?.semesters[0];
  return year && semester ? { yearId: year.id, semesterId: semester.id } : undefined;
}

/** The dark squares of a card's QR as one SVG path, on a grid of `size` modules. The code carries no personal data. */
export function qrPath(code: string) {
  const grid = encodeQR(`CDK1:${code}`, "raw", { ecc: "medium", border: 1 });
  const path = grid
    .flatMap((row, y) => row.map((dark, x) => (dark ? `M${x} ${y}h1v1h-1z` : "")))
    .join("");
  return { size: grid.length, path };
}
