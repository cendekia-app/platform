import { m } from "@cendekia/i18n/messages";
import { useEffect, useEffectEvent, useState } from "react";

import { parseWholeNumber } from "./whole-number";

/** Whether typed digits fall outside the limits; no digits, or a number too large to hold, count as outside. */
export function outsideRange(digits: string, min: number, max: number | undefined): boolean {
  const n = digits === "" ? null : parseWholeNumber(digits);
  return n === null || n < min || n > (max ?? Number.MAX_SAFE_INTEGER);
}

/**
 * What the visible input tells a validating submit about what it shows: the range when the typed digits, or with no
 * draft the committed count itself, fall outside the limits; nothing when they fit. Only a draft is parsed as digits,
 * so a negative count is compared as the number it is.
 */
export function rangeMessage(
  draft: string | null,
  value: number,
  min: number,
  max: number | undefined,
): string {
  const outside =
    draft === null
      ? value < min || value > (max ?? Number.MAX_SAFE_INTEGER)
      : outsideRange(draft, min, max);
  if (!outside) return "";
  return max === undefined ? m.number_at_least({ min }) : m.number_between({ min, max });
}

/**
 * The count a draft settles on when its rules change under it: the typed count kept within the limits, or null when
 * nothing was typed, so the draft is dropped and the committed count shows again.
 */
export function settledCount(draft: string, min: number, max: number | undefined): number | null {
  const n = draft === "" ? null : parseWholeNumber(draft);
  return n === null ? null : Math.min(max ?? Number.MAX_SAFE_INTEGER, Math.max(min, n));
}

/** Digits being typed, the count they were typed over, and the rules (limits and lock) they were typed under. */
type Typed = { text: string; over: number; rules: string; stale: boolean };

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
  // The rules a draft was typed under; a draft whose rules changed is stale: hidden at once, then settled below.
  const rules = `${min}:${max}:${locked}`;
  const [typed, setTyped] = useState<Typed | null>(null);
  if (typed && typed.over !== value) setTyped(null);
  else if (typed && !typed.stale && typed.rules !== rules) setTyped({ ...typed, stale: true });
  const draft = typed?.over === value && !typed.stale && typed.rules === rules ? typed.text : null;
  const set = (n: number) => {
    setTyped(null);
    if (!locked) onValueChange(Math.min(upper, Math.max(min, n)));
  };
  const type = (text: string) => {
    const digits = text.replace(/\D/g, "");
    const counts = !outsideRange(digits, min, max);
    const n = parseWholeNumber(digits) ?? value;
    setTyped({ text: digits, over: counts ? n : value, rules, stale: false });
    if (counts) onValueChange(n);
  };
  const commit = () => {
    if (draft !== null) set(parseWholeNumber(draft) ?? value);
  };
  // New limits, or a lock, would leave a draft shown that the form does not send and that validation no longer
  // guards, so a stale draft settles: committed within the new limits (also when just locked), or dropped when empty.
  const settle = useEffectEvent((text: string) => {
    const n = settledCount(text, min, max);
    if (n !== null && n !== value) onValueChange(n);
  });
  const stale = typed?.stale ? typed : null;
  useEffect(() => {
    if (stale) settle(stale.text);
  }, [stale]);
  return {
    draft,
    set,
    type,
    commit,
    upper,
    // A committed count outside the current limits (they changed under it) is refused too: the caller reconciles it.
    message: rangeMessage(draft, value, min, max),
  };
}
