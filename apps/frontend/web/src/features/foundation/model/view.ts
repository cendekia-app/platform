import type { UnitPulse, UnitsOverview } from "@cendekia/api-client/consolidation";
import { formatDate } from "@cendekia/i18n";

/** "11 Feb 2027" for an ISO day. */
export const dayText = (iso: string) => formatDate(new Date(iso), { month: "short" });

/** A share with one decimal at most, "96,4%"; undefined without anything to share. */
export const shareText = (part: number, whole: number) =>
  whole
    ? `${((part / whole) * 100).toLocaleString("id-ID", { maximumFractionDigits: 1 })}%`
    : undefined;

const add = (
  units: readonly UnitPulse[],
  read: (unit: UnitPulse) => number | undefined,
): number | undefined => {
  const known = units.map(read).filter((value) => value !== undefined);
  return known.length ? known.reduce((sum, value) => sum + value, 0) : undefined;
};

/** The figures of the whole foundation. One is undefined when no school uses the part it comes from. */
export function totalsOf({ units }: UnitsOverview) {
  return {
    pupils: add(units, (unit) => unit.pupils) ?? 0,
    staff: add(units, (unit) => unit.staff) ?? 0,
    present: add(units, (unit) => unit.attendance?.present),
    counted: add(units, (unit) => unit.attendance?.counted),
    // Schools do not all keep a register on the same day, so the oldest one says how fresh the share is.
    registerDay: units.flatMap((unit) => unit.attendance?.day ?? []).toSorted()[0],
    savings: add(units, (unit) => unit.savings),
    billed: add(units, (unit) => unit.fees?.billed),
    received: add(units, (unit) => unit.fees?.received),
    unpaid: add(units, (unit) => unit.fees?.unpaid),
  };
}

/** The units that teach. The office of the foundation has staff and money but no pupils. */
export const schoolsOf = (units: UnitsOverview["units"]) =>
  units.filter((unit) => unit.level !== "office");

/** The schools whose cash was left open on an earlier day, the longest first. */
export const leftOpen = ({ units }: UnitsOverview) =>
  units
    .flatMap(({ unitId, name, unlockedSince }) =>
      unlockedSince ? [{ unitId, name, since: unlockedSince }] : [],
    )
    .toSorted((a, b) => a.since.localeCompare(b.since));
