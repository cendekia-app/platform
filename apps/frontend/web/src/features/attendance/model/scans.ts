import { scannedCode } from "~/lib/card-code";

export interface Scan {
  key: string;
  code: string;
  at: number;
}
export interface Reader {
  token: string;
  pending: Scan[];
}

export function gateSecret(bytes: 8 | 32) {
  return Array.from(crypto.getRandomValues(new Uint8Array(bytes)), (n) =>
    n.toString(16).padStart(2, "0"),
  ).join("");
}

export function scanCode(text: string) {
  const raw = text.trim();
  return /^\d{10}$/.test(raw) ? raw : scannedCode(raw);
}

/** Measure elapsed time only. The server and school zone supply the actual date. */
export function ageSeconds(scan: Scan, now: number) {
  const age = Math.floor((now - scan.at) / 1000);
  return age >= 0 && age <= 86400 ? age : null;
}

function validScan(value: unknown): value is Scan {
  if (!value || typeof value !== "object") return false;
  return (
    "key" in value &&
    typeof value.key === "string" &&
    /^[a-f0-9-]{36}$/.test(value.key) &&
    "code" in value &&
    typeof value.code === "string" &&
    scanCode(value.code) === value.code &&
    "at" in value &&
    Number.isSafeInteger(value.at)
  );
}

/** Browser storage is untrusted. A broken queue needs staff attention before pairing again. */
export function restoreReader(raw: string | null): Reader | null {
  if (raw === null) return null;
  const data: unknown = JSON.parse(raw);
  if (
    data &&
    typeof data === "object" &&
    "token" in data &&
    typeof data.token === "string" &&
    /^[a-f0-9]{64}$/.test(data.token) &&
    "pending" in data &&
    Array.isArray(data.pending) &&
    data.pending.every(validScan)
  ) {
    return { token: data.token, pending: data.pending };
  }
  throw new Error("Unreadable gate queue");
}
