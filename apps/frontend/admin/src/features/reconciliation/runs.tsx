import type { ListReconciliationRunsStatus, ReconciliationRun } from "@cendekia/api-client/finance";
import { formatDateTime, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { useState } from "react";

import { DetailSheet } from "~/components/detail-sheet";
import { RecordList } from "~/components/record-list";
import { useDirectory } from "~/lib/directory";
import { useRuns } from "~/lib/use-runs";

import { outcomes, Run } from "./run-details";

type Filter = "all" | ListReconciliationRunsStatus;
const filters: Filter[] = ["all", "difference", "failed", "ok"];

/** The nightly check that every school's balances still match its journal. */
export function RunsPage() {
  const [filter, setFilter] = useState<Filter>("all");
  const [unit, setUnit] = useState("");
  const [open, setOpen] = useState<string>();
  const { units, nameOf } = useDirectory();
  const pages = useRuns({
    unitId: unit || undefined,
    status: filter === "all" ? undefined : filter,
  });
  const picked = pages.items.find((run) => run.id === open);
  const filtered = filter !== "all" || !!unit;
  return (
    <Page>
      <PageHeader title={m.runs_title()} />
      <Block>
        <RecordList<ReconciliationRun>
          toolbar={
            <Toolbar
              inset
              status={{
                value: filter,
                onChange: setFilter,
                label: m.runs_status(),
                options: filters.map((value) => ({
                  value,
                  label: value === "all" ? m.console_all() : outcomes[value](),
                })),
              }}
              filters={
                <SearchSelect
                  aria-label={m.console_unit()}
                  className="w-56"
                  value={unit}
                  onValueChange={setUnit}
                  placeholder={m.console_all_units()}
                  options={[
                    { value: "", label: m.console_all_units() },
                    ...units.map(({ id, name }) => ({ value: id, label: name })),
                  ]}
                />
              }
            />
          }
          pages={pages}
          columns={[
            { label: m.console_unit(), main: true },
            { label: m.console_run_started(), width: "w-40", hide: "@xl" },
            { label: m.console_run_accounts(), width: "w-32", align: "right", hide: "@2xl" },
            { label: m.console_run_differences(), width: "w-24", align: "right", hide: "@2xl" },
            { label: m.runs_status(), width: "w-28", strong: true },
          ]}
          row={(run) => ({
            key: run.id,
            onClick: () => setOpen(run.id),
            cells: [
              nameOf(run.unitId),
              formatDateTime(new Date(run.startedAt)),
              formatNumber(run.accountsChecked),
              formatNumber(run.differenceCount),
              <Badge key="state" tone={run.status === "ok" ? "success" : "danger"}>
                {outcomes[run.status]()}
              </Badge>,
            ],
          })}
          empty={
            filtered
              ? { title: m.console_no_match(), description: m.console_no_match_next() }
              : { title: m.console_runs_none(), description: m.console_runs_none_next() }
          }
        />
      </Block>
      {picked && (
        <DetailSheet
          title={m.console_run()}
          status={
            <Badge tone={picked.status === "ok" ? "success" : "danger"}>
              {outcomes[picked.status]()}
            </Badge>
          }
          onClose={() => setOpen(undefined)}
        >
          <Run run={picked} nameOf={nameOf} />
        </DetailSheet>
      )}
    </Page>
  );
}
