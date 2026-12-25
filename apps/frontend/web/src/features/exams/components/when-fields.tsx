import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";

import { Check } from "~/components/forms/check";
import type { FormErrors } from "~/components/forms/form-sheet";
import { addDays } from "~/lib/week";

import { closing, type When } from "../model/arrangement";

/** The server keeps an exam open for at most two weeks. */
const longestOpen = 14;

/** The day of an exam on paper, or the hours in which pupils may start on screen. */
export function WhenFields({
  when,
  minutes,
  screens,
  errors,
  onChange,
}: {
  when: When;
  minutes: number;
  /** Whether the school lets pupils take exams on screen. */
  screens: boolean;
  errors: FormErrors;
  onChange: (when: When) => void;
}) {
  const set = (part: Partial<When>) => onChange({ ...when, ...part });
  const end = closing(when, minutes);
  return (
    <>
      {(screens || when.onScreen) && (
        <Check
          label={m.exm_on_screen()}
          checked={when.onScreen}
          onChange={(onScreen) => set({ onScreen })}
        />
      )}
      {when.onScreen ? (
        <>
          <Moment
            day={{ label: m.exm_opens(), name: "opensOn", value: when.day }}
            clock={{ label: m.exm_opens_at(), name: "opensAt", value: when.opens }}
            errors={errors}
            onDay={(day) => set({ day })}
            onClock={(opens) => set({ opens })}
          />
          <Moment
            day={{ label: m.exm_closes(), name: "closesOn", value: end.day }}
            clock={{ label: m.exm_closes_at(), name: "closesAt", value: end.clock }}
            min={when.day}
            max={addDays(when.day, longestOpen)}
            errors={errors}
            onDay={(closesDay) => set({ closesDay })}
            onClock={(closes) => set({ closes })}
          />
        </>
      ) : (
        <Field label={m.exm_held_on()} error={errors.heldOn}>
          <DatePicker name="heldOn" value={when.day} onChange={(day) => set({ day })} />
        </Field>
      )}
    </>
  );
}

/** How far an exam on screen protects itself. */
export function GuardFields({ when, onChange }: { when: When; onChange: (when: When) => void }) {
  return (
    <>
      <Field label={m.exm_guard()}>
        <ChoiceGroup
          value={when.guarded ? "focus" : "none"}
          onValueChange={(value) => onChange({ ...when, guarded: value === "focus" })}
        >
          <ChoiceItem value="focus">
            <Choice title={m.exm_guard_focus()} about={m.exm_guard_focus_about()} />
          </ChoiceItem>
          <ChoiceItem value="none">
            <Choice title={m.exm_guard_none()} about={m.exm_guard_none_about()} />
          </ChoiceItem>
        </ChoiceGroup>
      </Field>
      <Check
        label={m.exm_shuffled()}
        checked={when.shuffled}
        onChange={(shuffled) => onChange({ ...when, shuffled })}
      />
    </>
  );
}

const Choice = ({ title, about }: { title: string; about: string }) => (
  <span className="flex flex-col gap-0.5">
    <span className="font-medium">{title}</span>
    <span className="text-muted-foreground">{about}</span>
  </span>
);

type Part = { label: string; name: string; value: string };

function Moment({
  day,
  clock,
  min,
  max,
  errors,
  onDay,
  onClock,
}: {
  day: Part;
  clock: Part;
  min?: string;
  max?: string;
  errors: FormErrors;
  onDay: (day: string) => void;
  onClock: (clock: string) => void;
}) {
  return (
    <div className="grid gap-3 sm:grid-cols-[1fr_8rem]">
      <Field label={day.label} error={errors[day.name]}>
        <DatePicker name={day.name} value={day.value} min={min} max={max} onChange={onDay} />
      </Field>
      <Field label={clock.label} error={errors[clock.name]}>
        <Input
          name={clock.name}
          type="time"
          required
          value={clock.value}
          onChange={(event) => onClock(event.target.value)}
        />
      </Field>
    </div>
  );
}
