import type { Holiday, ResidentLeave } from "@cendekia/api-client/boarding";
import { formatIsoDate } from "@cendekia/i18n";

import type { Sleeper } from "./beds";

export const holidayViews = ["belum", "pulang", "kembali"] as const;
export type HolidayView = (typeof holidayViews)[number];

/** A pupil the holiday reaches. `leave` is what they do with it; `elsewhere` tells they are out on another leave. */
export type Homegoer = {
  id: string;
  name: string;
  bed: string;
  leave?: ResidentLeave;
  elsewhere: boolean;
};

const dayOf = (moment: string) => formatIsoDate(new Date(moment));

/** Leaves that still say something about a holiday, newest first; a pickup that was replaced is cancelled. */
const usesOf = ({ id }: Holiday, leaves: readonly ResidentLeave[]) =>
  leaves.filter(
    ({ holidayId, state }) =>
      holidayId === id && (state === "asked" || state === "outside" || state === "returned"),
  );

/** Every resident of the dormitories that go home, and whoever is away or back but has no bed there now. */
export function homegoersOf(
  holiday: Holiday,
  sleepers: readonly Sleeper[],
  leaves: readonly ResidentLeave[],
  bedText: (sleeper: Sleeper) => string,
): Homegoer[] {
  const uses = new Map<string, ResidentLeave>();
  for (const leave of usesOf(holiday, leaves))
    if (!uses.has(leave.studentId)) uses.set(leave.studentId, leave);
  const residents = sleepers.filter(
    ({ dormitory, leftSchool }) => holiday.dormitoryIds.includes(dormitory.id) && !leftSchool,
  );
  const known = new Set(residents.map(({ studentId }) => studentId));
  return [
    ...residents.map((sleeper) => {
      const leave = uses.get(sleeper.studentId);
      const goer = {
        id: sleeper.studentId,
        name: sleeper.studentName,
        bed: bedText(sleeper),
        elsewhere: !!sleeper.away && leave?.state !== "outside",
      };
      return leave ? Object.assign(goer, { leave }) : goer;
    }),
    ...[...uses.values()]
      .filter(({ studentId, state }) => !known.has(studentId) && state !== "asked")
      .map((leave) => ({
        id: leave.studentId,
        name: leave.studentName,
        bed: "",
        elsewhere: false,
        leave,
      })),
  ].toSorted((a, b) => a.name.localeCompare(b.name, "id"));
}

export const viewOf = ({ leave }: Homegoer): HolidayView =>
  leave?.state === "outside" ? "pulang" : leave?.state === "returned" ? "kembali" : "belum";

/** Whether staff may record today that pupils go: from the first day until everybody is due back. */
export const mayGoHome = ({ from, dueAt }: Holiday, today: string) =>
  dayOf(from) <= today && today <= dayOf(dueAt);

type HolidayStage = "ahead" | "running" | "over";

/** How many are away, how many of them are late, and where the holiday stands. */
export function holidayFigures(holiday: Holiday, leaves: readonly ResidentLeave[], today: string) {
  const uses = usesOf(holiday, leaves);
  const away = uses.filter(({ state }) => state === "outside");
  const stage: HolidayStage =
    dayOf(holiday.from) > today
      ? "ahead"
      : today <= dayOf(holiday.dueAt) || away.length > 0
        ? "running"
        : "over";
  return {
    away: away.length,
    late: away.filter(({ late }) => late).length,
    used: uses.some(({ state }) => state !== "asked"),
    stage,
  };
}
