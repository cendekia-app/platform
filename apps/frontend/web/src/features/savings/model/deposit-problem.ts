import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";

/** What a refused collective deposit says on the form: a note for the whole deposit and a note per line index. */
export type DepositProblem = { summary: string | null; lines: ReadonlyMap<number, string> };

const code = (error: ApiError) => error.type?.split("/problems/")[1] ?? "";

/** `body.lines[3].accountId` names line 3. */
const lineOf = (location: string | undefined) => {
  const index = /lines\[(\d+)\]/.exec(location ?? "")?.[1];
  return index === undefined ? null : Number(index);
};

/**
 * The refusals a person can fix on the form, in plain Indonesian: a student outside the class (named on the line),
 * a missing class, a key used for another deposit. Anything else is null: the toast already tells it.
 */
export function depositProblemOf(error: unknown): DepositProblem | null {
  if (!(error instanceof ApiError)) return null;
  const lines = new Map<number, string>();
  switch (code(error)) {
    case "student-not-in-class": {
      for (const e of error.errors) {
        const index = lineOf(e.location);
        if (index !== null) lines.set(index, m.deposit_not_in_class());
      }
      return { summary: lines.size ? null : m.deposit_not_in_class(), lines };
    }
    case "class-group-required":
      return { summary: m.deposit_class_required(), lines };
    case "idempotency-key-reused":
      return { summary: m.deposit_key_reused(), lines };
    case "validation-failed": {
      for (const e of error.errors) {
        const index = lineOf(e.location);
        if (index !== null) lines.set(index, m.deposit_line_invalid());
      }
      return { summary: lines.size ? null : m.deposit_line_invalid(), lines };
    }
    default:
      return null;
  }
}
