import type {
  FeeBillSelection,
  FeeContributionCreate,
  FeeCorrection,
  FeeCorrectionCreate,
  FeeDecision,
  FeeDeposit,
  FeeDepositCreate,
  FeeHandover,
  FeeInvoice,
  FeePayment,
  FeePaymentCreate,
  FeePaymentSessionCreate,
  FeePlan,
  FeePlanCreate,
  FeeReceipt,
  FeeOpeningBatch,
  FeeOpeningBatchCreate,
  FeeRelief,
  FeeReliefCreate,
  FeeReliefRevokeCreate,
} from "@cendekia/api-client/finance";
import { formatIsoDate } from "@cendekia/i18n";
import { delay, http, HttpResponse } from "msw";

// Synthetic school fees for mock mode. The rules here are only as deep as the screens need; the server keeps the real ones.
const base = "*/api/v1/finance";
const day = 86_400_000;
const today = () => formatIsoDate(new Date());
const ago = (days: number) => formatIsoDate(new Date(Date.now() - days * day));
const stamp = (days: number) => new Date(Date.now() - days * day).toISOString();
const me = "demo-staff-me";
const year = { id: "demo-year", startsOn: "2026-07-01", endsOn: "2027-06-30" };

const pupils = [
  { id: "demo-fee-pupil-1", name: "Alya Ramadhan", nis: "24011" },
  { id: "demo-fee-pupil-2", name: "Farhan Ramadhan", nis: "25032" },
  { id: "demo-fee-pupil-3", name: "Citra Wijaya", nis: "24017" },
  { id: "demo-fee-pupil-4", name: "Bagas Hidayat", nis: "24009" },
  { id: "demo-fee-pupil-5", name: "Nadia Kusuma", nis: "25020" },
  { id: "demo-fee-pupil-6", name: "Rizky Permana", nis: "24028" },
];
const nameOf = (id: string) => pupils.find((pupil) => pupil.id === id)?.name ?? "Murid";

const plan = (
  row: Pick<FeePlan, "id" | "kind" | "title" | "amount" | "schedule"> & Partial<FeePlan>,
) => ({
  feeCode: row.kind,
  schoolYearId: year.id,
  status: "published" as const,
  createdAt: stamp(160),
  version: 2,
  ...row,
});
const window = { opensOn: year.startsOn, closesOn: year.endsOn };
const spp = plan({
  id: "demo-plan-spp",
  kind: "spp",
  title: "SPP bulanan",
  amount: 350_000,
  schedule: { ...window, eligibilityDay: 1, dueDay: 10 },
});
const trip = plan({
  id: "demo-plan-trip",
  kind: "activity",
  feeCode: "activity_studi_wisata",
  title: "Studi wisata kelas 5",
  amount: 425_000,
  schedule: { ...window, eligibilityOn: "2027-01-04", dueOn: "2027-02-12" },
  targetScope: { gradeLevelIds: ["demo-grade-5"] },
  status: "draft",
  createdAt: stamp(1),
  version: 1,
});
const entry = plan({
  id: "demo-plan-entry",
  kind: "admission",
  title: "Uang pangkal",
  amount: 3_000_000,
  schedule: {
    ...window,
    installments: ["2026-08-10", "2026-11-10", "2027-02-10"].map((dueOn, index) => ({
      code: `term_0${index + 1}`,
      amount: 1_000_000,
      dueOn,
      eligibilityOn: year.startsOn,
    })),
  },
});

/** The due date a bill gets: the chosen one, or the schedule's unless it has passed. */
const dueFor = ({ dueOn, occurrence }: { dueOn?: string; occurrence: string }) => {
  const [today, scheduled] = [new Date().toISOString().slice(0, 10), `${occurrence}-10`];
  return dueOn ?? (scheduled < today ? today : scheduled);
};
const late = (dueOn: string) => Math.max(0, Math.floor((Date.now() - Date.parse(dueOn)) / day));
function bill(
  studentId: string,
  of: FeePlan,
  occurrence: string,
  dueOn: string,
  patch: Partial<FeeInvoice> = {},
): FeeInvoice {
  const { grossAmount = of.amount, reliefAmount = 0, paidAmount = 0 } = patch;
  const month = /^\d{4}-\d{2}$/.test(occurrence)
    ? ` ${new Intl.DateTimeFormat("id-ID", { month: "long", year: "numeric" }).format(new Date(`${occurrence}-15`))}`
    : "";
  const balance = grossAmount - reliefAmount - paidAmount;
  return {
    id: `demo-bill-${studentId}-${of.id}-${occurrence}`,
    studentId,
    studentDisplay: nameOf(studentId),
    schoolYearId: year.id,
    feePlanId: of.id,
    feeCode: of.feeCode,
    kind: of.kind,
    title: of.title.replace(" bulanan", "") + month,
    occurrence,
    dueOn,
    eligibleOn: `${dueOn.slice(0, 8)}01`,
    issuedOn: `${dueOn.slice(0, 8)}01`,
    postedOn: `${dueOn.slice(0, 8)}01`,
    asOf: today(),
    overdueDays: balance ? late(dueOn) : 0,
    earlyIssued: false,
    creditAmount: 0,
    version: 1,
    ...patch,
    grossAmount,
    reliefAmount,
    paidAmount,
    balance,
    status: balance ? (paidAmount ? "partial" : "open") : paidAmount ? "paid" : "waived",
  };
}
const [alya, farhan, citra, bagas, nadia, rizky] = pupils.map(({ id }) => id) as [
  string,
  string,
  string,
  string,
  string,
  string,
];

