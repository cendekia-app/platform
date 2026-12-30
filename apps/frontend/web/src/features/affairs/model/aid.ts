import type { AidProgress, AidRecord } from "@cendekia/api-client/affairs";
import { m } from "@cendekia/i18n/messages";

export type Stage = "proposed" | "awarded" | "active" | "received" | "declined";

/** Where a record is stuck. It reads the days somebody reported and guesses none. */
export function stageOf({ decision, activeOn, receivedOn }: AidProgress): Stage {
  if (decision === "declined") return "declined";
  if (receivedOn) return "received";
  if (decision === "pending") return "proposed";
  return activeOn ? "active" : "awarded";
}

export const stages: Record<Stage, () => string> = {
  proposed: m.aff_aid_stage_proposed,
  awarded: m.aff_aid_stage_awarded,
  active: m.aff_aid_stage_active,
  received: m.aff_aid_stage_received,
  declined: m.aff_aid_stage_declined,
};

export const sources = {
  kemendikdasmen: m.aff_aid_kemendikdasmen,
  kemenag: m.aff_aid_kemenag,
};

/** Permendikdasmen 11/2026 article 9: from five until before 22 years old. The limit does not bind a pupil with a disability. */
export function outsideAge(birthDate: string, on: string) {
  const birthday = (age: number) => `${Number(birthDate.slice(0, 4)) + age}${birthDate.slice(4)}`;
  return on < birthday(5) || on >= birthday(22);
}

export type Pasted = { nisn: string; amount: number | undefined };

const cellsOf = (line: string) => {
  const by = line.includes("\t") ? "\t" : line.includes(";") ? ";" : ",";
  return line.split(by).map((cell) => cell.trim().replace(/^"(.*)"$/, "$1"));
};

/** "Rp450.000" or "450000,00" as whole rupiah; anything else is not an amount. */
function rupiahIn(cell: string) {
  const digits = cell.replace(/^rp\.?/i, "").trim();
  if (!/^(\d+|\d{1,3}(\.\d{3})+)(,00)?$/.test(digits)) return undefined;
  const amount = Number(digits.replace(/,00$/, "").replaceAll(".", ""));
  return Number.isSafeInteger(amount) && amount > 0 ? amount : undefined;
}

/** Rows of an official result with the columns NISN and Nominal; undefined without that header. */
export function readResult(text: string): Pasted[] | undefined {
  const [head = [], ...lines] = text
    .replaceAll("\r", "")
    .replace(/^\uFEFF/, "")
    .split("\n")
    .filter((line) => line.trim())
    .map(cellsOf);
  const nisn = head.findIndex((cell) => /^nisn$/i.test(cell));
  const amount = head.findIndex((cell) => /^nominal$/i.test(cell));
  if (nisn < 0 || amount < 0) return undefined;
  return lines.map((cells) => ({
    nisn: cells[nisn] ?? "",
    amount: rupiahIn(cells[amount] ?? ""),
  }));
}

export type Refusal = "nisn" | "amount" | "twice" | "unmatched" | "several" | "decided" | "early";

/** One source and period, and the day of its decision. */
export type Batch = { source: AidRecord["source"]; period: string; decidedOn: string };

export type Match = Pasted & { record?: AidRecord; refusal?: Refusal };

/** What each pasted row would do. A row is matched only by its exact NISN inside one source and period. */
export function matchResult(
  rows: readonly Pasted[],
  records: readonly AidRecord[],
  { source, period, decidedOn }: Batch,
): Match[] {
  const times = new Map<string, number>();
  for (const { nisn } of rows) times.set(nisn, (times.get(nisn) ?? 0) + 1);
  const batch = records.filter((one) => one.source === source && one.period === period);
  return rows.map((row) => {
    if (!/^\d{10}$/.test(row.nisn)) return { ...row, refusal: "nisn" };
    if ((times.get(row.nisn) ?? 0) > 1) return { ...row, refusal: "twice" };
    const [record, other] = batch.filter((one) => one.nisn === row.nisn);
    if (!record) return { ...row, refusal: "unmatched" };
    if (other) return { ...row, refusal: "several" };
    if (row.amount === undefined) return { ...row, record, refusal: "amount" };
    if (record.decision !== "pending") return { ...row, record, refusal: "decided" };
    if (decidedOn < record.proposedOn) return { ...row, record, refusal: "early" };
    return { ...row, record };
  });
}

export const refusals: Record<Refusal, () => string> = {
  nisn: m.aff_aid_bad_nisn,
  amount: m.aff_aid_bad_amount,
  twice: m.aff_aid_bad_twice,
  unmatched: m.aff_aid_bad_unmatched,
  several: m.aff_aid_bad_several,
  decided: m.aff_aid_bad_decided,
  early: m.aff_aid_bad_early,
};

/** The days and amount of a record, as a save sends them. */
export const progressOf = (one: AidRecord): AidProgress => ({
  ground: one.ground,
  proposedOn: one.proposedOn,
  decision: one.decision,
  ...(one.decidedOn ? { decidedOn: one.decidedOn } : {}),
  ...(one.amount ? { amount: one.amount } : {}),
  ...(one.activeOn ? { activeOn: one.activeOn } : {}),
  ...(one.receivedOn ? { receivedOn: one.receivedOn } : {}),
});
