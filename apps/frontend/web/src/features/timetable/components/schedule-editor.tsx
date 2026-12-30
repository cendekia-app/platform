import type { ClassTimetable, Timetable } from "@cendekia/api-client/academic";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { cn } from "@cendekia/ui/lib/utils";
import { type ReactNode, useState } from "react";

import { LeaveGuard } from "~/components/flow/leave-guard";
import { useCommand } from "~/components/forms/use-command";
import { dayName } from "~/lib/week";

import { timetableApi } from "../hooks/timetable-api";
import {
  cellsOf,
  elsewhere,
  hoursPer,
  itemsOf,
  keysIn,
  keyOf,
  slot,
  lessonsOf,
  placed,
  sameCells,
  tilesOf,
  toneBySubject,
  type Item,
} from "../model/schedule";
import { TileText, tileClass, WeekTable, type Cell } from "./week-table";

type EditorProps = {
  unit: string;
  year: string;
  timetable: Timetable;
  row: ClassTimetable;
  onSaved: (saved: ClassTimetable) => void;
  onCancel: () => void;
};

/**
 * Fills a class's week: pick a subject, then press the hours it takes. Hours where its teacher is already in another
 * class cannot be pressed and say which class.
 */
export function ScheduleEditor(props: EditorProps) {
  const { unit, year, timetable, row, onSaved, onCancel } = props;
  const [before] = useState(() => cellsOf(row.lessons));
  const [cells, setCells] = useState(before);
  const items = itemsOf(timetable);
  // A subject taught in groups is placed by its groups; the whole class can still take it.
  const choices = [...items.values()]
    .filter(({ classGroupId }) => classGroupId === row.classGroupId)
    .toSorted((a, b) => a.title.localeCompare(b.title, "id"));
  const [picked, pick] = useState(choices[0]?.key ?? "");
  const [rooms, setRooms] = useState<Record<string, string>>({});
  const lessons = assignRooms(lessonsOf(cells, timetable.groups), row, rooms);
  const command = useCommand({
    send: () => timetableApi.saveClass(unit, year, row, lessons),
    done: onSaved,
  });
  const tones = toneBySubject(timetable);
  const brush = items.get(picked);
  const busy = brush
    ? elsewhere(timetable, brush.staffId, row.classGroupId)
    : new Map<string, never>();
  const dirty = !sameCells(before, cells) || Object.keys(rooms).length > 0;
  const tiles = tilesOf(timetable, cells);
  if (!choices.length)
    return (
      <Card>
        <EmptyState
          title={m.tt_no_teaching({ name: row.classGroupName })}
          description={m.tt_no_teaching_hint()}
          action={<Button onClick={onCancel}>{m.tt_back()}</Button>}
        />
      </Card>
    );
  const cell = ({ key, day, hour, tiles: shown }: Cell) => {
    const held = keysIn(cells[key]);
    const mine = held.includes(picked);
    const other = busy.get(key)?.[0];
    // The same teacher may not take a second group of the hour.
    const twice =
      !mine &&
      !!brush?.group &&
      held.some((id) => {
        const there = items.get(id);
        return (
          there?.group?.divisionId === brush.group?.divisionId && there?.staffId === brush.staffId
        );
      });
    const reason = mine
      ? undefined
      : other
        ? m.tt_busy({ name: other.row.classGroupName })
        : twice
          ? m.tt_busy_group()
          : undefined;
    return (
      <HourButton
        day={day}
        hour={hour}
        shown={shown}
        reason={reason}
        busy={command.busy}
        mine={mine}
        onPlace={() => {
          command.changed();
          setCells(placed(cells, key, picked, timetable.groups));
        }}
      />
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
      <Card className="overflow-clip">
        <CardHeader icon={false} title={m.tt_editing({ name: row.classGroupName })} />
        <p className="px-5 pt-1 pb-2 text-sm text-muted-foreground">{m.tt_how()}</p>
        <Subjects
          choices={choices}
          tones={tones}
          tally={hoursPer(cells)}
          picked={picked}
          onPick={pick}
        />
        <div className="border-t">
          <WeekTable timetable={timetable} tiles={tiles} render={cell} />
        </div>
      </Card>
      <Rooms
        lessons={lessons}
        items={items}
        busy={command.busy}
        onChange={(id, value) => {
          command.changed();
          setRooms({ ...rooms, [id]: value });
        }}
      />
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

/** The subjects and groups of the class to pick from, each with the hours it has so far. */
function Subjects({
  choices,
  tones,
  tally,
  picked,
  onPick: pick,
}: {
  choices: readonly Item[];
  tones: ReturnType<typeof toneBySubject>;
  tally: ReturnType<typeof hoursPer>;
  picked: string;
  onPick: (key: string) => void;
}) {
  return (
    <div
      role="radiogroup"
      aria-label={m.tch_subjects()}
      className="flex gap-2 overflow-x-auto px-5 pt-2 pb-4 @3xl:flex-wrap"
    >
      {choices.map((choice) => (
        <label
          key={choice.key}
          className={cn(
            "relative flex min-h-11 shrink-0 cursor-pointer flex-col justify-center rounded-md px-3 py-1.5 text-sm has-focus-visible:shadow-focus",
            tileClass(tones.get(choice.subjectId)),
            choice.key === picked && "shadow-selected",
          )}
        >
          <input
            type="radio"
            name="subject"
            className="sr-only"
            checked={choice.key === picked}
            onChange={() => pick(choice.key)}
          />
          <span className="font-medium">
            {choice.title}{" "}
            <span className="font-normal tabular">
              {m.tt_hours_short({ count: formatNumber(tally.get(choice.key) ?? 0) })}
            </span>
          </span>
          <span className="text-xs">{choice.staffName ?? m.tch_gone()}</span>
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
    <div className="sticky bottom-0 z-20 flex flex-wrap items-center gap-3 rounded-xl bg-card px-4 pt-3 pb-safe shadow-overlay sm:px-5">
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

function HourButton({
  day,
  hour,
  shown,
  reason,
  busy,
  mine,
  onPlace,
}: Pick<Cell, "day" | "hour"> & {
  shown: Cell["tiles"];
  reason: string | undefined;
  busy: boolean;
  mine: boolean;
  onPlace: () => void;
}) {
  const place = m.tt_cell({ day: dayName(day.weekday), number: formatNumber(hour.number) });
  return (
    <button
      type="button"
      disabled={!!reason || busy}
      aria-pressed={mine}
      aria-label={[
        place,
        shown.length ? shown.map((t) => `${t.title}, ${t.sub}`).join(", ") : m.tt_free(),
        reason,
      ]
        .filter(Boolean)
        .join(", ")}
      onClick={onPlace}
      className={cn(
        "min-h-14 w-full flex-1 rounded-md text-left outline-none focus-visible:shadow-focus",
        shown.length ? "flex flex-col gap-0.5" : cn("px-2.5 py-2", tileClass(undefined)),
        mine && "shadow-selected",
        reason ? "cursor-not-allowed bg-hatch opacity-70" : "hover:shadow-control-hover",
      )}
    >
      {shown.map((tile) => (
        <span
          key={`${tile.title} ${tile.sub}`}
          className={cn("block flex-1 rounded-md px-2.5 py-2", tileClass(tile.tone))}
        >
          <TileText tile={tile} />
        </span>
      ))}
      {!shown.length && !reason && <span className="text-xs">{m.tt_free()}</span>}
      {reason && <span className="block px-2.5 text-xs text-muted-foreground">{reason}</span>}
    </button>
  );
}

function assignRooms(
  lessons: ClassTimetable["lessons"],
  row: ClassTimetable,
  rooms: Record<string, string>,
) {
  return lessons.map((l) => {
    const id = slot(l.weekday, l.hour) + "-" + keyOf(l);
    const room =
      rooms[id] ??
      row.lessons.find(
        (old) => old.weekday === l.weekday && old.hour === l.hour && keyOf(old) === keyOf(l),
      )?.room ??
      "";
    return Object.assign(l, { room });
  });
}

function Rooms({
  lessons,
  items,
  busy,
  onChange,
}: {
  lessons: ReturnType<typeof assignRooms>;
  items: ReadonlyMap<string, Item>;
  busy: boolean;
  onChange: (id: string, value: string) => void;
}) {
  if (!lessons.length) return null;
  return (
    <Card>
      <CardHeader icon={false} title={m.cv_rooms()} />
      <div className="grid gap-3 px-5 py-4 sm:grid-cols-2 lg:grid-cols-3">
        {lessons.map((l) => {
          const id = slot(l.weekday, l.hour) + "-" + keyOf(l);
          return (
            <Field
              key={id}
              optional
              label={[
                dayName(l.weekday),
                m.tt_hour({ number: formatNumber(l.hour) }),
                items.get(keyOf(l))?.title,
              ].join(" · ")}
            >
              <Input
                maxLength={100}
                value={l.room}
                disabled={busy}
                onChange={(e) => {
                  onChange(id, e.target.value);
                }}
              />
            </Field>
          );
        })}
      </div>
    </Card>
  );
}
