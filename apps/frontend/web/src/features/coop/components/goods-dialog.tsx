import type { CoopGoodsForm, CoopProduct } from "@cendekia/api-client/coop";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { ViaField } from "~/components/forms/via-field";
import { formText } from "~/lib/form-text";
import { sumRupiah } from "~/lib/rupiah";

import { coopApi } from "../hooks/coop-api";
import { goodsOf } from "../model/order";
import { type GoodsLine, GoodsLines } from "./goods-lines";

/** Goods that came in, with what they cost (0071 FR-011). */
export function GoodsDialog({
  unit,
  products,
  onSaved,
  onClose,
}: {
  unit: string;
  products: readonly CoopProduct[];
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const [lines, setLines] = useState<GoodsLine[]>([]);
  const [via, setVia] = useState<CoopGoodsForm["via"]>("cash");
  const total = sumRupiah(lines.map(({ cost }) => cost));
  return (
    <FormDialog
      title={m.cps_goods()}
      description={m.cps_goods_about()}
      submit={total > 0 ? m.cnt_record_total({ amount: formatRupiah(total) }) : m.cnt_record()}
      send={async (key, form) => {
        if (lines.length === 0) throw new FormError(m.cps_goods_first());
        if (lines.some(({ pieces }) => pieces <= 0)) throw new FormError(m.cps_goods_pieces());
        await coopApi.receive(unit, key, {
          via,
          note: formText(form, "note"),
          items: lines.map(({ id, pieces, cost }) => ({ variantId: id, quantity: pieces, cost })),
        });
      }}
      onSaved={() => onSaved(m.cps_goods_saved())}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <GoodsLines
            goods={goodsOf(products)}
            lines={lines}
            hintOf={({ quantity }) => m.cps_pieces({ count: formatNumber(quantity) })}
            extraOf={(line, { name }, change) => (
              <RupiahInput
                aria-label={m.cps_cost_of({ name })}
                value={line.cost}
                onValueChange={(cost) => change({ ...line, cost: Math.min(cost, 1_000_000_000) })}
              />
            )}
            onChange={(next) => {
              setLines(next);
              changed();
            }}
          />
          <ViaField
            label={m.cps_paid_from()}
            bank={m.cps_bank()}
            value={via}
            onChange={(next) => {
              setVia(next);
              changed();
            }}
          />
          <Field label={m.cps_from_shop()} optional error={errors.note}>
            <Input name="note" maxLength={200} placeholder={m.cps_from_shop_example()} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
