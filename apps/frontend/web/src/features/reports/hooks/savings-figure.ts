import { ApiError } from "@cendekia/api-client";
import { getReconciliationSummary } from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";

import { uncachedJson } from "~/api/unit-requests";

export function savingsFigure(date: string) {
  return {
    key: ["cash", "held", date] as const,
    load: (unit: string) => loadSavings(unit, date),
  };
}

/** What the school holds for its pupils at the last closed day. Null before the first one. */
async function loadSavings(unit: string, date: string) {
  try {
    const { data, status } = await getReconciliationSummary({ date }, uncachedJson(unit));
    if (status !== 200) throw new Error("getReconciliationSummary");
    return {
      summary: data,
      money: data.studentSavingsTotal,
      facts: [
        { label: m.sr_safe(), money: data.safeBalance },
        {
          label: m.dashboard_in_bank(),
          money: data.bankBalances.reduce((all, { balance }) => all + balance, 0),
        },
      ],
    };
  } catch (error) {
    if (error instanceof ApiError && error.status === 409) return null;
    throw error;
  }
}
