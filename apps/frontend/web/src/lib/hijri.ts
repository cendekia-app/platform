import { type HijriDate, hijriDate } from "@cendekia/i18n";

/** How many days a school's Hijri calendar runs ahead of the ministry's, by its choice. A hidden one has no entry. */
const ahead: Record<string, number> = { official: 0, earlier: 1, later: -1 };

/** Gives the Hijri date of a day, or nothing when the school shows none or the day is not known. */
export type HijriOf = (day: string) => HijriDate | null;

export const hijriBy =
  (choice: string | undefined): HijriOf =>
  (day) => {
    const days = ahead[choice ?? ""];
    return days === undefined ? null : hijriDate(day, days);
  };
