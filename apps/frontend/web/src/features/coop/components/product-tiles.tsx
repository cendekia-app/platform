import type { CoopProduct } from "@cendekia/api-client/coop";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { useState } from "react";

import { Tile, TileGrid } from "~/components/desk/tiles";
import { unbroken } from "~/lib/rupiah";

/** The products as large targets. One with several sizes asks which. */
export function ProductTiles({
  products,
  pieces,
  onAdd,
}: {
  products: readonly CoopProduct[];
  pieces: Readonly<Record<string, number>>;
  onAdd: (variant: string) => void;
}) {
  const [asked, ask] = useState<CoopProduct>();
  return (
    <>
      <TileGrid
        label={m.cps_tab_stock()}
        items={products.map(({ id, name }) => ({ key: id, name }))}
        tileOf={(key) => {
          const product = products.find(({ id }) => id === key)!;
          const [only] = product.variants;
          const prices = product.variants.map(({ price }) => price);
          const left = product.variants.reduce((sum, { quantity }) => sum + quantity, 0);
          const picked = product.variants.reduce((sum, { id }) => sum + (pieces[id] ?? 0), 0);
          const price =
            Math.min(...prices) === Math.max(...prices)
              ? formatRupiah(prices[0] ?? 0)
              : m.cps_price_from({ price: unbroken(Math.min(...prices)) });
          return (
            <Tile
              key={key}
              label={m.cnt_tile({ name: product.name, price })}
              picked={picked}
              disabled={left === 0}
              onPress={() =>
                product.variants.length === 1 && only ? onAdd(only.id) : ask(product)
              }
            >
              <span className="font-medium wrap-anywhere">{product.name}</span>
              <span className="flex flex-wrap justify-between gap-x-2 tabular">
                <span className="wrap-break-word">{price}</span>
                <span className="text-muted-foreground">
                  {left === 0 ? m.cps_sold_out() : m.cps_pieces({ count: formatNumber(left) })}
                </span>
              </span>
            </Tile>
          );
        }}
      />
      {asked && (
        <Dialog open onOpenChange={(open) => !open && ask(undefined)}>
          <DialogContent>
            <DialogHeader>
              <DialogTitle className="wrap-anywhere">{asked.name}</DialogTitle>
              <DialogDescription>{m.cps_which_size()}</DialogDescription>
            </DialogHeader>
            <DialogBody>
              <div className="grid grid-cols-[repeat(auto-fill,minmax(7rem,1fr))] gap-2">
                {asked.variants.map(({ id, label, price, quantity }) => (
                  <Tile
                    key={id}
                    label={m.cnt_tile({
                      name: `${asked.name} ${label}`,
                      price: formatRupiah(price),
                    })}
                    picked={pieces[id] ?? 0}
                    disabled={quantity <= (pieces[id] ?? 0)}
                    onPress={() => onAdd(id)}
                  >
                    <span className="text-base font-semibold wrap-anywhere">{label}</span>
                    <span className="flex flex-wrap justify-between gap-x-2 tabular">
                      <span>{formatRupiah(price)}</span>
                      <span className="text-muted-foreground">
                        {m.cps_pieces({ count: formatNumber(quantity) })}
                      </span>
                    </span>
                  </Tile>
                ))}
              </div>
            </DialogBody>
            <DialogFooter>
              <Button
                variant="primary"
                className="sm:ml-auto pointer-coarse:min-h-11"
                onClick={() => ask(undefined)}
              >
                {m.cps_size_done()}
              </Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      )}
    </>
  );
}
