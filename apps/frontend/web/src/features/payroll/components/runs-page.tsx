import type { PayRun } from "@cendekia/api-client/payroll";
import { formatCalendarMonth, formatIsoDate, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog } from "~/components/forms/form-sheet";
import { PickUnit } from "~/components/states/pick-unit";

import { keys, payApi } from "../hooks/pay-api";
import { openMonths, unfinished } from "../model/run";
import { stateLabel, stateTone } from "../model/words";
import { RunPage, type RunAccess } from "./run-page";

/** Pay by month (spec 0046). `gaji` is the open month. */
export function RunsPage({ unit, can }: { unit: string | null; can: RunAccess }) {
  const [id, open] = useQueryState("gaji", parseAsString.withOptions({ history: "push" }));
  if (!unit) return <PickUnit title={m.pay_runs_title()} />;
  if (id) return <RunPage key={id} {...{ unit, id, can }} onBack={() => void open(null)} />;
  return <Runs key={unit} {...{ unit, can }} onOpen={(run) => void open(run)} />;
}

function Runs({
  unit,
  can,
  onOpen,
}: {
  unit: string;
  can: RunAccess;
  onOpen: (id: string) => void;
}) {
  const client = useQueryClient();
  const [adding, add] = useState(false);
  const [today] = useState(() => formatIsoDate(new Date()));
  const query = useQuery({ queryKey: keys.runs(unit), queryFn: () => payApi.runs(unit) });
  const runs = query.data?.items ?? [];
  const months = openMonths(runs, today);
  const start = can.prepare && query.data && !unfinished(runs) && months.length > 0 && (
    <Button variant="primary" onClick={() => add(true)}>
      <PlusIcon aria-hidden />
      {m.pay_new_run()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.pay_runs_title()} actions={start} />
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              runs.length === 0 && query.data ? (
                <EmptyState
                  title={m.pay_runs_empty()}
                  description={can.prepare ? m.pay_runs_empty_hint() : undefined}
                />
              ) : undefined
            }
          >
            {() => (
              <DataList
                columns={[
                  { label: m.pay_period(), main: true },
                  { label: m.pay_staff(), width: "w-24", align: "right", hide: "@xl" },
                  { label: m.pay_net(), width: "w-36", align: "right", strong: true },
                ]}
                rows={runs.map((run) => ({
                  key: run.id,
                  onClick: () => onOpen(run.id),
                  cells: [
                    <span key="month" className="flex flex-wrap items-center gap-x-3 gap-y-1">
                      {formatCalendarMonth(run.month)}
                      <Badge tone={stateTone[run.state]}>{stateLabel[run.state]()}</Badge>
                    </span>,
                    formatNumber(run.people),
                    formatRupiah(run.net),
                  ],
                }))}
              />
            )}
          </ListState>
        </Card>
      </Block>
      {adding && (
        <NewRun
          {...{ unit, months }}
          // The next month follows the last one; a school that starts begins with this month.
          first={(runs.length > 0 ? months[0] : undefined) ?? today.slice(0, 7)}
          onSaved={(run) => {
            void client.invalidateQueries({ queryKey: keys.runs(unit) });
            onOpen(run.id);
          }}
          onClose={() => add(false)}
        />
      )}
    </Page>
  );
}

function NewRun({
  unit,
  months,
  first,
  onSaved,
  onClose,
}: {
  unit: string;
  months: readonly string[];
  first: string;
  onSaved: (run: PayRun) => void;
  onClose: () => void;
}) {
  const [month, pick] = useState(first);
  return (
    <FormDialog
      title={m.pay_new_run()}
      submit={m.pay_calculate()}
      send={(key) => payApi.open(unit, key, month)}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => (
        <Field label={m.pay_period()} hint={m.pay_new_run_hint()}>
          <Select
            value={month}
            options={months.map((value) => ({ value, label: formatCalendarMonth(value) }))}
            onValueChange={(next) => {
              changed();
              pick(next);
            }}
          />
        </Field>
      )}
    </FormDialog>
  );
}
