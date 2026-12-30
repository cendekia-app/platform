import type { EmployeeSummary } from "@cendekia/api-client/hr";
import { formatDate, formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { isDate } from "@cendekia/ui/lib/calendar";
import { useQuery } from "@tanstack/react-query";
import { parseAsString, parseAsStringLiteral, useQueryState } from "nuqs";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";

import { hrApi, keys } from "../hooks/hr-api";
import { degreeGap } from "../model/credentials";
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

const views = ["check", "all", "certification", "chart"] as const;
type View = (typeof views)[number];

function Employees({ unit, onOpen }: { unit: string; onOpen: (id: string) => void }) {
  // In the address, so both are still there after opening somebody's file.
  const [chosen, choose] = useQueryState("tampilan", parseAsStringLiteral(views));
  const [search, type] = useState("");
  const [today] = useState(() => formatIsoDate(new Date()));
  const [wanted, selectDate] = useQueryState("tanggal", parseAsString.withDefault(today));
  const on = isDate(wanted) ? wanted : today;
  const query = useQuery({
    queryKey: keys.employees(unit),
    queryFn: () => hrApi.employees(unit),
  });
  const everybody = query.data?.items ?? [];
  const waiting = everybody.filter((one) => toCheck(one) !== undefined);
  const gaps = everybody.filter((one) => degreeGap(one) !== undefined);
  const count = (rows: EmployeeSummary[]) => query.data && rows.length;
  // The page opens on the work there is.
  const view = chosen ?? (waiting.length > 0 ? "check" : "all");
  const certification = view === "certification";
  const items = matching(certification ? gaps : view === "check" ? waiting : everybody, search);
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_staff()}
        actions={
          (view === "all" || view === "check") &&
          items.length > 0 && (
            <ExportMenu subject={m.hr_employees_subject()} table={() => employeeTable(items)} />
          )
        }
      />
      <Block>
        <Card>
          <Toolbar<View>
            inset
            {...(view === "chart"
              ? {
                  filters: (
                    <DatePicker
                      label={m.hr_chart_on()}
                      required
                      value={on}
                      onChange={(next) => {
                        if (next) void selectDate(next);
                      }}
                      className="w-48"
                    />
                  ),
                }
              : { search, onSearch: type })}
            placeholder={m.hr_search()}
            status={{
              label: m.nav_staff(),
              value: view,
              onChange: (next) => void choose(next),
              options: [
                { value: "check", label: m.hr_to_check(), count: count(waiting) },
                { value: "all", label: m.hr_all(), count: count(everybody) },
                { value: "certification", label: m.hr_gaps(), count: count(gaps) },
                { value: "chart", label: m.hr_chart() },
              ],
            }}
          />
          {certification && (
            <p className="border-b px-4 py-3 text-sm text-muted-foreground">
              {m.hr_qualification()}{" "}
              <a
                className="text-foreground underline"
                href="https://peraturan.go.id/files/permendikbudristek-no-19-tahun-2024.pdf#page=3"
              >
                {m.hr_rule()}
              </a>
            </p>
          )}
          <ListState
            query={query}
            explain={errorMessage}
            empty={emptyList(view, items.length, gaps.length, everybody.length)}
          >
            {() =>
              view === "chart" ? (
                <StaffChart
                  unit={unit}
                  on={on}
                  current={new Set(everybody.map((one) => one.staffId))}
                  onOpen={onOpen}
                />
              ) : (
                <People {...{ items, onOpen, certification }} />
              )
            }
          </ListState>
        </Card>
      </Block>
    </Page>
  );
}

function emptyList(view: View, matches: number, gaps: number, staff: number) {
  if (view === "chart" || matches > 0) return undefined;
  if (view === "certification" && gaps === 0) return <EmptyState title={m.hr_no_gaps()} />;
  if (staff > 0) return <EmptyState title={m.hr_no_match()} />;
  return <EmptyState title={m.hr_empty()} description={m.hr_empty_hint()} />;
}

function People({
  items,
  onOpen,
  certification,
}: {
  items: readonly EmployeeSummary[];
  onOpen: (id: string) => void;
  certification: boolean;
}) {
  return (
    <DataList
      columns={
        certification
          ? [{ label: m.hr_name(), main: true }]
          : [
              { label: m.hr_name(), main: true },
              { label: m.hr_status(), width: "w-40", hide: "@2xl" },
              { label: m.hr_joined_on(), width: "w-40", hide: "@3xl" },
              { label: m.hr_papers(), width: "w-48", strong: true },
            ]
      }
      rows={items.map((one) => ({
        key: one.staffId,
        onClick: () => onOpen(one.staffId),
        cells: [
          <span key="name" className="flex min-w-0 flex-col">
            {one.name}
            <span className="font-normal text-muted-foreground">
              {certification ? degreeGap(one) : positionsOf(one)}
            </span>
          </span>,
          ...(certification
            ? []
            : [
                one.employment ? statusLabel[one.employment.status]() : "–",
                one.employment?.joinedOn ? formatDate(one.employment.joinedOn) : "–",
                <Paper key="paper" one={one} />,
              ]),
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
