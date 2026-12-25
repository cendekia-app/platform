import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { schoolTotals, share } from "../model/school-day";
import { classDay } from "./attendance-api";

/** How many pupils came today, over the classes that were recorded. Null on a day without school. */
export async function attendanceFigure(unit: string) {
  const { calendar, items } = await classDay(unit, undefined);
  if (calendar !== "open" || items.length === 0) return null;
  const { present, sick, excused, unexcused, all, open } = schoolTotals(items);
  return {
    value: share(present, all),
    of: m.dashboard_x_of_y_rombels({ done: items.length - open, total: items.length }),
    facts: [
      { label: m.dashboard_sick_permit(), value: formatNumber(sick + excused) },
      { label: m.dashboard_unexcused(), value: formatNumber(unexcused) },
    ],
  };
}
