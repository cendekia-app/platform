import { formatCalendarMonth } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { PrinterIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { parseAsString, parseAsStringLiteral, useQueryState } from "nuqs";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState } from "~/components/directory/directory-card";
import { PrintJob } from "~/components/documents/paper";
import { useLetterhead } from "~/hooks/use-letterhead";

import { booksApi, keys } from "../hooks/books-api";
import { bookYearOf, bookYears, monthOf, monthsOfYear, yearName } from "../model/months";
import {
  reportKinds,
  reportPeriod,
  reportTable,
  reportTab,
  reportTitle,
  type ReportKind,
} from "../model/statements";
import { StatementPaper } from "./statement-paper";
import { StatementTable } from "./statement-table";
import { WithBooks, type OpenBooks } from "./with-books";

/** The four statements of a school, on screen, on paper and in a spreadsheet (spec 0053, FR-030). */
export function StatementsPage({ unit, canSetUp }: { unit: string | null; canSetUp: boolean }) {
  return (
    <WithBooks unit={unit} title={m.nav_financial_statements()} canSetUp={canSetUp}>
      {(books) => unit && <Statements {...{ unit, books }} />}
    </WithBooks>
  );
}

function Statements({ unit, books: { calendar, today } }: { unit: string; books: OpenBooks }) {
  const [wanted, go] = useQueryState("sampai", parseAsString);
  const [kind, show] = useQueryState(
    "laporan",
    parseAsStringLiteral(reportKinds).withDefault("position"),
  );
  const [printing, print] = useState(false);
  const last = monthOf(today);
  const month = wanted && wanted >= monthOf(calendar.since) && wanted <= last ? wanted : last;
  const year = bookYearOf(calendar, `${month}-01`);
  const months = monthsOfYear(calendar, year).filter((one) => one <= last);
  // Statements always run from the start of the year of the books, as a foundation reads them.
  const period = reportPeriod(months[0] ?? month, month, today);
  const query = useQuery({
    queryKey: keys.statements(unit, period),
    queryFn: () => booksApi.statements(unit, period),
  });
  const school = useLetterhead(unit);
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_financial_statements()}
        actions={
          query.data && (
            <>
              <ExportMenu
                subject={reportTitle[kind]().toLowerCase()}
                table={() => reportTable(kind, query.data)}
              />
              <Button variant="primary" disabled={!school.data} onClick={() => print(true)}>
                <PrinterIcon aria-hidden />
                {m.acc_print_all()}
              </Button>
            </>
          )
        }
      />
      <Block className="flex flex-wrap items-center gap-3">
        <Select
          aria-label={m.acc_book_year()}
          className="w-36 max-sm:flex-1"
          value={String(year)}
          onValueChange={(value) => {
            const of = monthsOfYear(calendar, Number(value)).filter((one) => one <= last);
            void go(of.at(-1) ?? null);
          }}
          options={bookYears(calendar, today).map((value) => ({
            value: String(value),
            label: yearName(calendar, value),
          }))}
        />
        <Select
          aria-label={m.acc_until()}
          className="w-60 max-sm:flex-1"
          value={month}
          onValueChange={(value) => void go(value)}
          options={months.toReversed().map((value) => ({
            value,
            label: m.acc_until_month({ month: formatCalendarMonth(value) }),
          }))}
        />
      </Block>
      <Segmented<ReportKind>
        className="self-start"
        label={m.nav_financial_statements()}
        value={kind}
        onChange={(next) => void show(next)}
        options={reportKinds.map((value) => ({ value, label: reportTab[value]() }))}
      />
      <Block>
        <Card>
          <ListState query={query} explain={errorMessage}>
            {(statements) => <StatementTable kind={kind} statements={statements} />}
          </ListState>
        </Card>
      </Block>
      {printing && query.data && school.data && (
        <PrintJob onDone={() => print(false)}>
          {reportKinds.map((one) => (
            <StatementPaper key={one} kind={one} school={school.data} statements={query.data} />
          ))}
        </PrintJob>
      )}
    </Page>
  );
}
