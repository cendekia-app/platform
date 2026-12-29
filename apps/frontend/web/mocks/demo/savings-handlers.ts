import type {
  MovementTotals,
  SavingsAccount,
  ReconciliationSummary,
} from "@cendekia/api-client/finance";
import { formatIsoDate } from "@cendekia/i18n";
import { http, HttpResponse } from "msw";

import type { DemoData } from "./seed";
import type { DemoStore } from "./store";

export const savingsPath = "*/api/v1/finance/savings";
export const unitOf = (request: Request) => request.headers.get("X-Unit-ID");
const queryOf = (request: Request) => new URL(request.url).searchParams;
const today = () => formatIsoDate(new Date());
const missing = () => HttpResponse.json({ title: "Data tidak ditemukan." }, { status: 404 });
const page = (items: unknown[]) => HttpResponse.json({ items });
const periodOf = (request: Request) => ({
  from: queryOf(request).get("from") ?? today(),
  to: queryOf(request).get("to") ?? today(),
});

// The roster selector also has class ids from the editable roster fixture. Match those by name within this unit.
export function accounts(data: DemoData, unit: string | null, group?: string | null) {
  const groups = data.classGroups.filter((g) => g.unitId === unit);
  const members = new Map(data.enrolments.map((e) => [e.studentId, e.classGroupId]));
  const students = new Map(data.students.filter((s) => s.unitId === unit).map((s) => [s.id, s]));
  const balances = new Map<string, number>();
  for (const line of data.ledger)
    balances.set(line.accountId, (balances.get(line.accountId) ?? 0) + line.amount);
  return data.savingsAccounts.flatMap<SavingsAccount>((a) => {
    const student = students.get(a.studentId);
    if (!student) return [];
    const id = members.get(a.studentId);
    const name = groups.find((g) => g.id === id)?.name;
    if (group && group !== id && group !== "demo-class-" + name?.toLowerCase()) return [];
    return [
      {
        ...a,
        studentName: student.fullName,
        classGroupId: id,
        balance: balances.get(a.id) ?? 0,
        status: "active",
        version: 1,
      },
    ];
  });
}

export function cashInHand(data: DemoData, unit: string | null) {
  const recorded = data.deposits
    .filter((d) => d.unitId === unit)
    .reduce((sum, d) => sum + d.total, 0);
  const counted = (data.handovers ?? [])
    .filter((h) => h.unitId === unit && h.status === "closed")
    .reduce((sum, h) => sum + (h.expectedAmount ?? 0), 0);
  return recorded - counted;
}

export function savingsTotal(data: DemoData, unit: string | null) {
  return accounts(data, unit).reduce((sum, a) => sum + a.balance, 0);
}

function totals(rows: SavingsAccount[], request: Request): MovementTotals {
  const sum = rows.reduce((value, row) => value + row.balance, 0);
  const { from, to } = periodOf(request);
  const day = today();
  return {
    openingBalance: day < from ? sum : 0,
    closingBalance: day <= to ? sum : 0,
    depositAmount: from <= day && day <= to ? sum : 0,
    correctionNetAmount: 0,
    withdrawalAmount: 0,
    deductionAmount: 0,
  };
}

function statementLines(store: DemoStore, id: string) {
  let balance = 0;
  return store
    .read()
    .ledger.filter((l) => l.accountId === id)
    .map((line) => {
      balance += line.amount;
      return {
        id: line.id,
        journalId: line.id,
        amount: line.amount,
        balanceAfter: balance,
        kind: line.reverses ? "reversal" : "deposit",
        postedOn: today(),
        postingDate: today(),
        recordedAt: new Date().toISOString(),
        recordedBy: "Sekolah",
      };
    })
    .toReversed();
}

function deposits(store: DemoStore, request: Request, rows: SavingsAccount[]) {
  const ids = new Set(rows.map((row) => row.id));
  return store
    .read()
    .deposits.filter(
      (d) => d.unitId === unitOf(request) && d.lines?.some((l) => ids.has(l.accountId)),
    )
    .map(({ id, postedOn, channel, count, lines, total }) => ({
      id,
      postedOn,
      channel,
      count,
      lines,
      total,
    }))
    .toReversed();
}

