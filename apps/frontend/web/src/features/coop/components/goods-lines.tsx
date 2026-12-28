import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { NumberInput } from "@cendekia/ui/components/number-input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { XIcon } from "@phosphor-icons/react";
import type { ReactNode } from "react";

import type { Goods } from "../model/order";

export type GoodsLine = { id: string; pieces: number; cost: number };

/** Picks sizes one after the other, each with a number and what the form adds to it. */
export function GoodsLines({
  goods,
  lines,
  hintOf,
  extraOf,
  onChange,
}: {
  goods: readonly Goods[];
  lines: readonly GoodsLine[];
  hintOf?: (goods: Goods) => string;
  extraOf?: (line: GoodsLine, goods: Goods, change: (line: GoodsLine) => void) => ReactNode;
  onChange: (lines: GoodsLine[]) => void;
}) {
  const set = (line: GoodsLine) => onChange(lines.map((one) => (one.id === line.id ? line : one)));
  return (
    <div className="flex min-w-0 flex-col gap-2">
      <Field label={m.cps_goods_one()}>
        <SearchSelect
          // A new field after each pick, so that it is empty again.
          key={lines.length}
          placeholder={m.cps_goods_add()}
          onValueChange={(id) => onChange([...lines, { id, pieces: 0, cost: 0 }])}
          options={goods
            .filter(({ id }) => !lines.some((one) => one.id === id))
            .map((one) => ({ value: one.id, label: one.name, hint: hintOf?.(one) }))}
        />
      </Field>
      {lines.length > 0 && (
        <ul className="divide-y rounded-lg px-3 ring-hairline">
          {lines.map((line) => {
            const one = goods.find(({ id }) => id === line.id);
            return (
              one && (
                <li key={line.id} className="flex flex-col gap-2 py-3 text-sm">
                  <span className="flex items-center justify-between gap-3">
                    <span className="min-w-0">
                      <span className="block font-medium wrap-anywhere">{one.name}</span>
                      {hintOf && <span className="text-muted-foreground">{hintOf(one)}</span>}
                    </span>
                    <Button
                      size="icon"
                      variant="ghost"
                      className="shrink-0 pointer-coarse:size-11"
                      aria-label={m.cnt_item_remove({ name: one.name })}
                      onClick={() => onChange(lines.filter(({ id }) => id !== line.id))}
                    >
                      <XIcon aria-hidden />
                    </Button>
                  </span>
                  <span className="grid grid-cols-2 gap-2">
                    <NumberInput
                      aria-label={m.cps_pieces_of({ name: one.name })}
                      min={0}
                      max={100_000}
                      value={line.pieces}
                      onValueChange={(pieces) => set({ ...line, pieces })}
                    />
                    {extraOf?.(line, one, set)}
                  </span>
                </li>
              )
            );
          })}
        </ul>
      )}
    </div>
  );
}
