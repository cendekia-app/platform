import {
  createPurposePayment,
  listCustodyAccounts,
  listDeductionPurposes,
  listPurposePayments,
  type CustodyAccount,
  type DeductionPurpose,
  type PurposePayment as PaymentRow,
} from "@cendekia/api-client/finance";

import { json, ok, orNone } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";

import type { PaymentStatus, PurposePaymentRepository } from "../model/purpose-payment-repository";

const statuses: Record<PaymentRow["status"], PaymentStatus> = {
  pending_approval: "pending",
  paid: "paid",
  rejected: "rejected",
};

const purposes = (unit: string) =>
  readAll<DeductionPurpose>((page) => listDeductionPurposes(page, json(unit)));
const accounts = (unit: string) =>
  readAll<CustodyAccount>((page) => listCustodyAccounts(page, json(unit)));

export const purposePaymentApi: PurposePaymentRepository = {
  async list(unit) {
    const [rows, names, cash] = await Promise.all([
      readAll<PaymentRow>((page) => listPurposePayments(page, json(unit))),
      purposes(unit),
      orNone(accounts(unit)),
    ]);
    const purposeOf = new Map(names.map((item) => [item.id, item.name]));
    const labels = new Map(cash.map((item) => [item.id, item.label]));
    return rows.map((row) => ({
      id: row.id,
      purposeId: row.purposeId,
      purpose: purposeOf.get(row.purposeId) ?? "",
      amount: row.amount,
      sourceLabel: labels.get(row.paidFromAccountId) ?? null,
      recipient: row.recipient,
      reference: row.reference,
      requester: row.requestedByName ?? null,
      requestedAt: row.requestedAt,
      status: statuses[row.status],
      rejection: row.decisionReason ?? null,
    }));
  },
  async payable(unit) {
    return (await purposes(unit))
      .flatMap((item) =>
        item.payableBalance ? [{ id: item.id, name: item.name, held: item.payableBalance }] : [],
      )
      .toSorted((a, b) => b.held - a.held);
  },
  async sources(unit) {
    return (await accounts(unit))
      .filter((item) => item.status === "active" && (item.kind === "safe" || item.kind === "bank"))
      .map((item) => ({ id: item.id, label: item.label }));
  },
  async create(input, headers) {
    await ok<PaymentRow>(createPurposePayment(input, { headers }));
  },
};