export function savingsHandlers(store: DemoStore) {
  const rows = (request: Request, group?: string) =>
    accounts(store.read(), unitOf(request), group ?? queryOf(request).get("classGroupId"));
  const base = savingsPath;
  return [
    http.get(base + "/accounts", ({ request }) => page(rows(request))),
    http.get(base + "/accounts/:id", ({ request, params }) => {
      const row = rows(request).find((a) => a.id === params.id);
      return row ? HttpResponse.json(row) : missing();
    }),
    ...["/accounts/:id/movements", "/reports/accounts/:id/lines"].map((path) =>
      http.get(base + path, ({ request, params }) => {
        const row = rows(request).find((a) => a.id === params.id);
        if (!row) return missing();
        const { from, to } = periodOf(request);
        return page(
          statementLines(store, row.id).filter((l) => from <= l.postedOn && l.postedOn <= to),
        );
      }),
    ),
    http.get(base + "/deposits", ({ request }) => page(deposits(store, request, rows(request)))),
    http.get(base + "/deposits/:id", ({ request, params }) => {
      const row = deposits(store, request, rows(request)).find((d) => d.id === params.id);
      return row ? HttpResponse.json(row) : missing();
    }),
    http.get(base + "/reports/unit", ({ request }) => {
      const all = rows(request);
      const items = store
        .read()
        .classGroups.filter((g) => g.unitId === unitOf(request))
        .map((g) => {
          const members = all.filter((a) => a.classGroupId === g.id);
          return {
            classGroupId: g.id,
            classGroupName: g.name,
            accountCount: members.length,
            totals: totals(members, request),
          };
        });
      return HttpResponse.json({
        items,
        period: periodOf(request),
        accountCount: all.length,
        totals: totals(all, request),
      });
    }),
    http.get(base + "/reports/class-groups/:id", ({ request, params }) => {
      const all = rows(request, String(params.id));
      return HttpResponse.json({
        classGroupId: params.id,
        period: periodOf(request),
        totals: totals(all, request),
        items: all.map((a) => ({
          accountId: a.id,
          studentId: a.studentId,
          studentName: a.studentName,
          totals: totals([a], request),
        })),
      });
    }),
    http.get(base + "/reports/accounts/:id", ({ request, params }) => {
      const a = rows(request).find((row) => row.id === params.id);
      return a
        ? HttpResponse.json({
            accountId: a.id,
            studentId: a.studentId,
            studentName: a.studentName,
            classGroupId: a.classGroupId,
            period: periodOf(request),
            totals: totals([a], request),
          })
        : missing();
    }),
    http.get(base + "/reports/reconciliation", ({ request }) => {
      const data = store.read();
      const unit = unitOf(request);
      const total = savingsTotal(data, unit);
      const asOfDate = queryOf(request).get("date") ?? today();
      const close = data.closes?.find((c) => c.unitId === unit && c.businessDate === asOfDate);
      const staffCashTotal = cashInHand(data, unit);
      return HttpResponse.json<ReconciliationSummary>({
        asOfDate,
        bankBalances: [],
        closeStatus: close?.status === "locked" ? "locked" : "awaiting_close",
        differenceAmount: 0,
        nightlyCheck: { status: "not_run" },
        purposePayableTotal: 0,
        responsibleRole: "treasurer",
        safeBalance: total - staffCashTotal,
        safeCountedAmount: close?.countedAmount ?? 0,
        staffCashTotal,
        staffReceivableTotal: 0,
        studentSavingsTotal: total,
        suspenseTotal: 0,
      });
    }),
    ...[
      "/reports/weekly",
      "/reports/dormant-accounts",
      "/corrections",
      "/cash-differences",
      "/cash-transfers",
      "/tasks",
      "/receipts",
    ].map((path) => http.get(base + path, () => page([]))),
  ];
}
