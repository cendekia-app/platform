import type {
  BookAccountLine,
  FoundationStatements,
  UnitStatement,
} from "@cendekia/api-client/accounting";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import type { ExportTable } from "~/lib/spreadsheet";

import { monthOf, monthsOfYear, yearName } from "./months";
import { periodText, reportColumns, reportTitle, type ReportKind } from "./statements";

/** The total first, then every school with books. */
export const groupColumns = ({ total, units }: FoundationStatements) => [
  { key: "total", name: m.acc_group_total(), statement: total },
  ...units.flatMap(({ unitId, name, statement }) =>
    statement ? [{ key: unitId, name, statement }] : [],
  ),
];

/**
 * The years a foundation may read. Its schools keep their books by the calendar year or by the school year, so both
 * are offered, the latest first. A year is named by its first month.
 */
export function groupYears(today: string) {
  const now = Number(today.slice(0, 4));
  return [now, now - 1, now - 2]
    .flatMap((year) => [7, 1].map((firstMonth) => ({ firstMonth, year })))
    .map(({ firstMonth, year }) => {
      const calendar = { firstMonth, since: "2000-01-01" };
      const months = monthsOfYear(calendar, year).filter((month) => month <= monthOf(today));
      return { label: yearName(calendar, year), months };
    })
    .filter(({ months }) => months.length > 0);
}

const between = ({ statement }: UnitStatement, line: BookAccountLine) => {
  const found = statement?.activities.find((one) => one.line === line);
  return found ? found.free + found.restricted : 0;
};

/** Who sent and who received, when the two sides do not agree. */
export function unmatchedParties({ unmatched, units }: FoundationStatements): string[] {
  if (!unmatched) return [];
  return units.flatMap((unit) => {
    const sent = Math.abs(between(unit, "to_units"));
    const got = Math.abs(between(unit, "from_units"));
    return [
      ...(sent ? [m.acc_group_sent({ name: unit.name, amount: formatRupiah(sent) })] : []),
      ...(got ? [m.acc_group_got({ name: unit.name, amount: formatRupiah(got) })] : []),
    ];
  });
}

export const groupTable = (kind: ReportKind, group: FoundationStatements): ExportTable => {
  const columns = groupColumns(group);
  return {
    header: [
      `${reportTitle[kind]()}, ${periodText(kind, group.total)}`,
      ...columns.map(({ name }) => name),
    ],
    rows: reportColumns(
      kind,
      columns.map(({ statement }) => statement),
    ).map(({ label, values }) =>
      [label as string | number].concat(values.map((value) => value ?? "")),
    ),
  };
};
