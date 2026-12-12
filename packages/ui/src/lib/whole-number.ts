/**
 * Reads the digits a person typed as a whole number, ignoring everything else (spaces, dots, "Rp").
 * Returns 0 for no digits and null when the number is too large to hold exactly, so the caller keeps the old value.
 */
export function parseWholeNumber(text: string): number | null {
  const digits = text.replace(/\D/g, "");
  if (digits === "") return 0;
  const n = Number(digits);
  return Number.isSafeInteger(n) ? n : null;
}
