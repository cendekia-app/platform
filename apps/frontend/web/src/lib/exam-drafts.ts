import { z } from "zod";

import { fromBase64, toBase64 } from "./bytes";
import { forgetKeys, keptKey } from "./key-store";

const prefix = "exam:v2:";
/** An exam lasts at most five hours, and extra time three more. */
const lifetime = 12 * 60 * 60 * 1000;

const schema = z.strictObject({
  expires: z.number().int(),
  /** Answers the server does not have yet, by question. */
  waiting: z.record(z.uuid(), z.string().max(10_000)),
  /** Questions the student wants to look at again. */
  unsure: z.array(z.uuid()).max(100),
  /** Letters of the options the student crossed out, by question. */
  struck: z.record(z.uuid(), z.string().max(10)),
  /** Sentences of the reading the student highlighted, by question. */
  marked: z.record(z.uuid(), z.array(z.number().int().nonnegative()).max(500)),
});

export type ExamDraft = Omit<z.infer<typeof schema>, "expires">;

const nothing: ExamDraft = { waiting: {}, unsure: [], struck: {}, marked: {} };
const keyOf = (child: string, exam: string) => prefix + JSON.stringify([child, exam]);

/** Only this browser opens a draft: the storage of a shared computer shows no answer. */
const lock = () =>
  keptKey("exam-drafts", () =>
    crypto.subtle.generateKey({ name: "AES-GCM", length: 256 }, false, ["encrypt", "decrypt"]),
  );

/** What this device still keeps of an exam. It outlives the tab, so a closed browser loses no answer. */
export async function readExamDraft(child: string, exam: string): Promise<ExamDraft> {
  await saving;
  try {
    const key = keyOf(child, exam);
    const kept = localStorage.getItem(key);
    if (!kept) return nothing;
    const bytes = fromBase64(kept);
    const box = { name: "AES-GCM", iv: bytes.subarray(0, 12), additionalData: aboutIt(key) };
    const text = await crypto.subtle.decrypt(box, await lock(), bytes.subarray(12));
    const parsed = schema.safeParse(JSON.parse(new TextDecoder().decode(text)));
    if (parsed.success && parsed.data.expires > Date.now()) return parsed.data;
  } catch {
    /* Browser storage is disabled, damaged or locked with a key that is gone. */
  }
  return nothing;
}

const aboutIt = (key: string) => new TextEncoder().encode(key);

/** One after the other, so the newest draft is the one that stays. */
let saving = Promise.resolve();
let forgotten = 0;

export function saveExamDraft(child: string, exam: string, draft: ExamDraft = nothing) {
  const before = forgotten;
  const expires = Date.now() + lifetime;
  saving = saving.then(async () => {
    if (before !== forgotten) return;
    const key = keyOf(child, exam);
    try {
      if (Object.values(draft).every((part) => Object.keys(part).length === 0))
        return localStorage.removeItem(key);
      const iv = crypto.getRandomValues(new Uint8Array(12));
      const box = { name: "AES-GCM", iv, additionalData: aboutIt(key) };
      const text = new TextEncoder().encode(JSON.stringify({ expires, ...draft }));
      const data = new Uint8Array(await crypto.subtle.encrypt(box, await lock(), text));
      if (before === forgotten) localStorage.setItem(key, toBase64(iv) + toBase64(data));
    } catch {
      /* Without storage the answers live as long as the page. */
    }
  });
  return saving;
}

/** The next person on a shared device finds nothing. */
export function clearExamDrafts() {
  forgotten++;
  void forgetKeys();
  try {
    for (const key of Object.keys(localStorage))
      if (key.startsWith("exam:")) localStorage.removeItem(key);
  } catch {
    /* Browser storage is disabled. */
  }
}
