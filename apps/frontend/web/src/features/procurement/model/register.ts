import type {
  GoodsRegistration,
  GoodsCountCondition,
  SchoolPurchase,
  SchoolGoods,
  PurchaseLine,
  ProcurementStaff,
} from "@cendekia/api-client/procurement";
import { formatDate } from "@cendekia/i18n";

export function day(value: string) {
  return formatDate(new Date(value), { month: "short" });
}

export function estimated(lines: PurchaseLine[]) {
  let total = 0;
  const limit = 1_000_000_000_000;
  for (const { unitAmount, quantity } of lines) {
    if (
      !Number.isSafeInteger(quantity) ||
      !Number.isSafeInteger(unitAmount) ||
      quantity < 1 ||
      unitAmount < 0 ||
      unitAmount > Math.floor((limit - total) / quantity)
    )
      return undefined;
    total += quantity * unitAmount;
  }
  return total;
}

export function receiptLines(row: SchoolPurchase) {
  return row.request.lines.map((line, index) => {
    const accepted = row.deliveries
      .filter((d) => d.line === index + 1)
      .reduce((n, d) => n + d.accepted, 0);
    return { ...line, line: index + 1, accepted, open: line.quantity - accepted };
  });
}

export function goodsStatus(row: SchoolGoods, today: string) {
  const r = row.registration;
  if (row.retirement) return "retired";
  if (row.loan) return row.loan.dueOn < today ? "overdue" : "lent";
  if (r.consumable) return r.quantity <= r.minimum ? "low" : "available";
  if (!r.quantity) return "absent";
  return r.condition;
}

export function unchecked(row: SchoolGoods, today: string) {
  return !row.retirement && row.countedOn?.slice(0, 4) !== today.slice(0, 4);
}

export function staffName(staff: ProcurementStaff[], id: string) {
  return staff.find((s) => s.id === id)?.name;
}

export function labelCode(raw: string) {
  const code = raw.trim().toUpperCase();
  return /^[A-Z0-9][A-Z0-9./_-]{0,39}$/.test(code) ? code : undefined;
}

export function condition(raw: string): GoodsCountCondition {
  if (raw === "broken" || raw === "repair") return raw;
  return "good";
}

export function importedLines(text: string) {
  const lines = text
    .trim()
    .split(/\r?\n/)
    .map((row) => {
      const [item, quantity, price, ...extra] = row.split("\t");
      if (
        !item?.trim() ||
        item.trim().length > 120 ||
        extra.length ||
        !/^\d+$/.test(quantity ?? "") ||
        !/^\d+$/.test(price ?? "")
      )
        return undefined;
      return { item: item.trim(), quantity: Number(quantity), unitAmount: Number(price) };
    });
  const valid = lines
    .filter((l) => l !== undefined)
    .filter((l) => l.quantity > 0 && l.quantity <= 100000 && l.unitAmount > 0);
  return valid.length === lines.length && valid.length <= 30 && estimated(valid) !== undefined
    ? valid
    : undefined;
}

type RoomEntry = Omit<GoodsRegistration, "room" | "custodianId">;
function inventoryEntry(row: string, year: number, conditions: [string, string][]) {
  const [raw, item, source, when, fifth, sixth, ...extra] = row
    .split("\t")
    .map((part) => part.trim());
  const code = labelCode(raw ?? "");
  if (
    extra.length ||
    !code ||
    !item ||
    item.length > 120 ||
    !source ||
    source.length > 100 ||
    !when ||
    !/^\d{4}$/.test(when) ||
    Number(when) > year ||
    Number(when) < 1900 ||
    !fifth
  )
    return undefined;
  const state = stock(fifth, sixth, conditions);
  if (state) return { code, item, source, year: Number(when), ...state };
  return undefined;
}
function stock(fifth: string, sixth: string | undefined, conditions: [string, string][]) {
  const consumable = sixth !== undefined;
  const status = consumable
    ? "good"
    : conditions.find(([, label]) => label.toLowerCase() === fifth.toLowerCase())?.[0];
  if (
    !status ||
    (consumable &&
      ![fifth, sixth].every((s) => s !== undefined && /^\d+$/.test(s) && Number(s) <= 100000))
  )
    return undefined;
  return {
    consumable,
    condition: condition(status),
    quantity: consumable ? Number(fifth) : 1,
    minimum: consumable ? Number(sixth) : 0,
  };
}
export function roomEntries(
  text: string,
  year: number,
  registered: string[],
  labels: Record<GoodsCountCondition, string>,
): { bad: number } | { rows: RoomEntry[] } {
  const seen = new Set(registered);
  const rows: RoomEntry[] = [];
  const lines = text.trim().split(/\r?\n/);
  const conditions = Object.entries(labels);
  for (const [i, row] of lines.entries()) {
    const entry = inventoryEntry(row, year, conditions);
    if (i >= 30 || !entry?.condition || seen.has(entry.code)) return { bad: i + 1 };
    seen.add(entry.code);
    rows.push(entry);
  }
  return { rows };
}
