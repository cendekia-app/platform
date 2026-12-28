import type {
  PayComponent,
  PayJournalEntry,
  PayRunSummary,
  PayTerms,
} from "@cendekia/api-client/payroll";
import { formatDate, formatMonthYear, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

export const kinds = ["fixed", "variable", "lesson", "deduction", "zakat"] as const;
export const kindLabel: Record<PayComponent["kind"], () => string> = {
  fixed: m.pay_kind_fixed,
  variable: m.pay_kind_variable,
  lesson: m.pay_kind_lesson,
  deduction: m.pay_kind_deduction,
  zakat: m.pay_kind_zakat,
};

export const stateLabel: Record<PayRunSummary["state"], () => string> = {
  draft: m.pay_state_draft,
  submitted: m.pay_state_submitted,
  approved: m.pay_state_approved,
  paid: m.pay_state_paid,
  void: m.pay_state_void,
};
export const stateTone: Record<PayRunSummary["state"], BadgeTone> = {
  draft: "neutral",
  submitted: "warning",
  approved: "info",
  paid: "success",
  void: "neutral",
};

export const accountLabel: Record<PayJournalEntry["account"], () => string> = {
  pay: m.pay_account_pay,
  employer_contributions: m.pay_account_employer,
  net_pay: m.pay_account_net,
  income_tax: m.pay_account_tax,
  health: m.pay_account_health,
  work: m.pay_account_work,
  deductions: m.pay_account_deductions,
  zakat: m.pay_account_zakat,
};

export const taxStatuses = [
  "TK/0",
  "TK/1",
  "TK/2",
  "TK/3",
  "K/0",
  "K/1",
  "K/2",
  "K/3",
] as const satisfies readonly PayTerms["taxStatus"][];
/** "K/2, menikah dengan 2 tanggungan": the code of the tax office, and what it means. */
export function taxStatusLabel(status: PayTerms["taxStatus"]) {
  const [married, count] = status.split("/");
  const values = { code: status, count: count ?? "0" };
  return married === "K" ? m.pay_status_married(values) : m.pay_status_single(values);
}

export const day = (iso: string) => formatDate(new Date(iso));
export const monthName = (month: string) =>
  formatMonthYear(new Date(`${month}-01T00:00:00Z`), { timeZone: "UTC" });
/** Rates come in hundredths of a percent: 24 is 0,24%. */
export const percent = (rate: number) => `${formatNumber(rate / 100)}%`;
/** "+Rp 200.000" or "-Rp 50.000", and a dash without a change. */
export function change(amount: number) {
  if (amount === 0) return "–";
  return `${amount > 0 ? "+" : "-"}${formatRupiah(Math.abs(amount))}`;
}
