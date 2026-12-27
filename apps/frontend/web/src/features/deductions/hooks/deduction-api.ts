import { ApiError } from "@cendekia/api-client";
import {
  approveDeduction,
  cancelDeduction,
  createDeductions,
  declineDeduction,
  getDeduction,
  listDeductionPurposes,
  listDeductions,
  type Deduction,
  type DeductionBatch as Batch,
  type DeductionPurpose,
} from "@cendekia/api-client/finance";
import { listPolicies } from "@cendekia/api-client/setting";
import { formatIsoDate } from "@cendekia/i18n";

import { readClasses, readClassMembers } from "~/api/class-members";
import { deskStatus, json, ok, orNone, readGuardians, unitOf } from "~/api/desk-requests";
import { readAll, readClassNames, readSavingsAccounts } from "~/api/savings-accounts";
import type { DeskRequest } from "~/components/desk/desk-request";

import type { DeductionRepository } from "../model/deduction-repository";

async function decorate(unit: string, rows: Deduction[]): Promise<DeskRequest[]> {
  if (!rows.length) return [];
  const [accounts, classes] = await Promise.all([
    orNone(readSavingsAccounts(unit)),
    readClassNames(unit),
  ]);
  const byAccount = new Map(accounts.map((account) => [account.id, account]));
  return rows.map((row) => {
    const account = byAccount.get(row.accountId);
    return {
      kind: "deduction",
      id: row.id,
      studentId: row.studentId,
      accountId: row.accountId,
      student: row.studentName ?? account?.studentName ?? "",
      className: classes.get(account?.classGroupId ?? "") ?? null,
      amount: row.amount,
      balance: account?.balance ?? null,
      purpose: row.purposeName ?? null,
      sourceLabel: null,
      requester: row.requestedByName ?? null,
      requestedByViewer: row.requestedByYou ?? null,
      requestedAt: row.requestedAt,
      expiresAt: row.expiresAt,
      status: deskStatus[row.status],
      receiptNumber: row.receiptNumber ?? null,
      note: null,
      cancelReason: row.cancelReason ?? null,
      version: row.version,
    };
  });
}

async function one(unit: string, row: Deduction) {
  const [request] = await decorate(unit, [row]);
  return request!;
}

export const deductionApi: DeductionRepository = {
  async terms(unit) {
    try {
      const { items } = await ok<{ items: { key: string; value: { amount?: number } }[] }>(
        listPolicies({ module: "finance", limit: 200 }, json(unit)),
      );
      return {
        maxAmount:
          items.find((item) => item.key === "finance.deduction_max_amount")?.value.amount ?? null,
      };
    } catch (error) {
      // Without readable settings the form shows only the purpose's cap; the server still applies the school's.
      if (error instanceof ApiError && (error.status === 501 || error.status === 403))
        return { maxAmount: null };
      throw error;
    }
  },
  async purposes(unit) {
    const rows = await readAll<DeductionPurpose>((page) =>
      listDeductionPurposes({ status: ["active"], ...page }, json(unit)),
    );
    return rows
      .toSorted((a, b) => b.useCount - a.useCount)
      .map((row) => ({ id: row.id, name: row.name, maxAmount: row.maxAmount ?? null }));
  },
  async accounts(unit) {
    const [accounts, classes] = await Promise.all([
      readSavingsAccounts(unit),
      readClassNames(unit),
    ]);
    return accounts
      .filter((account) => account.studentName)
      .map((account) => ({
        accountId: account.id,
        studentId: account.studentId,
        name: account.studentName!,
        classId: account.classGroupId ?? null,
        className: classes.get(account.classGroupId ?? "") ?? null,
        balance: account.balance,
        // An unknown status is sent and left to the server, which names any account it skips.
        status: account.status ?? "active",
      }));
  },
  async members(unit, classId) {
    const { semesterId } = await readClasses(unit, formatIsoDate(new Date()));
    const members = await readClassMembers(unit, semesterId, classId);
    return members.map(({ studentId, studentName }) => ({ studentId, name: studentName }));
  },
  async list(unit, cursor) {
    const page = await ok<{ items: Deduction[]; nextCursor?: string }>(
      listDeductions(cursor ? { cursor } : {}, json(unit)),
    );
    return { items: await decorate(unit, page.items), nextCursor: page.nextCursor };
  },
  async get(unit, id) {
    return one(unit, await ok<Deduction>(getDeduction(id, json(unit))));
  },
  guardians: readGuardians,
  async create(input, headers) {
    const batch = await ok<Batch>(createDeductions(input, { headers }));
    const names = batch.skipped.length ? await orNone(readSavingsAccounts(unitOf(headers))) : [];
    const nameOf = new Map(names.map((account) => [account.studentId, account.studentName]));
    return {
      count: batch.count,
      total: batch.total,
      skipped: batch.skipped.map((item) => ({
        name: nameOf.get(item.studentId) ?? null,
        reason: item.reason,
      })),
    };
  },
  async cancel(id, reason, headers) {
    return one(unitOf(headers), await ok<Deduction>(cancelDeduction(id, { reason }, { headers })));
  },
  async decide(id, { approve, guardianId, pin }, headers) {
    const submit = approve ? approveDeduction : declineDeduction;
    const row = await ok<Deduction>(
      submit(id, { guardianId, pin, channel: "teller_pin" }, { headers }),
    );
    return one(unitOf(headers), row);
  },
  async receipt(unit, id) {
    const result = await getDeduction(id, {
      headers: { "X-Unit-ID": unit, Accept: "application/pdf" },
    });
    if (!(result.data instanceof Blob)) throw new Error("Missing PDF");
    return result.data;
  },
};
