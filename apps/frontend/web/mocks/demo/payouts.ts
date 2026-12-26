import type {
  CreatePayoutBatchRequest,
  DuePayout,
  PayPayoutRequest,
  Payout,
  PayoutBatch,
} from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";
import { http, HttpResponse } from "msw";

import { femaleNames, familyNames, maleNames } from "./names";
import { receiptPdf } from "./withdrawal-receipt";

// A synthetic payout for mock mode: enough rules for the screens, the server keeps the real ones.
const path = "*/api/v1/finance/savings";
const pin = "135790";
const classes = [
  { id: "demo-class-4a", name: "4A" },
  { id: "demo-class-4b", name: "4B" },
  { id: "demo-class-5a", name: "5A" },
  { id: "demo-class-5b", name: "5B" },
  { id: "demo-class-6a", name: "6A" },
  { id: "demo-class-6b", name: "6B" },
];

type Line = DuePayout & { paid?: Payout };
type State = { batches: PayoutBatch[]; lines: Line[]; receipts: number };
const units = new Map<string, State>();

const isoDay = (days: number) => {
  const day = new Date();
  day.setDate(day.getDate() + days);
  return day.toLocaleDateString("sv-SE");
};
const at = (days: number, time: string) => `${isoDay(days)}T${time}:00+07:00`;
const person = (index: number) => {
  const given = index % 2 ? maleNames : femaleNames;
  return `${given[(index * 7) % given.length]} ${familyNames[(index * 5) % familyNames.length]}`;
};

function batchOf(id: string, payOn: string, names: readonly { id: string; name: string }[]) {
  return {
    id,
    payOn,
    status: "waiting" as PayoutBatch["status"],
    classes: names.map((row) => ({
      classGroupId: row.id,
      className: row.name,
      remainingCount: 24,
      remainingAmount: 7_350_000,
      paidCount: 0,
      paidAmount: 0,
    })),
    requestedBy: "demo-treasurer",
    requestedByName: "Hana Prameswari",
    requestedByYou: false,
    requestedAt: at(-2, "09:12"),
    version: 1,
  } satisfies PayoutBatch;
}

function newState(): State {
  const running: PayoutBatch = {
    ...batchOf("demo-payout-1", isoDay(0), classes.slice(0, 2)),
    status: "open",
    decidedByName: "Budi Santoso",
    decidedAt: at(-1, "08:30"),
  };
  const lines: Line[] = Array.from({ length: 14 }, (_, index) => {
    const group = classes[index % 2]!;
    return {
      accountId: `demo-payout-account-${index}`,
      studentId: `demo-payout-student-${index}`,
      studentName: person(index + 40),
      classGroupId: group.id,
      className: group.name,
      batchId: running.id,
      reason: "scheduled",
      amount: 185_000 + ((index * 37) % 11) * 45_000,
      ...(index === 3 ? { blocked: "deposit-pending" as const } : {}),
      ...(index === 8 ? { blocked: "account-frozen" as const } : {}),
    };
  });
  lines.push({
    accountId: "demo-payout-account-left",
    studentId: "demo-payout-student-left",
    studentName: person(61),
    className: "6A",
    reason: "transferred_out",
    leftOn: isoDay(-6),
    amount: 612_000,
  });
  const state: State = {
    batches: [
      batchOf("demo-payout-2", isoDay(7), classes.slice(3, 5)),
      running,
      {
        ...batchOf("demo-payout-0", isoDay(-190), classes.slice(4)),
        status: "closed",
        classes: classes.slice(4).map((row) => ({
          classGroupId: row.id,
          className: row.name,
          remainingCount: 0,
          remainingAmount: 0,
          paidCount: 26,
          paidAmount: 11_240_000,
        })),
        requestedAt: at(-200, "10:05"),
        decidedByName: "Budi Santoso",
        decidedAt: at(-199, "08:10"),
        endedAt: at(-188, "13:20"),
      },
    ],
    lines,
    receipts: 118,
  };
  for (const line of lines.slice(9, 13)) pay(state, line);
  return state;
}

function stateOf(request: Request): State {
  const unit = request.headers.get("X-Unit-ID") ?? "";
  const state = units.get(unit) ?? newState();
  units.set(unit, state);
  return state;
}

function pay(state: State, line: Line): Payout {
  state.receipts += 1;
  line.paid = {
    id: `${line.accountId}-paid`,
    accountId: line.accountId,
    studentId: line.studentId,
    studentName: line.studentName ?? "",
    ...(line.batchId ? { batchId: line.batchId } : {}),
    className: line.className ?? "",
    reason: line.reason,
    amount: line.amount,
    postingDate: isoDay(0),
    receiptNumber: `CT-${String(state.receipts).padStart(4, "0")}`,
    guardianId: `guardian-${line.studentId}`,
    paidByName: "Hana Prameswari",
    paidAt: new Date().toISOString(),
    closedAccount: line.reason !== "scheduled",
  };
  return line.paid;
}

/** The day with what its lines say now; a class without demo pupils keeps its fixed figures. */
function shown(state: State, batch: PayoutBatch): PayoutBatch {
  if (batch.status !== "open") return batch;
  return {
    ...batch,
    classes: batch.classes.map((row) => {
      const own = state.lines.filter(
        (line) => line.batchId === batch.id && line.classGroupId === row.classGroupId,
      );
      if (!own.length) return row;
      const sum = (rows: Line[]) => rows.reduce((total, line) => total + line.amount, 0);
      const paid = own.filter((line) => line.paid);
      const left = own.filter((line) => !line.paid);
      return {
        ...row,
        paidCount: paid.length,
        paidAmount: sum(paid),
        remainingCount: left.length,
        remainingAmount: sum(left),
      };
    }),
  };
}

