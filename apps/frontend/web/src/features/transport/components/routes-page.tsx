import type { ShuttleList, ShuttleRoute } from "@cendekia/api-client/transport";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { BusIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState, Pager } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";
import { shortPlainDay } from "~/lib/day-text";

import { dispatch } from "../api/journeys";
import { routeKey } from "../hooks/use-passengers";
import { PlanEntry } from "./plan-entry";
import { RouteDetail, expired } from "./route-detail";

export type Grants = Record<"create" | "update" | "start" | "mark" | "finish", boolean>;
type Props = { can: Grants; account?: string; unit: string };

function flag(row: ShuttleRoute, day: string) {
  if (row.trip && !row.trip.finished) return <Badge tone="info">{m.trs_active()}</Badge>;
  if (row.plan.archived) return <Badge>{m.trs_archived()}</Badge>;
  if (expired(row.plan, day)) return <Badge tone="danger">{m.trs_expired()}</Badge>;
  return row.trip ? <Badge tone="success">{m.trs_ended()}</Badge> : <Badge>{m.trs_ready()}</Badge>;
}
const icon = <BusIcon />;
function noMatch() {
  return <EmptyState title={m.trs_no_match()} icon={icon} />;
}
function addButton(add: React.ReactNode) {
  return <div className="hidden sm:contents">{add}</div>;
}
function person(data: ShuttleList, id: string) {
  return data.staff.find((p) => p.id === id)?.name ?? m.prc_no_staff();
}
function download(data: ShuttleList, rows: ShuttleRoute[]) {
  return (
    <ExportMenu
      subject={m.trs_title()}
      filtered={rows.length !== data.items.length}
      table={(filtered) => ({
        header: [
          m.trs_name(),
          m.trs_plate(),
          m.trs_seats(),
          m.trs_driver(),
          m.trs_attendant(),
          m.trs_registration(),
          m.trs_inspection(),
          m.trs_licence(),
        ],
        rows: (filtered ? rows : data.items).map(({ plan: p }) => [
          p.label,
          p.plate,
          p.seats,
          person(data, p.driverId),
          person(data, p.attendantId),
          shortPlainDay(p.registration),
          shortPlainDay(p.inspection),
          shortPlainDay(p.licence),
        ]),
      })}
    />
  );
}
function Routes({ data, show }: { data: ShuttleList; show: (id: string) => void }) {
  const [search, find] = useState("");
  const [start, page] = useState(0);
  const rows = data.items.filter(({ plan }) =>
    (plan.label + " " + plan.plate).toLowerCase().includes(search.trim().toLowerCase()),
  );
  return (
    <>
      <Toolbar
        inset
        search={search}
        onSearch={(x) => {
          find(x);
          page(0);
        }}
        placeholder={m.trs_search()}
        actions={download(data, rows)}
      />
      <DataList
        columns={[
          { label: m.trs_name(), main: true },
          { label: m.trs_driver(), hide: "@2xl" },
          { label: m.trs_attendant(), hide: "@xl" },
          { label: m.prc_state(), hide: "@xl", align: "right" },
        ]}
        rows={rows.slice(start, start + 20).map((row) => ({
          key: row.id,
          onClick: () => show(row.id),
          cells: [
            <div key="name" className="grid min-w-0 justify-items-start gap-1 wrap-anywhere">
              <span className="font-medium">{row.plan.label}</span>
              <span className="text-sm text-muted-foreground">
                {row.plan.plate},{" "}
                {m.trs_occupancy({
                  n: formatNumber(row.plan.riders.length),
                  seats: formatNumber(row.plan.seats),
                })}
              </span>
              <span className="@xl:hidden">{flag(row, data.day)}</span>
            </div>,
            person(data, row.plan.driverId),
            person(data, row.plan.attendantId),
            <span key="state">{flag(row, data.day)}</span>,
          ],
        }))}
        empty={noMatch()}
      />
      <Pager
        previous={start ? () => page(start - 20) : undefined}
        next={start + 20 < rows.length ? () => page(start + 20) : undefined}
      />
    </>
  );
}
function Register({ unit, account, can, data }: Props & { data: ShuttleList }) {
  const [id, show] = useState("");
  const [editing, edit] = useState<"add" | ShuttleRoute>();
  const client = useQueryClient();
  const route = data.items.find((r) => r.id === id);
  const refresh = (message: string) => {
    toast.success(message);
    void client.invalidateQueries({ queryKey: routeKey(unit) });
  };
  const add = useMemo(
    () =>
      can.create && (
        <Button variant="primary" onClick={() => edit("add")}>
          <PlusIcon />
          {m.trs_add()}
        </Button>
      ),
    [can.create],
  );
  if (editing && (editing === "add" ? can.create : can.update))
    return (
      <PlanEntry
        unit={unit}
        data={data}
        route={editing === "add" ? undefined : editing}
        close={() => edit(undefined)}
        done={(saved) => {
          show(saved);
          edit(undefined);
          refresh(m.trs_saved());
        }}
      />
    );
  if (route)
    return (
      <RouteDetail
        key={route.id + account}
        unit={unit}
        data={data}
        account={account}
        can={can}
        route={route}
        refresh={refresh}
        back={() => show("")}
        edit={() => edit(route)}
      />
    );
  const has = data.items.length > 0;
  return (
    <Page>
      <PageHeader title={m.trs_title()} actions={has && add && addButton(add)} />
      <Block>
        <Card>
          {has ? (
            <Routes data={data} show={show} />
          ) : (
            <EmptyState
              title={can.mark ? m.trs_empty_own() : m.trs_empty()}
              icon={icon}
              action={add}
            />
          )}
        </Card>
      </Block>
      {has && add && <ActionDock>{add}</ActionDock>}
    </Page>
  );
}
function Shuttles(props: Props) {
  const query = useQuery({
    queryKey: routeKey(props.unit),
    queryFn: dispatch(props.unit).routes,
    gcTime: 0,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
  });
  return (
    <ListState query={query} explain={errorMessage}>
      {(data) => <Register {...props} data={data} />}
    </ListState>
  );
}
export function RoutesPage({ unit, ...props }: Omit<Props, "unit"> & { unit: string | null }) {
  return unit ? (
    <Shuttles key={unit + props.account} unit={unit} {...props} />
  ) : (
    <PickUnit title={m.trs_title()} />
  );
}
