/**
 * Pure logic behind DataGrid and FilterBuilder: sorting, filter rules, column summaries and the saved column
 * preferences. Free of React, so the export of "Tampilan ini" reads the same rows the grid shows.
 */

export type CellValue = string | number | boolean | null | undefined;
export type Sort = { id: string; dir: "asc" | "desc" } | null;

export type FieldKind = "text" | "number" | "option" | "date";
export type FilterField = {
  id: string;
  label: string;
  kind: FieldKind;
  options?: { value: string; label: string }[];
};

/** A choice is "is", text is "contains", numbers and dates are a range; one rule per field. */
export type FilterRule = {
  id: string;
  field: string;
  op: "is" | "contains" | "between";
  value: string;
  value2?: string;
};

const collator = new Intl.Collator("id-ID", { numeric: true, sensitivity: "base" });
const isEmpty = (v: CellValue) => v == null || v === "";

/** Compares two cells: empties last, numbers numerically, text with Indonesian collation. */
export function compareCells(a: CellValue, b: CellValue): number {
  if (isEmpty(a) || isEmpty(b)) return isEmpty(a) === isEmpty(b) ? 0 : isEmpty(a) ? 1 : -1;
  if (typeof a === "number" && typeof b === "number") return a - b;
  return collator.compare(String(a), String(b));
}

/** A stable sort that keeps empty cells last in either direction. */
export function sortRows<T>(rows: T[], sort: Sort, value: (row: T, id: string) => CellValue): T[] {
  if (!sort) return rows;
  const sign = sort.dir === "asc" ? 1 : -1;
  return rows
    .map((row, i) => ({ row, i, v: value(row, sort.id) }))
    .toSorted((x, y) => {
      const order = compareCells(x.v, y.v);
      return (isEmpty(x.v) || isEmpty(y.v) ? order : sign * order) || x.i - y.i;
    })
    .map((x) => x.row);
}

/** Header click cycle: unsorted, ascending, descending, back to unsorted. */
export function nextSort(sort: Sort, id: string): Sort {
  if (!sort || sort.id !== id) return { id, dir: "asc" };
  return sort.dir === "asc" ? { id, dir: "desc" } : null;
}

/** True when `v` passes `rule`; a range compares numbers as numbers and ISO dates as text. */
export function matchesRule(v: CellValue, rule: FilterRule, kind: FieldKind): boolean {
  if (rule.op === "between") {
    if (isEmpty(v)) return false;
    const num = kind === "number";
    const at = num ? Number(v) : String(v);
    const from = rule.value === "" ? null : num ? Number(rule.value) : rule.value;
    const to = !rule.value2 ? null : num ? Number(rule.value2) : rule.value2;
    return (from === null || at >= from) && (to === null || at <= to);
  }
  const s = String(v ?? "").toLocaleLowerCase("id-ID");
  const q = rule.value.toLocaleLowerCase("id-ID");
  return rule.op === "contains" ? s.includes(q) : s === q;
}

/** Keeps rows that pass every rule (AND). Rules on unknown fields are ignored. */
export function applyRules<T>(
  rows: T[],
  rules: FilterRule[],
  fields: FilterField[],
  value: (row: T, id: string) => CellValue,
): T[] {
  const live = rules.flatMap((r) => {
    const field = fields.find((f) => f.id === r.field);
    return field ? [{ r, kind: field.kind }] : [];
  });
  if (!live.length) return rows;
  return rows.filter((row) =>
    live.every(({ r, kind }) => matchesRule(value(row, r.field), r, kind)),
  );
}

/** The value part of a rule's chip: the option's label, the text, or "60–75" for a range. */
export function describeRule(rule: FilterRule, field: FilterField): string {
  if (rule.op === "between") return `${rule.value || "…"}–${rule.value2 || "…"}`;
  return field.options?.find((o) => o.value === rule.value)?.label ?? rule.value;
}

export type Summary = "sum" | "avg" | "count" | "min" | "max";

export function summarize(values: CellValue[], kind: Summary): number {
  if (kind === "count") return values.filter((v) => !isEmpty(v)).length;
  const nums = values.filter((v): v is number => typeof v === "number");
  if (!nums.length) return 0;
  if (kind === "min") return Math.min(...nums);
  if (kind === "max") return Math.max(...nums);
  const sum = nums.reduce((a, b) => a + b, 0);
  return kind === "sum" ? sum : sum / nums.length;
}

export type Density = "comfortable" | "compact";
export type GridPrefs = { hidden: string[]; density: Density };

/** Column and density choices per list, kept on this device only. */
export function loadPrefs(key: string | undefined, fallback: GridPrefs): GridPrefs {
  if (!key) return fallback;
  try {
    const raw = localStorage.getItem(`cendekia-grid:${key}`);
    if (!raw) return fallback;
    const p = JSON.parse(raw) as Partial<GridPrefs>;
    return {
      hidden: Array.isArray(p.hidden) ? p.hidden : fallback.hidden,
      density: p.density === "compact" ? "compact" : "comfortable",
    };
  } catch {
    return fallback;
  }
}

export function savePrefs(key: string | undefined, prefs: GridPrefs) {
  if (!key) return;
  try {
    localStorage.setItem(`cendekia-grid:${key}`, JSON.stringify(prefs));
  } catch {
    // Storage full or blocked: the choice lives for this visit only.
  }
}
