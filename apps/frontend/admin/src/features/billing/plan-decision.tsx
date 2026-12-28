import { createPlan, updatePlan, type Plan } from "@cendekia/api-client/billing";
import { CreatePlanBody } from "@cendekia/contracts/billing";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { termNames } from "@cendekia/ui/components/credit-wallet";

import { readOptions, writeOptions } from "~/lib/console-api";

import { field, integer } from "./common";

export function planDecision(data: FormData, plan?: Plan) {
  const parsed = CreatePlanBody.safeParse({
    code: plan?.code ?? field(data, "code"),
    name: field(data, "name"),
    term: field(data, "term"),
    active: data.has("active"),
    published: data.has("published"),
    ratePerStudentMonth: integer(data, "ratePerStudentMonth"),
    onboardingFee: integer(data, "onboardingFee"),
    unitFloorMonth: integer(data, "unitFloorMonth"),
    termMultiplierBp: integer(data, "termMultiplierBp"),
  });
  if (!parsed.success) return null;
  const { code, ...revision } = parsed.data;
  return {
    summary: (
      <p>
        {code} · {revision.name} · {termNames[revision.term]()} ·{" "}
        {formatRupiah(revision.ratePerStudentMonth)} ·{" "}
        {revision.active ? m.prepaid_active() : m.prepaid_inactive()}
        {revision.published && ` · ${m.console_plan_public()}`}
      </p>
    ),
    submit: async (key: string) => {
      if (plan)
        await updatePlan(plan.id, revision, {
          ...readOptions,
          headers: { "If-Match": '"' + String(plan.version) + '"', "Idempotency-Key": key },
        });
      else await createPlan(parsed.data, writeOptions(key));
    },
  };
}
