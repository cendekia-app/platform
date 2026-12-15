/**
 * A choice kept on this device, such as the theme or a collapsed sidebar. Storage the browser refuses (a blocked
 * policy, a full quota) counts as no choice when read and is skipped when written, so the choice holds for the visit.
 */
export function readChoice<T extends string>(key: string, allowed: readonly T[]): T | null {
  try {
    const saved = localStorage.getItem(key);
    return allowed.find((value) => value === saved) ?? null;
  } catch {
    return null;
  }
}

/** Keeps a choice for the next visit; when storage is blocked or full it is not remembered. */
export function saveChoice(key: string, value: string) {
  try {
    localStorage.setItem(key, value);
  } catch {
    // The choice still applies; it is just not remembered.
  }
}
