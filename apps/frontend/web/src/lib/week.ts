const day = 86_400_000;

export const addDays = (iso: string, count: number) =>
  new Date(Date.parse(`${iso}T00:00:00Z`) + count * day).toISOString().slice(0, 10);

const range = new Intl.DateTimeFormat("id-ID", {
  day: "numeric",
  month: "short",
  year: "numeric",
  timeZone: "UTC",
});
/** "8–14 Feb 2027", and "8 Feb 2027" for one day. */
export const daySpan = (from: string, to: string) =>
  range.formatRange(new Date(from), new Date(to));

/** The Monday of a day's week. */
export const mondayOf = (iso: string) =>
  addDays(iso, -((new Date(`${iso}T00:00:00Z`).getUTCDay() + 6) % 7));

export const validDay = (value: string | null): value is string =>
  !!value && /^\d{4}-\d{2}-\d{2}$/.test(value) && !Number.isNaN(Date.parse(`${value}T00:00:00Z`));

/** Whether the school was open that day; without a confirmed calendar every day counts. */
export const isSchoolDay = (
  { calendarConfirmed, schoolDays }: { calendarConfirmed: boolean; schoolDays: readonly string[] },
  on: string,
) => !calendarConfirmed || schoolDays.includes(on);
