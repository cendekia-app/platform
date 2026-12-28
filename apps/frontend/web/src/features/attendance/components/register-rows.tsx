import type { Pupil } from "@cendekia/api-client/attendance";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { cn } from "@cendekia/ui/lib/utils";

import { daySpan } from "~/lib/week";

import { choiceLabel, choices, type Choice, type Draft } from "../model/marks";

const picked: Record<Choice, string> = {
  hadir: "has-checked:bg-success-soft has-checked:text-success-ink",
  telat: "has-checked:bg-warning-soft has-checked:text-warning-ink",
  sakit: "has-checked:bg-primary-soft has-checked:text-primary-ink",
  izin: "has-checked:bg-primary-soft has-checked:text-primary-ink",
  alpa: "has-checked:bg-destructive-soft has-checked:text-destructive-ink",
};
const tone: Record<Choice, BadgeTone> = {
  hadir: "success",
  telat: "warning",
  sakit: "info",
  izin: "info",
  alpa: "danger",
};

/** The class, in the order given. Every mark is one tap away; the arrow keys move between a pupil's marks. */
export function RegisterRows({
  pupils,
  draft,
  accepted,
  editing,
  locked,
  onPick,
}: {
  pupils: readonly Pupil[];
  draft: Draft;
  accepted: Draft;
  editing: boolean;
  locked: boolean;
  onPick: (pupil: string, choice: Choice) => void;
}) {
  return (
    <ul className="flex flex-col divide-y divide-border px-3 pb-2 sm:px-5">
      {pupils.map(({ id, name, leave, arrival }, index) => {
        const choice = draft[id];
        const before = editing ? accepted[id] : undefined;
        return (
          <li
            key={id}
            data-open={editing && !choice ? "" : undefined}
            className="grid items-center gap-x-4 gap-y-2 py-2.5 @2xl:grid-cols-[1fr_auto]"
          >
            <div className="flex min-w-0 items-center gap-3">
              {editing && (
                <span className="w-5 shrink-0 text-right text-xs text-faint-foreground tabular">
                  {index + 1}
                </span>
              )}
              <Avatar name={name} size="md" aria-hidden="true" />
              <span className="min-w-0 flex-1">
                <span className="block truncate text-sm font-medium">{name}</span>
                {before && before !== choice && (
                  <span className="block text-xs text-muted-foreground">
                    {m.presence_before({ mark: choiceLabel[before]() })}
                  </span>
                )}
                {arrival && (
                  <span className="block text-sm text-muted-foreground tabular-nums">
                    {m.gate_time({ time: arrival.localTime })}
                  </span>
                )}
                {leave && (
                  <span className="block text-xs text-muted-foreground">
                    {m.presence_guardian_says({
                      kind: choiceLabel[leave.kind](),
                      days: daySpan(leave.firstDay, leave.lastDay),
                    })}
                  </span>
                )}
              </span>
              {!editing && choice && <Badge tone={tone[choice]}>{choiceLabel[choice]()}</Badge>}
            </div>
            {editing && (
              <MarkPicker
                name={name}
                pupil={id}
                value={choice}
                locked={locked}
                onPick={(next) => onPick(id, next)}
              />
            )}
          </li>
        );
      })}
    </ul>
  );
}

function MarkPicker({
  name,
  pupil,
  value,
  locked,
  onPick,
}: {
  name: string;
  pupil: string;
  value: Choice | undefined;
  locked: boolean;
  onPick: (choice: Choice) => void;
}) {
  return (
    <fieldset disabled={locked} className="min-w-0">
      <legend className="sr-only">{m.presence_marks_of({ name })}</legend>
      <div className="grid grid-cols-5 gap-0.5 rounded-md bg-muted p-0.5 ring-hairline @2xl:w-80">
        {choices.map((choice) => (
          <label
            key={choice}
            className={cn(
              "relative grid h-8 cursor-pointer place-items-center rounded-sm text-xs font-medium text-muted-foreground transition-colors select-none @sm:text-sm pointer-coarse:h-11",
              "hover:text-foreground has-checked:shadow-control has-focus-visible:shadow-focus has-disabled:cursor-default has-disabled:opacity-70",
              picked[choice],
            )}
          >
            <input
              type="radio"
              name={`presence-${pupil}`}
              value={choice}
              checked={value === choice}
              onChange={() => onPick(choice)}
              className="absolute inset-0 cursor-pointer opacity-0 disabled:cursor-default"
            />
            {choiceLabel[choice]()}
          </label>
        ))}
      </div>
    </fieldset>
  );
}
