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

/**
 * The digits an edit leaves, and how many of them stand before the caret. A forward Delete that removed only a
 * grouping dot also removes the digit after it, as the person meant; otherwise the dot comes back and the caret
 * cannot pass it. Leading zeros are dropped, as the amount drops them, and so are the caret's count of them.
 */
export function editDigits(
  shown: string,
  edited: string,
  caret: number,
  forwardDelete: boolean,
): { digits: string; before: number } {
  let digits = edited.replace(/\D/g, "");
  const before = edited.slice(0, caret).replace(/\D/g, "").length;
  if (forwardDelete && digits === shown.replace(/\D/g, "")) {
    digits = digits.slice(0, before) + digits.slice(before + 1);
  }
  const kept = digits.replace(/^0+/, "");
  return { digits: kept, before: Math.max(0, before - (digits.length - kept.length)) };
}
