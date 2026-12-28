import type { CoopMovement } from "@cendekia/api-client/coop";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

export const movementNames: Record<CoopMovement["kind"], () => string> = {
  entry: m.cop_entry,
  regular: m.cop_regular,
  voluntary: m.cop_voluntary,
  withdrawal: m.cop_withdrawal,
  leaving: m.cop_leaving,
  goods: m.cps_goods,
  count: m.cps_count,
  sale: m.cop_sale,
  return: m.cop_return,
  expense: m.cps_expense,
  income: m.cps_income,
  fund_use: m.cps_fund_use,
  profit: m.cps_profit_given,
  handover: m.cnt_handover,
  from_bank: m.cps_from_bank,
  to_bank: m.cps_to_bank,
};

/** "Batik M × 2, Pulpen". */
export const goodsText = (lines: readonly { name: string; quantity: number }[]) =>
  lines
    .map(({ name, quantity }) => (quantity === 1 ? name : `${name} × ${formatNumber(quantity)}`))
    .join(", ");
