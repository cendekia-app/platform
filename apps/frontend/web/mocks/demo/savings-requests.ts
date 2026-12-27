import { formatDateTime, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import type { DeskRequest, DeskStatus } from "~/components/desk/desk-request";
import type { ApprovalItem, ApprovalRepository } from "~/features/approvals";
import {
  previewDeductions,
  type CreateDeductionsInput,
  type DeductionAccount,
  type DeductionRepository,
} from "~/features/deductions";
import type { PurposePayment, PurposePaymentRepository } from "~/features/purpose-payments";
import { purposeNameError, type PurposeRepository, type SavingsPurpose } from "~/features/purposes";

import { demoAccounts, demoDeskPort, deskRows, perUnit, problem, unitIn } from "./desk";

/** Series prefix for Potongan receipts (spec 0010). */
const prefix = ["P", "T"].join("");
const receiptOf = (sequence: number) => `${prefix}-${String(sequence).padStart(4, "0")}`;

const operator = "Nur Fadilah";
const treasurer = "Sri Rahayu";

const sources = [
  { id: "bank", label: "Rekening bank sekolah" },
  { id: "safe", label: "Brankas bendahara" },
];

const purpose = (id: string, name: string, patch: Partial<SavingsPurpose>): SavingsPurpose => ({
  id,
  name,
  maxAmount: null,
  status: "active",
  pending: null,
  proposer: operator,
  proposedByViewer: false,
  uses: 0,
  held: 0,
  rejection: null,
  version: 1,
  ...patch,
});

const initialPurposes = () => [
  purpose("kp-01", "Seragam olahraga", { maxAmount: 150_000, uses: 214, held: 3_250_000 }),
  purpose("kp-02", "Buku paket semester", { maxAmount: 250_000, uses: 188, held: 1_820_000 }),
  purpose("kp-03", "Study tour Museum Geologi", { maxAmount: 100_000, uses: 96, held: 1_200_000 }),
  purpose("kp-04", "Iuran kegiatan Pramuka", {
    maxAmount: 50_000,
    uses: 61,
    pending: "deactivate",
  }),
  purpose("kp-05", "Sampul rapor", { maxAmount: 35_000, status: "proposed", pending: "activate" }),
  purpose("kp-06", "Les tambahan", { status: "deactivated", uses: 12 }),
];

type Correction = Extract<ApprovalItem, { kind: "correction" }>;

const receiptLines = (found: DeskRequest): string[] => [
  m.deduction_receipt(),
  m.withdrawal_receipt_line_number({ number: found.receiptNumber ?? "-" }),
  m.withdrawal_receipt_line_student({
    student: `${found.student}${found.className ? `, ${found.className}` : ""}`,
  }),
  m.withdrawal_receipt_line_amount({ amount: formatRupiah(found.amount) }),
  m.withdrawal_receipt_line_date({ date: formatDateTime(new Date(found.requestedAt)) }),
  m.withdrawal_receipt_line_approval({ requester: found.requester ?? "-" }),
];

type Payment = PurposePayment & { sourceId: string };
type DaysAgo = (days: number) => string;

const initialPayments = (daysAgo: DaysAgo): Payment[] => [
  {
    id: "bk-44",
    purposeId: "kp-01",
    purpose: "Seragam olahraga",
    amount: 2_400_000,
    sourceId: "bank",
    sourceLabel: sources[0]!.label,
    recipient: "Konveksi Berkah",
    reference: "INV-1182",
    requester: treasurer,
    requestedAt: daysAgo(1),
    status: "pending",
    rejection: null,
  },
  {
    id: "bk-43",
    purposeId: "kp-02",
    purpose: "Buku paket semester",
    amount: 5_100_000,
    sourceId: "bank",
    sourceLabel: sources[0]!.label,
    recipient: "Toko Buku Cahaya",
    reference: "NT-0917",
    requester: treasurer,
    requestedAt: daysAgo(12),
    status: "paid",
    rejection: null,
  },
];

const initialCorrections = (daysAgo: DaysAgo): Correction[] => [
  {
    kind: "correction",
    id: "kr-07",
    student: "Fikri Maulana",
    className: "4B",
    receiptNumber: "TB-0821",
    before: 50_000,
    after: 5_000,
    reason: "Salah ketik nol, uang di amplop lima ribu.",
    requester: "Hana Prameswari",
    requestedByViewer: false,
    requestedAt: daysAgo(2),
    version: 1,
  },
];

const deduction = (
  sequence: number,
  account: ReturnType<typeof demoAccounts>[number],
  purposeName: string,
  amount: number,
  status: DeskStatus,
  requestedAt: string,
  requestedByViewer = false,
): DeskRequest => ({
  kind: "deduction",
  id: `demo-${sequence}`,
  studentId: account.studentId,
  accountId: account.accountId,
  student: account.name,
  className: account.className,
  amount,
  balance: account.balance,
  purpose: purposeName,
  sourceLabel: null,
  requester: treasurer,
  requestedByViewer,
  requestedAt,
  expiresAt: new Date(new Date(requestedAt).getTime() + 14 * 86_400_000).toISOString(),
  status,
  receiptNumber: status === "approved" ? receiptOf(sequence) : null,
  note: null,
  cancelReason: null,
  version: 1,
});

const initialDeductions = (
  byName: (name: string) => ReturnType<typeof demoAccounts>[number],
  purposeName: (id: string) => string,
  daysAgo: DaysAgo,
): DeskRequest[] => [
  deduction(232, byName("Salsa Ramadhani"), purposeName("kp-01"), 125_000, "pending", daysAgo(3)),
  deduction(231, byName("Fikri Maulana"), purposeName("kp-01"), 125_000, "pending", daysAgo(3)),
  deduction(228, byName("Bima Pratama"), purposeName("kp-03"), 75_000, "declined", daysAgo(5)),
];

const paymentItem = (item: Payment, held: number | null): ApprovalItem => ({
  ...item,
  kind: "payment",
  held,
  requestedByViewer: false,
  version: 1,
});

/** Everything the principal still decides, oldest first. */
function waiting({
  payments,
  purposes,
  corrections,
  purposeAskedAt,
}: {
  payments: Payment[];
  purposes: SavingsPurpose[];
  corrections: Correction[];
  purposeAskedAt: string;
}): ApprovalItem[] {
  const held = (id: string) => purposes.find((item) => item.id === id)?.held ?? null;
  return [
    ...payments
      .filter((item) => item.status === "pending")
      .map((item) => paymentItem(item, held(item.purposeId))),
    ...purposes.flatMap((item) =>
      item.pending
        ? [
            {
              kind: "purpose" as const,
              id: item.id,
              action: item.pending,
              name: item.name,
              maxAmount: item.maxAmount,
              uses: item.uses,
              held: item.held,
              requester: item.proposer,
              requestedByViewer: false,
              requestedAt: purposeAskedAt,
              version: item.version,
            },
          ]
        : [],
    ),
    ...corrections,
  ].toSorted((a, b) => a.requestedAt.localeCompare(b.requestedAt));
}

const newPayment = (
  sequence: number,
  input: Parameters<PurposePaymentRepository["create"]>[0],
  purposeName: string,
  at: Date,
): Payment => ({
  id: `bk-${String(sequence)}`,
  purposeId: input.purposeId,
  purpose: purposeName,
  amount: input.amount,
  sourceId: input.paidFromAccountId,
  sourceLabel: sources.find((item) => item.id === input.paidFromAccountId)?.label ?? null,
  recipient: input.recipient,
  reference: input.reference,
  requester: treasurer,
  requestedAt: at.toISOString(),
  status: "pending",
  rejection: null,
});

const settled = (item: Payment, approve: boolean, reason: string | null): Payment => ({
  ...item,
  status: approve ? "paid" : "rejected",
  rejection: reason,
});

const withClass = <T extends { className: string }>(account: T) => ({
  ...account,
  classId: account.className,
});

/** One unit's purposes, deductions, payments and corrections. They share state, so a decision shows everywhere. */
function unitState(now: () => Date) {
  const accounts = demoAccounts();
  const daysAgo = (days: number) => new Date(now().getTime() - days * 86_400_000).toISOString();
  let purposes = initialPurposes();
  let payments = initialPayments(daysAgo);
  let corrections = initialCorrections(daysAgo);
  const purposeById = (id: string) => {
    const found = purposes.find((item) => item.id === id);
    if (!found) throw problem(404, m.error_unexpected(), "not-found");
    return found;
  };
  const save = (id: string, patch: Partial<SavingsPurpose>) => {
    const next = { ...purposeById(id), ...patch, version: purposeById(id).version + 1 };
    purposes = purposes.map((item) => (item.id === id ? next : item));
    return next;
  };

  const byName = (name: string) => accounts.find((item) => item.name === name)!;
  const desk = deskRows({
    accounts,
    rows: initialDeductions(byName, (id) => purposeById(id).name, daysAgo),
    receiptNumber: (item) => receiptOf(Number(item.id.split("-")[1])),
    receiptLines,
    onApproved(item) {
      const found = purposes.find((entry) => entry.name === item.purpose);
      if (found) save(found.id, { uses: found.uses + 1, held: (found.held ?? 0) + item.amount });
    },
  });
  let sequence = 233;

  return {
    desk,
    deductionAccounts: (): DeductionAccount[] => accounts.map(withClass),
    purposes: () =>
      purposes.toSorted((a, b) => a.name.localeCompare(b.name, "id") || a.id.localeCompare(b.id)),
    payments: () => payments,
    deduct(input: CreateDeductionsInput) {
      const chosen = accounts
        .map(withClass)
        .filter((account) =>
          "classGroupId" in input
            ? account.classId === input.classGroupId
            : input.accountIds.includes(account.accountId),
        );
      const { charged, skipped, total } = previewDeductions(chosen, input.amount);
      const cap = purposeById(input.purposeId).maxAmount;
      if (!charged.length || input.amount <= 0 || (cap !== null && input.amount > cap))
        throw problem(422, m.error_unexpected(), "validation-failed");
      desk.add(
        charged.map((account) => {
          const created = deduction(
            sequence,
            byName(account.name),
            purposeById(input.purposeId).name,
            input.amount,
            "pending",
            now().toISOString(),
            true,
          );
          sequence += 1;
          return created;
        }),
      );
      return {
        count: charged.length,
        total,
        skipped: skipped.map((account) => ({
          name: account.name,
          reason: "account_frozen" as const,
        })),
      };
    },
    propose(name: string, maxAmount: number | null) {
      if (purposeNameError(name, purposes))
        throw problem(422, m.purpose_field_name_duplicate(), "purpose-name-taken");
      const created = purpose(`kp-${String(purposes.length + 1).padStart(2, "0")}`, name.trim(), {
        maxAmount,
        status: "proposed",
        pending: "activate",
        proposedByViewer: true,
      });
      purposes = [...purposes, created];
      return created;
    },
    requestChange: (id: string, action: "deactivate" | "reactivate") =>
      save(id, { pending: action, proposedByViewer: true }),
    pay(input: Parameters<PurposePaymentRepository["create"]>[0]) {
      payments = [
        newPayment(43 + payments.length, input, purposeById(input.purposeId).name, now()),
        ...payments,
      ];
    },
    approvals: () => waiting({ payments, purposes, corrections, purposeAskedAt: daysAgo(4) }),
    decide(item: ApprovalItem, approve: boolean, reason: string | null) {
      if (item.kind === "correction") {
        corrections = corrections.filter((entry) => entry.id !== item.id);
        return;
      }
      if (item.kind === "purpose") {
        const status = item.action === "deactivate" ? "deactivated" : "active";
        save(item.id, {
          pending: null,
          rejection: reason,
          ...(approve && { status }),
          ...(!approve && item.action === "activate" && { status: "rejected" }),
        });
        return;
      }
      const paid = payments.find((entry) => entry.id === item.id)!;
      const { held } = purposeById(paid.purposeId);
      if (approve && (held ?? 0) < paid.amount)
        throw problem(422, m.approval_payment_short(), "exceeds-payable");
      if (approve) save(paid.purposeId, { held: (held ?? 0) - paid.amount });
      payments = payments.map((entry) =>
        entry.id === item.id ? settled(entry, approve, reason) : entry,
      );
    },
  };
}

/** The demo's purposes, deductions, purpose payments and approvals, apart for each unit. */
export function demoSavingsRequests(now: () => Date = () => new Date()): {
  deductions: DeductionRepository;
  purposes: PurposeRepository;
  purposePayments: PurposePaymentRepository;
  approvals: ApprovalRepository;
} {
  const of = perUnit(() => unitState(now));
  return {
    deductions: {
      ...demoDeskPort((unit) => of(unit).desk),
      terms: async () => ({ maxAmount: null }),
      purposes: async (unit) =>
        of(unit)
          .purposes()
          .filter((item) => item.status === "active")
          .toSorted((a, b) => b.uses - a.uses),
      accounts: async (unit) => of(unit).deductionAccounts(),
      members: async (unit, classId) =>
        of(unit)
          .deductionAccounts()
          .filter((account) => account.classId === classId),
      create: async (input, headers) => of(unitIn(headers)).deduct(input),
    },
    purposes: {
      list: async (unit) => of(unit).purposes(),
      propose: async (input, headers) =>
        of(unitIn(headers)).propose(input.name, input.maxAmount ?? null),
      requestChange: async (id, action, headers) => of(unitIn(headers)).requestChange(id, action),
    },
    purposePayments: {
      list: async (unit) => of(unit).payments(),
      payable: async (unit) =>
        of(unit)
          .purposes()
          .flatMap((item) => (item.held ? [{ id: item.id, name: item.name, held: item.held }] : []))
          .toSorted((a, b) => b.held - a.held),
      sources: async () => sources,
      create: async (input, headers) => of(unitIn(headers)).pay(input),
    },
    approvals: {
      pending: async (unit, kinds) =>
        of(unit)
          .approvals()
          .filter((item) => kinds.includes(item.kind)),
      decide: async (item, decision, headers) =>
        of(unitIn(headers)).decide(
          item,
          decision.approve,
          decision.approve ? null : decision.reason,
        ),
    },
  };
}
