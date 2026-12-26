import type { CanteenStall } from "@cendekia/api-client/canteen";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { ListBulletsIcon, StorefrontIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";

import { canteenApi, keys } from "../hooks/canteen-api";
import { MenuDialog } from "./menu-dialog";
import { SalesCard } from "./sales-card";
import { Till } from "./till";

/** Where a cashier sells at their stall (0070 FR-010 to FR-013). `account` is who is signed in. */
export function TillPage({ unit, account }: { unit: string | null; account?: string }) {
  if (!unit) return <PickUnit title={m.nav_till()} />;
  return account && <Stalls key={unit} unit={unit} account={account} />;
}

function Stalls({ unit, account }: { unit: string; account: string }) {
  const [picked, pick] = useState("");
  const query = useQuery({ queryKey: keys.stalls(unit), queryFn: () => canteenApi.stalls(unit) });
  const mine = query.data?.items.filter(({ mine }) => mine) ?? [];
  const stall = mine.find(({ id }) => id === picked) ?? mine[0];
  if (stall)
    return (
      <Counter
        key={stall.id}
        unit={unit}
        account={account}
        stall={stall}
        choice={
          mine.length > 1 && (
            <Select
              aria-label={m.cnt_stall()}
              className="w-52 max-w-full min-w-40"
              value={stall.id}
              onValueChange={pick}
              options={mine.map(({ id, name }) => ({ value: id, label: name }))}
            />
          )
        }
      />
    );
  return (
    <Page>
      <PageHeader title={m.nav_till()} />
      <Block>
        <Card>
          <ListState query={query} explain={errorMessage}>
            {() => (
              <EmptyState
                icon={<StorefrontIcon />}
                title={m.cnt_no_stall()}
                description={m.cnt_no_stall_hint()}
              />
            )}
          </ListState>
        </Card>
      </Block>
    </Page>
  );
}

type View = "sell" | "sold";

function Counter({
  unit,
  account,
  stall,
  choice,
}: {
  unit: string;
  account: string;
  stall: CanteenStall;
  choice: React.ReactNode;
}) {
  const client = useQueryClient();
  const [view, show] = useState<View>("sell");
  const [changing, change] = useState(false);
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_till()}
        meta={choice ? undefined : [stall.name]}
        actions={
          <>
            {choice}
            <Segmented<View>
              fill
              className="min-w-48"
              label={m.nav_till()}
              value={view}
              onChange={show}
              options={[
                { value: "sell", label: m.cnt_sell() },
                { value: "sold", label: m.cnt_sold() },
              ]}
            />
            {/* Rarely used, so on a phone it leaves the room to the menu itself. */}
            <Button
              className="max-sm:size-11 max-sm:flex-none! max-sm:p-0 pointer-coarse:min-h-11"
              onClick={() => change(true)}
            >
              <ListBulletsIcon aria-hidden />
              <span className="max-sm:sr-only">{m.cnt_menu_change()}</span>
            </Button>
          </>
        }
      />
      {/* The till stays, so that a purchase that waits goes on being sent. */}
      <div className={view === "sell" ? "flex flex-1 flex-col" : "hidden"}>
        <Till unit={unit} account={account} stall={stall} onMenu={() => change(true)} />
      </div>
      {view === "sold" && <SalesCard unit={unit} stall={stall.id} canRefund />}
      {changing && (
        <MenuDialog
          unit={unit}
          stall={stall}
          onSaved={() => {
            void client.invalidateQueries({ queryKey: keys.stalls(unit) });
            toast.success(m.cnt_menu_saved());
            change(false);
          }}
          onClose={() => change(false)}
        />
      )}
    </Page>
  );
}
