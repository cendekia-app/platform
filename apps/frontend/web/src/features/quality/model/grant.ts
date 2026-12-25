import type {
  Grant,
  GrantHead,
  GrantItem,
  GrantItemForm,
  GrantLimit,
  GrantRecord,
  GrantReport,
} from "@cendekia/api-client/quality";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { getLocale } from "@cendekia/i18n/runtime";

import type { ExportTable } from "~/lib/spreadsheet";

export const grantName = ({ title, year }: Pick<GrantHead, "title" | "year">) => `${title} ${year}`;

/** The grant a page opens with: the one asked for, else the newest one that is not for a year to come. */
export function openingGrant(
  grants: readonly GrantHead[],
  wanted: string | null,
  today: string,
): GrantHead | undefined {
  const now = Number(today.slice(0, 4));
  return (
    grants.find(({ id }) => id === wanted) ?? grants.find(({ year }) => year <= now) ?? grants[0]
  );
}

export const money = ({ granted, carried }: Pick<GrantHead, "granted" | "carried">) =>
  granted + carried;

export const monthName = (month: number, style: "short" | "long" = "long") =>
  new Intl.DateTimeFormat(getLocale(), { month: style, timeZone: "UTC" }).format(
    Date.UTC(2026, month - 1, 1),
  );

function monthsText({ firstMonth, lastMonth }: Pick<GrantItem, "firstMonth" | "lastMonth">) {
  return firstMonth === lastMonth
    ? monthName(firstMonth)
    : `${monthName(firstMonth, "short")}–${monthName(lastMonth, "short")}`;
}

export const itemTotal = (i: Pick<GrantItem, "quantity" | "price" | "firstMonth" | "lastMonth">) =>
  i.quantity * i.price * Math.max(0, i.lastMonth - i.firstMonth + 1);

/** How the total of an item came about. */
export function itemSum(item: GrantItem) {
  const { quantity, unit } = item;
  const price = formatRupiah(item.price);
  const count = item.lastMonth - item.firstMonth + 1;
  const months = monthsText(item);
  return count === 1
    ? m.bos_item_sum({ quantity, unit, price, months })
    : m.bos_item_sum_months({ quantity, unit, price, count, months });
}

/** The items under what they are for, in the order of the regulation. */
export function byComponent({ components, items }: Pick<Grant, "components" | "items">) {
  return components.flatMap((component) => {
    const own = items.filter((item) => item.component === component.code);
    if (own.length === 0) return [];
    return [
      {
        component,
        items: own,
        total: own.reduce((sum, item) => sum + item.total, 0),
        spent: own.reduce((sum, item) => sum + item.spent, 0),
      },
    ];
  });
}

/** An item as the server takes it back, without what it calculated. */
const formOf = ({ total: _total, spent: _spent, used: _used, ...form }: GrantItem): GrantItemForm =>
  form;

export const planWith = (items: readonly GrantItem[], one: GrantItemForm): GrantItemForm[] =>
  one.id ? items.map((i) => (i.id === one.id ? one : formOf(i))) : [...items.map(formOf), one];

export const planWithout = (items: readonly GrantItem[], id: string): GrantItemForm[] =>
  items.filter((i) => i.id !== id).map(formOf);

const useNames = { books: m.bos_use_books, upkeep: m.bos_use_upkeep, honor: m.bos_use_honor };

/** A limit in words with the amount that is missing, too much or still free (UX-002). */
export function limitText(limit: GrantLimit, measure: "planned" | "spent") {
  const { atLeast, percent, bound } = limit;
  const amount = limit[measure];
  const gap = formatRupiah(Math.abs(bound - amount));
  const words = { amount: gap, bound: formatRupiah(bound), percent };
  const broken = atLeast ? amount < bound : amount > bound;
  return {
    name: useNames[limit.use](),
    amount,
    broken,
    share: bound > 0 ? Math.min(100, Math.round((amount / bound) * 100)) : 0,
    text: atLeast
      ? broken
        ? m.bos_least_short(words)
        : m.bos_least_met(words)
      : broken
        ? m.bos_most_over(words)
        : m.bos_most_room(words),
  };
}

const day = (iso: string) => formatDate(new Date(iso));

