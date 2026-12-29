import type { PayRun, PayRunSummary } from "@cendekia/api-client/payroll";
import { formatCalendarMonth, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";

import { keys, payApi } from "../hooks/pay-api";
import { bpjsTable, premiums, rateText, taxTable, workPart } from "../model/run";
import { RatesView } from "./rates-view";

type View = "tax" | "bpjs" | "rates";

/** What the school owes the tax office and BPJS for a month, and the rates behind it (spec 0046, FR-005 and FR-017). */
export function TaxPage({ unit, canEdit }: { unit: string | null; canEdit: boolean }) {
  const [view, show] = useState<View>("tax");
  if (!unit) return <PickUnit title={m.nav_payroll_tax()} />;
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.pay_tax_title()} />
      <Segmented<View>
        className="self-start"
        label={m.pay_tax_title()}
        value={view}
        onChange={show}
        options={[
          { value: "tax", label: m.pay_tax() },
          { value: "bpjs", label: m.pay_bpjs() },
          { value: "rates", label: m.pay_rates() },
        ]}
      />
      {view === "rates" ? (
        <RatesView key={unit} {...{ unit, canEdit }} />
      ) : (
        <Recap key={unit} {...{ unit, view }} />
      )}
    </Page>
  );
}

type Kind = Exclude<View, "rates">;

function Recap({ unit, view }: { unit: string; view: Kind }) {
  const [picked, pick] = useState<string>();
  const runs = useQuery({ queryKey: keys.runs(unit), queryFn: () => payApi.runs(unit) });
  const standing = (runs.data?.items ?? []).filter(({ state }) => state !== "void");
  const id = picked ?? standing[0]?.id;
  if (!id)
    return (
      <Block>
        <Card>
          <ListState
            query={runs}
            explain={errorMessage}
            empty={runs.data && <EmptyState title={m.pay_runs_empty()} />}
          >
            {() => null}
          </ListState>
        </Card>
      </Block>
    );
  return <MonthRecap {...{ unit, view, id }} runs={standing} onPick={pick} />;
}

const columns: Record<Kind, DataColumn[]> = {
  tax: [
    { label: "", main: true },
    { label: "", width: "w-28", hide: "@2xl" },
    { label: "", width: "w-36", align: "right", hide: "@2xl" },
    { label: "", width: "w-28", align: "right", hide: "@xl" },
    { label: "", width: "w-32", align: "right", strong: true },
  ],
  bpjs: [
    { label: "", main: true },
    { label: "", width: "w-36", align: "right", hide: "@2xl" },
    { label: "", width: "w-32", align: "right", hide: "@xl" },
    { label: "", width: "w-44", align: "right", hide: "@xl" },
    { label: "", width: "w-32", align: "right", strong: true },
  ],
};
const heads: Record<Kind, () => string[]> = {
  tax: () => [m.pay_name(), m.pay_tax_status(), m.pay_gross(), m.pay_rate(), m.pay_tax()],
  bpjs: () => [m.pay_name(), m.pay_wage(), m.pay_bpjs_health(), m.pay_bpjs_work(), m.acc_sum()],
};
const cells: Record<Kind, (slip: PayRun["slips"][number]) => string[]> = {
  tax: (slip) => [
    slip.name,
    slip.terms.taxStatus,
    formatRupiah(slip.taxGross),
    rateText(slip),
    formatRupiah(slip.tax),
  ],
  bpjs: ({ name, wage, employer, worker }) => [
    name,
    formatRupiah(wage),
    formatRupiah(employer.health + worker.health),
    formatRupiah(workPart(employer) + workPart(worker)),
    formatRupiah(premiums({ employer, worker })),
  ],
};
const tables = { tax: taxTable, bpjs: bpjsTable };
const subjects = { tax: m.pay_tax_subject, bpjs: m.pay_bpjs_subject };

function MonthRecap({
  unit,
  view,
  id,
  runs,
  onPick,
}: {
  unit: string;
  view: Kind;
  id: string;
  runs: readonly PayRunSummary[];
  onPick: (id: string) => void;
}) {
  const query = useQuery({
    queryKey: keys.run(unit, id),
    queryFn: () => payApi.run(unit, id),
    gcTime: 0,
  });
  const run = query.data;
  return (
    <Block>
      <Card>
        <Toolbar
          inset
          filters={
            <Select
              className="w-48"
              aria-label={m.pay_period()}
              value={id}
              options={runs.map((one) => ({
                value: one.id,
                label: formatCalendarMonth(one.month),
              }))}
              onValueChange={onPick}
            />
          }
          actions={
            run && (
              <ExportMenu
                subject={subjects[view]({ month: formatCalendarMonth(run.month) })}
                table={() => tables[view](run)}
              />
            )
          }
        />
        <ListState query={query} explain={errorMessage}>
          {({ slips }) => (
            <DataList
              columns={columns[view].map((column, index) =>
                Object.assign({}, column, { label: heads[view]()[index] ?? "" }),
              )}
              rows={[
                ...slips.map((slip) => ({ key: slip.staffId, cells: cells[view](slip) })),
                { key: "sum", cells: totals(view, slips) },
              ]}
            />
          )}
        </ListState>
      </Card>
    </Block>
  );
}

function totals(view: Kind, slips: PayRun["slips"]) {
  const sum = (of: (slip: PayRun["slips"][number]) => number) => (
    <strong className="font-semibold text-foreground">
      {formatRupiah(slips.reduce((all, slip) => all + of(slip), 0))}
    </strong>
  );
  const head = <strong className="font-semibold">{m.acc_sum()}</strong>;
  if (view === "tax") return [head, "", sum(({ taxGross }) => taxGross), "", sum(({ tax }) => tax)];
  return [
    head,
    sum(({ wage }) => wage),
    sum(({ employer, worker }) => employer.health + worker.health),
    sum(({ employer, worker }) => workPart(employer) + workPart(worker)),
    sum(premiums),
  ];
}
