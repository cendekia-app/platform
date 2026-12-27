import type { ClassTimetable, Timetable } from "@cendekia/api-client/academic";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { cn } from "@cendekia/ui/lib/utils";
import { type ReactNode, useState } from "react";

import { LeaveGuard } from "~/components/flow/leave-guard";
import { useCommand } from "~/components/forms/use-command";

import { timetableApi } from "../hooks/timetable-api";
import { dayName } from "../model/hours";
import {
  cellsOf,
  elsewhere,
  hoursPer,
  lessonsOf,
  placed,
  sameCells,
  toneBySubject,
  type Tile,
} from "../model/schedule";
import { TileText, tileClass, WeekTable, type Cell } from "./week-table";

/**
 * Fills a class's week: pick a subject, then press the hours it takes. Hours where its teacher is already in another
 * class cannot be pressed and say which class.
 */
export function ScheduleEditor({
  unit,
  year,
  timetable,
  row,
  onSaved,
  onCancel,
}: {
  unit: string;
  year: string;
  timetable: Timetable;
  row: ClassTimetable;
  onSaved: (saved: ClassTimetable) => void;
  onCancel: () => void;
}) {
  const [before] = useState(() => cellsOf(row.lessons));
  const [cells, setCells] = useState(before);
  const names = new Map(timetable.teaching.map((t) => [t.id, t]));
  const subjects = timetable.teaching
    .filter(({ classGroupId }) => classGroupId === row.classGroupId)
    .toSorted((a, b) => a.subjectName.localeCompare(b.subjectName, "id"));
  const [picked, pick] = useState(subjects[0]?.id ?? "");
  const command = useCommand({
    send: () => timetableApi.saveClass(unit, year, row, lessonsOf(cells)),
    done: onSaved,
  });
  const tones = toneBySubject(timetable);
  const brush = names.get(picked);
  const busy = brush
    ? elsewhere(timetable, brush.staffId, row.classGroupId)
    : new Map<string, never>();
  const dirty = !sameCells(before, cells);
  const tiles = tilesOf(cells, names, tones);
  if (!subjects.length)
    return (
      <Card>
        <EmptyState
          title={m.tt_no_teaching({ name: row.classGroupName })}
          description={m.tt_no_teaching_hint()}
          action={<Button onClick={onCancel}>{m.tt_back()}</Button>}
        />
      </Card>
    );
  const cell = ({ key, day, hour, tile }: Cell) => {
    const other = busy.get(key)?.[0];
    const mine = cells[key] === picked;
    const blocked = !!other && !mine;
    const place = m.tt_cell({ day: dayName(day.weekday), number: formatNumber(hour.number) });
    return (
      <button
        type="button"
        disabled={blocked || command.busy}
        aria-pressed={mine}
        aria-label={[
          place,
          tile ? `${tile.title}, ${tile.sub}` : m.tt_free(),
          blocked && m.tt_busy({ name: other.row.classGroupName }),
        ]
          .filter(Boolean)
          .join(", ")}
        onClick={() => {
          command.changed();
          setCells(placed(cells, key, picked));
        }}
        className={cn(
          "min-h-14 w-full flex-1 rounded-md px-2.5 py-2 text-left outline-none focus-visible:shadow-focus",
          tileClass(tile?.tone),
          mine && "shadow-selected",
          blocked ? "cursor-not-allowed bg-hatch opacity-70" : "hover:shadow-control-hover",
        )}
      >
        {tile && <TileText tile={tile} />}
        {!tile && !blocked && <span className="text-xs">{m.tt_free()}</span>}
        {blocked && (
          <span className="block text-xs text-muted-foreground">
            {m.tt_busy({ name: other.row.classGroupName })}
          </span>
        )}
      </button>
    );
  };
  return (
    <div className="flex flex-col gap-4">
      <LeaveGuard
        active={dirty}
        moved={false}
        onStay={() => {}}
        onLeave={() => {}}
        title={m.tt_leave()}
        hint={m.tt_leave_hint()}
      />
      <Card>
        <CardHeader icon={false} title={m.tt_editing({ name: row.classGroupName })} />
        <p className="px-5 pt-1 pb-2 text-sm text-muted-foreground">{m.tt_how()}</p>
        <Subjects
          subjects={subjects}
          tones={tones}
          tally={hoursPer(cells)}
          picked={picked}
          onPick={pick}
        />
        <div className="border-t">
          <WeekTable timetable={timetable} tiles={tiles} render={cell} />
        </div>
      </Card>
      <SaveBar
        filled={Object.keys(cells).length}
        dirty={dirty}
        busy={command.busy}
        failure={command.failure}
        onCancel={onCancel}
        onSave={() => command.run(undefined)}
      />
    </div>
  );
}

