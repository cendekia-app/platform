import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ArrowsLeftRightIcon, BankIcon, TagIcon } from "@phosphor-icons/react";

import type { ApprovalItem } from "../model/approval-repository";

const purposeTitle = {
  activate: m.approval_purpose_activate,
  deactivate: m.approval_purpose_deactivate,
  reactivate: m.approval_purpose_reactivate,
} as const;

const purposeDone = {
  activate: m.approval_done_purpose_on,
  deactivate: m.approval_done_purpose_off,
  reactivate: m.approval_done_purpose_on,
} as const;

export const kindMeta = {
  payment: { label: m.approvals_tab_payments, icon: BankIcon },
  purpose: { label: m.approvals_tab_purposes, icon: TagIcon },
  correction: { label: m.approval_kind_correction, icon: ArrowsLeftRightIcon },
} as const;

/** The decision in one line, as the queue and the detail name it. */
export function itemTitle(item: ApprovalItem): string {
  if (item.kind === "payment") return m.approval_payment_title({ recipient: item.recipient });
  if (item.kind === "purpose") return purposeTitle[item.action]({ name: item.name });
  return item.student
    ? m.approval_correction_title({ student: item.student })
    : m.approval_correction_untitled();
}

export const itemAmount = (item: ApprovalItem): number | null => {
  if (item.kind === "payment") return item.amount;
  return item.kind === "correction" ? item.before : null;
};

/** What the decision just did, in the words of the money or the list it changed. */
export function decidedText(item: ApprovalItem, approved: boolean): string {
  if (!approved) return m.approval_done_rejected();
  if (item.kind === "payment")
    return m.approval_done_payment({
      amount: formatRupiah(item.amount),
      recipient: item.recipient,
    });
  if (item.kind === "purpose") return purposeDone[item.action]({ name: item.name });
  return item.after === null ? m.approval_done_cancelled() : m.approval_done_corrected();
}
