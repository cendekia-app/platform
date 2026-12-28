import type { PlanDraftForm } from "@cendekia/api-client/inclusive";

import { formText } from "~/lib/form-text";
import type { PlanContent } from "~/lib/learning-plan";
import { addDays } from "~/lib/week";

/** The server's own limits. */
export const mostGoals = 10;
export const mostHelps = 20;
export const longestDays = 366;
/** About one semester. */
const usualDays = 180;

type Goal = PlanDraftForm["goals"][number];
type Help = PlanDraftForm["accommodations"][number];
/** A row of the form; the key keeps its place while rows come and go. */
export type Row<T> = T & { key: string };

const row = <T>(value: T): Row<T> => ({ ...value, key: crypto.randomUUID() });
export const newGoal = (): Row<Goal> => row({ aim: "", steps: "", measure: "" });
export const newHelp = (): Row<Help> => row({ kind: "method", detail: "" });

export type Start = Pick<
  PlanDraftForm,
  "strengths" | "barriers" | "needs" | "begins" | "review"
> & {
  assessedOn: string | undefined;
  goals: Row<Goal>[];
  helps: Row<Help>[];
};

/**
 * What the form opens with: the draft itself, or for a new plan a copy of the one in use with new days. The day of the
 * assessment stays open then, because a new plan rests on a new look at the pupil.
 */
export function startOf(today: string, draft?: PlanContent, used?: PlanContent): Start {
  const from = draft ?? used;
  const { strengths, barriers, needs } = from ?? { strengths: "", barriers: "", needs: "" };
  return {
    strengths,
    barriers,
    needs,
    assessedOn: draft?.assessedOn,
    begins: draft?.begins ?? today,
    review: draft?.review ?? addDays(today, usualDays),
    goals: from?.goals.length
      ? from.goals.map(({ aim, steps, measure }) => row({ aim, steps, measure }))
      : [newGoal()],
    helps: from?.accommodations.length ? from.accommodations.map(row) : [newHelp()],
  };
}

/** Reads the form back. Rows that nobody filled in are left out. */
export const draftOf = (
  form: FormData,
  goals: readonly Goal[],
  helps: readonly Help[],
): PlanDraftForm => ({
  assessedOn: formText(form, "assessedOn"),
  strengths: formText(form, "strengths"),
  barriers: formText(form, "barriers"),
  needs: formText(form, "needs"),
  begins: formText(form, "begins"),
  review: formText(form, "review"),
  goals: goals
    .filter(({ aim, steps, measure }) => aim || steps || measure)
    .map(({ aim, steps, measure }) => ({ aim, steps, measure })),
  accommodations: helps
    .filter(({ detail }) => detail.trim())
    .map(({ kind, detail }) => ({ kind, detail })),
});
