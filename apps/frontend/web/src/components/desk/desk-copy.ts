import { m } from "@cendekia/i18n/messages";

import type { DeskKind } from "./desk-request";

/** The words that differ between a withdrawal, which hands over cash, and a deduction, which only moves the balance. */
const copy = {
  withdrawal: {
    title: m.withdrawal_sheet_title,
    filter: m.withdrawal_filter_label,
    search: m.withdrawal_search_placeholder,
    detail: m.withdrawal_col_source,
    approved: m.withdrawal_done_paid,
    nextApproved: m.withdrawal_next_paid,
    nextDeclined: m.withdrawal_next_declined,
    nextCancelled: m.withdrawal_next_cancelled,
    nextExpired: m.withdrawal_next_expired,
    unknown: m.withdrawal_unknown_body,
    cancel: m.withdrawal_cancel_confirm,
    file: "bukti-penarikan",
  },
  deduction: {
    title: m.deduction_sheet_title,
    filter: m.deduction_filter_label,
    search: m.deduction_search_placeholder,
    detail: m.deduction_col_purpose,
    approved: m.deduction_done_approved,
    nextApproved: m.deduction_next_approved,
    nextDeclined: m.deduction_next_unchanged,
    nextCancelled: m.deduction_next_unchanged,
    nextExpired: m.deduction_next_expired,
    unknown: m.deduction_unknown_body,
    cancel: m.deduction_cancel_confirm,
    file: "bukti-potongan",
  },
} as const;

export const deskCopy = (kind: DeskKind) => copy[kind];
