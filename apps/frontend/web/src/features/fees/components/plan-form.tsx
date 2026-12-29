import type { FeePlan } from "@cendekia/api-client/finance";
import { formatIsoDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { Fragment, useState } from "react";

import { errorMessage, FormError } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { CheckList } from "~/components/forms/check-list";
import { FormDialog } from "~/components/forms/form-sheet";
import { type FormStep, StepDialog } from "~/components/forms/step-dialog";

import { changePlan, createPlan, gradeLevels, schoolYears } from "../hooks/fees-api";
import { shortDay, splitTerms } from "../model/periods";
import { draftOf, planBody, type PlanDraft, type PlanKind } from "../model/plan-form";
import { kinds, options } from "../model/words";

const planKinds: PlanKind[] = ["spp", "admission", "reenrolment", "activity"];
const days = Array.from({ length: 28 }, (_, i) => ({ value: String(i + 1), label: String(i + 1) }));
const counts = Array.from({ length: 11 }, (_, i) => ({
  value: String(i + 2),
  label: m.fee_terms_value({ count: i + 2 }),
}));

type Named = { id: string; name: string };
type Year = Named & { startsOn: string; endsOn: string };

/** Drafts a fee or edits one that still waits for approval. Nothing is billed until the principal approves it. */
export function PlanForm({
  unit,
  plan,
  onSaved,
  onClose,
}: {
  unit: string;
  plan?: FeePlan;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const [draft, setDraft] = useState(() => draftOf(plan));
  const [chosenYear, setChosenYear] = useState(plan?.schoolYearId);
  const lists = useQuery({
    queryKey: ["fees", unit, "plan-form"],
    queryFn: async () => {
      const [years, levels] = await Promise.all([schoolYears(unit), gradeLevels(unit)]);
      return { years: years.filter(({ status }) => status !== "closed"), levels };
    },
  });
  const years = lists.data?.years ?? [];
  const year =
    years.find(({ id }) => id === chosenYear) ??
    years.find(({ status }) => status === "active") ??
    years[0];
  const edit = (changed: () => void) => (patch: Partial<PlanDraft>) => {
    changed();
    setDraft((now) => ({ ...now, ...patch }));
  };
  const steps: FormStep[] = [
    {
      key: "what",
      label: m.fee_step_what(),
      loading: lists.isPending,
      missing: () => (year ? undefined : m.search_select_prompt()),
      fields: (errors, changed) => (
        <WhatFields
          {...{ draft, years, year, changed }}
          fixed={!!plan}
          set={edit(changed)}
          error={errors.title}
          onYear={setChosenYear}
        />
      ),
    },
    {
      key: "amount",
      label: m.fee_step_amount(),
      fields: (errors, changed) => {
        const set = edit(changed);
        return (
          <>
            <Field
              label={draft.kind === "spp" ? m.fee_amount_month() : m.fee_amount_total()}
              error={errors.amount}
            >
              <RupiahInput
                name="amount"
                required
                value={draft.amount}
                onValueChange={(amount) => set({ amount: Math.min(amount, 100_000_000) })}
              />
            </Field>
            <DueFields draft={draft} set={set} year={year} error={errors.due} />
          </>
        );
      },
    },
    {
      key: "who",
      label: m.fee_step_who(),
      missing: () => (draft.levels?.length === 0 ? m.fee_levels_pick() : undefined),
      fields: (_, changed) => (
        <ListState query={lists} explain={errorMessage}>
          {({ levels }) => (
            <Levels
              options={levels.map(({ id, name }) => ({ value: id, label: name }))}
              value={draft.levels}
              onChange={(next) => edit(changed)({ levels: next })}
            />
          )}
        </ListState>
      ),
    },
  ];
  const send = async (key: string) => {
    if (!year) throw new FormError(m.search_select_prompt());
    if (draft.levels?.length === 0) throw new FormError(m.fee_levels_pick());
    const body = planBody(draft, year, today);
    if (!plan) return createPlan(unit, key, body);
    const { title, amount, schedule, targetScope } = body;
    return changePlan(unit, key, plan, { title, amount, schedule, targetScope });
  };
  // A change is often one field, so it shows everything at once; only a new fee is led step by step.
  if (plan)
    return (
      <FormDialog
        title={m.fee_plan_edit()}
        submit={m.fee_plan_save_changes()}
        {...{ send, onSaved, onClose }}
      >
        {(errors, changed) =>
          steps.map(({ key, fields }) => <Fragment key={key}>{fields(errors, changed)}</Fragment>)
        }
      </FormDialog>
    );
  return (
    <StepDialog
      title={m.fee_plan_new()}
      submit={m.fee_plan_save()}
      steps={steps}
      review={() => answersOf(draft, year, lists.data?.levels)}
      {...{ send, onSaved, onClose }}
    />
  );
}

/** Every answer of a new fee, as the review shows it. */
function answersOf(draft: PlanDraft, year: Year | undefined, levels: Named[] | undefined) {
  const monthly = draft.kind === "spp";
  const inTerms = !monthly && draft.kind !== "activity" && draft.terms > 1;
  return [
    { label: m.fee_type(), value: kinds[draft.kind]() },
    { label: m.fee_name(), value: draft.title.trim() },
    { label: m.fee_year(), value: year?.name },
    {
      label: monthly ? m.fee_amount_month() : m.fee_amount_total(),
      value: formatRupiah(draft.amount),
    },
    {
      label: inTerms ? m.fee_terms_first() : m.fee_due(),
      value: monthly
        ? m.fee_due_day_value({ day: draft.dueDay })
        : draft.dueOn && shortDay(draft.dueOn),
    },
    ...(inTerms
      ? [{ label: m.fee_terms_count(), value: m.fee_terms_value({ count: draft.terms }) }]
      : []),
    {
      label: m.fee_levels(),
      value: draft.levels
        ? levels
            ?.filter(({ id }) => draft.levels?.includes(id))
            .map(({ name }) => name)
            .join(", ")
        : m.fee_levels_all(),
    },
  ];
}

/** The type and name of a fee. A fee that exists keeps its type and its school year. */
function WhatFields({
  draft,
  years,
  year,
  fixed,
  set,
  error,
  changed,
  onYear,
}: {
  draft: PlanDraft;
  years: Year[];
  year: Year | undefined;
  fixed: boolean;
  set: (patch: Partial<PlanDraft>) => void;
  error: string | undefined;
  changed: () => void;
  onYear: (id: string) => void;
}) {
  return (
    <>
      {!fixed && (
        <Field label={m.fee_type()}>
          <Select
            value={draft.kind}
            onValueChange={(value) => {
              const kind = value as PlanKind;
              // The usual name follows the type until the person writes their own.
              const named = draft.title === kinds[draft.kind]();
              set({
                kind,
                title: named ? (kind === "activity" ? "" : kinds[kind]()) : draft.title,
              });
            }}
            options={options(kinds, planKinds)}
          />
        </Field>
      )}
      <KindNote kind={draft.kind} />
      <Field label={m.fee_name()} hint={m.fee_name_hint()} error={error}>
        <Input
          name="title"
          required
          maxLength={200}
          value={draft.title}
          onChange={(event) => set({ title: event.target.value })}
        />
      </Field>
      {years.length > 1 && !fixed && (
        <Field label={m.fee_year()}>
          <Select
            value={year?.id}
            onValueChange={(id) => {
              changed();
              onYear(id);
            }}
            options={years.map(({ id, name }) => ({ value: id, label: name }))}
          />
        </Field>
      )}
    </>
  );
}

function KindNote({ kind }: { kind: PlanKind }) {
  const note =
    kind === "admission"
      ? m.fee_intake_only()
      : kind === "reenrolment"
        ? m.fee_returning_only()
        : undefined;
  return note && <p className="-mt-3 text-sm text-muted-foreground">{note}</p>;
}

function DueFields({
  draft,
  set,
  year,
  error,
}: {
  draft: PlanDraft;
  set: (patch: Partial<PlanDraft>) => void;
  year: { startsOn: string; endsOn: string } | undefined;
  error: string | undefined;
}) {
  if (draft.kind === "spp")
    return (
      <Field label={m.fee_due_day()}>
        <Select
          value={String(draft.dueDay)}
          onValueChange={(day) => set({ dueDay: Number(day) })}
          options={days}
        />
      </Field>
    );
  const inTerms = draft.terms > 1 && draft.kind !== "activity";
  const terms =
    inTerms && draft.dueOn && draft.amount && year
      ? splitTerms(draft.amount, draft.terms, draft.dueOn, year.startsOn)
      : [];
  return (
    <>
      {draft.kind !== "activity" && (
        <div className="flex flex-col gap-1.5">
          <span className="text-sm font-medium">{m.fee_paid_how()}</span>
          <Segmented
            fill
            label={m.fee_paid_how()}
            value={inTerms ? "terms" : "once"}
            onChange={(to) => set({ terms: to === "terms" ? 3 : 1 })}
            options={[
              { value: "once", label: m.fee_paid_once() },
              { value: "terms", label: m.fee_paid_terms() },
            ]}
          />
        </div>
      )}
      {inTerms && (
        <Field label={m.fee_terms_count()}>
          <Select
            value={String(draft.terms)}
            onValueChange={(count) => set({ terms: Number(count) })}
            options={counts}
          />
        </Field>
      )}
      <Field
        label={inTerms ? m.fee_terms_first() : m.fee_due()}
        hint={inTerms ? m.fee_terms_hint() : undefined}
        error={error}
      >
        <DatePicker
          name="due"
          required
          value={draft.dueOn}
          onChange={(dueOn) => set({ dueOn })}
          min={year?.startsOn}
          max={year?.endsOn}
        />
      </Field>
      {terms.length > 0 && (
        <ol className="divide-y rounded-lg border text-sm">
          {terms.map(({ code, amount, dueOn }, index) => (
            <li key={code} className="flex items-center justify-between gap-3 px-3 py-2">
              <span>{m.fee_term({ number: index + 1 })}</span>
              <span className="text-muted-foreground">{shortDay(dueOn)}</span>
              <span className="font-medium tabular">{formatRupiah(amount)}</span>
            </li>
          ))}
        </ol>
      )}
    </>
  );
}

function Levels({
  options: levels,
  value,
  onChange,
}: {
  options: { value: string; label: string }[];
  value: string[] | undefined;
  onChange: (value: string[] | undefined) => void;
}) {
  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-col gap-1.5">
        <span className="text-sm font-medium">{m.fee_levels()}</span>
        <Segmented
          fill
          label={m.fee_levels()}
          value={value ? "some" : "all"}
          onChange={(to) => onChange(to === "all" ? undefined : [])}
          options={[
            { value: "all", label: m.fee_levels_all() },
            { value: "some", label: m.fee_levels_some() },
          ]}
        />
      </div>
      {value && (
        <CheckList label={m.fee_levels_some()} options={levels} value={value} onChange={onChange} />
      )}
    </div>
  );
}
