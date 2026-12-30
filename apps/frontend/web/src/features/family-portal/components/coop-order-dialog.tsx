import type { ChildCoopProduct } from "@cendekia/api-client/coop";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { NumberStepper } from "@cendekia/ui/components/number-stepper";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { sumRupiah } from "~/lib/rupiah";

import { placeCoopOrder } from "../hooks/child-api";

/** What the shop takes at once (0071). */
const mostOfOne = 20;
const searchFrom = 9;

/** A guardian picks sizes and how many. It is paid when it is collected (0071 FR-015). */
export function CoopOrderDialog({
  child,
  products,
  onSaved,
  onClose,
}: {
  child: string;
  products: readonly ChildCoopProduct[];
  onSaved: () => void;
  onClose: () => void;
}) {
  const [pieces, setPieces] = useState<Readonly<Record<string, number>>>({});
  const [text, setText] = useState("");
  const wanted = text.trim().toLowerCase();
  const total = sumRupiah(
    products.flatMap(({ variants }) => variants.map(({ id, price }) => price * (pieces[id] ?? 0))),
  );
  return (
    <FormDialog
      title={m.cop_order()}
      description={m.cop_order_about()}
      submit={total > 0 ? m.cop_order_send({ amount: formatRupiah(total) }) : m.cop_order()}
      send={async (key) => {
        const items = Object.entries(pieces)
          .filter(([, quantity]) => quantity > 0)
          .map(([variantId, quantity]) => ({ variantId, quantity }));
        if (items.length === 0) throw new FormError(m.cop_order_first());
        return placeCoopOrder(child, items, key);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => (
        <>
          {products.some(({ kind }) => kind !== "general") && (
            <p className="text-sm">{m.cop_order_anywhere()}</p>
          )}
          {products.length >= searchFrom && (
            <Toolbar search={text} onSearch={setText} placeholder={m.cop_find()} />
          )}
          <ul className="flex flex-col gap-5">
            {products
              .filter(({ name }) => name.toLowerCase().includes(wanted))
              .map((product) => (
                <Product
                  key={product.id}
                  product={product}
                  pieces={pieces}
                  onChange={(id, quantity) => {
                    setPieces({ ...pieces, [id]: quantity });
                    changed();
                  }}
                />
              ))}
          </ul>
        </>
      )}
    </FormDialog>
  );
}

const Product = ({
  product: { name, about, variants },
  pieces,
  onChange,
}: {
  product: ChildCoopProduct;
  pieces: Readonly<Record<string, number>>;
  onChange: (variant: string, quantity: number) => void;
}) => (
  <li>
    <p className="font-medium wrap-anywhere">{name}</p>
    {about && <p className="text-sm whitespace-pre-line text-muted-foreground">{about}</p>}
    <ul className="mt-1 divide-y">
      {variants.map(({ id, label, price, inStock }) => (
        <li key={id} className="flex min-h-14 items-center justify-between gap-3 py-2 text-sm">
          <span className="min-w-0">
            <span className="block font-medium wrap-anywhere tabular">
              {[label, formatRupiah(price)].filter(Boolean).join(", ")}
            </span>
            <span className="text-muted-foreground">
              {inStock ? m.cop_in_stock() : m.cop_made_first()}
            </span>
          </span>
          <NumberStepper
            label={`${name} ${label}`.trim()}
            max={mostOfOne}
            value={pieces[id] ?? 0}
            onValueChange={(quantity) => onChange(id, quantity)}
          />
        </li>
      ))}
    </ul>
  </li>
);
