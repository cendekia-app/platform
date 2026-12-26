import { m } from "@cendekia/i18n/messages";

import { errorMessage, FormError, isClientError } from "~/api/errors";
import { sumRupiah } from "~/lib/rupiah";

/** The most people one request takes. */
const mostAtOnce = 500;

/** The same amount for everybody, and what was changed for one (0070 UX-004). */
export type Amounts = { each: number; own: Readonly<Record<string, number>> };

type Named = { key: string; name: string };

export const amountOf = ({ each, own }: Amounts, { key }: Named) => own[key] ?? each;
export const totalOf = (people: readonly Named[], amounts: Amounts) =>
  sumRupiah(people.map((one) => amountOf(amounts, one)));

export function entriesOf(people: readonly Named[], amounts: Amounts) {
  if (people.length > mostAtOnce) throw new FormError(m.cnt_too_many());
  return people.map((one) => {
    const amount = amountOf(amounts, one);
    if (amount <= 0) throw new FormError(m.cnt_amount_missing({ name: one.name }));
    return { key: one.key, amount };
  });
}

/** Names the person who stopped a list: nothing of it was recorded. */
export function withPerson(error: unknown, people: readonly Named[]): unknown {
  if (!isClientError(error)) return error;
  const at = error.errors
    .map(({ location }) => /^body\.entries\[(\d+)\]/.exec(location ?? "")?.[1])
    .find(Boolean);
  const one = at && people[Number(at)];
  return one
    ? new FormError(m.cnt_stopped_by({ name: one.name, why: errorMessage(error) }))
    : error;
}
