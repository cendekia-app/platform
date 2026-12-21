import { z } from "zod";

const prefix = "deposit:v1:";
const lifetime = 12 * 60 * 60 * 1000;
const schema = z
  .strictObject({
    key: z.uuid(),
    expires: z.number().int(),
    state: z.enum(["editing", "queued", "sent"]),
    lines: z
      .array(
        z.strictObject({ accountId: z.uuid(), amount: z.number().int().min(0).max(100000000) }),
      )
      .min(1)
      .max(100),
  })
  .refine((draft) => draft.state === "editing" || draft.lines.length <= 60);
export type Draft = z.infer<typeof schema>;

export function draftScope(user: string, unit: string, group: string) {
  return prefix + JSON.stringify([user, unit, group]);
}

const timers = new Map<string, ReturnType<typeof setTimeout>>();
function schedule(scope: string, draft: Draft | null) {
  clearTimeout(timers.get(scope));
  timers.delete(scope);
  if (draft)
    timers.set(
      scope,
      setTimeout(
        () => {
          const current = readDraft(scope);
          if (current) schedule(scope, current);
          else saveDraft(scope, null);
        },
        Math.max(0, draft.expires - Date.now()),
      ),
    );
}

export function clearDrafts() {
  try {
    for (const key of Object.keys(sessionStorage)) if (key.startsWith(prefix)) saveDraft(key, null);
  } catch {
    /* Browser storage is disabled. */
  }
}

export function isDraftCurrent(draft: Draft) {
  const now = Date.now();
  return draft.expires > now && draft.expires <= now + lifetime;
}

export function readDraft(scope: string): Draft | null {
  try {
    const raw = sessionStorage.getItem(scope);
    if (!raw) return null;
    const parsed = schema.safeParse(JSON.parse(raw));
    if (parsed.success && isDraftCurrent(parsed.data)) return parsed.data;
  } catch {
    return null;
  }
  return null;
}

export function saveDraft(scope: string, draft: Draft | null) {
  try {
    if (!draft) sessionStorage.removeItem(scope);
    else sessionStorage.setItem(scope, JSON.stringify(schema.parse(draft)));
    schedule(scope, draft);
    return true;
  } catch {
    return false;
  }
}

export function newDraft(lines: Draft["lines"]): Draft {
  return { key: crypto.randomUUID(), expires: Date.now() + lifetime, state: "editing", lines };
}

export function expireDrafts() {
  try {
    for (const key of Object.keys(sessionStorage))
      if (key.startsWith(prefix)) {
        const draft = readDraft(key);
        if (draft) schedule(key, draft);
        else saveDraft(key, null);
      }
  } catch {
    /* Browser storage is disabled. */
  }
}