/** What a report costs or asks today. */
export function reportState({ stage, dueOn, sentOn, cut, lost, toSpend }: GrantReport) {
  const title = stage === "half" ? m.bos_report_half() : m.bos_report_year();
  const penalty = lost
    ? m.bos_report_lost()
    : cut > 0
      ? sentOn
        ? m.bos_report_was_cut({ percent: cut })
        : m.bos_report_cut({ percent: cut })
      : undefined;
  return {
    title,
    when: sentOn
      ? m.bos_report_sent({ date: day(sentOn) })
      : m.bos_report_due({ date: day(dueOn) }),
    warning:
      penalty ?? (toSpend > 0 ? m.bos_report_spend({ amount: formatRupiah(toSpend) }) : undefined),
    done: !!sentOn,
  };
}

/** What a line of the cash book says it was for. */
export function recordName(record: GrantRecord, items: readonly GrantItem[]) {
  if (record.itemId) return items.find(({ id }) => id === record.itemId)?.name ?? "–";
  return record.stage ? m.bos_income_stage({ stage: record.stage }) : m.bos_income_name();
}

export const recordMark = ({ reverses, reversedBy }: GrantRecord) =>
  reverses ? m.bos_record_cancels() : reversedBy ? m.bos_record_cancelled() : undefined;

/** Money in is positive, spending negative; a cancelling record turns the sign. */
export const moved = ({ itemId, amount }: GrantRecord) => (itemId ? -amount : amount);

/** The columns ARKAS asks for, in its order (FR-036). */
export const planTable = (grant: Grant): ExportTable => ({
  header: [
    m.bos_component_name(),
    m.bos_name(),
    m.bos_quantity(),
    m.bos_unit(),
    m.bos_price(),
    m.bos_from_month(),
    m.bos_to_month(),
    m.bos_total(),
  ],
  rows: byComponent(grant).flatMap(({ component, items }) =>
    items.map((i) => [
      component.name,
      i.name,
      i.quantity,
      i.unit,
      i.price,
      monthName(i.firstMonth),
      monthName(i.lastMonth),
      i.total,
    ]),
  ),
});

export const bookTable = (grant: Grant): ExportTable => ({
  header: [
    m.acc_day(),
    m.acc_proof(),
    m.acc_memo(),
    m.bos_component_name(),
    m.bos_party(),
    m.bos_paid_by(),
    m.bos_in(),
    m.bos_out(),
    m.acc_balance(),
  ],
  rows: grant.records.map((r) => {
    const item = grant.items.find(({ id }) => id === r.itemId);
    const mark = recordMark(r);
    return [
      r.day,
      r.proof,
      [recordName(r, grant.items), mark && `(${mark})`].filter(Boolean).join(" "),
      grant.components.find(({ code }) => code === item?.component)?.name ?? "",
      r.party,
      r.itemId ? (r.cash ? m.bos_cash() : m.bos_bank()) : "",
      r.itemId ? 0 : r.amount,
      r.itemId ? r.amount : 0,
      r.balance,
    ];
  }),
  text: [1],
});

/** A record stands on a day of the grant's year that has come. */
export function recordDays({ year, today }: Pick<Grant, "year" | "today">) {
  const end = `${year}-12-31`;
  const max = today < end ? today : end;
  return { min: `${year}-01-01`, max, start: max };
}

/** Whether an amount fits what is left of the item and of the money. The server checks it again. */
export function spendingRoom(grant: Pick<Grant, "totals">, item: GrantItem, amount: number) {
  const left = item.total - item.spent;
  if (amount > left) return { fits: false, text: m.bos_after_over({ amount: formatRupiah(left) }) };
  if (amount > grant.totals.left)
    return { fits: false, text: m.bos_after_short({ amount: formatRupiah(grant.totals.left) }) };
  return { fits: true, text: m.bos_after({ amount: formatRupiah(left - amount) }) };
}

/** The payment that most likely came in now. */
export function nextStage({ programme, records }: Pick<Grant, "programme" | "records">) {
  if (programme !== "regular") return "0";
  return records.some(({ stage, reversedBy, reverses }) => stage === 1 && !reversedBy && !reverses)
    ? "2"
    : "1";
}
