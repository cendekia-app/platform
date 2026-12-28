import type { CanteenStall } from "@cendekia/api-client/canteen";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { type DataColumn, DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { PlusIcon, StorefrontIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";

import { canteenApi, keys } from "../hooks/canteen-api";
import { MenuDialog } from "./menu-dialog";
import { PayDialog } from "./pay-dialog";
import { StallDialog } from "./stall-dialog";
import { StallSheet } from "./stall-sheet";

export type StallAccess = {
  manage: boolean;
  menu: boolean;
  pay: boolean;
  /** Reads what every stall sold. The office does not. */
  sales: boolean;
  outside: boolean;
};

type Asked = "new" | "stall" | "menu" | "pay";

const columns: DataColumn[] = [
  { label: m.cnt_stall(), main: true },
  { label: m.cnt_cashiers(), width: "w-56", hide: "@2xl" },
  { label: m.cnt_menu(), width: "w-24", align: "right", hide: "@xl" },
  { label: m.cnt_owed_one(), width: "w-36", align: "right", strong: true },
];

/** The stalls of the school, and what it owes them (0070 FR-009, FR-014). */
export function StallsPage({ unit, can }: { unit: string | null; can: StallAccess }) {
  return unit ? <Stalls key={unit} unit={unit} can={can} /> : <PickUnit title={m.nav_stalls()} />;
}

function Stalls({ unit, can }: { unit: string; can: StallAccess }) {
  const client = useQueryClient();
  const [opened, open] = useState<string>();
  const [asked, ask] = useState<Asked>();
  const query = useQuery({ queryKey: keys.stalls(unit), queryFn: () => canteenApi.stalls(unit) });
  const stall = query.data?.items.find(({ id }) => id === opened);
  const close = () => ask(undefined);
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: keys.all(unit) });
    toast.success(text);
    close();
  };
  const add = can.manage && (
    <Button variant="primary" className="pointer-coarse:min-h-11" onClick={() => ask("new")}>
      <PlusIcon aria-hidden />
      {m.cnt_stall_new()}
    </Button>
  );
  const shared = { unit, onSaved: settle, onClose: close };
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_stalls()} actions={!!query.data?.items.length && add} />
      <Block>
        <Card>
          <CardHeader icon={<StorefrontIcon />} title={m.nav_stalls()} />
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              query.data?.items.length === 0 && (
                <EmptyState
                  title={m.cnt_stalls_none()}
                  description={m.cnt_stalls_none_hint()}
                  action={add || undefined}
                />
              )
            }
          >
            {({ items }) => (
              <DataList
                columns={columns}
                rows={items.map((one) => ({
                  key: one.id,
                  onClick: () => open(one.id),
                  cells: [
                    one.name,
                    one.cashiers.map(({ name }) => name).join(", ") || m.cnt_cashiers_none(),
                    formatNumber(one.menu.length),
                    formatRupiah(one.owed),
                  ],
                }))}
              />
            )}
          </ListState>
        </Card>
      </Block>
      {stall && (
        <StallSheet
          unit={unit}
          stall={stall}
          can={can}
          onAsk={ask}
          onClose={() => open(undefined)}
        />
      )}
      <AskedForm {...shared} asked={asked} stall={stall} canHaveOutside={can.outside} />
    </Page>
  );
}

function AskedForm({
  asked,
  stall,
  canHaveOutside,
  ...shared
}: {
  asked?: Asked;
  stall?: CanteenStall;
  canHaveOutside: boolean;
  unit: string;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  if (asked === "new") return <StallDialog {...shared} canHaveOutside={canHaveOutside} />;
  if (!stall) return null;
  switch (asked) {
    case "stall":
      return <StallDialog {...shared} stall={stall} canHaveOutside={canHaveOutside} />;
    case "menu":
      return (
        <MenuDialog {...shared} stall={stall} onSaved={() => shared.onSaved(m.cnt_menu_saved())} />
      );
    case "pay":
      return <PayDialog {...shared} stall={stall} />;
    default:
      return null;
  }
}
