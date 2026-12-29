import { z } from "zod";

const prefix = "text:v1:";
/** Shorter than the server remembers a key, so an old draft never sends the same text twice. */
const lifetime = 12 * 60 * 60 * 1000;
const schema = z.strictObject({
  key: z.uuid(),
  expires: z.number().int(),
  /** It was sent and no answer came: the same key and text find out what happened. */
  unsure: z.boolean(),
  fields: z.record(z.string(), z.string().max(2000)),
});

export type TextDraft<Fields> = { key: string; unsure: boolean; fields: Fields };

/** What a person typed and did not send yet. It stays in this tab until they sign out. */
export function readTextDraft<Fields extends Record<string, string>>(
  scope: string,
  empty: Fields,
): TextDraft<Fields> {
  try {
    const kept = sessionStorage.getItem(prefix + scope);
    const parsed = kept ? schema.safeParse(JSON.parse(kept)) : undefined;
    if (parsed?.success && parsed.data.expires > Date.now()) {
      const { key, unsure, fields } = parsed.data;
      return { key, unsure, fields: { ...empty, ...fields } };
    }
    sessionStorage.removeItem(prefix + scope);
  } catch {
    /* Browser storage is disabled or damaged. */
  }
  return { key: crypto.randomUUID(), unsure: false, fields: empty };
}

export function saveTextDraft(scope: string, draft: TextDraft<Record<string, string>> | null) {
  try {
    if (draft)
      sessionStorage.setItem(
        prefix + scope,
        JSON.stringify({ ...draft, expires: Date.now() + lifetime }),
      );
    else sessionStorage.removeItem(prefix + scope);
  } catch {
    /* Browser storage is disabled. */
  }
}

export function clearTextDrafts() {
  try {
    for (const key of Object.keys(sessionStorage))
      if (key.startsWith(prefix)) sessionStorage.removeItem(key);
  } catch {
    /* Browser storage is disabled. */
  }
}
