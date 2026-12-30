import type { EmployeeSummary } from "@cendekia/api-client/hr";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { useQuery } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";

import { hrApi, keys } from "../hooks/hr-api";
import {
  employeeTable,
  lastDay,
  matching,
  positionsOf,
  statusLabel,
  toCheck,
} from "../model/employee";
import { EmployeePage } from "./employee-page";
import { StaffChart } from "./staff-chart";

/** Who works at the school and on what terms (spec 0045). `pegawai` is the person whose file is open. */
export function EmployeesPage({ unit, canEdit }: { unit: string | null; canEdit: boolean }) {
  const [id, open] = useQueryState("pegawai", parseAsString.withOptions({ history: "push" }));
  if (!unit) return <PickUnit title={m.nav_staff()} />;
  if (id)
    return <EmployeePage key={id} {...{ unit, id, canEdit }} onBack={() => void open(null)} />;
  return <Employees key={unit} unit={unit} onOpen={(staff) => void open(staff)} />;
}

type View = "check" | "all" | "chart";

function Employees({ unit, onOpen }: { unit: string; onOpen: (id: string) => void }) {
  const [chosen, choose] = useState<View>();
  const [search, type] = useState("");
  const query = useQuery({
    queryKey: keys.employees(unit),
    queryFn: () => hrApi.employees(unit),
  });
  const everybody = query.data?.items ?? [];
  const waiting = everybody.filter((one) => toCheck(one) !== undefined);
  // The page opens on the work there is.
  const view = chosen ?? (waiting.length > 0 ? "check" : "all");
  const items = matching(view === "check" ? waiting : everybody, search);
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_staff()}
        actions={
          view !== "chart" &&
          items.length > 0 && (
            <ExportMenu subject={m.hr_employees_subject()} table={() => employeeTable(items)} />
          )
        }
      />
      <Block>
        <Card>
          <Toolbar<View>
            inset
            {...(view === "chart" ? {} : { search, onSearch: type })}
            placeholder={m.hr_search()}
            status={{
              label: m.nav_staff(),
              value: view,
              onChange: choose,
              options: [
                { value: "chart", label: m.hr_chart() },
                { value: "check", label: m.hr_to_check(), count: query.data && waiting.length },
                { value: "all", label: m.hr_all(), count: query.data && everybody.length },
              ],
            }}
          />
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              view !== "chart" && query.data && items.length === 0 ? (
                everybody.length > 0 ? (
                  <EmptyState title={m.hr_no_match()} />
                ) : (
                  <EmptyState title={m.hr_empty()} description={m.hr_empty_hint()} />
                )
              ) : undefined
            }
          >
            {() =>
              view === "chart" ? (
                <StaffChart unit={unit} employees={everybody} onOpen={onOpen} />
              ) : (
                <People {...{ items, onOpen }} />
              )
            }
          </ListState>
        </Card>
      </Block>
    </Page>
  );
}

function People({
  items,
  onOpen,
}: {
  items: readonly EmployeeSummary[];
  onOpen: (id: string) => void;
}) {
  return (
    <DataList
      columns={[
        { label: m.hr_name(), main: true },
        { label: m.hr_status(), width: "w-40", hide: "@2xl" },
        { label: m.hr_joined_on(), width: "w-40", hide: "@3xl" },
        { label: m.hr_papers(), width: "w-48", strong: true },
      ]}
      rows={items.map((one) => ({
        key: one.staffId,
        onClick: () => onOpen(one.staffId),
        cells: [
          <span key="name" className="flex min-w-0 flex-col">
            {one.name}
            <span className="font-normal text-muted-foreground">{positionsOf(one)}</span>
          </span>,
          one.employment ? statusLabel[one.employment.status]() : "–",
          one.employment?.joinedOn ? formatDate(one.employment.joinedOn) : "–",
          <Paper key="paper" one={one} />,
        ],
      }))}
    />
  );
}

function Paper({ one }: { one: EmployeeSummary }) {
  const check = toCheck(one);
  if (check) return <Badge tone={check.tone}>{check.text}</Badge>;
  if (!one.contract) return "–";
  const last = lastDay(one.contract);
  return last ? m.hr_alert_ends({ day: formatDate(last) }) : m.hr_in_force();
}
