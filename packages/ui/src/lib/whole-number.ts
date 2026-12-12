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

/** The caret position just after the `digits`-th digit of `text`, so a caret keeps its place when grouping changes. */
export function caretAfterDigits(text: string, digits: number): number {
  if (digits <= 0) return 0;
  let seen = 0;
  for (let i = 0; i < text.length; i++) {
    if (/\d/.test(text.charAt(i)) && ++seen === digits) return i + 1;
  }
  return text.length;
}
