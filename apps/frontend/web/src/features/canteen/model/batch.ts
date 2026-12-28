import type { PocketEntryForm, PocketPupil } from "@cendekia/api-client/canteen";
import { m } from "@cendekia/i18n/messages";

import { errorMessage, FormError, isClientError } from "~/api/errors";
import { sumRupiah } from "~/lib/rupiah";

/** The most pupils one request takes. */
const mostAtOnce = 500;

/** The same amount for everybody, and what was changed for one (0070 UX-004). */
export type Amounts = { each: number; own: Readonly<Record<string, number>> };

type Named = Pick<PocketPupil, "studentId" | "name">;

export const amountOf = ({ each, own }: Amounts, { studentId }: Named) => own[studentId] ?? each;
export const totalOf = (pupils: readonly Named[], amounts: Amounts) =>
  sumRupiah(pupils.map((pupil) => amountOf(amounts, pupil)));

export function entriesOf(pupils: readonly Named[], amounts: Amounts): PocketEntryForm[] {
  if (pupils.length > mostAtOnce) throw new FormError(m.cnt_too_many());
  return pupils.map((pupil) => {
    const amount = amountOf(amounts, pupil);
    if (amount <= 0) throw new FormError(m.cnt_amount_missing({ name: pupil.name }));
    return { studentId: pupil.studentId, amount };
  });
}

/** Names the pupil who stopped a list: nothing of it was recorded. */
export function withPupil(error: unknown, pupils: readonly Named[]): unknown {
  if (!isClientError(error)) return error;
  const at = error.errors
    .map(({ location }) => /^body\.entries\[(\d+)\]/.exec(location ?? "")?.[1])
    .find(Boolean);
  const pupil = at && pupils[Number(at)];
  return pupil
    ? new FormError(m.cnt_stopped_by({ name: pupil.name, why: errorMessage(error) }))
    : error;
}
