import type {
  FoundationSchool,
  FoundationWave,
  IntakeCounts,
  OnwardResult,
  OnwardResultGap,
} from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";

/** The server takes this many pupils in one request. */
export const mostAtOnce = 60;

export type Candidate = { id: string; name: string; gap: OnwardResultGap | undefined };

const gaps: Record<OnwardResultGap, () => string> = {
  inactive: m.onward_gap_inactive,
  no_guardian: m.onward_gap_guardian,
  no_phone: m.onward_gap_phone,
  details: m.onward_gap_details,
  already_sent: m.onward_gap_sent,
};
export const gapText = (gap: OnwardResultGap) => gaps[gap]();

export function chunksOf<T>(rows: readonly T[], size: number): T[][] {
  return Array.from({ length: Math.ceil(rows.length / size) }, (_, at) =>
    rows.slice(at * size, (at + 1) * size),
  );
}

export type Departed = { id: string; name: string; code: string };

/** The pupils who went, with the code for their guardian, and those who could not after all. */
export function departures(results: readonly OnwardResult[], from: readonly Candidate[]) {
  const names = new Map(from.map(({ id, name }) => [id, name]));
  const named = results
    .map((result) => Object.assign({}, result, { name: names.get(result.studentId) ?? "" }))
    .toSorted((a, b) => a.name.localeCompare(b.name, "id"));
  return {
    sent: named.flatMap(({ studentId, name, code }): Departed[] =>
      code ? [{ id: studentId, name, code }] : [],
    ),
    left: named.flatMap(({ studentId, name, gap }): Candidate[] =>
      gap ? [{ id: studentId, name, gap }] : [],
    ),
  };
}

export const codeLines = (sent: readonly Departed[]) =>
  sent.map(({ name, code }) => `${name}: ${code}`).join("\n");

/** Seats somebody holds: offered, taken or already a pupil. */
export const seatsHeld = ({ offered, accepted, enrolled }: IntakeCounts) =>
  offered + accepted + enrolled;

/** Everyone who ever applied to a wave. `ready` only marks some of the registered. */
export const applicants = ({ ready: _, ...counts }: IntakeCounts) =>
  Object.values(counts).reduce((sum, count) => sum + count, 0);

export type SchoolWave = { school: string; unitId: string; wave: FoundationWave | undefined };

/** One line per wave; a school without a wave keeps its own line, because that is news as well. */
export const schoolWaves = (schools: readonly FoundationSchool[]): SchoolWave[] =>
  schools.flatMap(({ unitId, name, waves }) =>
    (waves.length ? waves : [undefined]).map((wave) => ({ unitId, school: name, wave })),
  );

export function totals(rows: readonly SchoolWave[]) {
  const sum = (of: (wave: FoundationWave) => number) =>
    rows.reduce((all, { wave }) => all + (wave ? of(wave) : 0), 0);
  return {
    seats: sum(({ seats }) => seats),
    held: sum(({ counts }) => seatsHeld(counts)),
    applicants: sum(({ counts }) => applicants(counts)),
    enrolled: sum(({ counts }) => counts.enrolled),
    fromFoundation: sum((wave) => wave.fromFoundation),
    waitingOnline: sum((wave) => wave.waitingOnline),
  };
}
