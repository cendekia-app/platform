import type { PayComponent, PaySetup } from "@cendekia/api-client/payroll";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { LeaveGuard } from "~/components/flow/leave-guard";
import { PickUnit } from "~/components/states/pick-unit";
import { useUnitParameter } from "~/hooks";
import { useHeld } from "~/hooks/use-held";
import { positionName } from "~/lib/positions";

import { keys, payApi } from "../hooks/pay-api";
import { monthly } from "../model/setup";
import { kindLabel } from "../model/words";
import { ComponentSheet } from "./component-sheet";
import { PersonPage } from "./person-page";

/** How staff are paid (spec 0046). `pegawai` is the person whose pay is open; amounts not saved yet hold the page. */
export function SetupPage({ unit: scope, canEdit }: { unit: string | null; canEdit: boolean }) {
  const [asked, ask] = useQueryState("pegawai", parseAsString.withOptions({ history: "push" }));
  const [unitParameter, setUnitParameter] = useUnitParameter();
  const page = useHeld(
    { id: asked, unit: scope, unitParameter },
    (a, b) => a.unit === b.unit && a.id === b.id,
  );
  const { unit, id } = page.shown;
  if (!unit) return <PickUnit title={m.nav_pay_setup()} />;
  return (
    <>
      <LeaveGuard
        active={!!page.held}
        moved={page.moved}
        onStay={() => {
          void ask(id);
          if (unit !== scope) void setUnitParameter(page.shown.unitParameter);
        }}
        onLeave={page.leave}
        title={m.pay_leave()}
        hint={m.pay_leave_hint()}
      />
      {id ? (
        <PersonPage
          key={id}
          {...{ unit, id, canEdit }}
          onDirty={page.hold}
          onBack={() => void ask(null)}
        />
      ) : (
        <Setup key={unit} {...{ unit, canEdit }} onOpen={(staff) => void ask(staff)} />
      )}
    </>
  );
}

type View = "people" | "components";

function Setup({
  unit,
  canEdit,
  onOpen,
}: {
  unit: string;
  canEdit: boolean;
  onOpen: (id: string) => void;
}) {
  const client = useQueryClient();
  const [view, show] = useState<View>("people");
  const [editing, edit] = useState<PayComponent | "new">();
  const components = useQuery({
    queryKey: keys.components(unit),
    queryFn: () => payApi.components(unit),
  });
  const close = () => edit(undefined);
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.pay_setup_title()}
        actions={
          canEdit &&
          view === "components" && (
            <Button variant="primary" onClick={() => edit("new")}>
              <PlusIcon aria-hidden />
              {m.pay_add_component()}
            </Button>
          )
        }
      />
      <Segmented<View>
        className="self-start"
        label={m.pay_setup_title()}
        value={view}
        onChange={show}
        options={[
          { value: "people", label: m.pay_staff() },
          { value: "components", label: m.pay_components() },
        ]}
      />
      {view === "people" ? (
        <People
          {...{ unit, onOpen }}
          components={components.data?.items ?? []}
          onComponents={() => show("components")}
        />
      ) : (
        <Block>
          <Card>
            <ListState
              query={components}
              explain={errorMessage}
              empty={
                components.data?.items.length === 0 ? (
                  <EmptyState
                    title={m.pay_components_empty()}
                    description={m.pay_components_empty_hint()}
                  />
                ) : undefined
              }
            >
              {({ items }) => (
                <DataList
                  columns={[
                    { label: m.pay_component_name(), main: true },
                    { label: m.pay_kind(), width: "w-52", strong: true },
                  ]}
                  rows={items.map((one) => ({
                    key: one.id,
                    ...(canEdit ? { onClick: () => edit(one) } : {}),
                    cells: [
                      <span key="name" className="flex min-w-0 flex-wrap items-center gap-2">
                        {one.name}
                        {one.archived && <Badge>{m.pay_archived_short()}</Badge>}
                      </span>,
                      kindLabel[one.kind](),
                    ],
                  }))}
                />
              )}
            </ListState>
          </Card>
        </Block>
      )}
      {editing && (
        <ComponentSheet
          unit={unit}
          {...(editing === "new" ? {} : { component: editing })}
          onSaved={() => {
            void client.invalidateQueries({ queryKey: keys.components(unit) });
            close();
            toast.success(m.pay_component_saved());
          }}
          onClose={close}
        />
      )}
    </Page>
  );
}

function People({
  unit,
  components,
  onOpen,
  onComponents,
}: {
  unit: string;
  components: readonly PayComponent[];
  onOpen: (id: string) => void;
  onComponents: () => void;
}) {
  const [search, type] = useState("");
  const query = useQuery({ queryKey: keys.people(unit), queryFn: () => payApi.people(unit) });
  const wanted = search.trim().toLocaleLowerCase("id-ID");
  const everybody = query.data?.items ?? [];
  const items = everybody.filter(({ name }) => name.toLocaleLowerCase("id-ID").includes(wanted));
  return (
    <Block>
      <Card>
        <Toolbar
          inset
          className="border-b"
          search={search}
          onSearch={type}
          placeholder={m.pay_search()}
        />
        <ListState
          query={query}
          explain={errorMessage}
          empty={
            query.data && items.length === 0 ? (
              everybody.length > 0 ? (
                <EmptyState title={m.pay_no_match()} />
              ) : (
                <EmptyState title={m.pay_no_staff()} description={m.pay_no_staff_hint()} />
              )
            ) : undefined
          }
        >
          {() =>
            components.length === 0 ? (
              <EmptyState
                title={m.pay_components_empty()}
                description={m.pay_components_first()}
                action={<Button onClick={onComponents}>{m.pay_components()}</Button>}
              />
            ) : (
              <DataList
                columns={[
                  { label: m.pay_name(), main: true },
                  { label: m.pay_tax_status(), width: "w-28", hide: "@xl" },
                  { label: m.pay_per_month(), width: "w-36", align: "right", strong: true },
                ]}
                rows={items.map((one) => ({
                  key: one.staffId,
                  onClick: () => onOpen(one.staffId),
                  cells: [
                    <span key="name" className="flex min-w-0 flex-col">
                      {one.name}
                      <span className="font-normal text-muted-foreground">
                        {one.positions.map(positionName).join(", ")}
                      </span>
                    </span>,
                    one.setup?.terms.taxStatus ?? "–",
                    <PerMonth key="month" {...{ one, components }} />,
                  ],
                }))}
              />
            )
          }
        </ListState>
      </Card>
    </Block>
  );
}

function PerMonth({ one, components }: { one: PaySetup; components: readonly PayComponent[] }) {
  if (!one.setup) return <Badge tone="warning">{m.pay_not_set()}</Badge>;
  return formatRupiah(monthly(one, components));
}
