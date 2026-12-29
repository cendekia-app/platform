import type { SupportQuestionStatus } from "@cendekia/api-client/billing";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import { errorMessage, problemCode } from "~/api/errors";

type State = { tone: BadgeTone; label: () => string; done: () => string; next: () => string };

/** Where a question stands and who writes next. */
export const questionStates: Record<SupportQuestionStatus, State> = {
  open: {
    tone: "warning",
    label: m.help_state_open,
    done: m.help_open_done,
    next: m.help_open_next,
  },
  responded: {
    tone: "info",
    label: m.help_state_responded,
    done: m.help_responded_done,
    next: m.help_responded_next,
  },
  resolved: {
    tone: "success",
    label: m.help_state_resolved,
    done: m.help_resolved_done,
    next: m.help_resolved_next,
  },
};

export type QuestionFields = { subject: string; text: string; page: string };

const shorterThan = (text: string, least: number) => text.trim().length < least;

/** What to fix before a question is sent; the server checks the same and more. */
export function questionErrors({ subject, text }: QuestionFields) {
  return {
    ...(shorterThan(subject, 5) && { subject: m.help_subject_length() }),
    ...(shorterThan(text, 10) && { text: m.help_text_length() }),
  };
}

/** A refusal in the server's words, or in our own where those do not say what to do next. */
export function refusalText(error: unknown) {
  const code = problemCode(error);
  if (code === "too-many-questions") return m.help_five_open();
  if (code === "idempotency-key-reused") return m.help_changed();
  return errorMessage(error);
}

export const isStarted = ({ subject, text }: QuestionFields) =>
  Boolean(subject.trim() || text.trim());

/** The page a question can be about: the one it was started on, else the one the person came from. */
export function pageAbout(
  fields: QuestionFields,
  from: { route: string; name: string } | undefined,
  nameOf: (route: string) => string | undefined,
) {
  if (!fields.page || !isStarted(fields)) return from;
  return { route: fields.page, name: nameOf(fields.page) ?? fields.page };
}
