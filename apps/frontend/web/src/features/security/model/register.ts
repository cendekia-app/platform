import type { GateBook, GateEntry, GateRow } from "@cendekia/api-client/security";
import { formatTime } from "@cendekia/i18n";

export type Section = "visits" | "duties" | "leaves" | "incidents";
export type NewEntry = "duty" | "leave" | "visit" | "incident";
export type CloseEntry = "cancel" | "revoke" | "collect" | "finish" | "resolve";
export type Action = NewEntry | CloseEntry;
export type Grants = Record<Action | "pickup", boolean>;

export function minute(clock: string) {
  const [hours, minutes] = clock.split(":");
  return Number(hours) * 60 + Number(minutes);
}
export function hour(n: number) {
  return String(Math.floor(n / 60)).padStart(2, "0") + "." + String(n % 60).padStart(2, "0");
}
export function timeAt(instant: string) {
  const timeZone = instant.endsWith("+09:00")
    ? "Asia/Jayapura"
    : instant.endsWith("+08:00")
      ? "Asia/Makassar"
      : "Asia/Jakarta";
  return formatTime(new Date(instant), { timeZone });
}
export function passCode(entry: GateEntry) {
  return entry.id.slice(-8).toUpperCase();
}
export function sectionOf(e: GateEntry): Section {
  if (e.duty) return "duties";
  if (e.incident) return "incidents";
  return e.studentId ? "leaves" : "visits";
}
export function dutyState(data: GateBook, e: GateEntry) {
  const shift = e.duty;
  if (!shift || e.closed) return "cancelled";
  if (shift.day > data.today) return "planned";
  const now = minute(data.now.slice(11, 16));
  if (shift.day < data.today || now >= shift.end) return "closed";
  return now < shift.start ? "planned" : "on_duty";
}
export function active(data: GateBook, { record: e }: GateRow) {
  return !e.closed && (!e.duty || dutyState(data, e) !== "closed");
}
export function work(data: GateBook, can: Grants, tab: Section): NewEntry | undefined {
  if (tab === "duties" && can.duty) return "duty";
  if (tab === "leaves" && !data.preschool && can.leave) return "leave";
  if (tab === "visits" && data.onDuty && can.visit) return "visit";
  if (tab === "incidents" && data.onDuty && can.incident) return "incident";
  return undefined;
}
export function available(data: GateBook, can: Grants, row: GateRow): CloseEntry[] {
  if (!active(data, row)) return [];
  const e = row.record;
  if (e.duty) return can.cancel ? ["cancel"] : [];
  if (e.incident) return can.resolve ? ["resolve"] : [];
  if (e.studentId) return pickupActions(data, can, row);
  return can.finish && data.onDuty ? ["finish"] : [];
}
function pickupActions(data: GateBook, can: Grants, row: GateRow): CloseEntry[] {
  if (data.preschool) return [];
  const out: CloseEntry[] = [];
  if (can.collect && data.onDuty && row.student && row.name) out.push("collect");
  if (can.revoke) out.push("revoke");
  return out;
}
