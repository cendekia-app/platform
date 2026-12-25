import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { DownloadSimpleIcon } from "@phosphor-icons/react";

import { Check } from "~/components/forms/check";
import { Failure, type FormErrors } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { saveFile } from "~/lib/spreadsheet";
import { addDays } from "~/lib/week";

import { examApi } from "../hooks/exam-api";
import { closing, type Guard, type When } from "../model/arrangement";

export const guards: Record<Guard, () => string> = {
  none: m.exm_guard_none,
  focus: m.exm_guard_focus,
  locked: m.exm_guard_locked,
};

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
export function GuardFields({
  unit,
  when,
  locks,
  onChange,
}: {
  unit: string;
  when: When;
  /** Whether the school uses Safe Exam Browser. */
  locks: boolean;
  onChange: (when: When) => void;
}) {
  const choices = [
    { value: "focus", about: m.exm_guard_focus_about() },
    ...(locks || when.guard === "locked"
      ? [{ value: "locked", about: m.exm_guard_locked_about() } as const]
      : []),
    { value: "none", about: m.exm_guard_none_about() },
  ] as const;
  return (
    <>
      <Field label={m.exm_guard()}>
        <ChoiceGroup
          value={when.guard}
          onValueChange={(value) => {
            const next = choices.find((one) => one.value === value);
            if (next) onChange({ ...when, guard: next.value });
          }}
        >
          {choices.map(({ value, about }) => (
            <ChoiceItem key={value} value={value}>
              <Choice title={guards[value]()} about={about} />
            </ChoiceItem>
          ))}
        </ChoiceGroup>
      </Field>
      {when.guard === "locked" && <BrowserFile unit={unit} />}
      <Check
        label={m.exm_shuffled()}
        checked={when.shuffled}
        onChange={(shuffled) => onChange({ ...when, shuffled })}
      />
    </>
  );
}

/** The computers need it once; it is the same for every exam. */
function BrowserFile({ unit }: { unit: string }) {
  const command = useCommand<void, Blob>({
    send: () => examApi.browserFile(unit),
    done: (file) => saveFile(file, "ujian-cendekia.seb"),
  });
  return (
    <div className="flex flex-col items-start gap-2 rounded-lg bg-subtle p-4 text-sm">
      <p className="text-muted-foreground">{m.exm_browser_file_about()}</p>
      <Button type="button" loading={command.busy} onClick={() => command.run()}>
        <DownloadSimpleIcon aria-hidden />
        {m.exm_browser_file()}
      </Button>
      <Failure text={command.failure} />
    </div>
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
