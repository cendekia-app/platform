import type { Timetable } from "@cendekia/api-client/academic";
import { render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";

import { useMediaQuery } from "~/hooks/use-media-query";

import { WeekTable } from "./week-table";

vi.mock("~/hooks/use-media-query", () => ({ useMediaQuery: vi.fn<typeof useMediaQuery>() }));

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllEnvs();
});

const timetable: Timetable = {
  hours: {
    version: 1,
    days: [5, 6, 7].map((weekday) => ({
      weekday,
      hours: [{ number: 1, startsAt: "07:00", endsAt: "07:40" }],
    })),
  },
  classes: [],
  teaching: [],
  groups: [],
};

it.each([
  ["2027-01-01T16:59:59Z", "Jumat"],
  ["2027-01-01T17:00:00Z", "Sabtu"],
  ["2027-01-02T17:00:00Z", "Minggu"],
])("uses the school day on both layouts at %s", (instant, name) => {
  vi.stubEnv("TZ", "UTC");
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(new Date(instant));
  vi.mocked(useMediaQuery).mockReturnValue(true);
  const view = render(<WeekTable timetable={timetable} tiles={new Map()} />);
  expect(screen.getByRole("columnheader", { current: "date" })).toHaveTextContent(name);
  vi.mocked(useMediaQuery).mockReturnValue(false);
  view.rerender(<WeekTable timetable={timetable} tiles={new Map()} />);
  expect(screen.getByRole("list", { name })).toBeVisible();
});
