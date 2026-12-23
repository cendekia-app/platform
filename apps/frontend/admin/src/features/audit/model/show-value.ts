import { m } from "@cendekia/i18n/messages";

/** A recorded value as text: words for yes and no, a dash for nothing, JSON for anything nested. */
export function showValue(value: unknown): string {
  if (value === undefined || value === null || value === "") return "–";
  if (typeof value === "boolean") return value ? m.console_yes() : m.console_no();
  return typeof value === "string" || typeof value === "number"
    ? String(value)
    : JSON.stringify(value);
}
