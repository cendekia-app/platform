import type { PublishedPlan } from "@cendekia/api-client/billing";
import { LEVELS, levelInfo } from "@cendekia/core/organization";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { termNames } from "@cendekia/ui/components/credit-wallet";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import {
  ArrowRightIcon,
  GraduationCapIcon,
  PackageIcon,
  PlusIcon,
  TrashIcon,
} from "@phosphor-icons/react";

import { type Draft, type DraftUnit, maxUnits, newUnit } from "../model/draft";
import { EstimateCard } from "./estimate-card";
import { StudentsInput } from "./students-input";

const levelOptions = LEVELS.map((value) => ({ value, label: levelInfo(value).label }));

/** Prices before anything else: how many students, which plan, what it costs. */
export function EstimateStep({
  plans,
  draft,
  onChange,
  onNext,
}: {
  plans: PublishedPlan[];
  draft: Draft;
  onChange: (draft: Draft) => void;
  onNext: () => void;
}) {
  const { errors, check, clear } = useFormCheck();
  const plan = plans.find(({ code }) => code === draft.plan) ?? plans[0];
  if (!plan) return null;
  const change = (units: DraftUnit[]) => {
    clear();
    onChange({ ...draft, units });
  };
  return (
    <form
      noValidate
      autoComplete="off"
      className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_22rem] lg:gap-6"
      onSubmit={(event) => {
        event.preventDefault();
        if (check(event.currentTarget)) onNext();
      }}
    >
      <div className="grid gap-4 lg:gap-6">
        <Card>
          <CardHeader icon={<GraduationCapIcon />} title={m.signup_schools()} />
          <CardBody className="gap-4">
            <ul className="grid gap-4">
              {draft.units.map((unit, index) => (
                <li key={unit.key}>
                  <UnitRow
                    unit={unit}
                    n={index + 1}
                    error={errors[`students-${unit.key}`]}
                    onChange={(next) =>
                      change(draft.units.map((other) => (other.key === unit.key ? next : other)))
                    }
                    onRemove={
                      draft.units.length > 1
                        ? () => change(draft.units.filter((other) => other.key !== unit.key))
                        : undefined
                    }
                  />
                </li>
              ))}
            </ul>
            {draft.units.length < maxUnits && (
              <Button
                className="self-start"
                onClick={() => change([...draft.units, newUnit()])}
                type="button"
              >
                <PlusIcon aria-hidden />
                {m.signup_school_add()}
              </Button>
            )}
          </CardBody>
        </Card>
        <Card>
          <CardHeader icon={<PackageIcon />} title={m.signup_plan()} />
          <CardBody>
            <ChoiceGroup
              aria-label={m.signup_plan()}
              value={plan.code}
              onValueChange={(code) => onChange({ ...draft, plan: code })}
            >
              {plans.map((option) => (
                <ChoiceItem key={option.code} value={option.code}>
                  <span className="flex flex-wrap justify-between gap-x-4">
                    <span className="font-medium">
                      {option.name}
                      <span className="font-normal text-muted-foreground">
                        {" · " + termNames[option.term]()}
                      </span>
                    </span>
                    <span className="text-muted-foreground tabular">
                      {m.signup_rate({ rate: formatRupiah(rateOf(option)) })}
                    </span>
                  </span>
                </ChoiceItem>
              ))}
            </ChoiceGroup>
          </CardBody>
        </Card>
      </div>
      <EstimateCard plan={plan} units={draft.units}>
        <Button type="submit" variant="primary" className="w-full">
          {m.signup_apply()}
          <ArrowRightIcon aria-hidden />
        </Button>
      </EstimateCard>
    </form>
  );
}

const rateOf = (plan: PublishedPlan) =>
  Math.round((plan.ratePerStudentMonth * plan.termMultiplierBp) / 10_000);

function UnitRow({
  unit,
  n,
  error,
  onChange,
  onRemove,
}: {
  unit: DraftUnit;
  n: number;
  error: string | undefined;
  onChange: (unit: DraftUnit) => void;
  onRemove: (() => void) | undefined;
}) {
  return (
    <fieldset className="grid grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto] items-start gap-3">
      <legend className="sr-only">{m.signup_school({ n })}</legend>
      <Field label={m.signup_level()}>
        <Select
          value={unit.level}
          onValueChange={(level) => onChange({ ...unit, level: level as DraftUnit["level"] })}
          options={levelOptions}
        />
      </Field>
      <Field label={m.signup_students()} error={error}>
        <StudentsInput unit={unit} onChange={onChange} />
      </Field>
      {onRemove && (
        <Button
          type="button"
          variant="ghost"
          size="icon"
          className="mt-6"
          aria-label={m.signup_school_remove({ n })}
          onClick={onRemove}
        >
          <TrashIcon aria-hidden />
        </Button>
      )}
    </fieldset>
  );
}
