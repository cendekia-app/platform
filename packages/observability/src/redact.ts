/**
 * Keys whose values never leave the device, matched case-insensitively. The same list
 * as the backend logger (kernel/obs), so UU PDP rules hold on both sides.
 */
const SENSITIVE = new Set([
  "name",
  "full_name",
  "fullname",
  "nisn",
  "nik",
  "nip",
  "nuptk",
  "phone",
  "email",
  "address",
  "password",
  "pin",
  "token",
  "cardcode",
  "card_code",
  "authorization",
  "birth_date",
  "birthdate",
]);

const REDACTED = "[redacted]";

/** Strip query strings from embedded URLs while retaining surrounding diagnostics. */
export function stripQuery(text: string): string {
  return text.replace(/\?[^\s]*/gu, "");
}

/** Returns a copy of value with every sensitive key's value replaced, at any depth. */
export function redact(value: unknown, seen = new WeakSet<object>()): unknown {
  if (typeof value === "string") return stripQuery(value);
  if (value === null || typeof value !== "object") return value;
  if (seen.has(value)) return "[circular]";
  seen.add(value);
  if (Array.isArray(value)) return value.map((v) => redact(v, seen));
  return Object.fromEntries(
    Object.entries(value).map(([k, v]) => [
      k,
      SENSITIVE.has(k.toLowerCase()) ? REDACTED : redact(v, seen),
    ]),
  );
}
