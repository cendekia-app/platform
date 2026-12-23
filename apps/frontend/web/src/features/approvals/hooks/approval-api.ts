import {
  approveDepositCorrection,
  approvePurposeChange,
  approvePurposePayment,
  listCustodyAccounts,
  listDeductionPurposes,
  listDepositCorrections,
  listPurposePayments,
  rejectDepositCorrection,
  rejectPurposeChange,
  rejectPurposePayment,
  type CustodyAccount,
  type DeductionPurpose,
  type DepositCorrection,
  type PurposePayment,
} from "@cendekia/api-client/finance";

import { json, ok, orNone } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";

import type {
  ApprovalItem,
  ApprovalKind,
  ApprovalRepository,
  CorrectionApproval,
  PaymentApproval,
  PurposeApproval,
} from "../model/approval-repository";

const readPurposes = (unit: string) =>
  readAll<DeductionPurpose>((page) => listDeductionPurposes(page, json(unit)));

async function purposes(unit: string): Promise<PurposeApproval[]> {
  return (await readPurposes(unit)).flatMap((row) =>
    row.pendingAction
      ? [
          {
            kind: "purpose" as const,
            id: row.id,
            action: row.pendingAction,
            name: row.name,
            maxAmount: row.maxAmount ?? null,
            uses: row.useCount,
            held: row.payableBalance ?? null,
            requester: row.proposedByName ?? null,
            requestedByViewer: row.proposedByYou ?? null,
            requestedAt: row.proposedAt,
            version: row.version,
          },
        ]
      : [],
  );
}

async function payments(unit: string): Promise<PaymentApproval[]> {
  const rows = await readAll<PurposePayment>((page) =>
    listPurposePayments({ status: "pending_approval", ...page }, json(unit)),
  );
  if (!rows.length) return [];
  const [names, cash] = await Promise.all([
    readPurposes(unit),
    orNone(readAll<CustodyAccount>((page) => listCustodyAccounts(page, json(unit)))),
  ]);
  const purposeOf = new Map(names.map((item) => [item.id, item]));
  const labels = new Map(cash.map((item) => [item.id, item.label]));
  return rows.map((row) => ({
    kind: "payment",
    id: row.id,
    purpose: purposeOf.get(row.purposeId)?.name ?? "",
    amount: row.amount,
    held: purposeOf.get(row.purposeId)?.payableBalance ?? null,
    sourceLabel: labels.get(row.paidFromAccountId) ?? null,
    recipient: row.recipient,
    reference: row.reference,
    requester: row.requestedByName ?? null,
    requestedByViewer: row.requestedByYou ?? null,
    requestedAt: row.requestedAt,
    version: row.version,
  }));
}

async function corrections(unit: string): Promise<CorrectionApproval[]> {
  const rows = await readAll<DepositCorrection>((page) =>
    listDepositCorrections({ status: "pending", ...page }, json(unit)),
  );
  return rows.map((row) => ({
    kind: "correction",
    id: row.id,
    student: row.studentName ?? null,
    className: row.className ?? null,
    receiptNumber: row.originalReceiptNumber ?? null,
    before: row.originalAmount,
    after: row.correctedAmount ?? null,
    reason: row.reason,
    requester: row.requestedByName ?? null,
    requestedByViewer: row.requestedByYou ?? null,
    requestedAt: row.requestedAt,
    version: row.version,
  }));
}

const readers: Record<ApprovalKind, (unit: string) => Promise<ApprovalItem[]>> = {
  payment: payments,
  purpose: purposes,
  correction: corrections,
};

const writers = {
  payment: { approve: approvePurposePayment, reject: rejectPurposePayment },
  purpose: { approve: approvePurposeChange, reject: rejectPurposeChange },
  correction: { approve: approveDepositCorrection, reject: rejectDepositCorrection },
} as const;

export const approvalApi: ApprovalRepository = {
  async pending(unit, kinds) {
    const lists = await Promise.all(kinds.map((kind) => readers[kind](unit)));
    return lists.flat().toSorted((a, b) => a.requestedAt.localeCompare(b.requestedAt));
  },
  async decide(item, decision, headers) {
    const { approve, reject } = writers[item.kind];
    await ok<unknown>(
      decision.approve
        ? approve(item.id, { headers })
        : reject(item.id, { reason: decision.reason }, { headers }),
    );
  },
};