type Money = Record<FeeHandover["stream"], number>;
type Store = {
  plans: FeePlan[];
  invoices: FeeInvoice[];
  payments: FeePayment[];
  receipts: FeeReceipt[];
  reliefs: FeeRelief[];
  arrears: FeeOpeningBatch[];
  corrections: FeeCorrection[];
  handovers: FeeHandover[];
  /** What the desk really recorded; the screen learns it only after a count. */
  recorded: Map<string, number>;
  deposits: FeeDeposit[];
  mine: Money;
  safe: Money;
  bank: Money;
};
const stores = new Map<string, Store>();
function storeOf(request: Request): Store {
  const unit = request.headers.get("X-Unit-ID") ?? "";
  let store = stores.get(unit);
  if (!store) {
    store = seed();
    stores.set(unit, store);
  }
  return store;
}
function seed(): Store {
  const invoices = [
    bill(alya, spp, "2026-12", "2026-12-10"),
    bill(farhan, spp, "2026-12", "2026-12-10", { reliefAmount: 175_000 }),
    bill(citra, spp, "2026-11", "2026-11-10", { paidAmount: 150_000 }),
    bill(citra, spp, "2026-12", "2026-12-10"),
    bill(bagas, spp, "2026-09", "2026-09-10"),
    bill(bagas, spp, "2026-12", "2026-12-10"),
    bill(nadia, entry, "term_03", "2027-02-10", {
      title: "Uang pangkal, cicilan 3",
      issuedOn: year.startsOn,
    }),
    bill(nadia, spp, "2026-12", "2026-12-10", { paidAmount: 350_000 }),
    bill(rizky, spp, "2026-12", "2026-12-10", { paidAmount: 350_000 }),
  ];
  const payments: FeePayment[] = [];
  const receipts: FeeReceipt[] = [];
  const store: Store = {
    plans: [spp, entry, trip],
    invoices,
    payments,
    receipts,
    arrears: [],
    reliefs: [
      {
        id: "demo-relief-1",
        studentId: farhan,
        studentDisplay: nameOf(farhan),
        feePlanId: spp.id,
        fromOccurrence: "2026-07",
        throughOccurrence: "2027-06",
        reason: "sibling",
        evidenceReference: "018-SK-2026",
        terms: { mode: "rate", basisPoints: 5000 },
        status: "approved",
        decisionReason: "evidence_confirmed",
        createdAt: stamp(150),
        version: 2,
      },
      {
        id: "demo-relief-2",
        studentId: bagas,
        studentDisplay: nameOf(bagas),
        feePlanId: spp.id,
        fromOccurrence: "2027-01",
        throughOccurrence: "2027-06",
        reason: "orphan",
        evidenceReference: "041-SK-2026",
        terms: { mode: "waiver" },
        status: "proposed",
        createdAt: stamp(1),
        version: 1,
      },
    ],
    corrections: [
      {
        id: "demo-correction-1",
        kind: "invoice_credit",
        targetId: invoices[4]?.id ?? "",
        targetLabel: invoices[4]?.title,
        studentDisplay: nameOf(bagas),
        amount: 350_000,
        reason: "billing_error",
        evidenceReference: "SK-007-2026",
        status: "proposed",
        createdAt: stamp(2),
        version: 1,
      },
    ],
    handovers: [
      {
        id: "demo-handover-1",
        stream: "fees",
        holderStaffId: "demo-staff-teller",
        holderName: "Dewi Lestari",
        businessDate: today(),
        status: "open",
        createdAt: stamp(0),
        version: 1,
      },
      {
        id: "demo-handover-2",
        stream: "fees",
        holderStaffId: "demo-staff-teller-2",
        holderName: "Hendra Gunawan",
        businessDate: ago(1),
        status: "disputed",
        expectedAmount: 1_050_000,
        countedAmount: 1_000_000,
        countedBy: "demo-staff-other",
        createdAt: stamp(1),
        version: 2,
      },
    ],
    recorded: new Map([["demo-handover-1", 700_000]]),
    deposits: [
      {
        id: "demo-deposit-1",
        stream: "fees",
        amount: 5_000_000,
        bankAccountId: "demo-bank-1",
        reference: "SLIP-20261218-03",
        businessDate: ago(6),
        recordedAt: stamp(6),
      },
    ],
    mine: { fees: 0, contributions: 0 },
    safe: { fees: 2_450_000, contributions: 600_000 },
    bank: { fees: 18_750_000, contributions: 1_200_000 },
  };
  for (const [studentId, days] of [
    [nadia, 9],
    [rizky, 5],
  ] as const) {
    const paid = invoices.find((row) => row.studentId === studentId && row.status === "paid");
    if (paid)
      take(store, studentId, [{ feeInvoiceId: paid.id, amount: 350_000 }], "cash", ago(days));
  }
  const partly = invoices.find((row) => row.status === "partial");
  if (partly)
    take(
      store,
      partly.studentId,
      [{ feeInvoiceId: partly.id, amount: partly.paidAmount }],
      "cash",
      ago(30),
    );
  gift(store, 600_000, "cash", ago(12));
  return store;
}

