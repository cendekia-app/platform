import type { CoopProduct } from "@cendekia/api-client/coop";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { coopApi } from "../hooks/coop-api";
import { type Goods, goodsOf } from "../model/order";
import { type GoodsLine, GoodsLines } from "./goods-lines";

const differenceText = (line: GoodsLine, { quantity }: Goods) => {
  const difference = line.pieces - quantity;
  if (difference === 0) return m.cps_count_same();
  const count = formatNumber(Math.abs(difference));
  return difference > 0 ? m.cps_count_more({ count }) : m.cps_count_less({ count });
};

/** Brings the shelf to what somebody counted; gifts and second-hand clothes come in this way (0071 FR-012). */
export function CountDialog({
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
  const goods = goodsOf(products);
  return (
    <FormDialog
      title={m.cps_count()}
      description={m.cps_count_about()}
      submit={m.cps_count_save()}
      send={async (key, form) => {
        if (lines.length === 0) throw new FormError(m.cps_goods_first());
        await coopApi.count(unit, key, {
          reason: formText(form, "reason"),
          items: lines.map(({ id, pieces }) => ({ variantId: id, quantity: pieces })),
        });
      }}
      onSaved={() => onSaved(m.cps_count_saved())}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <GoodsLines
            goods={goods}
            lines={lines}
            hintOf={({ quantity }) => m.cps_recorded({ count: formatNumber(quantity) })}
            extraOf={(line, one) => (
              <span className="self-center text-muted-foreground">{differenceText(line, one)}</span>
            )}
            onChange={(next) => {
              setLines(next);
              changed();
            }}
          />
          <Field label={m.cps_count_why()} error={errors.reason}>
            <Input
              name="reason"
              required
              minLength={3}
              maxLength={200}
              title={m.form_required()}
              placeholder={m.cps_count_example()}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
