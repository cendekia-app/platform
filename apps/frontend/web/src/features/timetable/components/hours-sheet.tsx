import type { LessonHours } from "@cendekia/api-client/academic";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { NumberStepper } from "@cendekia/ui/components/number-stepper";
import { cn } from "@cendekia/ui/lib/utils";
import { PlusIcon, XIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { dayName, weekdays } from "~/lib/week";

import { timetableApi } from "../hooks/timetable-api";
import { part, planFits, shown, timed, toTime, withPlan, type DayPlan } from "../model/hours";

export type HoursDraft = { days: readonly number[]; plan: DayPlan };

/** One school day built from the first bell down: lengths are typed, times follow by themselves. */
export function HoursSheet({
  unit,
  year,
  week,
  draft,
  onSaved,
  onClose,
}: {
  unit: string;
  year: string;
  week: LessonHours;
  draft: HoursDraft;
  onSaved: (saved: LessonHours) => void;
  onClose: () => void;
}) {
  const [chosen, choose] = useState(draft.days);
  const [plan, setPlan] = useState(draft.plan);
  const taken = week.days
    .map(({ weekday }) => weekday)
    .filter((day) => !draft.days.includes(day) && chosen.includes(day));
  const lesson = plan.parts.findLast(({ label }) => label === undefined)?.minutes ?? 40;
  return (
    <FormDialog
      wide
      title={draft.days.length ? m.tt_edit_hours() : m.tt_set_hours()}
      submit={m.sub_save()}
      send={() => {
        if (!chosen.length) throw new FormError(m.tt_pick_days());
        if (!planFits(plan)) throw new FormError(m.tt_check_parts());
        return timetableApi.saveHours(
          unit,
          year,
          week.version,
          withPlan(week, draft.days, chosen, plan),
        );
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => {
        const change = (parts: DayPlan["parts"]) => {
          changed();
          setPlan({ ...plan, parts });
        };
        return (
          <>
            <fieldset className="flex flex-col gap-2">
              <legend className="mb-2 text-sm font-medium">{m.tt_days()}</legend>
              <div className="flex flex-wrap gap-2">
                {weekdays.map((day) => {
                  const on = chosen.includes(day);
                  return (
                    <button
                      key={day}
                      type="button"
                      aria-pressed={on}
                      onClick={() => {
                        changed();
                        choose(
                          on
                            ? chosen.filter((d) => d !== day)
                            : [...chosen, day].toSorted((a, b) => a - b),
                        );
                      }}
                      className={cn(
                        "min-h-10 rounded-md px-3 text-sm shadow-control outline-none focus-visible:shadow-focus",
                        on
                          ? "bg-primary-soft font-medium text-primary-ink shadow-selected"
                          : "bg-card",
                      )}
                    >
                      {dayName(day)}
                    </button>
                  );
                })}
              </div>
              {taken.length > 0 && (
                <p className="text-sm text-warning-ink">
                  {m.tt_replaces({ days: taken.map(dayName).join(", ") })}
                </p>
              )}
            </fieldset>
            <Field label={m.tt_first_bell()} className="w-36">
              <Input
                type="time"
                required
                value={plan.start}
                onChange={(event) => {
                  if (event.target.value) setPlan({ ...plan, start: event.target.value });
                }}
              />
            </Field>
            <ol className="@container flex flex-col divide-y border-y" aria-label={m.tt_parts()}>
              {timed(plan).map((row, i) => (
                <li key={row.key} className="@container flex items-center gap-2 py-2 text-sm">
                  <div className="flex min-w-0 flex-1 flex-col gap-1 @lg:flex-row @lg:items-center @lg:gap-3">
                    <span className="w-24 shrink-0 text-muted-foreground tabular">
                      {shown(row.startsAt)}–{shown(row.endsAt)}
                    </span>
                    <span className="min-w-0 flex-1">
                      {row.number === undefined ? (
                        <Input
                          aria-label={m.tt_break_name()}
                          maxLength={40}
                          value={row.label}
                          onChange={(event) =>
                            change(
                              plan.parts.map((p, n) =>
                                n === i ? { ...p, label: event.target.value } : p,
                              ),
                            )
                          }
                        />
                      ) : (
                        <span className="font-medium">
                          {m.tt_hour({ number: formatNumber(row.number) })}
                        </span>
                      )}
                    </span>
                  </div>
                  <NumberStepper
                    className="w-28 shrink-0"
                    label={m.tt_minutes({ time: shown(row.startsAt) })}
                    min={0}
                    max={240}
                    value={row.minutes}
                    onValueChange={(minutes) =>
                      change(plan.parts.map((p, n) => (n === i ? { ...p, minutes } : p)))
                    }
                  />
                  <Button
                    size="icon"
                    variant="ghost"
                    aria-label={m.tt_remove_part({ time: shown(row.startsAt) })}
                    onClick={() => change(plan.parts.filter((_part, n) => n !== i))}
                  >
                    <XIcon />
                  </Button>
                </li>
              ))}
            </ol>
            <div className="flex flex-wrap gap-2">
              <Button onClick={() => change([...plan.parts, part(lesson)])}>
                <PlusIcon />
                {m.tt_add_hour()}
              </Button>
              <Button onClick={() => change([...plan.parts, part(15, m.tt_break())])}>
                <PlusIcon />
                {m.tt_add_break()}
              </Button>
            </div>
            {plan.parts.length > 0 && (
              <output className="text-sm text-muted-foreground">
                {m.tt_ends_at({
                  time: shown(timed(plan).at(-1)?.endsAt ?? toTime(0)),
                })}
              </output>
            )}
          </>
        );
      }}
    </FormDialog>
  );
}