const words = new Map([
  [150_000, "seratus lima puluh ribu rupiah"],
  [175_000, "seratus tujuh puluh lima ribu rupiah"],
  [250_000, "dua ratus lima puluh ribu rupiah"],
  [350_000, "tiga ratus lima puluh ribu rupiah"],
  [600_000, "enam ratus ribu rupiah"],
]);
function receipt(
  store: Pick<Store, "receipts">,
  patch: Partial<FeeReceipt> & { amount: number; receivedOn: string },
) {
  const row: FeeReceipt = {
    id: crypto.randomUUID(),
    number: `KW/2026/12/${String(store.receipts.length + 118).padStart(4, "0")}`,
    kind: "payment",
    channel: "cash",
    issuedBy: "Dewi Lestari",
    issuedOn: patch.receivedOn,
    postedOn: patch.receivedOn,
    unitName: "SD Contoh",
    unitAddress: "Jalan Contoh No. 1, Bandung",
    schoolYearLabel: "2026/2027",
    amountInWords: words.get(patch.amount) ?? "sesuai jumlah yang tertera",
    lines: [],
    reversed: false,
    awaitsReplacement: false,
    stampReviewRequired: patch.amount > 5_000_000,
    ...patch,
  };
  store.receipts.unshift(row);
  return row;
}
/** Applies money already taken: the bills are settled by the caller or here, and one receipt per pupil is kept. */
function take(
  store: Pick<Store, "receipts" | "payments" | "invoices">,
  studentId: string,
  allocations: FeePayment["allocations"],
  channel: FeePayment["channel"],
  receivedOn: string,
  sessionId?: string,
) {
  const amount = allocations.reduce((all, part) => all + part.amount, 0);
  const id = crypto.randomUUID();
  const row = receipt(store, {
    amount,
    receivedOn,
    channel,
    paymentId: id,
    sessionId,
    studentId,
    studentDisplay: nameOf(studentId),
    classGroupName: "5A",
    lines: allocations.map((part) => {
      const found = store.invoices.find(({ id: billId }) => billId === part.feeInvoiceId);
      return {
        invoiceId: part.feeInvoiceId,
        description: found?.title ?? "Tagihan",
        amount: part.amount,
        remainingBalanceAfter: found?.balance ?? 0,
        statusAfter: found?.balance ? ("partial" as const) : ("paid" as const),
      };
    }),
  });
  const payment: FeePayment = {
    id,
    studentId,
    allocations,
    amount,
    channel,
    receiptId: row.id,
    receivedOn,
    postedOn: receivedOn,
    reversed: false,
    sessionId,
  };
  store.payments.unshift(payment);
  return payment;
}
function settle(store: Store, allocations: FeePayment["allocations"]) {
  for (const { feeInvoiceId, amount } of allocations) {
    const found = store.invoices.find(({ id }) => id === feeInvoiceId);
    if (!found || amount > found.balance) return false;
    found.paidAmount += amount;
    found.balance -= amount;
    found.status = found.balance ? "partial" : "paid";
    if (!found.balance) found.overdueDays = 0;
  }
  return true;
}
const gift = (
  store: Pick<Store, "receipts">,
  amount: number,
  channel: "cash" | "bank_transfer",
  on: string,
) =>
  receipt(store, {
    amount,
    channel,
    receivedOn: on,
    kind: "contribution",
    contributionId: crypto.randomUUID(),
    lines: [{ description: "Sumbangan sukarela", amount }],
  });

const refuse = (code: string, title: string, status: number) =>
  HttpResponse.json({ type: `https://cendekia.app/problems/${code}`, title, status }, { status });
const missing = () => refuse("not-found", "Data tidak ditemukan", 404);
const stale = () => refuse("fee-state-conflict", "Data sudah berubah. Muat ulang halaman", 409);
const page = <T>(items: T[]) => HttpResponse.json({ items });
const query = (request: Request) => new URL(request.url).searchParams;
const body = async <T>(request: Request) => (await request.json()) as T;

