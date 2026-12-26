import type { FeeStatementCredit } from "@cendekia/api-client/finance";

export const statementHeader = "rekening,tanggal,referensi,jumlah";
export const statementBytes = 64 * 1024;
export const referencePattern = "[A-Za-z0-9][A-Za-z0-9_\\-]{3,63}";
const reference = new RegExp(`^${referencePattern}$`);
type Result = { lines: FeeStatementCredit[] } | { problem: "header" | "size" | "row"; row: number };

function validDay(day: string) {
  if (!/^\d{4}-\d\d-\d\d$/.test(day) || day.startsWith("0000")) return false;
  const date = new Date(`${day}T00:00:00Z`);
  return Number.isFinite(date.getTime()) && date.toISOString().slice(0, 10) === day;
}

/** A header and four plain values. Reject extra columns before any payer text can leave the device. */
export function readStatement(text: string): Result {
  const [header, ...rows] = text
    .replace(/^\uFEFF/, "")
    .replace(/\r?\n$/, "")
    .split(/\r?\n/);
  if (header !== statementHeader) return { problem: "header", row: 1 };
  if (!rows.length || rows.length > 200) return { problem: "size", row: 0 };
  const lines: FeeStatementCredit[] = [];
  for (const [index, raw] of rows.entries()) {
    const parts = raw.split(",");
    const [accountLast4 = "", receivedOn = "", ref = "", amount = ""] = parts;
    if (
      parts.length !== 4 ||
      !/^\d{4}$/.test(accountLast4) ||
      !validDay(receivedOn) ||
      !reference.test(ref) ||
      !/^[1-9]\d{0,8}$/.test(amount) ||
      Number(amount) > 100_000_000
    ) {
      return { problem: "row", row: index + 2 };
    }
    lines.push({ accountLast4, receivedOn, reference: ref, amount: Number(amount) });
  }
  return { lines };
}
