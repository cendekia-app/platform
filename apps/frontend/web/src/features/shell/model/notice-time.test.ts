import { describe, expect, it } from "vitest";

import { noticeTime } from "./notice-time";

const now = new Date("2026-12-12T13:00:00+07:00");

describe("noticeTime", () => {
  it.each([
    ["five minutes ago", "2026-12-12T12:55:00+07:00", "5 menit yang lalu"],
    ["earlier today", "2026-12-12T09:15:00+07:00", "09.15 WIB"],
    ["yesterday", "2026-12-11T15:40:00+07:00", "11 Des"],
    ["late last night", "2026-12-11T23:30:00+07:00", "11 Des"],
  ])("%s", (_, at, shown) => {
    expect(noticeTime(at, now)).toBe(shown);
  });
});