const planHandlers = [
  http.get(`${base}/fee-plans`, ({ request }) => {
    const status = query(request).get("status");
    return page(storeOf(request).plans.filter((row) => !status || row.status === status));
  }),
  http.post(`${base}/fee-plans`, async ({ request }) => {
    const { plans } = storeOf(request);
    const row = plan({
      ...(await body<FeePlanCreate>(request)),
      id: crypto.randomUUID(),
      status: "draft",
      createdAt: stamp(0),
      version: 1,
    });
    if (plans.some((other) => other.feeCode === row.feeCode && other.status === "published"))
      return refuse("plan-scope-overlap", "Sudah ada biaya sejenis untuk tingkat ini", 409);
    plans.unshift(row);
    return HttpResponse.json(row, { status: 201 });
  }),
  http.patch(`${base}/fee-plans/:id`, async ({ request, params }) => {
    const row = storeOf(request).plans.find(({ id }) => id === params.id);
    if (!row) return missing();
    Object.assign(row, await body<object>(request), { version: row.version + 1 });
    return HttpResponse.json(row);
  }),
  http.post(`${base}/fee-plans/:id/:step`, ({ request, params }) => {
    const row = storeOf(request).plans.find(({ id }) => id === params.id);
    if (!row) return missing();
    row.status = params.step === "publish" ? "published" : "archived";
    row.version += 1;
    return HttpResponse.json(row);
  }),
];

const previews = new Map<string, FeeBillSelection>();
const runs = new Map<string, () => object>();
const billHandlers = [
  http.get(`${base}/fee-invoices`, ({ request }) => {
    const at = query(request);
    const wanted = (key: string, value: string) => !at.get(key) || at.get(key) === value;
    const owing = at.get("owing");
    return page(
      storeOf(request)
        .invoices.filter(
          (row) =>
            wanted("studentId", row.studentId) &&
            wanted("kind", row.kind) &&
            wanted("status", row.status) &&
            (!owing || row.balance > 0) &&
            (owing !== "overdue" || row.overdueDays > 0),
        )
        .toSorted((a, b) => b.dueOn.localeCompare(a.dueOn)),
    );
  }),
  http.get(`${base}/fee-invoices/:id`, ({ request, params }) => {
    const row = storeOf(request).invoices.find(({ id }) => id === params.id);
    return row ? HttpResponse.json(row) : missing();
  }),
  http.post(`${base}/fee-bill-runs/preview`, async ({ request }) => {
    const store = storeOf(request);
    const chosen = await body<FeeBillSelection>(request);
    const of = store.plans.find(({ id }) => id === chosen.feePlanId);
    if (!of) return missing();
    const billed = new Set(
      store.invoices
        .filter((row) => row.feePlanId === of.id && row.occurrence === chosen.occurrence)
        .map(({ studentId }) => studentId),
    );
    const rows = pupils.map(({ id, name }, index) => {
      if (billed.has(id)) return { studentId: id, rowStatus: "already_billed" as const };
      if (index === 5) return { studentId: id, rowStatus: "processing_refused" as const };
      const reliefAmount = id === farhan && of.kind === "spp" ? of.amount / 2 : 0;
      return {
        studentId: id,
        studentDisplay: name,
        rowStatus: "eligible" as const,
        grossAmount: of.amount,
        reliefAmount,
        netAmount: of.amount - reliefAmount,
      };
    });
    const count = (status: string) => rows.filter((row) => row.rowStatus === status).length;
    const previewId = crypto.randomUUID();
    previews.set(previewId, chosen);
    return HttpResponse.json({
      previewId,
      previewDigest: "demo",
      ready: true,
      expiresAt: new Date(Date.now() + 900_000).toISOString(),
      chunkCount: 1,
      eligibleOn: `${chosen.occurrence}-01`,
      dueOn: dueFor(chosen),
      rows,
      totalEligibleCount: count("eligible"),
      alreadyBilledCount: count("already_billed"),
      notEligibleCount: count("not_eligible"),
      processingRefusedCount: count("processing_refused"),
      totalNetAmount: rows.reduce((all, row) => all + (row.netAmount ?? 0), 0),
    });
  }),
  http.post(`${base}/fee-bill-runs`, async ({ request }) => {
    const store = storeOf(request);
    const chosen = previews.get((await body<{ previewId: string }>(request)).previewId);
    const of = store.plans.find(({ id }) => id === chosen?.feePlanId);
    if (!chosen || !of) return stale();
    const due = dueFor(chosen);
    const added = pupils
      .slice(0, 5)
      .filter(
        ({ id }) =>
          !store.invoices.some(
            (row) =>
              row.studentId === id &&
              row.feePlanId === of.id &&
              row.occurrence === chosen.occurrence,
          ),
      )
      .map(({ id }) =>
        bill(id, of, chosen.occurrence, due, {
          reliefAmount: id === farhan && of.kind === "spp" ? of.amount / 2 : 0,
          issuedOn: today(),
        }),
      );
    // Issued in two steps, the way a large school is billed.
    const run = {
      id: crypto.randomUUID(),
      feePlanId: of.id,
      occurrence: chosen.occurrence,
      skippedCount: 1,
      totalEligibleCount: added.length,
      totalChunks: 2,
      postedOn: today(),
    };
    const upTo = (count: number, version: number) => ({
      ...run,
      status: count === added.length ? "completed" : "paused",
      issuedCount: count,
      completedChunks: version,
      billedAmount: added.slice(0, count).reduce((all, row) => all + row.balance, 0),
      version,
    });
    const first = added.slice(0, 3);
    const rest = added.slice(3);
    store.invoices.push(...first);
    if (rest.length)
      runs.set(run.id, () => {
        store.invoices.push(...rest);
        return upTo(added.length, 2);
      });
    return HttpResponse.json(upTo(first.length, 1), { status: rest.length ? 202 : 201 });
  }),
  http.post(`${base}/fee-bill-runs/:id/resume`, async ({ params }) => {
    await delay(600);
    const finish = runs.get(String(params.id));
    if (!finish) return stale();
    runs.delete(String(params.id));
    return HttpResponse.json(finish());
  }),
  http.post(`${base}/fee-invoices/early-issue`, async ({ request }) => {
    const store = storeOf(request);
    const chosen = await body<{ feePlanId: string; studentId: string; occurrences: string[] }>(
      request,
    );
    const of = store.plans.find(({ id }) => id === chosen.feePlanId);
    if (!of) return missing();
    const added = chosen.occurrences.map((at) =>
      bill(chosen.studentId, of, at, `${at}-10`, { earlyIssued: true, issuedOn: today() }),
    );
    store.invoices.push(...added);
    return HttpResponse.json(
      {
        feePlanId: of.id,
        studentId: chosen.studentId,
        invoiceIds: added.map(({ id }) => id),
        billedAmount: added.reduce((all, row) => all + row.balance, 0),
        postedOn: today(),
      },
      { status: 201 },
    );
  }),
];

