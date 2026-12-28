import type { CoopPerson, CoopSaleForm } from "@cendekia/api-client/coop";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { NumberStepper } from "@cendekia/ui/components/number-stepper";

import { PupilSearch } from "~/components/desk/pupil-finder";
import { TillLine } from "~/components/desk/till-line";
import { ViaField } from "~/components/forms/via-field";

import type { Goods, linesOf } from "../model/order";
import { idOf } from "../model/people";

const standingOf = ({ className, number }: CoopPerson) =>
  [className || m.cps_staff(), number > 0 && m.cps_member_no({ number: formatNumber(number) })]
    .filter(Boolean)
    .join(", ");

/** Who buys. Nobody has to be named, but only a named member gets a share of the profit for it. */
export function Buyer({
  people,
  buyer,
  fixed,
  onPick,
}: {
  people: readonly CoopPerson[];
  buyer?: CoopPerson;
  /** An order belongs to the child it was placed for. */
  fixed: boolean;
  onPick: (buyer: CoopPerson | undefined) => void;
}) {
  if (buyer)
    return (
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <p className="text-lg font-semibold wrap-anywhere">{buyer.name}</p>
          <p className="text-sm text-muted-foreground">{standingOf(buyer)}</p>
        </div>
        {!fixed && (
          <Button className="shrink-0 pointer-coarse:min-h-11" onClick={() => onPick(undefined)}>
            {m.cps_other_buyer()}
          </Button>
        )}
      </div>
    );
  // Staff who are no member buy without a name: nothing would be kept about it.
  const known = people.filter(({ studentId, memberId }) => studentId ?? memberId);
  return (
    <PupilSearch
      compact
      label={m.cps_buyer()}
      pupils={known.map((one) => ({
        key: idOf(one),
        name: one.name,
        className: standingOf(one),
        aside: null,
      }))}
      onPick={(id) => onPick(known.find((one) => idOf(one) === id))}
    />
  );
}

export function BasketLines({
  lines,
  onChange,
  onClear,
}: {
  lines: ReturnType<typeof linesOf>;
  onChange: (goods: Goods, pieces: number) => void;
  onClear: () => void;
}) {
  return (
    <>
      <ul className="divide-y">
        {lines.map(({ goods, quantity, price }) => (
          <TillLine key={goods.id} name={goods.name} amount={price * quantity}>
            <NumberStepper
              label={goods.name}
              max={goods.quantity}
              value={quantity}
              onValueChange={(next) => onChange(goods, next)}
            />
          </TillLine>
        ))}
      </ul>
      <Button
        size="sm"
        variant="ghost"
        className="mt-1 -ml-3 pointer-coarse:min-h-11"
        onClick={onClear}
      >
        {m.cnt_order_clear()}
      </Button>
    </>
  );
}

export function BasketTotal({
  total,
  via,
  refusal,
  busy,
  onVia,
  onSell,
}: {
  total: number;
  via: CoopSaleForm["via"];
  refusal?: string;
  busy: boolean;
  onVia: (via: CoopSaleForm["via"]) => void;
  onSell: () => void;
}) {
  return (
    <>
      <ViaField label={m.cps_paid_with()} bank={m.cps_transfer()} value={via} onChange={onVia} />
      {refusal && (
        <p role="alert" className="text-sm text-destructive-ink">
          {refusal}
        </p>
      )}
      <p className="flex items-baseline justify-between gap-3">
        <span className="text-sm text-muted-foreground">{m.cnt_total()}</span>
        <span className="text-2xl font-semibold tabular">{formatRupiah(total)}</span>
      </p>
      <Button
        variant="primary"
        size="lg"
        className="min-h-12"
        disabled={total === 0}
        loading={busy}
        onClick={onSell}
      >
        {total > 0 ? m.cnt_sell_for({ amount: formatRupiah(total) }) : m.cnt_sell()}
      </Button>
    </>
  );
}
