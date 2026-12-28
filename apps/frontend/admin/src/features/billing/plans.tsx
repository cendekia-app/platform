import {
  createCreditTariff,
  listCreditTariffHistory,
  listPlans,
  type CreditTariff,
  type Plan,
} from "@cendekia/api-client/billing";
import { CreateCreditTariffBody } from "@cendekia/contracts/billing";
import { formatDate, formatIsoDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { ConfirmedForm } from "@cendekia/ui/components/confirmed-form";
import { serviceNames, termNames, unitNames } from "@cendekia/ui/components/credit-wallet";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useState } from "react";

import { RecordList } from "~/components/record-list";
import { TwoLine } from "~/components/two-line";
import { ok, readOptions, writeOptions } from "~/lib/console-api";
import { usePages } from "~/lib/use-pages";

import { DecisionSheet, integer, useDecision } from "./common";
import { planDecision } from "./plan-decision";

const prices = {
  ratePerStudentMonth: m.prepaid_monthly,
  unitFloorMonth: m.prepaid_floor,
  onboardingFee: m.prepaid_fee,
  termMultiplierBp: m.prepaid_factor,
};

function PlanForm({ plan }: { plan?: Plan }) {
  return (
    <ConfirmedForm
      {...useDecision()}
      label={plan ? m.prepaid_edit() : m.prepaid_create()}
      prepare={(form) => planDecision(form, plan)}
    >
      <div className="grid items-end gap-3 sm:grid-cols-2">
        {!plan && (
          <Field label={m.prepaid_code()}>
            <Input name="code" required pattern="[a-z0-9_]{2,40}" />
          </Field>
        )}
        <Field label={m.prepaid_name()}>
          <Input name="name" required defaultValue={plan?.name} />
        </Field>
        <Field label={m.prepaid_term()}>
          <Select
            name="term"
            defaultValue={plan?.term ?? "one_year"}
            options={Object.entries(termNames).map(([value, label]) => ({ value, label: label() }))}
          />
        </Field>
        {Object.entries(prices).map(([key, label]) => (
          <Field key={key} label={label()}>
            <Input
              name={key}
              required
              inputMode="numeric"
              defaultValue={
                plan?.[key as keyof typeof prices] ??
                (key === "termMultiplierBp" ? 10000 : undefined)
              }
            />
          </Field>
        ))}
        <label className="flex min-h-9 items-center gap-3 self-end text-sm pointer-coarse:min-h-11">
          <Checkbox name="active" defaultChecked={plan?.active ?? true} />
          {m.prepaid_active()}
        </label>
        <label className="flex min-h-9 items-start gap-3 text-sm sm:col-span-2 pointer-coarse:min-h-11">
          <Checkbox name="published" defaultChecked={plan?.published} className="mt-0.5" />
          <span className="grid gap-0.5">
            {m.console_plan_published()}
            <span className="text-muted-foreground">{m.console_plan_published_hint()}</span>
          </span>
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
      <div className="grid items-end gap-3 sm:grid-cols-2">
        <Field label={m.prepaid_service()}>
          <Select
            name="feature"
            defaultValue={Object.keys(serviceNames)[0]}
            options={Object.entries(serviceNames).map(([value, label]) => ({ value, label }))}
          />
        </Field>
        <Field label={m.prepaid_unit_kind()}>
          <Select
            name="unitLabel"
            defaultValue="1k_tokens"
            options={Object.entries(unitNames).map(([value, label]) => ({ value, label: label() }))}
          />
        </Field>
        <Field label={m.prepaid_price()}>
          <Input name="unitPrice" required inputMode="numeric" />
        </Field>
        <Field label={m.prepaid_effective()}>
          <DatePicker name="effectiveFrom" required />
        </Field>
      </div>
    </ConfirmedForm>
  );
}
const plansPage = (cursor?: string) => ok(listPlans({ cursor }, readOptions));
const tariffsPage = (cursor?: string) => ok(listCreditTariffHistory({ cursor }, readOptions));

/** What schools can buy and what each message or AI answer costs. */
export function ConsolePlans() {
  const [open, setOpen] = useState<string>();
  const [adding, setAdding] = useState<"plan" | "tariff">();
  const plans = usePages<Plan>(["billing", "plans"], plansPage);
  const tariffs = usePages<CreditTariff>(["billing", "tariffs"], tariffsPage);
  const picked = plans.items.find((item) => item.id === open);
  return (
    <Page>
      <PageHeader
        title={m.prepaid_plans()}
        actions={
          <Button variant="primary" onClick={() => setAdding("plan")}>
            <PlusIcon aria-hidden />
            {m.prepaid_create()}
          </Button>
        }
      />
      <Block>
        <RecordList<Plan>
          title={m.prepaid_plan()}
          pages={plans}
          columns={[
            { label: m.prepaid_name(), main: true },
            { label: m.prepaid_term(), width: "w-28", hide: "@2xl" },
            { label: m.prepaid_fee(), width: "w-36", align: "right", hide: "@3xl" },
            { label: m.prepaid_monthly(), width: "w-36", align: "right", strong: true },
            { label: m.console_status(), width: "w-28", hide: "@xl" },
          ]}
          row={(plan) => ({
            key: plan.id,
            onClick: () => setOpen(plan.id),
            cells: [
              <TwoLine
                key="name"
                title={plan.name}
                note={plan.published ? `${plan.code}, ${m.console_plan_public()}` : plan.code}
              />,
              termNames[plan.term](),
              formatRupiah(plan.onboardingFee),
              formatRupiah(plan.ratePerStudentMonth),
              <Badge key="state" tone={plan.active ? "success" : "neutral"}>
                {plan.active ? m.prepaid_active() : m.prepaid_inactive()}
              </Badge>,
            ],
          })}
          empty={{ title: m.console_plans_none(), description: m.console_plans_none_next() }}
        />
      </Block>
      <Block>
        <RecordList<CreditTariff>
          title={m.prepaid_tariff()}
          actions={<Button onClick={() => setAdding("tariff")}>{m.prepaid_newtariff()}</Button>}
          pages={tariffs}
          columns={[
            { label: m.prepaid_service(), main: true },
            { label: m.prepaid_effective(), width: "w-36", hide: "@lg" },
            { label: m.prepaid_price(), width: "w-40", align: "right", strong: true },
          ]}
          row={(tariff) => ({
            key: tariff.id,
            cells: [
              <TwoLine
                key="service"
                title={serviceNames[tariff.feature]}
                note={m.console_per_unit({ unit: unitNames[tariff.unitLabel]() })}
              />,
              formatDate(new Date(tariff.effectiveFrom)),
              formatRupiah(tariff.unitPrice),
            ],
          })}
          empty={{ title: m.console_tariffs_none(), description: m.console_tariffs_none_next() }}
        />
      </Block>
      {picked && (
        <DecisionSheet title={picked.name} onClose={() => setOpen(undefined)}>
          <PlanForm plan={picked} />
        </DecisionSheet>
      )}
      {adding && (
        <DecisionSheet
          title={adding === "plan" ? m.prepaid_create() : m.prepaid_newtariff()}
          onClose={() => setAdding(undefined)}
        >
          {adding === "plan" ? <PlanForm /> : <TariffForm />}
        </DecisionSheet>
      )}
    </Page>
  );
}
