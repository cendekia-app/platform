import {
  createCreditTariff,
  listCreditTariffHistory,
  listPlans,
  type Plan,
} from "@cendekia/api-client/billing";
import { CreateCreditTariffBody } from "@cendekia/contracts/billing";
import { formatDate, formatIsoDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { ConfirmedForm } from "@cendekia/ui/components/confirmed-form";
import { serviceNames, termNames, unitNames } from "@cendekia/ui/components/credit-wallet";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { CaretRightIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { readOptions, writeOptions } from "../activation/hooks/console-api";
import { BillingPage, integer, Records, useDecision } from "./common";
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
      <div className="grid items-end gap-3 md:grid-cols-2">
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
      <div className="grid items-end gap-3 md:grid-cols-2">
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
function PlanRow({ plan, onOpen }: { plan: Plan; onOpen: () => void }) {
  return (
    <li>
      <button
        type="button"
        onClick={onOpen}
        className="flex w-full items-center gap-3 rounded-md px-2 py-3 text-left outline-none hover:bg-subtle focus-visible:shadow-focus"
      >
        <span className="grid min-w-0 flex-1 gap-0.5">
          <span className="flex flex-wrap items-center gap-2 font-semibold">
            {plan.name}
            <Badge tone={plan.active ? "success" : "neutral"}>
              {plan.active ? m.prepaid_active() : m.prepaid_inactive()}
            </Badge>
          </span>
          <span className="text-sm text-muted-foreground">
            {plan.code} · {termNames[plan.term]()}
          </span>
        </span>
        <span className="grid shrink-0 text-right">
          <span className="font-semibold tabular-nums">
            {formatRupiah(plan.ratePerStudentMonth)}
          </span>
          <span className="text-xs text-muted-foreground">{m.prepaid_rate_label()}</span>
        </span>
        <CaretRightIcon className="size-4 shrink-0 text-faint-foreground" aria-hidden />
      </button>
    </li>
  );
}

function PlanList({ items }: { items: Plan[] }) {
  const [open, setOpen] = useState<string>();
  const plan = items.find((item) => item.id === open);
  return (
    <>
      <ul className="-mx-2 divide-y">
        {items.map((item) => (
          <PlanRow key={item.id} plan={item} onOpen={() => setOpen(item.id)} />
        ))}
      </ul>
      <PlanSheet plan={plan} open={!!plan} onClose={() => setOpen(undefined)} />
    </>
  );
}

function PlanSheet({ plan, open, onClose }: { plan?: Plan; open: boolean; onClose: () => void }) {
  return (
    <Sheet open={open} onOpenChange={(next) => !next && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{plan?.name ?? m.prepaid_create()}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <PlanForm plan={plan} />
        </SheetBody>
      </SheetContent>
    </Sheet>
  );
}

export function ConsolePlans() {
  const [creating, setCreating] = useState(false);
  return (
    <BillingPage title={m.prepaid_plans()}>
      <Card>
        <CardHeader
          title={m.prepaid_plan()}
          actions={<Button onClick={() => setCreating(true)}>{m.prepaid_create()}</Button>}
        />
        <CardBody>
          <Records scope="plans" load={plans}>
            {(items) => <PlanList items={items} />}
          </Records>
          <PlanSheet open={creating} onClose={() => setCreating(false)} />
        </CardBody>
      </Card>
      <Card>
        <CardHeader title={m.prepaid_tariff()} />
        <CardBody>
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
          <div className="mt-4 border-t pt-4">
            <TariffForm />
          </div>
        </CardBody>
      </Card>
    </BillingPage>
  );
}
