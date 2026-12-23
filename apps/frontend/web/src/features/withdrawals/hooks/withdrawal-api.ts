import { ApiError } from "@cendekia/api-client";
import {
  approveWithdrawal,
  cancelWithdrawal,
  createWithdrawal,
  declineWithdrawal,
  getWithdrawal,
  listCustodyAccounts,
  listWithdrawals,
  type CustodyAccount,
  type Withdrawal,
} from "@cendekia/api-client/finance";
import { listPolicies } from "@cendekia/api-client/setting";

import { deskStatus, json, ok, orNone, readGuardians, unitOf } from "~/api/desk-requests";
import { readAll, readClassNames, readSavingsAccounts } from "~/api/savings-accounts";
import type { DeskRequest } from "~/components/desk/desk-request";

import type { StudentAccount, WithdrawalRepository } from "../model/withdrawal-repository";

const sources = (unit: string) =>
  readAll<CustodyAccount>((page) => listCustodyAccounts(page, json(unit)));

async function decorate(unit: string, rows: Withdrawal[]): Promise<DeskRequest[]> {
  if (!rows.length) return [];
  const [accountList, classes, custody] = await Promise.all([
    orNone(readSavingsAccounts(unit)),
    readClassNames(unit),
    orNone(sources(unit)),
  ]);
  const byAccount = new Map(accountList.map((account) => [account.id, account]));
  const labels = new Map(custody.map((source) => [source.id, source.label]));
  return rows.map((row) => {
    const account = byAccount.get(row.accountId);
    return {
      kind: "withdrawal",
      purpose: null,
      id: row.id,
      studentId: row.studentId,
      accountId: row.accountId,
      student: row.studentName ?? account?.studentName ?? "",
      className: classes.get(account?.classGroupId ?? "") ?? null,
      amount: row.amount,
      balance: account?.balance ?? null,
      sourceLabel: labels.get(row.paidFromAccountId) ?? null,
      requester: row.requestedByName ?? null,
      requestedByViewer: row.requestedByYou ?? null,
      requestedAt: row.requestedAt,
      expiresAt: row.expiresAt,
      status: deskStatus[row.status],
      receiptNumber: row.receiptNumber ?? null,
      note: row.note ?? null,
      cancelReason: row.cancelReason ?? null,
      version: row.version,
    };
  });
}

async function one(unit: string, row: Withdrawal) {
  const [request] = await decorate(unit, [row]);
  return request!;
}

export const withdrawalApi: WithdrawalRepository = {
  async terms(unit) {
    let items: { key: string; value: { amount?: number; boolean?: boolean } }[];
    try {
      ({ items } = await ok<{ items: typeof items }>(
        listPolicies({ module: "finance", limit: 200 }, json(unit)),
      ));
    } catch (error) {
      // Without readable settings the screen shows no limit; the server still applies the school's.
      if (!(error instanceof ApiError) || (error.status !== 501 && error.status !== 403))
        throw error;
      items = [];
    }
    const value = (key: string) => items.find((item) => item.key === key)?.value;
    return {
      enabled: value("finance.withdrawals_enabled")?.boolean ?? true,
      maxPerTransaction: value("finance.withdrawal_max_amount")?.amount ?? null,
    };
  },
  async list(unit, cursor) {
    const page = await ok<{ items: Withdrawal[]; nextCursor?: string }>(
      listWithdrawals(cursor ? { cursor } : {}, json(unit)),
    );
    return { items: await decorate(unit, page.items), nextCursor: page.nextCursor };
  },
  async get(unit, id) {
    return one(unit, await ok<Withdrawal>(getWithdrawal(id, json(unit))));
  },
  async students(unit) {
    const [accountList, classes] = await Promise.all([
      readSavingsAccounts(unit),
      readClassNames(unit),
    ]);
    return accountList
      .filter((account) => account.status === "active" && account.studentName)
      .map((account): StudentAccount => ({
        accountId: account.id,
        studentId: account.studentId,
        name: account.studentName!,
        className: classes.get(account.classGroupId ?? "") ?? null,
        balance: account.balance,
      }));
  },
  async cashSources(unit) {
    return (await sources(unit))
      .filter((source) => source.status === "active" && source.canPayWithdrawal)
      .map((source) => ({
        id: source.id,
        label: source.label,
        kind: source.kind === "safe" ? "safe" : "staff",
      }));
  },
  guardians: readGuardians,
  async create(input, headers) {
    const row = await ok<Withdrawal>(createWithdrawal(input, { headers }));
    // Whoever just created it is its recorder, even when the server could not check that again.
    return { ...(await one(unitOf(headers), row)), requestedByViewer: true };
  },
  async cancel(id, reason, headers) {
    const row = await ok<Withdrawal>(cancelWithdrawal(id, { reason }, { headers }));
    return one(unitOf(headers), row);
  },
  async decide(id, { approve, guardianId, pin }, headers) {
    const submit = approve ? approveWithdrawal : declineWithdrawal;
    const row = await ok<Withdrawal>(
      submit(id, { guardianId, pin, channel: "teller_pin" }, { headers }),
    );
    return one(unitOf(headers), row);
  },
  async receipt(unit, id) {
    const result = await getWithdrawal(id, {
      headers: { "X-Unit-ID": unit, Accept: "application/pdf" },
    });
    if (!(result.data instanceof Blob)) throw new Error("Missing PDF");
    return result.data;
  },
};