/** A reversed payment leaves its bills unpaid. Put on the wrong bill, its money waits to be recorded again. */
function takeBack(store: Store, paper: FeeReceipt, row: FeeCorrection) {
  for (const { invoiceId, amount } of paper.lines) {
    const owed = store.invoices.find(({ id }) => id === invoiceId);
    if (!owed) continue;
    owed.paidAmount -= amount;
    owed.balance += amount;
    owed.status = owed.paidAmount ? "partial" : "open";
  }
  paper.reversed = true;
  if (row.reason !== "wrong_allocation" && row.reason !== "billing_error") return;
  paper.awaitsReplacement = true;
  row.replaceReceiptId = paper.id;
}
function recordedAgain(store: Store, paymentId: string) {
  const paper = store.receipts.find((row) => row.paymentId === paymentId);
  if (!paper) return;
  paper.awaitsReplacement = false;
  for (const row of store.corrections)
    if (row.replaceReceiptId === paper.id) row.replaceReceiptId = undefined;
}

const paymentHandlers = [
  http.get(`${base}/fee-payments`, ({ request }) => {
    const id = query(request).get("feeInvoiceId");
    return page(
      storeOf(request).payments.filter(
        (row) => !id || row.allocations.some(({ feeInvoiceId }) => feeInvoiceId === id),
      ),
    );
  }),
  http.post(`${base}/fee-payments`, async ({ request }) => {
    const store = storeOf(request);
    const { allocations, channel, receivedOn, amount, replacesPaymentId } =
      await body<FeePaymentCreate>(request);
    const owner = store.invoices.find(({ id }) => id === allocations[0]?.feeInvoiceId);
    if (!owner || !settle(store, allocations))
      return refuse("allocation-invalid", "Periksa jumlah pembayaran dan sisa tagihan", 422);
    if (replacesPaymentId) recordedAgain(store, replacesPaymentId);
    else if (channel === "cash") store.mine.fees += amount;
    return HttpResponse.json(take(store, owner.studentId, allocations, channel, receivedOn), {
      status: 201,
    });
  }),
  http.post(`${base}/fee-payment-sessions`, async ({ request }) => {
    const store = storeOf(request);
    const session = await body<FeePaymentSessionCreate>(request);
    const id = crypto.randomUUID();
    if (!session.pupils.every(({ allocations }) => settle(store, allocations)))
      return refuse("allocation-invalid", "Periksa jumlah pembayaran dan sisa tagihan", 422);
    if (session.channel === "cash") store.mine.fees += session.totalAmount;
    return HttpResponse.json(
      {
        id,
        channel: session.channel,
        receivedOn: session.receivedOn,
        postedOn: today(),
        totalAmount: session.totalAmount,
        stampReviewRequired: false,
        payments: session.pupils.map(({ studentId, allocations }) =>
          take(store, studentId, allocations, session.channel, session.receivedOn, id),
        ),
      },
      { status: 201 },
    );
  }),
  http.post(`${base}/fee-contributions`, async ({ request }) => {
    const store = storeOf(request);
    const { amount, channel, receivedOn } = await body<FeeContributionCreate>(request);
    if (channel === "cash") store.mine.contributions += amount;
    return HttpResponse.json(gift(store, amount, channel, receivedOn), { status: 201 });
  }),
  http.get(`${base}/fee-receipts`, ({ request }) => {
    const kind = query(request).get("kind");
    return page(storeOf(request).receipts.filter((row) => !kind || row.kind === kind));
  }),
  http.get(`${base}/fee-receipts/:id`, ({ request, params }) => {
    if (request.headers.get("Accept")?.includes("application/pdf"))
      return new HttpResponse(new Blob(["%PDF-1.4"], { type: "application/pdf" }), {
        headers: { "Content-Type": "application/pdf" },
      });
    const row = storeOf(request).receipts.find(({ id }) => id === params.id);
    return row ? HttpResponse.json(row) : missing();
  }),
];

