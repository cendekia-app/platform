import type { ExamArrangement, ExamScreenForm, ExamSittingLine } from "@cendekia/api-client/exam";
import { formatIsoDate, type TimeZone } from "@cendekia/i18n";

import { clockOf, instantOf } from "~/lib/zoned-time";

export type Guard = NonNullable<ExamScreenForm["guard"]>;

/** When a class takes an exam, as it is filled in. Without its own closing time the exam closes soon after its end. */
export type When = {
  onScreen: boolean;
  day: string;
  opens: string;
  closesDay?: string;
  closes?: string;
  shuffled: boolean;
  guard: Guard;
};

/** Minutes between the end of the first pupil and closing, for those who start late. */
const spare = 15;
const lastMinute = 24 * 60 - 1;

export const firstWhen = (day: string): When => ({
  onScreen: false,
  day,
  opens: "07:30",
  shuffled: true,
  guard: "focus",
});

export function whenOf(
  { heldOn, screen }: Pick<ExamSittingLine, "heldOn" | "screen">,
  zone: TimeZone,
): When {
  if (!screen) return firstWhen(heldOn);
  const dayOf = (at: string) => formatIsoDate(new Date(at), { timeZone: zone });
  return {
    onScreen: true,
    day: dayOf(screen.opensAt),
    opens: clockOf(screen.opensAt, zone),
    closesDay: dayOf(screen.closesAt),
    closes: clockOf(screen.closesAt, zone),
    shuffled: screen.shuffled,
    guard: screen.guard ?? "none",
  };
}

/** The closing day and time that are shown and sent. */
export function closing({ day, opens, closesDay, closes }: When, minutes: number) {
  const [hour = 0, minute = 0] = opens.split(":").map(Number);
  const end = Math.min(hour * 60 + minute + minutes + spare, lastMinute);
  const two = (value: number) => String(value).padStart(2, "0");
  return {
    day: closesDay && closesDay > day ? closesDay : day,
    clock: closes ?? `${two(Math.floor(end / 60))}:${two(end % 60)}`,
  };
}

export function toArrangement(when: When, minutes: number, zone: TimeZone): ExamArrangement {
  if (!when.onScreen) return { heldOn: when.day };
  const end = closing(when, minutes);
  return {
    heldOn: when.day,
    screen: {
      opensAt: instantOf(when.day, when.opens, zone),
      closesAt: instantOf(end.day, end.clock, zone),
      shuffled: when.shuffled,
      guard: when.guard,
    },
  };
}

/** Whether a pupil who starts at the opening time could still finish. */
export const fits = ({ screen }: ExamArrangement, minutes: number) =>
  !screen || Date.parse(screen.closesAt) - Date.parse(screen.opensAt) >= minutes * 60_000;
