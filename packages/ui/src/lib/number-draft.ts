import { m } from "@cendekia/i18n/messages";
import { useState } from "react";

import { parseWholeNumber } from "./whole-number";

/** Whether typed digits fall outside the limits; no digits, or a number too large to hold, count as outside. */
export function outsideRange(digits: string, min: number, max: number | undefined): boolean {
  const n = digits === "" ? null : parseWholeNumber(digits);
  return n === null || n < min || n > (max ?? Number.MAX_SAFE_INTEGER);
}

/** What the visible input tells a validating submit about a draft: the range, or nothing when the draft fits. */
export function rangeMessage(draft: string | null, min: number, max: number | undefined): string {
  if (draft === null || !outsideRange(draft, min, max)) return "";
  return max === undefined ? m.number_at_least({ min }) : m.number_between({ min, max });
}

/**
 * The count a NumberInput shows and how it changes. The digits being typed are held with the count they were typed
 * over; they show in place of `value` until committed, and a count the caller sets drops them for good, so they never
 * come back when the count returns. A typed count within the limits counts at once; any other waits for `commit`.
 */
export function useNumberDraft(options: {
  value: number;
  onValueChange: (value: number) => void;
  min: number;
  max: number | undefined;
  locked: boolean;
}) {
  const { value, onValueChange, min, max, locked } = options;
  const upper = max ?? Number.MAX_SAFE_INTEGER;
  const [typed, setTyped] = useState<{ text: string; over: number } | null>(null);
  if (typed && typed.over !== value) setTyped(null);
  const draft = typed?.over === value ? typed.text : null;
  const set = (n: number) => {
    setTyped(null);
    if (!locked) onValueChange(Math.min(upper, Math.max(min, n)));
  };
  const type = (text: string) => {
    const digits = text.replace(/\D/g, "");
    const counts = !outsideRange(digits, min, max);
    const n = parseWholeNumber(digits) ?? value;
    setTyped({ text: digits, over: counts ? n : value });
    if (counts) onValueChange(n);
  };
  const commit = () => {
    if (draft !== null) set(parseWholeNumber(draft) ?? value);
  };
  return { draft, set, type, commit, upper, message: rangeMessage(draft, min, max) };
}
