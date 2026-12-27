import type { FoundationStatements } from "@cendekia/api-client/accounting";
import { formatIsoDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { cn } from "@cendekia/ui/lib/utils";
import { useQuery } from "@tanstack/react-query";
import { parseAsString, parseAsStringLiteral, useQueryState } from "nuqs";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState } from "~/components/directory/directory-card";

import { booksApi, keys } from "../hooks/books-api";
import { groupColumns, groupTable, groupYears, unmatchedParties } from "../model/group";
import { monthName } from "../model/months";
import {
  periodText,
  reportColumns,
  reportKinds,
  reportPeriod,
  reportTab,
  reportTitle,
  type ReportKind,
} from "../model/statements";
import { plain } from "../model/words";
import { looks } from "./statement-table";

/** The statements of every school of a foundation, added up without what they paid each other (spec 0054, FR-010). */
export function FoundationStatementsPage({ foundation }: { foundation: string }) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const [wantedYear, goYear] = useQueryState("tahun", parseAsString);
  const [wanted, go] = useQueryState("sampai", parseAsString);
  const [kind, show] = useQueryState(
    "laporan",
    parseAsStringLiteral(reportKinds).withDefault("position"),
  );
  const years = groupYears(today);
  const year = years.find(({ label }) => label === wantedYear) ?? years[0];
  const months = year?.months ?? [];
  const month = months.find((one) => one === wanted) ?? months.at(-1) ?? today.slice(0, 7);
  const period = reportPeriod(months[0] ?? month, month, today);
  const query = useQuery({
    queryKey: keys.group(foundation, period),
    queryFn: () => booksApi.group(foundation, period),
  });
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.acc_group_title()}
        actions={
          query.data && (
            <ExportMenu
              subject={reportTitle[kind]().toLowerCase()}
              table={() => groupTable(kind, query.data)}
            />
          )
        }
      />
      <Block className="flex flex-wrap items-center gap-3">
        <Select
          aria-label={m.acc_group_period()}
          className="w-36 max-sm:flex-1"
          value={year?.label ?? ""}
          onValueChange={(value) => {
            void goYear(value);
            void go(null);
          }}
          options={years.map(({ label }) => ({ value: label, label }))}
        />
        <Select
          aria-label={m.acc_until()}
          className="w-60 max-sm:flex-1"
          value={month}
          onValueChange={(value) => void go(value)}
          options={months.toReversed().map((value) => ({
            value,
            label: m.acc_until_month({ month: monthName(value) }),
          }))}
        />
      </Block>
      {query.data && <Remarks group={query.data} />}
      <Segmented<ReportKind>
        className="self-start"
        label={m.acc_group_title()}
        value={kind}
        onChange={(next) => void show(next)}
        options={reportKinds.map((value) => ({ value, label: reportTab[value]() }))}
      />
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              query.data?.units.every(({ statement }) => !statement) && (
                <EmptyState title={m.acc_group_none()} description={m.acc_group_none_hint()} />
              )
            }
          >
            {(group) => <GroupTable kind={kind} group={group} />}
          </ListState>
        </Card>
      </Block>
    </Page>
  );
}

/** What the reader must know before trusting the total: money on one side only, then schools without books. */
function Remarks({ group }: { group: FoundationStatements }) {
  const { unmatched, units } = group;
  const without = units.filter(({ statement }) => !statement).map(({ name }) => name);
  const amount = formatRupiah(Math.abs(unmatched));
  return (
    <>
      {unmatched !== 0 && (
        <Block>
          <Notice
            tone="warning"
            title={
              unmatched > 0
                ? m.acc_group_unmatched_sent({ amount })
                : m.acc_group_unmatched_got({ amount })
            }
          >
            {unmatchedParties(group).join(". ")}.
          </Notice>
        </Block>
      )}
      {without.length > 0 && without.length < units.length && (
        <Block>
          <p className="text-sm text-muted-foreground">
            {m.acc_group_without({ names: without.join(", ") })}
          </p>
        </Block>
      )}
    </>
  );
}

/** The total and every school in columns. A narrow screen shows the one that was picked. */
function GroupTable({ kind, group }: { kind: ReportKind; group: FoundationStatements }) {
  const columns = groupColumns(group);
  const [picked, pick] = useState("total");
  const rest = (key: string) => key !== picked && "@max-3xl:hidden";
  return (
    <div className="@container pb-2">
      <div className="px-5 pt-5 @3xl:hidden">
        <Select
          aria-label={m.acc_group_column()}
          className="w-full"
          value={picked}
          onValueChange={pick}
          options={columns.map(({ key, name }) => ({ value: key, label: name }))}
        />
      </div>
      <div className="overflow-x-auto">
        <table className="w-full text-sm">
          <caption className="px-5 pt-5 pb-2 text-left">
            <span className="block text-md font-semibold">{reportTitle[kind]()}</span>
            <span className="text-muted-foreground">
              {periodText(kind, group.total)} · {m.acc_in_rupiah()}
            </span>
          </caption>
          <thead>
            <tr className="border-b text-xs text-muted-foreground *:px-5 *:py-2 *:font-medium">
              <th scope="col">
                <span className="sr-only">{m.acc_line()}</span>
              </th>
              {columns.map(({ key, name }) => (
                <th key={key} scope="col" className={cn("text-right", rest(key))}>
                  {name}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {reportColumns(
              kind,
              columns.map(({ statement }) => statement),
            ).map(({ key: row, label, level, values }) => (
              <tr key={row} className={cn("*:px-5 *:py-2 *:align-top", looks[level])}>
                <th scope="row" className="text-left @3xl:min-w-64">
                  {label}
                </th>
                {columns.map(({ key }, index) => {
                  const value = values[index];
                  return (
                    <td
                      key={key}
                      className={cn(
                        "text-right whitespace-nowrap tabular",
                        index > 0 && "@3xl:text-muted-foreground",
                        rest(key),
                      )}
                    >
                      {value === undefined ? "" : plain(value)}
                    </td>
                  );
                })}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
