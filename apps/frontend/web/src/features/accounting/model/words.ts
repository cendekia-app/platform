import type {
  BookAccount,
  BookAccountLine,
  CashFlowLineFlow,
} from "@cendekia/api-client/accounting";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

/** The captions of the statements, in the order in which they appear there. */
export const lineLabel: Record<BookAccountLine, () => string> = {
  cash: m.acc_line_cash,
  receivable: m.acc_line_receivable,
  short_investment: m.acc_line_short_investment,
  other_current: m.acc_line_other_current,
  investment: m.acc_line_investment,
  fixed: m.acc_line_fixed,
  payable: m.acc_line_payable,
  deferred: m.acc_line_deferred,
  savings: m.acc_line_savings,
  long_payable: m.acc_line_long_payable,
  benefits: m.acc_line_benefits,
  opening: m.acc_line_opening,
  release: m.acc_line_release,
  donation: m.acc_line_donation,
  service: m.acc_line_service,
  investment_income: m.acc_line_investment_income,
  other_income: m.acc_line_other_income,
  from_units: m.acc_line_from_units,
  salaries: m.acc_line_salaries,
  professional: m.acc_line_professional,
  administrative: m.acc_line_administrative,
  depreciation: m.acc_line_depreciation,
  interest: m.acc_line_interest,
  other_expense: m.acc_line_other_expense,
  to_units: m.acc_line_to_units,
};
export const lines = Object.keys(lineLabel) as BookAccountLine[];

export const flowLabel: Record<CashFlowLineFlow, () => string> = {
  donors: m.acc_flow_donors,
  pupils: m.acc_flow_pupils,
  returns: m.acc_flow_returns,
  other: m.acc_flow_other,
  staff: m.acc_flow_staff,
  suppliers: m.acc_flow_suppliers,
  interest: m.acc_flow_interest,
  savings: m.acc_flow_savings,
  assets: m.acc_flow_assets,
  investments: m.acc_flow_investments,
  loans: m.acc_flow_loans,
  units: m.acc_flow_units,
};

export const kindLabel: Record<BookAccount["kind"], () => string> = {
  asset: m.acc_kind_asset,
  liability: m.acc_kind_liability,
  equity: m.acc_kind_equity,
  income: m.acc_kind_income,
  expense: m.acc_kind_expense,
};

const sources: Record<string, () => string> = {
  "finance.fee_invoice": m.acc_source_fee_invoice,
  "finance.fee_payment": m.acc_source_fee_payment,
  "finance.fee_opening_arrear": m.acc_source_fee_opening_arrear,
  "finance.fee_contribution": m.acc_source_fee_contribution,
  "finance.fee_credit": m.acc_source_fee_credit,
  "finance.fee_reallocation": m.acc_source_fee_reallocation,
  "finance.fee_refund": m.acc_source_fee_refund,
  "finance.gateway_capture": m.acc_source_gateway_capture,
  "finance.gateway_application": m.acc_source_gateway_application,
  "finance.gateway_settlement": m.acc_source_gateway_settlement,
  "finance.gateway_refund": m.acc_source_gateway_refund,
  "finance.fee_handover": m.acc_source_fee_handover,
  "finance.fee_deposit": m.acc_source_fee_deposit,
  "finance.collective_deposit": m.acc_source_savings_deposit,
  "finance.teller_deposit": m.acc_source_savings_deposit,
  "finance.deposit_correction": m.acc_source_deposit_correction,
  "finance.deposit_credit": m.acc_source_deposit_credit,
  "finance.handover": m.acc_source_handover,
  "finance.handover_correction": m.acc_source_handover,
  "finance.cash_transfer": m.acc_source_cash_transfer,
  "finance.shortage_settlement": m.acc_source_shortage,
  "finance.day_close_difference": m.acc_source_shortage,
  "finance.withdrawal": m.acc_source_withdrawal,
  "finance.deduction": m.acc_source_deduction,
  "finance.payout": m.acc_source_payout,
  "finance.migration": m.acc_source_migration,
};
/** What finance did. Finance may learn to do more before this list does. */
export const sourceLabel = (source: string) => (sources[source] ?? m.acc_source_unknown)();

/** Amounts in statements and ledgers: grouped, without "Rp", a negative one in brackets. */
export const plain = (amount: number) =>
  amount < 0 ? `(${formatNumber(-amount)})` : formatNumber(amount);
