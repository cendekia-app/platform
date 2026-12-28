import {
  approvePayoutBatch,
  cancelPayoutBatch,
  closePayoutBatch,
  createPayoutBatch,
  getPayout,
  listCustodyAccounts,
  listDuePayouts,
  listPayoutBatches,
  listPayouts,
  payPayout,
  rejectPayoutBatch,
  type CustodyAccount,
  type DuePayout,
  type DuePayoutPage,
  type ListDuePayoutsParams,
  type Payout,
  type PayoutBatch,
  type PayoutPage,
} from "@cendekia/api-client/finance";
import {
  listClassGroups,
  listSchoolYears,
  type ClassGroup,
  type SchoolYear,
} from "@cendekia/api-client/roster";

import { json, ok, readGuardians } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";
import type { DeskPort } from "~/components/desk/desk-request";

import { deskRequest, paymentOf } from "../model/payout";

const at = (unit: string, batch: PayoutBatch) => ({
  headers: { "X-Unit-ID": unit, "If-Match": `"${batch.version}"` },
});

export const payoutApi = {
  batches: (unit: string) =>
    readAll<PayoutBatch>((page) => listPayoutBatches({ limit: 100, ...page }, json(unit))),
  due: (unit: string, params: ListDuePayoutsParams) =>
    ok<DuePayoutPage>(listDuePayouts({ limit: 50, ...params }, json(unit))),
  paid: (unit: string, cursor?: string) =>
    ok<PayoutPage>(listPayouts(cursor ? { limit: 50, cursor } : { limit: 50 }, json(unit))),
  /** The classes of the running school year, by name. */
  async classes(unit: string) {
    const years = await readAll<SchoolYear>((page) =>
      listSchoolYears({ limit: 100, ...page }, json(unit)),
    );
    const year = years.find(({ status }) => status === "active");
    if (!year) return [];
    const groups = await readAll<ClassGroup>((page) =>
      listClassGroups({ schoolYearId: year.id, limit: 200, ...page }, json(unit)),
    );
    return groups
      .filter((group) => !group.archived)
      .toSorted((a, b) => a.name.localeCompare(b.name, "id", { numeric: true }));
  },
  /** The cash this person may pay out from: the safe for a treasurer, their own cash for a teller. */
  async sources(unit: string) {
    const accounts = await readAll<CustodyAccount>((page) => listCustodyAccounts(page, json(unit)));
    return accounts.filter((account) => account.status === "active" && account.canPayWithdrawal);
  },
  plan: (unit: string, key: string, payOn: string, classGroupIds: string[]) =>
    ok<PayoutBatch>(
      createPayoutBatch(
        { payOn, classGroupIds },
        { headers: { "X-Unit-ID": unit, "Idempotency-Key": key } },
      ),
    ),
  approve: (unit: string, batch: PayoutBatch) =>
    ok<PayoutBatch>(approvePayoutBatch(batch.id, at(unit, batch))),
  sendBack: (unit: string, batch: PayoutBatch, reason: string) =>
    ok<PayoutBatch>(rejectPayoutBatch(batch.id, { reason }, at(unit, batch))),
  cancel: (unit: string, batch: PayoutBatch, reason: string) =>
    ok<PayoutBatch>(cancelPayoutBatch(batch.id, { reason }, at(unit, batch))),
  close: (unit: string, batch: PayoutBatch) =>
    ok<PayoutBatch>(closePayoutBatch(batch.id, at(unit, batch))),
  async receipt(unit: string, payout: Payout) {
    const result = await getPayout(payout.id, {
      headers: { "X-Unit-ID": unit, Accept: "application/pdf" },
    });
    if (!(result.data instanceof Blob)) throw new Error("Missing PDF");
    return result.data;
  },
};

/** One line as the shared PIN dialog reaches it. `paid` receives the payment, also when only a later read finds it. */
export function payoutPort(
  due: DuePayout,
  paidFromAccountId: string,
  paid: (payout: Payout) => void,
): Pick<DeskPort, "get" | "guardians" | "decide" | "demoPinHint"> {
  return {
    guardians: readGuardians,
    async get(unit) {
      const payment = paymentOf(due, (await payoutApi.paid(unit)).items);
      if (payment) paid(payment);
      return deskRequest(due, payment);
    },
    async decide(_, { guardianId, pin }, headers) {
      const payment = await ok<Payout>(
        payPayout(
          {
            accountId: due.accountId,
            paidFromAccountId,
            amount: due.amount,
            channel: "teller_pin",
            guardianId,
            pin,
          },
          {
            headers: {
              "X-Unit-ID": headers["X-Unit-ID"] ?? "",
              "Idempotency-Key": headers["Idempotency-Key"] ?? "",
            },
          },
        ),
      );
      paid(payment);
      return deskRequest(due, payment);
    },
  };
}

/** The plans someone else has to decide; nobody approves their own. */
export async function payoutsToDecide(unit: string) {
  const batches = await payoutApi.batches(unit);
  return {
    items: batches.filter(({ status, requestedByYou }) => status === "waiting" && !requestedByYou),
  };
}
