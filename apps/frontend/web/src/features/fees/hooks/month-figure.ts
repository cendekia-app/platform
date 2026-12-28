import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { monthText } from "../model/periods";
import { aging, monthly } from "./fees-api";

const old = new Set(["days_61_90", "days_over_90"]);

/** What families paid this month, beside what was billed and what has waited for more than 60 days. */
export async function feeFigure(unit: string) {
  const month = formatIsoDate(new Date()).slice(0, 7);
  const [summary, unpaid] = await Promise.all([monthly(unit, month), aging(unit)]);
  return {
    money: summary.collectionsTotal,
    of: monthText(month),
    facts: [
      { label: m.foundation_unpaid(), money: unpaid.total },
      {
        label: m.dashboard_overdue_60(),
        money: unpaid.buckets
          .filter(({ bucket }) => old.has(bucket))
          .reduce((all, { amount }) => all + amount, 0),
      },
    ],
  };
}
