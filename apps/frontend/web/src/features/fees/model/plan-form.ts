import type { FeePlan, FeePlanCreate, FeePlanScope } from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";

import { FormError } from "~/api/errors";

import { splitTerms } from "./periods";
import { kinds } from "./words";

export type PlanKind = FeePlan["kind"];
export type PlanDraft = {
  kind: PlanKind;
  title: string;
  amount: number;
  /** Day of the month a monthly fee falls due. */
  dueDay: number;
  /** Due date of a one-off fee, or of its first term. */
  dueOn: string;
  /** One when the fee is paid at once. */
  terms: number;
  levels: string[] | undefined;
};
type Year = { id: string; startsOn: string; endsOn: string };

export function draftOf(plan: FeePlan | undefined): PlanDraft {
  if (!plan)
    return {
      kind: "spp",
      title: kinds.spp(),
      amount: 0,
      dueDay: 10,
      dueOn: "",
      terms: 1,
      levels: undefined,
    };
  const { dueDay = 10, dueOn, installments } = plan.schedule;
  return {
    kind: plan.kind,
    title: plan.title,
    amount: plan.amount,
    dueDay,
    dueOn: dueOn ?? installments?.[0]?.dueOn ?? "",
    terms: installments?.length ?? 1,
    levels: plan.targetScope?.gradeLevelIds,
  };
}

const code = (title: string) =>
  `activity_${title
    .normalize("NFD")
    .toLowerCase()
    .replaceAll(/[^a-z0-9]+/g, "_")
    .replaceAll(/^_+|_+$/g, "")}`.slice(0, 48);

/** The plan as the server takes it. A one-off fee covers pupils active today, or on the first day of a later year. */
export function planBody(draft: PlanDraft, year: Year, today: string): FeePlanCreate {
  const { kind, amount, dueDay, dueOn, terms, levels } = draft;
  const title = draft.title.trim();
  const window = { opensOn: year.startsOn, closesOn: year.endsOn };
  let schedule: FeePlanCreate["schedule"];
  if (kind === "spp") schedule = { ...window, eligibilityDay: 1, dueDay };
  else if (terms > 1 && kind !== "activity") {
    const installments = splitTerms(amount, terms, dueOn, year.startsOn);
    if ((installments.at(-1)?.dueOn ?? "") > year.endsOn) throw new FormError(m.fee_terms_beyond());
    schedule = { ...window, installments };
  } else {
    const from = kind === "activity" && today > year.startsOn ? today : year.startsOn;
    schedule = { ...window, eligibilityOn: from > dueOn ? dueOn : from, dueOn };
  }
  const targetScope: FeePlanScope | undefined = levels && { gradeLevelIds: levels };
  return {
    schoolYearId: year.id,
    kind,
    feeCode: kind === "activity" ? code(title) : kind,
    title,
    amount,
    schedule,
    targetScope,
  };
}
