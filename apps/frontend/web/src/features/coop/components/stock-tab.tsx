import type { CoopProduct } from "@cendekia/api-client/coop";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { type DataColumn, DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block } from "@cendekia/ui/components/page";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { ClipboardTextIcon, PlusIcon, TruckIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { coopApi, keys } from "../hooks/coop-api";
import type { TabProps } from "./coop-page";
import { CountDialog } from "./count-dialog";
import { GoodsDialog } from "./goods-dialog";
import { ProductDialog } from "./product-dialog";
import { SalesCard } from "./sales-card";

const columns: DataColumn[] = [
  { label: m.cps_goods_one(), main: true },
  { label: m.cps_price(), width: "w-40", align: "right", hide: "@2xl" },
  { label: m.cps_worth(), width: "w-36", align: "right", hide: "@3xl" },
  { label: m.cps_stock(), width: "w-20", align: "right", strong: true },
];

const kinds = {
  general: undefined,
  uniform: m.cop_uniform,
  textbook: m.cop_textbook,
} as const;

type Asked = "new" | "goods" | "count" | CoopProduct;

/** What the shop sells and how much of it lies on the shelf (0071 FR-010 to FR-012). */
export function StockTab({ unit, officer, onSaved }: TabProps) {
  const query = useQuery({ queryKey: keys.products(unit), queryFn: () => coopApi.products(unit) });
  const [search, setSearch] = useState("");
  const [asked, ask] = useState<Asked>();
  const close = () => ask(undefined);
  const settle = (text: string) => {
    onSaved(text);
    close();
  };
  const products = query.data?.items ?? [];
  const wanted = search.trim().toLowerCase();
  const add = officer && (
    <Button variant="primary" className="pointer-coarse:min-h-11" onClick={() => ask("new")}>
      <PlusIcon aria-hidden />
      {m.cps_product_new()}
    </Button>
  );
  return (
    <>
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              query.data?.items.length === 0 && (
                <EmptyState
                  title={m.cps_products_none()}
                  description={m.cps_products_none_hint()}
                  action={add || undefined}
                />
              )
            }
          >
            {() => (
              <>
                <div className="border-b">
                  <Toolbar
                    inset
                    search={search}
                    onSearch={setSearch}
                    placeholder={m.cnt_find_item()}
                    actions={
                      officer && (
                        <>
                          <Button className="pointer-coarse:min-h-11" onClick={() => ask("count")}>
                            <ClipboardTextIcon aria-hidden />
                            {m.cps_count()}
                          </Button>
                          <Button className="pointer-coarse:min-h-11" onClick={() => ask("goods")}>
                            <TruckIcon aria-hidden />
                            {m.cps_goods()}
                          </Button>
                          {add}
                        </>
                      )
                    }
                  />
                </div>
                <DataList
                  columns={columns}
                  empty={m.cnt_item_unknown()}
                  rows={products
                    .filter(({ name }) => name.toLowerCase().includes(wanted))
                    .map((product) => ({
                      key: product.id,
                      onClick: officer ? () => ask(product) : undefined,
                      cells: rowOf(product),
                    }))}
                />
              </>
            )}
          </ListState>
        </Card>
      </Block>
      {!officer && (
        <Block>
          <SalesCard unit={unit} onSaved={onSaved} />
        </Block>
      )}
      {asked === "goods" && (
        <GoodsDialog unit={unit} products={products} onSaved={settle} onClose={close} />
      )}
      {asked === "count" && (
        <CountDialog unit={unit} products={products} onSaved={settle} onClose={close} />
      )}
      {(asked === "new" || typeof asked === "object") && (
        <ProductDialog
          unit={unit}
          product={typeof asked === "object" ? asked : undefined}
          schoolGoods={!!query.data?.schoolGoodsOpen}
          onSaved={settle}
          onClose={close}
        />
      )}
    </>
  );
}

function rowOf({ name, kind, variants }: CoopProduct) {
  const pieces = variants.reduce((sum, { quantity }) => sum + quantity, 0);
  const worth = variants.reduce((sum, one) => sum + one.worth, 0);
  const prices = variants.map(({ price }) => price);
  const [lowest, highest] = [Math.min(...prices), Math.max(...prices)];
  const kindName = kinds[kind];
  return [
    <span key="name" className="flex min-w-0 flex-col gap-0.5">
      <span className="flex flex-wrap items-center gap-2 wrap-anywhere">
        {name}
        {kindName && <Badge>{kindName()}</Badge>}
      </span>
      {variants.some(({ label }) => label) && (
        <span className="font-normal text-muted-foreground">
          {variants.map((one) => `${one.label} ${formatNumber(one.quantity)}`).join(", ")}
        </span>
      )}
    </span>,
    lowest === highest ? formatRupiah(lowest) : m.cps_price_from({ price: formatRupiah(lowest) }),
    formatRupiah(worth),
    formatNumber(pieces),
  ];
}