const proposalHandlers = [
  http.get(`${base}/fee-corrections`, ({ request }) => {
    const status = query(request).get("status");
    const held = status === "awaiting_replacement";
    return page(
      storeOf(request).corrections.filter((row) =>
        held ? row.replaceReceiptId : !status || row.status === status,
      ),
    );
  }),
  http.post(`${base}/fee-corrections`, async ({ request }) => {
    const store = storeOf(request);
    const wanted = await body<FeeCorrectionCreate>(request);
    const billed = store.invoices.find(({ id }) => id === wanted.targetId);
    const paper = store.receipts.find((row) =>
      [row.paymentId, row.sessionId, row.contributionId].includes(wanted.targetId),
    );
    const row: FeeCorrection = {
      ...wanted,
      id: crypto.randomUUID(),
      targetLabel: billed?.title ?? paper?.number,
      studentDisplay: billed?.studentDisplay ?? paper?.studentDisplay,
      status: "proposed",
      createdAt: stamp(0),
      version: 1,
    };
    store.corrections.unshift(row);
    return HttpResponse.json(row, { status: 201 });
  }),
  http.post(`${base}/fee-corrections/:id/decide`, async ({ request, params }) => {
    const store = storeOf(request);
    const row = store.corrections.find(({ id }) => id === params.id);
    const { decision, decisionReason } = await body<FeeDecision>(request);
    if (!row) return missing();
    Object.assign(row, {
      status: decision === "approve" ? "approved" : "rejected",
      decisionReason,
      version: row.version + 1,
    });
    const billed = store.invoices.find(({ id }) => id === row.targetId);
    if (decision === "approve" && billed && row.amount) {
      billed.creditAmount += row.amount;
      billed.balance -= row.amount;
      if (!billed.balance) Object.assign(billed, { status: "waived", overdueDays: 0 });
    }
    const paper = store.receipts.find(({ paymentId }) => paymentId === row.targetId);
    if (decision === "approve" && paper) takeBack(store, paper, row);
    return HttpResponse.json(row);
  }),
  http.get(`${base}/fee-opening-arrears`, ({ request }) => {
    const status = query(request).get("status");
    return page(storeOf(request).arrears.filter((row) => !status || row.status === status));
  }),
  http.post(`${base}/fee-opening-arrears/preview`, async ({ request }) => {
    const { cutoffOn, rows } = await body<FeeOpeningBatchCreate>(request);
    return HttpResponse.json({
      previewId: crypto.randomUUID(),
      previewDigest: "demo",
      expiresAt: new Date(Date.now() + 900_000).toISOString(),
      cutoffOn,
      ready: true,
      totalAmount: rows.reduce((all, row) => all + row.amount, 0),
      rows: rows.map(({ studentId, legacyReference, amount }) => ({
        studentId,
        legacyReference,
        amount,
        rowStatus: "valid",
      })),
    });
  }),
  http.post(`${base}/fee-opening-arrears`, async ({ request }) => {
    const { cutoffOn, evidenceReference, rows } = await body<FeeOpeningBatchCreate>(request);
    const row: FeeOpeningBatch = {
      id: crypto.randomUUID(),
      cutoffOn,
      evidenceReference,
      rows: rows.map(
        ({ studentId, underlyingKind, label, legacyReference, originalDueOn, amount }) => ({
          studentDisplay: nameOf(studentId),
          underlyingKind,
          label,
          legacyReference,
          originalDueOn,
          amount,
        }),
      ),
      rowCount: rows.length,
      totalAmount: rows.reduce((all, { amount }) => all + amount, 0),
      status: "proposed",
      createdAt: stamp(0),
      version: 1,
    };
    storeOf(request).arrears.unshift(row);
    return HttpResponse.json(row, { status: 201 });
  }),
  http.get(`${base}/fee-reliefs`, ({ request }) => {
    const status = query(request).get("status");
    return page(
      storeOf(request).reliefs.filter(
        (row) =>
          !status ||
          row.status === status ||
          (status === "proposed" && row.revocationStatus === "proposed"),
      ),
    );
  }),
  http.post(`${base}/fee-reliefs`, async ({ request }) => {
    const wanted = await body<FeeReliefCreate>(request);
    const row: FeeRelief = {
      ...wanted,
      id: crypto.randomUUID(),
      studentDisplay: nameOf(wanted.studentId),
      status: "proposed",
      createdAt: stamp(0),
      version: 1,
    };
    storeOf(request).reliefs.unshift(row);
    return HttpResponse.json(row, { status: 201 });
  }),
  http.post(`${base}/fee-reliefs/:id/:step`, async ({ request, params }) => {
    const row = storeOf(request).reliefs.find(({ id }) => id === params.id);
    if (!row) return missing();
    row.version += 1;
    if (params.step === "revoke-request") {
      const { effectiveFromOccurrence, reason, evidenceReference } =
        await body<FeeReliefRevokeCreate>(request);
      return HttpResponse.json(
        Object.assign(row, {
          revocationStatus: "proposed",
          revokedFromOccurrence: effectiveFromOccurrence,
          revocationReason: reason,
          revocationEvidenceReference: evidenceReference,
        }),
      );
    }
    const { decision, decisionReason } = await body<FeeDecision>(request);
    const status = decision === "approve" ? "approved" : "rejected";
    if (params.step === "decide") Object.assign(row, { status, decisionReason });
    else {
      row.revocationStatus = status;
      if (status === "approved") row.status = "partially_revoked";
    }
    return HttpResponse.json(row);
  }),
];

