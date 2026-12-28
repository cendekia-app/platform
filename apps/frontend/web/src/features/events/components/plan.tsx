import type { ProgrammeDesk, ProgrammeList, ProgrammeSaved } from "@cendekia/api-client/events";
import type { SchoolEvent } from "@cendekia/api-client/roster";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { StepDialog, type FormStep } from "~/components/forms/step-dialog";
import { shortPlainDay } from "~/lib/day-text";
import { formText } from "~/lib/form-text";

import { events } from "../api/plans";

type PlanInfo = { unit: string; data: ProgrammeList; desk?: ProgrammeDesk };
function useSchedule({ unit, data, desk }: PlanInfo) {
  const plan = desk?.plan;
  const [day, pick] = useState(desk?.head.startsOn ?? data.today);
  const [chosen, choose] = useState(plan?.calendarId ?? "");
  const calendar = useQuery({
    queryKey: ["events", unit, "schedule", day],
    queryFn: () => events(unit).schedule(day),
    staleTime: Infinity,
    enabled: !!day,
    gcTime: 0,
  });
  const slot = calendar.data?.find((s) => s.id === chosen);

  const step: FormStep = {
    key: "day",
    label: m.evs_schedule(),
    missing: () => (slot ? undefined : m.evs_pick_needed()),
    fields: (errors, change) => (
      <>
        <Field label={m.evs_date()} error={errors.day}>
          <DatePicker
            name="day"
            value={day}
            today={data.today}
            required
            onChange={(value) => {
              pick(value);
              choose("");
              change();
            }}
          />
        </Field>
        {day && (
          <ListState query={calendar} explain={errorMessage}>
            {(items) =>
              items.length ? (
                <Field label={m.evs_pick()} error={errors.activity}>
                  <SearchSelect
                    name="activity"
                    value={chosen}
                    required
                    onValueChange={(id) => {
                      choose(id);
                      change();
                    }}
                    options={items.map((s) => ({
                      value: s.id,
                      label: s.title + (s.note ? " / " + s.note : ""),
                    }))}
                  />
                </Field>
              ) : (
                <p className="text-sm">
                  {m.evs_no_dates()} {m.evs_calendar_hint()}
                </p>
              )
            }
          </ListState>
        )}
        <Field label={m.evs_venue()} error={errors.venue}>
          <Input required name="venue" defaultValue={plan?.venue} maxLength={120} />
        </Field>
        <Field label={m.evs_proposal()} error={errors.proposal}>
          <Input required name="proposal" defaultValue={plan?.proposal} maxLength={100} />
        </Field>
      </>
    ),
  };
  return { step, slot };
}
function tasks(
  { data, desk }: PlanInfo,
  slot: SchoolEvent | undefined,
  rows: number[],
  set: (rows: number[]) => void,
): FormStep {
  const plan = desk?.plan;
  return {
    key: "team",
    label: m.evs_committee(),
    missing: () => (data.staff.length ? undefined : m.evs_no_team()),
    fields: (errors, change) => (
      <>
        {rows.map((i) => (
          <div key={i} className="grid gap-3">
            <Field label={m.evs_task()} error={errors["work" + i]}>
              <Input
                required
                name={"work" + i}
                maxLength={120}
                defaultValue={plan?.tasks[i]?.work}
              />
            </Field>
            <Field label={m.evs_responsible()} error={errors["staff" + i]}>
              <SearchSelect
                required
                name={"staff" + i}
                defaultValue={plan?.tasks[i]?.staffId}
                options={data.staff.map((s) => ({ value: s.id, label: s.name }))}
                onValueChange={change}
              />
            </Field>
            <Field label={m.evs_due()} error={errors["due" + i]}>
              <DatePicker
                key={slot?.id}
                name={"due" + i}
                required
                today={data.today}
                defaultValue={plan?.tasks[i]?.due ?? slot?.startsOn}
                max={slot?.endsOn}
                onChange={change}
              />
            </Field>
            {rows.length > 1 && (
              <Button
                type="button"
                onClick={() => {
                  set(rows.filter((x) => x !== i));
                  change();
                }}
              >
                {m.evs_remove()}
              </Button>
            )}
          </div>
        ))}
        {rows.length < 100 && (
          <Button
            type="button"
            onClick={() => {
              set([...rows, Math.max(plan?.tasks.length ?? 0, Math.max(...rows) + 1)]);
              change();
            }}
          >
            {m.evs_another()}
          </Button>
        )}
      </>
    ),
  };
}

export function Plan({
  unit,
  data,
  desk,
  onClose,
  onSaved,
}: {
  unit: string;
  data: ProgrammeList;
  desk?: ProgrammeDesk;
  onClose: () => void;
  onSaved: (result: ProgrammeSaved) => void;
}) {
  const plan = desk?.plan;
  const { step, slot } = useSchedule({ unit, data, desk });
  const [budget, amount] = useState(plan?.budget ?? 0);
  const [rows, set] = useState(() => plan?.tasks.map((_, i) => i) ?? [0]);
  const entry = (form: FormData, selected: SchoolEvent) => ({
    calendarId: selected.id,
    calendarVersion: selected.version,
    venue: formText(form, "venue"),
    proposal: formText(form, "proposal"),
    capacity: Number(formText(form, "capacity")),
    funding: formText(form, "funding"),
    budget,
    tasks: rows.map((i) => ({
      staffId: formText(form, "staff" + i),
      work: formText(form, "work" + i),
      due: formText(form, "due" + i),
    })),
  });
  return (
    <StepDialog
      title={plan ? m.evs_edit() : m.evs_create()}
      submit={m.evs_save()}
      onClose={onClose}
      onSaved={onSaved}
      send={(key, form) => events(unit).draft(key, entry(form, slot!), desk?.head)}
      steps={[
        step,
        {
          key: "costs",
          label: m.evs_costs(),
          fields: (errors) => (
            <>
              <Field label={m.evs_capacity()} error={errors.capacity}>
                <Input
                  name="capacity"
                  type="number"
                  inputMode="numeric"
                  min={1}
                  max={10000}
                  required
                  defaultValue={plan?.capacity}
                />
              </Field>
              <Field label={m.evs_funding()} error={errors.funding}>
                <Input name="funding" required maxLength={100} defaultValue={plan?.funding} />
              </Field>
              <Field label={m.evs_budget()} hint={m.evs_zero()} error={errors.budget}>
                <RupiahInput value={budget} name="budget" onValueChange={amount} />
              </Field>
            </>
          ),
        },
        tasks({ unit, data, desk }, slot, rows, set),
      ]}
      review={(form) => {
        const draft = entry(form, slot!);
        return [
          { label: m.evs_title(), value: slot?.title },
          { label: m.evs_schedule(), value: shortPlainDay(slot!.startsOn) },
          { label: m.evs_venue(), value: draft.venue },
          { label: m.evs_proposal(), value: draft.proposal },
          { label: m.evs_capacity(), value: formatNumber(draft.capacity) },
          { label: m.evs_funding(), value: draft.funding },
          { label: m.evs_budget(), value: formatRupiah(budget) },
          ...draft.tasks.map((t, i) => ({
            label: m.evs_task() + " " + formatNumber(i + 1),
            value: [
              t.work,
              data.staff.find((s) => s.id === t.staffId)?.name,
              shortPlainDay(t.due),
            ].join(" / "),
          })),
        ];
      }}
    />
  );
}
