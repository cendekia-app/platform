import type { CoopSale } from "@cendekia/api-client/coop";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { NumberStepper } from "@cendekia/ui/components/number-stepper";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { ViaField } from "~/components/forms/via-field";
import { sumRupiah } from "~/lib/rupiah";

import { coopApi, keys } from "../hooks/coop-api";
import { goodsOf } from "../model/order";

type Way = "money" | "size";

/** Takes goods back for money, or exchanges one size for another in one step (0071 FR-014). */
export function ReturnDialog({
  unit,
  sale: { id, lines },
  onSaved,
  onClose,
}: {
  unit: string;
  sale: CoopSale;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const products = useQuery({
    queryKey: keys.products(unit),
    queryFn: () => coopApi.products(unit),
  });
  const open = lines.filter(({ left }) => left > 0);
  const [way, setWay] = useState<Way>("money");
  const [line, setLine] = useState(open[0]?.variantId ?? "");
  const [pieces, setPieces] = useState(1);
  const [other, setOther] = useState("");
  const [via, setVia] = useState<"cash" | "bank">("cash");
  const chosen = open.find(({ variantId }) => variantId === line);
  const goods = goodsOf(products.data?.items ?? []);
  const product = goods.find((one) => one.id === line)?.product.id;
  const sizes = goods.filter(
    (one) => one.product.id === product && one.id !== line && one.quantity >= pieces,
  );
  const size = way === "size" ? sizes.find((one) => one.id === other) : undefined;
  const back = sumRupiah([(chosen?.price ?? 0) * pieces]);
  const next = size ? size.price * pieces : 0;
  const difference = next - back;
  return (
    <FormDialog
      title={m.cps_return()}
      submit={way === "money" ? m.cps_return_money({ amount: formatRupiah(back) }) : m.cps_swap()}
      send={async (key) => {
        if (way === "size" && !size) throw new FormError(m.cps_swap_pick());
        await coopApi.takeBack(unit, key, id, {
          via,
          items: [{ variantId: line, quantity: pieces }],
          exchange: size ? [{ variantId: size.id, quantity: pieces }] : [],
          exchangeTotal: next,
        });
      }}
      onSaved={() => onSaved(way === "money" ? m.cps_returned() : m.cps_swapped())}
      onClose={onClose}
    >
      {(_, changed) => (
        <>
          {open.length > 1 && (
            <Field label={m.cps_which_goods()}>
              <Select
                value={line}
                onValueChange={(id_) => {
                  setLine(id_);
                  setPieces(1);
                  setOther("");
                  changed();
                }}
                options={open.map(({ variantId, name }) => ({ value: variantId, label: name }))}
              />
            </Field>
          )}
          <div className="flex items-center justify-between gap-3 text-sm">
            <span className="min-w-0">
              <span className="block font-medium wrap-anywhere">{chosen?.name}</span>
              <span className="text-muted-foreground">
                {m.cps_can_return({ count: formatNumber(chosen?.left ?? 0) })}
              </span>
            </span>
            <NumberStepper
              label={m.cps_how_many()}
              min={1}
              max={chosen?.left ?? 1}
              value={pieces}
              onValueChange={(count) => {
                setPieces(count);
                changed();
              }}
            />
          </div>
          <Field label={m.cps_return_how()}>
            <ChoiceGroup
              value={way}
              onValueChange={(value) => {
                setWay(value as Way);
                changed();
              }}
            >
              <ChoiceItem value="money">{m.cps_return_for_money()}</ChoiceItem>
              <ChoiceItem value="size" disabled={sizes.length === 0}>
                {m.cps_return_for_size()}
              </ChoiceItem>
            </ChoiceGroup>
          </Field>
          {way === "size" && (
            <Field
              label={m.cps_new_size()}
              hint={
                size &&
                (difference === 0
                  ? m.cps_swap_even()
                  : difference > 0
                    ? m.cps_swap_pay({ amount: formatRupiah(difference) })
                    : m.cps_swap_get({ amount: formatRupiah(-difference) }))
              }
            >
              <Select
                value={other}
                placeholder={m.cps_which_size()}
                onValueChange={(value) => {
                  setOther(value);
                  changed();
                }}
                options={sizes.map((one) => ({
                  value: one.id,
                  label: one.label,
                  hint: formatRupiah(one.price),
                }))}
              />
            </Field>
          )}
          {(way === "money" || difference !== 0) && (
            <ViaField
              label={m.cps_paid_with()}
              bank={m.cps_transfer()}
              value={via}
              onChange={(value) => {
                setVia(value);
                changed();
              }}
            />
          )}
        </>
      )}
    </FormDialog>
  );
}
