import { z } from "zod";

const prefix = "exam:v1:";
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

/** What this device still keeps of an exam. It outlives the tab, so a closed browser loses no answer. */
export function readExamDraft(child: string, exam: string): ExamDraft {
  try {
    const parsed = schema.safeParse(JSON.parse(localStorage.getItem(keyOf(child, exam)) ?? "null"));
    if (parsed.success && parsed.data.expires > Date.now()) return parsed.data;
  } catch {
    /* Browser storage is disabled or damaged. */
  }
  return nothing;
}

export function saveExamDraft(child: string, exam: string, draft: ExamDraft = nothing) {
  const key = keyOf(child, exam);
  try {
    if (Object.values(draft).every((part) => Object.keys(part).length === 0))
      localStorage.removeItem(key);
    else localStorage.setItem(key, JSON.stringify({ expires: Date.now() + lifetime, ...draft }));
  } catch {
    /* Without storage the answers live as long as the page. */
  }
}

/** The next person on a shared device finds nothing. */
export function clearExamDrafts() {
  try {
    for (const key of Object.keys(localStorage))
      if (key.startsWith(prefix)) localStorage.removeItem(key);
  } catch {
    /* Browser storage is disabled. */
  }
}
