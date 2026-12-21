import {
  createCreditTariff,
  createPlan,
  listCreditTariffHistory,
  listPlans,
  updatePlan,
  type Plan,
} from "@cendekia/api-client/billing";
import { CreateCreditTariffBody, CreatePlanBody } from "@cendekia/contracts/billing";
import { formatDate, formatIsoDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { ConfirmedForm } from "@cendekia/ui/components/confirmed-form";
import { serviceNames, termNames, unitNames } from "@cendekia/ui/components/credit-wallet";
import { Input } from "@cendekia/ui/components/input";

import { readOptions, writeOptions } from "../activation/hooks/console-api";
import { BillingPage, field, integer, Records, useDecision } from "./common";

const selectClass = "block h-9 w-full rounded-lg bg-card px-3 shadow-control";
const prices = {
  ratePerStudentMonth: m.prepaid_monthly,
  unitFloorMonth: m.prepaid_floor,
  onboardingFee: m.prepaid_fee,
  termMultiplierBp: m.prepaid_factor,
};

export function planDecision(data: FormData, plan?: Plan) {
  const parsed = CreatePlanBody.safeParse({
    code: plan?.code ?? field(data, "code"),
    name: field(data, "name"),
    term: field(data, "term"),
    active: data.has("active"),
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
function PlanForm({ plan }: { plan?: Plan }) {
  return (
    <ConfirmedForm
      {...useDecision()}
      label={plan ? m.prepaid_edit() : m.prepaid_create()}
      prepare={(form) => planDecision(form, plan)}
    >
      <div className="grid gap-3 md:grid-cols-2">
        {!plan && (
          <label>
            {m.prepaid_code()}
            <Input name="code" required pattern="[a-z0-9_]{2,40}" />
          </label>
        )}
        <label>
          {m.prepaid_name()}
          <Input name="name" required defaultValue={plan?.name} />
        </label>
        <label>
          {m.prepaid_term()}
          <select name="term" className={selectClass} defaultValue={plan?.term ?? "one_year"}>
            {Object.entries(termNames).map(([id, label]) => (
              <option value={id} key={id}>
                {label()}
              </option>
            ))}
          </select>
        </label>
        {Object.entries(prices).map(([key, label]) => (
          <label key={key}>
            {label()}
            <Input
              name={key}
              required
              inputMode="numeric"
              defaultValue={
                plan?.[key as keyof typeof prices] ??
                (key === "termMultiplierBp" ? 10000 : undefined)
              }
            />
          </label>
        ))}
        <label>
          <input type="checkbox" name="active" defaultChecked={plan?.active ?? true} />{" "}
          {m.prepaid_active()}
        </label>
      </div>
    </ConfirmedForm>
  );
}
function TariffForm() {
  return (
    <ConfirmedForm
      {...useDecision()}
      label={m.prepaid_newtariff()}
      prepare={(form) => {
        const parsed = CreateCreditTariffBody.safeParse({
          ...Object.fromEntries(form),
          unitPrice: integer(form, "unitPrice"),
        });
        if (!parsed.success || parsed.data.effectiveFrom <= formatIsoDate(new Date())) return null;
        const body = parsed.data;
        return {
          summary: (
            <p>
              {serviceNames[body.feature]} · {formatRupiah(body.unitPrice)} /{" "}
              {unitNames[body.unitLabel]()} · {body.effectiveFrom}
            </p>
          ),
          submit: async (key) => {
            await createCreditTariff(body, writeOptions(key));
          },
        };
      }}
    >
      <div className="grid gap-3 md:grid-cols-2">
        <label>
          {m.prepaid_service()}
          <select className={selectClass} name="feature">
            {Object.entries(serviceNames).map(([id, label]) => (
              <option key={id} value={id}>
                {label}
              </option>
            ))}
          </select>
        </label>
        <label>
          {m.prepaid_price()}
          <select className={selectClass} name="unitLabel" defaultValue="1k_tokens">
            {Object.entries(unitNames).map(([id, label]) => (
              <option key={id} value={id}>
                {label()}
              </option>
            ))}
          </select>
        </label>
        <label>
          {m.prepaid_amount()}
          <Input name="unitPrice" required inputMode="numeric" />
        </label>
        <label>
          {m.prepaid_effective()}
          <Input type="date" name="effectiveFrom" required />
        </label>
      </div>
    </ConfirmedForm>
  );
}
async function plans(cursor?: string) {
  const result = await listPlans({ cursor }, readOptions);
  if (result.status !== 200) throw new Error();
  return result.data;
}
async function tariffs(cursor?: string) {
  const result = await listCreditTariffHistory({ cursor }, readOptions);
  if (result.status !== 200) throw new Error();
  return result.data;
}
export function ConsolePlans() {
  return (
    <BillingPage title={m.prepaid_plans()}>
      <Card>
        <CardHeader title={m.prepaid_plan()} />
        <Records scope="plans" load={plans}>
          {(items) =>
            items.map((plan) => (
              <details key={plan.id + "-" + plan.version} className="py-3">
                <summary className="cursor-pointer font-semibold">
                  {plan.name} · {plan.code} · {termNames[plan.term]()} ·{" "}
                  {formatRupiah(plan.ratePerStudentMonth)} ·{" "}
                  {plan.active ? m.prepaid_active() : m.prepaid_inactive()}
                </summary>
                <PlanForm plan={plan} />
              </details>
            ))
          }
        </Records>
        <details className="py-3">
          <summary className="cursor-pointer font-semibold text-primary">
            {m.prepaid_create()}
          </summary>
          <PlanForm />
        </details>
      </Card>
      <Card>
        <CardHeader title={m.prepaid_tariff()} />
        <Records scope="tariffs" load={tariffs}>
          {(items) => (
            <ul className="divide-y">
              {items.map((item) => (
                <li className="flex flex-wrap justify-between gap-2 py-3" key={item.id}>
                  <strong>
                    {serviceNames[item.feature]} · {formatRupiah(item.unitPrice)} /{" "}
                    {unitNames[item.unitLabel]()}
                  </strong>
                  {formatDate(new Date(item.effectiveFrom))}
                </li>
              ))}
            </ul>
          )}
        </Records>
        <TariffForm />
      </Card>
    </BillingPage>
  );
}
