/** "1.250.000" and "12,5": dots between thousands, a comma before decimals. */
export function formatNumber(n: number, maximumFractionDigits = 2): string {
  return new Intl.NumberFormat("id-ID", { maximumFractionDigits }).format(n);
}
