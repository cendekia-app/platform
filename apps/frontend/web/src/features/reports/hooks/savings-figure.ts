import { ApiError } from "@cendekia/api-client";
import { getReconciliationSummary } from "@cendekia/api-client/finance";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { json } from "~/api/desk-requests";

/** What the school holds for its pupils at the last closed day. Null before the first one. */
export async function savingsFigure(unit: string) {
  try {
    const { data, status } = await getReconciliationSummary(
      { date: formatIsoDate(new Date()) },
      json(unit),
    );
    if (status !== 200) throw new Error("getReconciliationSummary");
    return {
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
