import type { Pupil } from "@cendekia/api-client/attendance";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { cn } from "@cendekia/ui/lib/utils";
import { type CSSProperties, useState } from "react";

import { daySpan } from "~/lib/week";

import {
  choiceByLetter,
  choiceLabel,
  letters,
  nextChoice,
  type Choice,
  type Draft,
} from "../model/marks";

const disc: Record<Choice, string> = {
  hadir: "bg-success-soft text-success-ink",
  sakit: "bg-warning text-warning-foreground",
  izin: "bg-primary text-primary-foreground",
  alpa: "bg-destructive text-destructive-foreground",
  telat: "bg-foreground text-background",
};

/** The round letter of a mark. Present is a soft green, so the full colours point at who is not. */
function Letter({ choice }: { choice: Choice | undefined }) {
  return (
    <span
      aria-hidden
      className={cn(
        "grid size-8 shrink-0 place-items-center rounded-full text-sm font-semibold transition-colors",
        choice ? disc[choice] : "text-muted-foreground ring-hairline",
      )}
    >
      {choice ? letters[choice] : "–"}
    </span>
  );
}

/** The class as one plain list, read down the columns like the paper register. A tap on a pupil goes to the next letter; the letter's key sets it directly. */
export function RegisterTiles({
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
  const [last, setLast] = useState("");
  return (
    <>
      <ul
        style={
          {
            "--half": Math.ceil(pupils.length / 2),
            "--third": Math.ceil(pupils.length / 3),
          } as CSSProperties
        }
        className="grid gap-x-10 px-3 pb-3 sm:px-5 @xl:grid-flow-col @xl:grid-cols-2 @xl:grid-rows-[repeat(var(--half),auto)] @4xl:grid-cols-3 @4xl:grid-rows-[repeat(var(--third),auto)]"
      >
        {pupils.map((pupil, index) => {
          const { id, name } = pupil;
          const choice = draft[id];
          const pick = (next: Choice) => {
            onPick(id, next);
            setLast(`${name}: ${choiceLabel[next]()}`);
          };
          const look = cn(
            "-mb-px flex min-h-11 w-full items-center gap-3 rounded-lg py-1 text-left",
          );
          const body = (
            <>
              {editing && (
                <span className="w-5 shrink-0 text-right text-xs text-muted-foreground tabular">
                  {index + 1}
                </span>
              )}
              <Avatar name={name} size="md" aria-hidden="true" />
              <PupilText
                pupil={pupil}
                choice={choice}
                before={editing ? accepted[id] : undefined}
              />
              <Letter choice={choice} />
            </>
          );
          return (
            <li key={id} className="flex min-w-0 border-b">
              {editing ? (
                <button
                  type="button"
                  data-open={choice ? undefined : ""}
                  aria-label={`${name}: ${choice ? choiceLabel[choice]() : m.presence_open_short()}`}
                  aria-describedby={`presence-${id}`}
                  disabled={locked}
                  onClick={() => pick(nextChoice(choice))}
                  onKeyDown={(event) => {
                    const typed = choiceByLetter(event.key);
                    if (typed && !event.ctrlKey && !event.metaKey && !event.altKey) pick(typed);
                  }}
                  className={cn(
                    look,
                    "cursor-pointer touch-manipulation scroll-mb-32 outline-none select-none",
                    "transition focus-visible:shadow-focus active:bg-muted disabled:cursor-default disabled:opacity-70",
                  )}
                >
                  {body}
                </button>
              ) : (
                <div className={look}>{body}</div>
              )}
            </li>
          );
        })}
      </ul>
      <output className="sr-only">{last}</output>
    </>
  );
}

/** The name and what the teacher should know beside it: the saved mark, the arrival at the gate, or what the guardian wrote. */
function PupilText({
  pupil: { id, name, leave, arrival },
  choice,
  before,
}: {
  pupil: Pupil;
  choice: Choice | undefined;
  before: Choice | undefined;
}) {
  const moved = before && before !== choice;
  return (
    <span className="min-w-0 flex-1">
      <span className="line-clamp-2 text-sm leading-tight font-medium wrap-anywhere">{name}</span>
      <span id={`presence-${id}`} className="text-xs leading-tight text-muted-foreground">
        {choice && (
          <span className={cn("block", choice === "hadir" && !moved && "sr-only")}>
            {choiceLabel[choice]()}
            {moved && `. ${m.presence_before({ mark: choiceLabel[before]() })}`}
          </span>
        )}
        {arrival && (
          <span className="block tabular-nums">
            {m.gate_arrived_at({ time: arrival.localTime })}
          </span>
        )}
        {leave && (
          <span className="block">
            {m.presence_guardian_says({
              kind: choiceLabel[leave.kind](),
              days: daySpan(leave.firstDay, leave.lastDay),
            })}
          </span>
        )}
      </span>
    </span>
  );
}
