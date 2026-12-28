import type { FeePlan, FeeReliefCreate, FeeReliefTerms } from "@cendekia/api-client/finance";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { NumberInput } from "@cendekia/ui/components/number-input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage, FormError } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PersonPicker, type Found } from "~/components/directory/person-picker";
import { FormDialog } from "~/components/forms/form-sheet";

import { activePlans, findStudents, proposeRelief } from "../hooks/fees-api";
import { reference } from "../model/payment";
import { currentPeriod, periodsOf, periodText } from "../model/periods";
import { options, reliefModes, reliefReasons } from "../model/words";
import { EvidenceField } from "./evidence-field";

type Mode = FeeReliefTerms["mode"];
/** Both amounts stay as typed while the kind of relief changes; only the chosen one is sent. */
type Worth = { mode: Mode; amount: number; percent: number };
const termsOf = ({ mode, amount, percent }: Worth): FeeReliefTerms => ({
  mode,
  amount: mode === "amount" ? amount : undefined,
  basisPoints: mode === "rate" ? Math.round(percent * 100) : undefined,
});

/** Asks for a discount or a waiver for one child over a run of bills, decided once for the whole run. */
export function ReliefForm({
  unit,
  onSent,
  onClose,
}: {
  unit: string;
  onSent: () => void;
  onClose: () => void;
}) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const [person, setPerson] = useState<Found>();
  const [planId, setPlanId] = useState<string>();
  const [range, setRange] = useState<{ from?: string; through?: string }>({});
  const [worth, setWorth] = useState<Worth>({ mode: "rate", amount: 0, percent: 50 });
  const query = useQuery({
    queryKey: ["fees", unit, "active-plans"],
    queryFn: () => activePlans(unit),
    gcTime: 0,
  });
  const plan = query.data?.find(({ id }) => id === planId) ?? query.data?.[0];
  const periods = plan ? periodsOf(plan) : [];
  const from = range.from ?? (plan && currentPeriod(plan, today));
  const through = range.through ?? periods.at(-1);
  return (
    <FormDialog
      title={m.fee_relief_new()}
      description={m.fee_relief_note()}
      submit={m.fee_send()}
      onClose={onClose}
      onSaved={() => {
        toast.success(m.fee_sent());
        onSent();
      }}
      send={async (key, form) => {
        if (!plan || !person || !from || !through) throw new FormError(m.fee_run_no_plan());
        if (periods.indexOf(from) > periods.indexOf(through))
          throw new FormError(m.fee_relief_range_wrong());
        return proposeRelief(unit, key, {
          feePlanId: plan.id,
          studentId: person.id,
          fromOccurrence: from,
          throughOccurrence: through,
          reason: form.get("reason") as FeeReliefCreate["reason"],
          evidenceReference: reference(form.get("evidence") as string),
          terms: termsOf(worth),
        });
      }}
    >
      {(errors, changed) => (
        <ListState
          query={query}
          explain={errorMessage}
          empty={
            query.data && !plan ? (
              <p className="text-sm text-muted-foreground">{m.fee_run_no_plan()}</p>
            ) : undefined
          }
        >
          {(plans) => (
            <>
              <PersonPicker
                source={["fees", unit]}
                find={(term) => findStudents(unit, term)}
                label={m.fee_student()}
                placeholder={m.fee_search_student()}
                picked={person}
                onPick={(found) => {
                  changed();
                  setPerson(found);
                }}
                error={errors.subject}
              />
              <Field label={m.fee_relief_plan()}>
                <Select
                  value={plan?.id}
                  onValueChange={(id) => {
                    changed();
                    setPlanId(id);
                    setRange({});
                  }}
                  options={plans.map(({ id, title }) => ({ value: id, label: title }))}
                />
              </Field>
              {plan && periods.length > 1 && (
                <Range
                  plan={plan}
                  periods={periods}
                  from={from}
                  through={through}
                  onChange={(next) => {
                    changed();
                    setRange((now) => ({ ...now, ...next }));
                  }}
                />
              )}
              <Terms
                worth={worth}
                errors={errors}
                onMode={(mode) => {
                  changed();
                  setWorth((now) => ({ ...now, mode }));
                }}
                onChange={(patch) => setWorth((now) => ({ ...now, ...patch }))}
              />
              <ReasonField error={errors.reason} />
              <EvidenceField error={errors.evidence} />
            </>
          )}
        </ListState>
      )}
    </FormDialog>
  );
}

function ReasonField({ error }: { error: string | undefined }) {
  return (
    <Field label={m.fee_relief_reason()} error={error}>
      <Select
        name="reason"
        required
        placeholder={m.search_select_prompt()}
        options={options(reliefReasons)}
      />
    </Field>
  );
}

function Range({
  plan,
  periods,
  from,
  through,
  onChange,
}: {
  plan: FeePlan;
  periods: string[];
  from: string | undefined;
  through: string | undefined;
  onChange: (range: { from?: string; through?: string }) => void;
}) {
  const choices = periods.map((value) => ({ value, label: periodText(value) }));
  const monthly = plan.kind === "spp";
  return (
    <div className="grid gap-5 sm:grid-cols-2 sm:gap-3">
      <Field label={monthly ? m.fee_relief_from() : m.fee_relief_from_period()}>
        <Select value={from} onValueChange={(to) => onChange({ from: to })} options={choices} />
      </Field>
      <Field label={monthly ? m.fee_relief_through() : m.fee_relief_through_period()}>
        <Select
          value={through}
          onValueChange={(to) => onChange({ through: to })}
          options={choices}
        />
      </Field>
    </div>
  );
}

/** A share of the fee, a fixed amount, or all of it. */
function Terms({
  worth: { mode, amount, percent },
  errors,
  onMode,
  onChange,
}: {
  worth: Worth;
  errors: Readonly<Record<string, string>>;
  onMode: (mode: Mode) => void;
  onChange: (patch: Partial<Worth>) => void;
}) {
  return (
    <>
      <div className="flex flex-col gap-1.5">
        <span className="text-sm font-medium">{m.fee_relief_terms()}</span>
        <Segmented<Mode>
          fill
          label={m.fee_relief_terms()}
          value={mode}
          onChange={onMode}
          options={options(reliefModes, ["rate", "amount", "waiver"])}
        />
      </div>
      {mode === "amount" && (
        <Field label={m.fee_relief_amount()} error={errors.amount}>
          <RupiahInput
            name="amount"
            required
            value={amount}
            onValueChange={(next) => onChange({ amount: next })}
          />
        </Field>
      )}
      {mode === "rate" && (
        <Field label={m.fee_relief_rate()} error={errors.percent}>
          <NumberInput
            name="percent"
            required
            min={1}
            max={100}
            value={percent}
            onValueChange={(next) => onChange({ percent: next })}
          />
        </Field>
      )}
    </>
  );
}