function tilesOf(
  cells: ReturnType<typeof cellsOf>,
  names: ReadonlyMap<string, Timetable["teaching"][number]>,
  tones: ReturnType<typeof toneBySubject>,
) {
  const tiles = new Map<string, Tile>();
  for (const [key, id] of Object.entries(cells)) {
    const subject = names.get(id);
    if (subject)
      tiles.set(key, {
        title: subject.subjectName,
        sub: subject.staffName ?? m.tch_gone(),
        tone: tones.get(subject.subjectId) ?? "blue",
      });
  }
  return tiles;
}

/** The subjects of the class to pick from, each with the hours it has so far. */
function Subjects({
  subjects,
  tones,
  tally,
  picked,
  onPick: pick,
}: {
  subjects: Timetable["teaching"];
  tones: ReturnType<typeof toneBySubject>;
  tally: ReturnType<typeof hoursPer>;
  picked: string;
  onPick: (teaching: string) => void;
}) {
  return (
    <div
      role="radiogroup"
      aria-label={m.tch_subjects()}
      className="flex gap-2 overflow-x-auto px-5 pt-2 pb-4 @3xl:flex-wrap"
    >
      {subjects.map((subject) => (
        <label
          key={subject.id}
          className={cn(
            "flex min-h-11 shrink-0 cursor-pointer flex-col justify-center rounded-md px-3 py-1.5 text-sm has-focus-visible:shadow-focus",
            tileClass(tones.get(subject.subjectId)),
            subject.id === picked && "shadow-selected",
          )}
        >
          <input
            type="radio"
            name="subject"
            className="sr-only"
            checked={subject.id === picked}
            onChange={() => pick(subject.id)}
          />
          <span className="font-medium">
            {subject.subjectName}{" "}
            <span className="font-normal tabular">
              {m.tt_hours_short({ count: formatNumber(tally.get(subject.id) ?? 0) })}
            </span>
          </span>
          <span className="text-xs">{subject.staffName ?? m.tch_gone()}</span>
        </label>
      ))}
    </div>
  );
}

function SaveBar({
  filled,
  dirty,
  busy,
  failure,
  onCancel,
  onSave,
}: {
  filled: number;
  dirty: boolean;
  busy: boolean;
  failure: ReactNode;
  onCancel: () => void;
  onSave: () => void;
}) {
  return (
    <div className="sticky bottom-0 z-20 flex flex-wrap items-center gap-3 rounded-xl bg-card px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] shadow-overlay sm:px-5">
      <div className="min-w-48 flex-1 text-sm">
        <output className="block font-medium tabular">
          {m.tt_filled({ count: formatNumber(filled) })}
        </output>
        {failure && (
          <p role="alert" className="text-destructive-ink">
            {failure}
          </p>
        )}
      </div>
      <div className="flex gap-2 *:flex-1 max-sm:w-full">
        <Button disabled={busy} onClick={onCancel}>
          {m.grd_undo()}
        </Button>
        <Button variant="primary" loading={busy} disabled={!dirty} onClick={onSave}>
          {m.tt_save()}
        </Button>
      </div>
    </div>
  );
}