const reportHandlers = [
  http.get(`${base}/fee-aging`, ({ request }) => {
    const owed = storeOf(request).invoices.filter(({ balance }) => balance > 0);
    const place = (days: number) =>
      days === 0
        ? "current"
        : days <= 30
          ? "days_1_30"
          : days <= 60
            ? "days_31_60"
            : days <= 90
              ? "days_61_90"
              : "days_over_90";
    const part = (rows: FeeInvoice[]) => ({
      total: rows.reduce((all, row) => all + row.balance, 0),
      invoiceCount: rows.length,
      buckets: ["current", "days_1_30", "days_31_60", "days_61_90", "days_over_90"].map(
        (bucket) => {
          const here = rows.filter((row) => place(row.overdueDays) === bucket);
          return {
            bucket,
            amount: here.reduce((all, row) => all + row.balance, 0),
            invoiceCount: here.length,
          };
        },
      ),
    });
    const all = part(owed);
    return HttpResponse.json({
      asOf: today(),
      reconciliation: "pending",
      reconciledThrough: formatIsoDate(new Date(Date.now() - 86_400_000)),
      total: all.total,
      buckets: all.buckets,
      currentBills: all,
      openingArrears: part([]),
    });
  }),
  http.get(`${base}/fee-monthly-summary`, ({ request }) => {
    const { invoices, payments, receipts } = storeOf(request);
    const month = query(request).get("month") ?? today().slice(0, 7);
    const billed = invoices.filter((row) => row.issuedOn.startsWith(month));
    const before = invoices.filter((row) => row.issuedOn < month);
    const paid = payments.filter((row) => row.receivedOn.startsWith(month));
    const net = (rows: FeeInvoice[]) =>
      rows.reduce((all, row) => all + row.grossAmount - row.reliefAmount, 0);
    const money = (rows: { amount: number }[]) => rows.reduce((all, row) => all + row.amount, 0);
    const collected = money(paid);
    const opening = net(before) - money(payments.filter((row) => row.receivedOn < month));
    return HttpResponse.json({
      month,
      throughOn: today(),
      openingReceivable: opening,
      newBillsNet: net(billed),
      openingArrearsAdded: 0,
      reversalsAndRefunds: 0,
      collectionsTotal: collected,
      creditsTotal: 0,
      closingReceivable: opening + net(billed) - collected,
      ledgerReceivable: opening + net(billed) - collected,
      reconciliation: "matched",
      reconciliationDifference: 0,
      unclosedSchoolDays: month === today().slice(0, 7) ? [today()] : [],
      voluntaryContributionsTotal: money(
        receipts.filter((row) => row.kind === "contribution" && row.receivedOn?.startsWith(month)),
      ),
      byChannel: (["cash", "bank_transfer", "online"] as const).map((channel) => {
        const rows = paid.filter((row) => row.channel === channel);
        return { channel, amount: money(rows), paymentCount: rows.length };
      }),
      byKind: (["spp", "admission", "reenrolment", "activity", "opening_arrear"] as const).map(
        (kind) => {
          const mine = new Set(invoices.filter((row) => row.kind === kind).map(({ id }) => id));
          return {
            kind,
            billedAmount: net(billed.filter((row) => row.kind === kind)),
            creditedAmount: 0,
            collectedAmount: money(
              paid.flatMap((row) =>
                row.allocations.filter(({ feeInvoiceId }) => mine.has(feeInvoiceId)),
              ),
            ),
          };
        },
      ),
    });
  }),
];

