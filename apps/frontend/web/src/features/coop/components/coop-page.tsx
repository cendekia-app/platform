import type { CoopMine } from "@cendekia/api-client/coop";
import { m } from "@cendekia/i18n/messages";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { HandshakeIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";

import { coopApi, keys } from "../hooks/coop-api";
import { AccountView } from "./account-view";
import { CashTab } from "./cash-tab";
import { MembersTab } from "./members-tab";
import { ShopTab } from "./shop-tab";
import { StockTab } from "./stock-tab";
import { YearTab } from "./year-tab";

/** The cooperative for whoever has a task there, and one's own savings for everybody else (0071 FR-021). */
export function CoopPage({
  unit,
  canSetRules,
}: {
  unit: string | null;
  /** The principal names who runs the cooperative. */
  canSetRules: boolean;
}) {
  if (!unit) return <PickUnit title={m.nav_cooperative()} />;
  return <Coop key={unit} unit={unit} canSetRules={canSetRules} />;
}

function Coop({ unit, canSetRules }: { unit: string; canSetRules: boolean }) {
  const query = useQuery({ queryKey: keys.mine(unit), queryFn: () => coopApi.mine(unit) });
  if (query.data?.task)
    return <Desk unit={unit} task={query.data.task} mine={query.data} canSetRules={canSetRules} />;
  return (
    <Page>
      <PageHeader title={m.nav_cooperative()} />
      <Block>
        <Card>
          <ListState query={query} explain={errorMessage}>
            {({ account }) =>
              account ? (
                <CardBody>
                  <AccountView account={account} />
                </CardBody>
              ) : (
                <EmptyState
                  icon={<HandshakeIcon />}
                  title={m.cps_no_member()}
                  description={m.cps_no_member_hint()}
                />
              )
            }
          </ListState>
        </Card>
      </Block>
    </Page>
  );
}

type Tab = "shop" | "members" | "stock" | "cash" | "year";
const tabs = (): { value: Tab; label: string }[] => [
  { value: "shop", label: m.cps_tab_shop() },
  { value: "members", label: m.cps_tab_members() },
  { value: "stock", label: m.cps_tab_stock() },
  { value: "cash", label: m.cps_tab_cash() },
  { value: "year", label: m.cps_tab_year() },
];

/** What every tab gets. Only an officer records; a supervisor and the principal read and approve. */
export type TabProps = { unit: string; officer: boolean; onSaved: (text: string) => void };

function Desk({
  unit,
  task,
  mine,
  canSetRules,
}: {
  unit: string;
  task: NonNullable<CoopMine["task"]>;
  mine: CoopMine;
  canSetRules: boolean;
}) {
  const client = useQueryClient();
  const officer = task === "officer";
  const [tab, show] = useState<Tab>(officer ? "shop" : "members");
  const shared: TabProps = {
    unit,
    officer,
    onSaved: (text) => {
      void client.invalidateQueries({ queryKey: keys.all(unit) });
      toast.success(text);
    },
  };
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_cooperative()}>
        <Segmented
          label={m.nav_cooperative()}
          value={tab}
          onChange={show}
          options={
            // Who does not sell has no till, and finds the sales with the goods.
            officer ? tabs() : tabs().filter(({ value }) => value !== "shop")
          }
        />
      </PageHeader>
      {tab === "shop" && <ShopTab {...shared} />}
      {tab === "members" && (
        <MembersTab {...shared} canSetRules={canSetRules} own={mine.account?.id} />
      )}
      {tab === "stock" && <StockTab {...shared} />}
      {tab === "cash" && <CashTab {...shared} />}
      {tab === "year" && <YearTab {...shared} />}
    </Page>
  );
}
