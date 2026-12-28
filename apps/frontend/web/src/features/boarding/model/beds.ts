import type { Dormitory, Resident, Room, RoomForm } from "@cendekia/api-client/boarding";

/** A pupil with the bed they have. */
export type Sleeper = Resident & { room: Room; dormitory: Dormitory };

export const sleepersOf = (dormitories: readonly Dormitory[]): Sleeper[] =>
  dormitories.flatMap((dormitory) =>
    dormitory.rooms.flatMap((room) =>
      room.residents.map((resident) => ({ ...resident, room, dormitory })),
    ),
  );

export type Whereabouts = "left" | "late" | "away" | "referred" | "rest" | "in";

/** The one thing staff must know about a resident now, the most pressing first. */
export function whereabouts({ leftSchool, away, condition }: Resident): Whereabouts {
  if (leftSchool) return "left";
  if (away) return away.late ? "late" : "away";
  return condition?.outcome ?? "in";
}

export function bedCounts(dormitories: readonly Dormitory[]) {
  const states = sleepersOf(dormitories).map(whereabouts);
  const count = (...of: Whereabouts[]) => states.filter((state) => of.includes(state)).length;
  return {
    residents: states.length,
    beds: dormitories.reduce(
      (sum, { rooms }) => sum + rooms.reduce((beds, room) => beds + room.beds, 0),
      0,
    ),
    outside: count("away", "late"),
    late: count("late"),
    resting: count("rest", "referred"),
  };
}

export type FreeRoom = { dormitory: Dormitory; room: Room; free: number };

/** Rooms a resident could move to: for the same gender, with a bed left, and not the one they have. */
export const roomsFor = (dormitories: readonly Dormitory[], sleeper: Sleeper): FreeRoom[] =>
  dormitories
    .filter(({ gender }) => gender === sleeper.dormitory.gender)
    .flatMap((dormitory) =>
      dormitory.rooms.map((room) => ({ dormitory, room, free: room.beds - room.residents.length })),
    )
    .filter(({ room, free }) => free > 0 && room.id !== sleeper.room.id);

/** A room while its dormitory is edited; `key` keeps the line in place, `held` counts who sleeps there. */
export type RoomDraft = RoomForm & { key: string; held: number };

const usualBeds = 8;

export const newRoom = (count: number): RoomDraft => ({
  key: crypto.randomUUID(),
  name: String(count + 1),
  beds: usualBeds,
  held: 0,
});

export const draftsOf = (rooms: readonly Room[]): RoomDraft[] =>
  rooms.map(({ id, name, beds, residents }) => ({
    key: id,
    id,
    name,
    beds,
    held: residents.length,
  }));

export const formOf = (drafts: readonly RoomDraft[]): RoomForm[] =>
  drafts.map(({ id, name, beds }) => ({ ...(id ? { id } : {}), name: name.trim(), beds }));