const problem = (status: number, title: string, slug: string, more: object = {}) =>
  HttpResponse.json(
    { type: `https://cendekia.app/problems/${slug}`, title, status, ...more },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );

function change(
  request: Request,
  id: string | readonly string[] | undefined,
  next: Partial<PayoutBatch>,
) {
  const state = stateOf(request);
  const batch = state.batches.find((row) => row.id === id);
  if (!batch) return problem(404, m.error_unexpected(), "not-found");
  const saved = { ...shown(state, batch), ...next, version: batch.version + 1 };
  state.batches = state.batches.map((row) => (row.id === id ? saved : row));
  return HttpResponse.json(shown(state, saved));
}

const reasonOf = async (request: Request) => ((await request.json()) as { reason: string }).reason;
const now = () => new Date().toISOString();

export const demoPayoutHandlers = [
  http.get("*/api/v1/people/students/:id/guardians", ({ request, params }) => {
    const line = stateOf(request).lines.find((row) => row.studentId === params.id);
    if (!line) return undefined;
    return HttpResponse.json({
      items: [
        {
          guardianId: `guardian-${line.studentId}`,
          guardianName: `${femaleNames[line.amount % femaleNames.length]} ${line.studentName?.split(" ").at(-1)}`,
          relationship: "mother",
          authorityStatus: "verified",
        },
      ],
    });
  }),
  http.get(`${path}/custody-accounts`, () =>
    HttpResponse.json({
      items: [
        {
          id: "demo-safe",
          kind: "safe",
          label: "Brankas bendahara",
          status: "active",
          balance: 18_450_000,
          canPayWithdrawal: true,
          createdAt: "2026-07-01T00:00:00Z",
        },
      ],
    }),
  ),
  http.get(`${path}/payout-batches`, ({ request }) => {
    const state = stateOf(request);
    return HttpResponse.json({ items: state.batches.map((batch) => shown(state, batch)) });
  }),
  http.post(`${path}/payout-batches`, async ({ request }) => {
    const state = stateOf(request);
    const body = (await request.json()) as CreatePayoutBatchRequest;
    const batch: PayoutBatch = {
      ...batchOf(
        `demo-payout-${state.batches.length + 1}`,
        body.payOn,
        body.classGroupIds.map((id) => ({
          id,
          name: classes.find((row) => row.id === id)?.name ?? id,
        })),
      ),
      requestedByYou: true,
      requestedAt: now(),
    };
    state.batches = [batch, ...state.batches];
    return HttpResponse.json(batch, { status: 201 });
  }),
  http.post(`${path}/payout-batches/:id/approve`, ({ request, params }) =>
    change(request, params.id, {
      status: "open",
      decidedByName: "Budi Santoso",
      decidedAt: now(),
    }),
  ),
  http.post(`${path}/payout-batches/:id/reject`, async ({ request, params }) =>
    change(request, params.id, { status: "rejected", reason: await reasonOf(request) }),
  ),
  http.post(`${path}/payout-batches/:id/cancel`, async ({ request, params }) =>
    change(request, params.id, { status: "cancelled", reason: await reasonOf(request) }),
  ),
  http.post(`${path}/payout-batches/:id/close`, ({ request, params }) =>
    change(request, params.id, { status: "closed", endedAt: now() }),
  ),
  http.get(`${path}/due-payouts`, ({ request }) => {
    const state = stateOf(request);
    const query = new URL(request.url).searchParams;
    const q = (query.get("q") ?? "").toLowerCase();
    const group = query.get("classGroupId");
    const running = new Set(
      state.batches.filter(({ status }) => status === "open").map(({ id }) => id),
    );
    const rows = state.lines
      .filter((line) => !line.paid && (!line.batchId || running.has(line.batchId)))
      .filter((line) => (line.studentName ?? "").toLowerCase().includes(q))
      .filter((line) => !group || line.classGroupId === group)
      .filter((line) => query.get("left") !== "true" || !line.batchId)
      .toSorted((a, b) => (a.studentName ?? "").localeCompare(b.studentName ?? "", "id"));
    return HttpResponse.json({
      items: rows,
      totalCount: rows.length,
      totalAmount: rows.reduce((total, line) => total + line.amount, 0),
    });
  }),
  http.get(`${path}/payouts`, ({ request }) =>
    HttpResponse.json({ items: stateOf(request).lines.flatMap((line) => line.paid ?? []) }),
  ),
  http.post(`${path}/payouts`, async ({ request }) => {
    const state = stateOf(request);
    const body = (await request.json()) as PayPayoutRequest;
    const line = state.lines.find((row) => row.accountId === body.accountId);
    if (!line || line.paid) return problem(409, "Murid ini belum bisa dibayar", "payout-not-due");
    if (body.pin !== pin)
      return problem(422, "PIN wali salah", "pin-incorrect", { attemptsLeft: 4 });
    return HttpResponse.json(pay(state, line), { status: 201 });
  }),
  http.get(`${path}/payouts/:id`, async ({ request, params }) => {
    const paid = stateOf(request).lines.find((line) => line.paid?.id === params.id)?.paid;
    if (!paid) return problem(404, m.error_unexpected(), "not-found");
    if (!request.headers.get("Accept")?.includes("pdf")) return HttpResponse.json(paid);
    const lines = [m.payout_paid_title(), paid.receiptNumber, paid.studentName ?? ""];
    return HttpResponse.arrayBuffer(await receiptPdf(lines).arrayBuffer(), {
      headers: { "Content-Type": "application/pdf" },
    });
  }),
];
