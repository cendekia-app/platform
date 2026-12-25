import type { FeePlan } from "@cendekia/api-client/finance";
import { formatIsoDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Field } from "@cendekia/ui/components/field";
import { Notice } from "@cendekia/ui/components/notice";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage, FormError } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PersonPicker, type Found } from "~/components/directory/person-picker";
import { CheckList } from "~/components/forms/check-list";
import { FormDialog } from "~/components/forms/form-sheet";

import { activePlans, findStudents, issueEarly } from "../hooks/fees-api";
import { amountOf, periodsOf, periodText } from "../model/periods";

const splits = ({ kind, schedule }: FeePlan) => kind === "spp" || Boolean(schedule.installments);
function later(plan: FeePlan, today: string) {
  return periodsOf(plan).filter((period) => {
    const from =
      plan.schedule.installments?.find(({ code }) => code === period)?.eligibilityOn ??
      `${period}-01`;
    return from > today;
  });
}

/** Bills months ahead for a family that wants to pay early. They hear first that the money cannot come back this way. */
export function EarlySheet({
  unit,
  onIssued,
  onClose,
}: {
  unit: string;
  onIssued: () => void;
  onClose: () => void;
}) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const [person, setPerson] = useState<Found>();
  const [planId, setPlanId] = useState<string>();
  const [periods, setPeriods] = useState<string[]>([]);
  const [told, setTold] = useState(false);
  const query = useQuery({
    queryKey: ["fees", unit, "active-plans"],
    queryFn: () => activePlans(unit),
    gcTime: 0,
  });
  const plans = (query.data ?? []).filter((plan) => splits(plan) && later(plan, today).length);
  const plan = plans.find(({ id }) => id === planId) ?? plans[0];
  return (
    <FormDialog
      title={m.fee_early_issue()}
      description={m.fee_early_who()}
      submit={m.fee_early_submit()}
      onClose={onClose}
      onSaved={() => {
        toast.success(m.fee_run_done({ count: periods.length }));
        onIssued();
      }}
      send={async (key) => {
        if (!plan || !person) throw new FormError(m.fee_early_none());
        if (!periods.length) throw new FormError(m.fee_early_months_pick());
        if (!told) throw new FormError(m.fee_early_ack_needed());
        return issueEarly(unit, key, {
          feePlanId: plan.id,
          studentId: person.id,
          occurrences: periods.toSorted((a, b) => a.localeCompare(b)),
          refundPolicyAcknowledged: true,
        });
      }}
    >
      {(errors, changed) => (
        <ListState
          query={query}
          explain={errorMessage}
          empty={
            query.data && !plan ? (
              <p className="text-sm text-muted-foreground">{m.fee_early_none()}</p>
            ) : undefined
          }
        >
          {() =>
            plan && (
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
                <Field label={m.fee_type()}>
                  <Select
                    value={plan.id}
                    onValueChange={(id) => {
                      changed();
                      setPlanId(id);
                      setPeriods([]);
                    }}
                    options={plans.map(({ id, title }) => ({ value: id, label: title }))}
                  />
                </Field>
                <CheckList
                  label={m.fee_early_months()}
                  options={later(plan, today).map((value) => ({ value, label: periodText(value) }))}
                  value={periods}
                  onChange={(next) => {
                    changed();
                    setPeriods(next);
                  }}
                />
                {periods.length > 0 && (
                  <p className="flex justify-between gap-3 text-sm font-medium">
                    <span>{m.fee_run_total()}</span>
                    <span className="tabular">
                      {formatRupiah(periods.reduce((all, at) => all + amountOf(plan, at), 0))}
                    </span>
                  </p>
                )}
                <Notice tone="warning" title={m.fee_early_notice()} />
                <label className="flex min-h-11 items-center gap-2.5 text-sm">
                  <Checkbox
                    checked={told}
                    onCheckedChange={(on) => {
                      changed();
                      setTold(on === true);
                    }}
                  />
                  {m.fee_early_ack()}
                </label>
              </>
            )
          }
        </ListState>
      )}
    </FormDialog>
  );
}
