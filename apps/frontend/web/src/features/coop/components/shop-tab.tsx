import type { CoopOrder } from "@cendekia/api-client/coop";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { Block } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { coopApi, keys } from "../hooks/coop-api";
import type { TabProps } from "./coop-page";
import { OrdersCard } from "./orders-card";
import { SalesCard } from "./sales-card";
import { ShopTill } from "./shop-till";

type View = "sell" | "sold" | "orders";

/** Where an officer sells, takes back, and hands over what guardians ordered (0071 FR-013 to FR-016). */
export function ShopTab({ unit, onSaved }: TabProps) {
  const [view, show] = useState<View>("sell");
  const [order, serve] = useState<CoopOrder>();
  const products = useQuery({
    queryKey: keys.products(unit),
    queryFn: () => coopApi.products(unit),
  });
  const people = useQuery({ queryKey: keys.people(unit), queryFn: () => coopApi.people(unit) });
  const orders = useQuery({ queryKey: keys.orders(unit), queryFn: () => coopApi.orders(unit) });
  const waiting = orders.data?.items.filter(
    ({ state }) => state === "placed" || state === "ready",
  ).length;
  return (
    <>
      <Segmented<View>
        className="self-start"
        label={m.cps_tab_shop()}
        value={view}
        onChange={show}
        options={[
          { value: "sell", label: m.cnt_sell() },
          { value: "sold", label: m.cnt_sold() },
          { value: "orders", label: m.cps_orders(), count: waiting || undefined },
        ]}
      />
      {view === "sell" &&
        (products.data && people.data ? (
          <ShopTill
            key={order?.id}
            unit={unit}
            products={products.data.items}
            people={people.data.items}
            order={order}
            onSold={() => {
              serve(undefined);
              onSaved(m.cps_sold());
            }}
            onLeave={() => serve(undefined)}
          />
        ) : (
          <Block>
            <Card>
              <ListState query={products.data ? people : products} explain={errorMessage}>
                {() => null}
              </ListState>
            </Card>
          </Block>
        ))}
      {view === "sold" && (
        <Block>
          <SalesCard unit={unit} canReturn onSaved={onSaved} />
        </Block>
      )}
      {view === "orders" && (
        <Block>
          <OrdersCard
            unit={unit}
            query={orders}
            onServe={(one) => {
              serve(one);
              show("sell");
            }}
            onSaved={onSaved}
          />
        </Block>
      )}
    </>
  );
}
