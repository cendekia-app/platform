import type { Payout } from "@cendekia/api-client/finance";
import { useState } from "react";

import { payoutApi } from "./payout-api";

/** Downloads the receipt of one payment. */
export function useReceipt(unit: string, payout: Payout) {
  const [failed, setFailed] = useState(false);
  const download = async () => {
    setFailed(false);
    try {
      const url = URL.createObjectURL(await payoutApi.receipt(unit, payout));
      const link = document.createElement("a");
      link.href = url;
      link.download = `${payout.receiptNumber}.pdf`;
      link.click();
      setTimeout(() => URL.revokeObjectURL(url), 60_000);
    } catch {
      setFailed(true);
    }
  };
  return { failed, download };
}
