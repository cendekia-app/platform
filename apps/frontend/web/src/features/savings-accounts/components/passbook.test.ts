import { getLocale, setLocale } from "@cendekia/i18n/runtime";
import { expect, it } from "vitest";

import { demoSavingsAccounts } from "../hooks/demo-savings-accounts";
import { balanceTrend } from "../model/savings-accounts-repository";
import { movementLabels } from "./passbook";

it("uses the current language for movements and chart months", async () => {
  const previous = getLocale();
  try {
    const repo = demoSavingsAccounts();
    const account = repo.list()![0]!;
    const deposit = repo.getHistory(account)[1]!;
    await setLocale("en", { reload: false });
    expect(movementLabels(deposit)).toEqual({
      title: "Deposit via class teacher",
      date: "Today 07.40",
      status: "Awaiting count",
    });
    expect(balanceTrend(account)[2]?.label).toBe("Aug");
    await setLocale("ar", { reload: false });
    expect(movementLabels(deposit)).toEqual({
      title: "إيداع عبر معلم الصف",
      date: "اليوم 07.40",
      status: "بانتظار العد",
    });
    expect(balanceTrend(account)[2]?.label).toBe("أغسطس");
  } finally {
    await setLocale(previous, { reload: false });
  }
});