const banks = [
  {
    id: "demo-bank-1",
    kind: "bank",
    label: "BSI operasional",
    bankName: "Bank Syariah Indonesia",
    accountNumberLast4: "0412",
    status: "active",
    createdAt: "2026-07-01T02:00:00Z",
  },
];
const cashHandlers = [
  http.get(`${base}/fee-cash`, ({ request }) => {
    const { mine, safe, bank } = storeOf(request);
    return page(
      (["fees", "contributions"] as const).flatMap((stream) => [
        {
          id: `mine-${stream}`,
          stream,
          kind: "staff",
          label: "Anda",
          holderStaffId: me,
          balance: mine[stream],
        },
        ...(stream === "fees"
          ? [
              {
                id: "teller",
                stream,
                kind: "staff",
                label: "Dewi Lestari",
                holderStaffId: "demo-staff-teller",
              },
            ]
          : []),
        { id: `safe-${stream}`, stream, kind: "safe", label: "Brankas", balance: safe[stream] },
        {
          id: `bank-${stream}`,
          stream,
          kind: "bank",
          label: "BSI operasional",
          bankAccountId: "demo-bank-1",
          balance: bank[stream],
        },
      ]),
    );
  }),
  http.get(`${base}/fee-handovers`, ({ request }) => {
    const status = query(request).get("status");
    return page(storeOf(request).handovers.filter((row) => !status || row.status === status));
  }),
  http.post(`${base}/fee-handovers`, async ({ request }) => {
    const store = storeOf(request);
    const { stream } = await body<{ stream: FeeHandover["stream"] }>(request);
    const row: FeeHandover = {
      id: crypto.randomUUID(),
      stream,
      holderStaffId: me,
      holderName: "Anda",
      businessDate: today(),
      status: "open",
      expectedAmount: store.mine[stream],
      createdAt: stamp(0),
      version: 1,
    };
    store.handovers.unshift(row);
    return HttpResponse.json(row, { status: 201 });
  }),
  http.post(`${base}/fee-handovers/:id/count`, async ({ request, params }) => {
    const store = storeOf(request);
    const row = store.handovers.find(({ id }) => id === params.id);
    const { countedAmount } = await body<{ countedAmount: number }>(request);
    if (!row) return missing();
    const expectedAmount = row.expectedAmount ?? store.recorded.get(row.id) ?? countedAmount;
    const match = expectedAmount === countedAmount;
    if (match) store.safe[row.stream] += countedAmount;
    Object.assign(row, {
      expectedAmount,
      countedAmount,
      status: match ? "settled" : "disputed",
      version: row.version + 1,
    });
    return HttpResponse.json(row);
  }),
  http.post(`${base}/fee-handovers/:id/resolve`, async ({ request, params }) => {
    const store = storeOf(request);
    const row = store.handovers.find(({ id }) => id === params.id);
    const { outcome, note } = await body<{ outcome: string; note: string }>(request);
    if (!row) return missing();
    if (outcome === "accept_counted") store.safe[row.stream] += row.countedAmount ?? 0;
    Object.assign(row, {
      note,
      status: outcome === "accept_counted" ? "settled_short" : "returned",
      version: row.version + 1,
    });
    return HttpResponse.json(row);
  }),
  http.get(`${base}/fee-deposits`, ({ request }) => page(storeOf(request).deposits)),
  http.post(`${base}/fee-deposits`, async ({ request }) => {
    const store = storeOf(request);
    const wanted = await body<FeeDepositCreate>(request);
    if (store.deposits.some(({ reference }) => reference === wanted.reference))
      return refuse("bank-credit-duplicate", "Transfer ini sudah tercatat", 409);
    const row: FeeDeposit = {
      ...wanted,
      id: crypto.randomUUID(),
      businessDate: today(),
      recordedAt: stamp(0),
    };
    store.safe[wanted.stream] -= wanted.amount;
    store.bank[wanted.stream] += wanted.amount;
    store.deposits.unshift(row);
    return HttpResponse.json(row, { status: 201 });
  }),
  // Other pages keep their own answer; only the list of bank accounts belongs to fees.
  http.get(`${base}/savings/custody-accounts`, ({ request }) =>
    query(request).get("kind") === "bank" ? page(banks) : undefined,
  ),
];

const found = ({ id, name, nis }: (typeof pupils)[number]) => ({
  id,
  fullName: name,
  nis,
  gender: "female",
  birthDate: "2015-03-02",
  status: "active",
  version: 1,
});
/** Pupils with bills can be found by name; every other search goes on to the demo directory. */
const pupilHandlers = [
  http.get("*/api/v1/people/students", ({ request }) => {
    const q = query(request).get("q")?.toLowerCase();
    const rows = q
      ? pupils.filter(({ name, nis }) => `${name} ${nis}`.toLowerCase().includes(q))
      : [];
    return rows.length ? page(rows.map(found)) : undefined;
  }),
  http.get("*/api/v1/people/students/:id", ({ params }) => {
    const row = pupils.find(({ id }) => id === params.id);
    return row && HttpResponse.json(found(row));
  }),
];

/** The demo's own staff record. Only the browser has it: component tests read a session without an account. */
export const demoAccountHandler = http.get("*/api/v1/auth/me", () =>
  HttpResponse.json({
    linked: true,
    mfa: { required: false, verified: false },
    account: {
      id: "demo-account",
      kind: "staff",
      staffId: me,
      status: "active",
      createdAt: "2026-07-01T02:00:00Z",
      version: 1,
    },
  }),
);

export const demoFeeHandlers = [
  ...planHandlers,
  ...billHandlers,
  ...paymentHandlers,
  ...proposalHandlers,
  ...reportHandlers,
  ...cashHandlers,
  ...pupilHandlers,
];
