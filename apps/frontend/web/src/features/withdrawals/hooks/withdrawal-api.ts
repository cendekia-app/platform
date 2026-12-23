import { ApiError } from "@cendekia/api-client";
import {
  approveWithdrawal,
  cancelWithdrawal,
  createWithdrawal,
  declineWithdrawal,
  getWithdrawal,
  listCustodyAccounts,
  listSavingsAccounts,
  listWithdrawals,
  type CustodyAccount,
  type SavingsAccount,
  type Withdrawal,
} from "@cendekia/api-client/finance";
import { listStudentGuardians } from "@cendekia/api-client/people";
import { listClassGroups } from "@cendekia/api-client/roster";
import { listPolicies } from "@cendekia/api-client/setting";

import type {
  StudentAccount,
  WithdrawalRepository,
  WithdrawalRequest,
  WithdrawalStatus,
} from "../model/withdrawal-repository";

const json = (unit: string) => ({ headers: { "X-Unit-ID": unit, Accept: "application/json" } });

async function ok<T>(result: Promise<{ status: number; data: unknown }>): Promise<T> {
  const response = await result;
  if (response.status !== 200 && response.status !== 201) throw new Error("Request failed");
  return response.data as T;
}

/** Reads every page: a school has at most a few thousand accounts, and search needs them all. */
async function all<T>(
  load: (cursor: string | undefined) => Promise<{ items: T[]; nextCursor?: string }>,
  cursor?: string,
): Promise<T[]> {
  const page = await load(cursor);
  return page.nextCursor ? [...page.items, ...(await all(load, page.nextCursor))] : page.items;
}

const paged = (cursor: string | undefined) => (cursor ? { cursor } : {});

const accounts = (unit: string) =>
  all<SavingsAccount>((cursor) =>
    ok(listSavingsAccounts({ limit: 200, ...paged(cursor) }, json(unit))),
  );

const sources = (unit: string) =>
  all<CustodyAccount>((cursor) => ok(listCustodyAccounts(paged(cursor), json(unit))));

/**
 * Display facts are optional: a recorded write must not look failed because one could not be read, and a role that
 * may not read the roster still sees the rest of the screen.
 */
const orNone = <T>(read: Promise<T[]>): Promise<T[]> => read.catch(() => []);

/** Names each class. */
async function classNames(unit: string): Promise<Map<string, string>> {
  const groups = await orNone(
    all<{ id: string; name: string }>((cursor) =>
      ok(listClassGroups({ limit: 200, ...paged(cursor) }, json(unit))),
    ),
  );
  return new Map(groups.map((group) => [group.id, group.name]));
}

const statuses: Record<Withdrawal["status"], WithdrawalStatus> = {
  pending_approval: "pending",
  approved: "approved",
  declined: "declined",
  expired: "expired",
  cancelled: "cancelled",
};

async function decorate(unit: string, rows: Withdrawal[]): Promise<WithdrawalRequest[]> {
  if (!rows.length) return [];
  const [accountList, classes, custody] = await Promise.all([
    orNone(accounts(unit)),
    classNames(unit),
    orNone(sources(unit)),
  ]);
  const byAccount = new Map(accountList.map((account) => [account.id, account]));
  const labels = new Map(custody.map((source) => [source.id, source.label]));
  return rows.map((row) => {
    const account = byAccount.get(row.accountId);
    return {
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
      status: statuses[row.status],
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

const unitOf = (headers: Record<string, string>) => headers["X-Unit-ID"] ?? "";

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
      listWithdrawals(paged(cursor), json(unit)),
    );
    return { items: await decorate(unit, page.items), nextCursor: page.nextCursor };
  },
  async get(unit, id) {
    return one(unit, await ok<Withdrawal>(getWithdrawal(id, json(unit))));
  },
  async students(unit) {
    const [accountList, classes] = await Promise.all([accounts(unit), classNames(unit)]);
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
  async guardians(unit, studentId) {
    const links = await all<{
      guardianId: string;
      guardianName?: string;
      authorityStatus?: string;
      endedAt?: string;
    }>((cursor) => ok(listStudentGuardians(studentId, paged(cursor), json(unit))));
    return links
      .filter(
        (link) => !link.endedAt && (!link.authorityStatus || link.authorityStatus === "verified"),
      )
      .map((link) => ({
        id: link.guardianId,
        name: link.guardianName ?? "",
        authorityKnown: link.authorityStatus === "verified",
      }));
  },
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
