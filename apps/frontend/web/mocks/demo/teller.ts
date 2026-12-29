import { ApiError } from "@cendekia/api-client";

import type { TellerDepositRepository } from "~/features/teller";

import { accountsOf, balanceOf, recordCollectiveDeposit } from "./savings";
import type { DemoStore } from "./store";

export function demoTeller(
  store: DemoStore,
  api: TellerDepositRepository,
  newId: () => string,
  now: () => Date,
): TellerDepositRepository {
  return {
    ...api,
    async students(unit) {
      const data = store.read();
      return accountsOf(data, unit).map((a) => ({
        accountId: a.id,
        studentName: a.studentName,
        className: a.classGroup,
        status: "active",
        balance: balanceOf(data, a.id),
      }));
    },
    async usual(accountId, unit) {
      const amounts = store
        .read()
        .deposits.filter((d) => d.unitId === unit)
        .map((d) => d.amounts.get(accountId) ?? 0);
      return { depositedTodayAmount: amounts.reduce((sum, n) => sum + n, 0) };
    },
    async scanCard() {
      return null;
    },
    async deposit(input, key, unit) {
      if (!unit || !key || !Number.isSafeInteger(input.amount) || input.amount <= 0)
        throw new ApiError(422, "Setoran belum bisa dicatat");
      const data = store.read();
      if (!Number.isSafeInteger(balanceOf(data, input.accountId) + input.amount))
        throw new ApiError(422, "Saldo melebihi batas");
      const recorded = recordCollectiveDeposit(
        data,
        unit,
        { lines: [{ accountId: input.accountId, amount: input.amount }] },
        key,
        newId,
        now,
        "teller",
      );
      if (recorded.data !== data) store.write(recorded.data);
      return recorded.deposit;
    },
    async mine(unit) {
      if (!unit) return { items: [] };
      const data = store.read();
      const accounts = accountsOf(data, unit);
      const balances = new Map<string, number>();
      const after = new Map<string, number>();
      for (const line of data.ledger) {
        const value = (balances.get(line.accountId) ?? 0) + line.amount;
        balances.set(line.accountId, value);
        after.set(line.id, value);
      }
      return {
        items: data.deposits
          .filter((d) => d.unitId === unit && d.channel === "teller")
          .toReversed()
          .flatMap((d) =>
            (d.lines ?? []).map((line) => {
              const a = accounts.find((row) => row.id === line.accountId)!;
              return {
                id: line.receiptId,
                depositId: d.id,
                number: line.receiptNumber,
                accountId: a.id,
                studentName: a.studentName,
                className: a.classGroup,
                issuedOn: d.postedOn!,
                kind: "deposit" as const,
                channel: "teller" as const,
                amount: line.amount,
                balanceAfter: after.get(line.journalId)!,
                recordedByName: "Kasir",
                lineStatus: line.status,
              };
            }),
          ),
      };
    },
  };
}
