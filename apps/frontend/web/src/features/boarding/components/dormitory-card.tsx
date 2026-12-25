import type { Dormitory, Room } from "@cendekia/api-client/boarding";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { BedIcon, PlusIcon } from "@phosphor-icons/react";

import { type FreeRoom, type Sleeper, type Whereabouts, whereabouts } from "../model/beds";

/** One dormitory, room by room. */
export function DormitoryCard({
  dormitory,
  onChange,
  onAdd,
  onOpen,
}: {
  dormitory: Dormitory;
  onChange?: () => void;
  onAdd?: (place: FreeRoom) => void;
  onOpen: (resident: Sleeper) => void;
}) {
  const { name, gender, staffName, rooms } = dormitory;
  return (
    <Card aria-label={name}>
      <CardHeader
        icon={<BedIcon />}
        title={name}
        description={[
          gender === "male" ? m.dorm_male() : m.dorm_female(),
          staffName && m.dorm_caretaker_is({ name: staffName }),
        ]
          .filter(Boolean)
          .join(". ")}
        actions={
          onChange && (
            <Button className="pointer-coarse:min-h-11" onClick={onChange}>
              {m.dorm_change()}
            </Button>
          )
        }
      />
      <CardBody>
        <div className="grid items-start gap-3 @2xl:grid-cols-2 @5xl:grid-cols-3">
          {rooms.map((room) => (
            <RoomBox
              key={room.id}
              room={room}
              onAdd={onAdd && ((free) => onAdd({ dormitory, room, free }))}
              onOpen={(resident) => onOpen({ ...resident, room, dormitory })}
            />
          ))}
        </div>
      </CardBody>
    </Card>
  );
}

function RoomBox({
  room,
  onAdd,
  onOpen,
}: {
  room: Room;
  onAdd?: (free: number) => void;
  onOpen: (resident: Room["residents"][number]) => void;
}) {
  const { name, beds, residents } = room;
  const free = beds - residents.length;
  return (
    <section aria-label={name} className="rounded-lg bg-subtle p-1">
      <header className="flex items-baseline justify-between gap-3 px-2.5 py-2">
        <h3 className="min-w-0 text-sm font-medium">{name}</h3>
        <span className="shrink-0 text-sm text-muted-foreground tabular">
          {m.dorm_filled({ taken: formatNumber(residents.length), beds: formatNumber(beds) })}
        </span>
      </header>
      {residents.length > 0 && (
        <ul>
          {residents.map((resident) => (
            <li key={resident.studentId}>
              <button
                type="button"
                className="flex min-h-9 w-full items-center justify-between gap-3 rounded-md px-2.5 py-1.5 text-left text-sm transition-colors outline-none hover:bg-muted focus-visible:shadow-focus pointer-coarse:min-h-11"
                onClick={() => onOpen(resident)}
              >
                <span className="min-w-0">{resident.studentName}</span>
                <Standing state={whereabouts(resident)} />
              </button>
            </li>
          ))}
        </ul>
      )}
      {residents.length === 0 && (
        <p className="px-2.5 pb-2 text-sm text-muted-foreground">{m.dorm_empty_room()}</p>
      )}
      {onAdd && free > 0 && (
        <Button
          variant="ghost"
          className="pointer-coarse:min-h-11"
          aria-label={`${m.dorm_add()} ${name}`}
          onClick={() => onAdd(free)}
        >
          <PlusIcon aria-hidden />
          {m.dorm_add()}
        </Button>
      )}
    </section>
  );
}

const standing: Record<Exclude<Whereabouts, "in">, { name: () => string; tone: BadgeTone }> = {
  left: { name: m.dorm_left, tone: "warning" },
  late: { name: m.brd_late, tone: "danger" },
  away: { name: m.brd_state_outside, tone: "info" },
  referred: { name: m.hpo_referred, tone: "warning" },
  rest: { name: m.hpo_rest, tone: "info" },
};

const Standing = ({ state }: { state: Whereabouts }) =>
  state !== "in" && <Badge tone={standing[state].tone}>{standing[state].name()}</Badge>;
