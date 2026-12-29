/**
 * Indonesian dates. They default to Western Indonesia Time (Asia/Jakarta); pass the unit's time zone for WITA
 * (Asia/Makassar) or WIT (Asia/Jayapura). A page that speaks English says its dates in English too.
 */

import { dateTag } from "../spoken";

export type TimeZone = "Asia/Jakarta" | "Asia/Makassar" | "Asia/Jayapura";

/** "4 Desember 2026"; with weekday: "Jumat, 4 Desember 2026"; with the short month: "4 Des 2026". */
export function formatDate(
  date: Date | string,
  opts: { weekday?: boolean; month?: "long" | "short"; timeZone?: TimeZone } = {},
): string {
  return new Intl.DateTimeFormat(dateTag(), {
    day: "numeric",
    month: opts.month ?? "long",
    year: "numeric",
    ...(opts.weekday ? { weekday: "long" } : {}),
    timeZone: opts.timeZone ?? "Asia/Jakarta",
  }).format(typeof date === "string" ? new Date(date) : date);
}

/** "Desember 2026": long month and year; use UTC for calendar-month snapshots. */
export function formatMonthYear(date: Date, opts: { timeZone?: TimeZone | "UTC" } = {}): string {
  return new Intl.DateTimeFormat(dateTag(), {
    month: "long",
    year: "numeric",
    timeZone: opts.timeZone ?? "Asia/Jakarta",
  }).format(date);
}

/** "4 Des 2026 14.05": short date and 24-hour time, the way Indonesian receipts print it. */
export function formatDateTime(date: Date | string, opts: { timeZone?: TimeZone } = {}): string {
  return new Intl.DateTimeFormat(dateTag(), {
    day: "numeric",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
    timeZone: opts.timeZone ?? "Asia/Jakarta",
  }).format(typeof date === "string" ? new Date(date) : date);
}

/** The short name people in the zone use. */
export const zoneLabel: Record<TimeZone, string> = {
  "Asia/Jakarta": "WIB",
  "Asia/Makassar": "WITA",
  "Asia/Jayapura": "WIT",
};

/** "14.05 WIB": the 24-hour time of day with its zone, so nobody reads it as their own local time. */
export function formatTime(date: Date, opts: { timeZone?: TimeZone } = {}): string {
  const timeZone = opts.timeZone ?? "Asia/Jakarta";
  const clock = new Intl.DateTimeFormat(dateTag(), {
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
    timeZone,
  }).format(date);
  return `${clock} ${zoneLabel[timeZone]}`;
}

/** "2026-12-04": the calendar date in the unit's time zone, for file names and data that sort as text. */
export function formatIsoDate(date: Date, opts: { timeZone?: TimeZone } = {}): string {
  return new Intl.DateTimeFormat("en-CA", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    timeZone: opts.timeZone ?? "Asia/Jakarta",
  }).format(date);
}
