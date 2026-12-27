import type { JournalLesson, JournalWeek } from "@cendekia/api-client/academic";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, expect, it, vi } from "vitest";

import { useJournalWeek } from "~/hooks/use-journal-week";

import { LessonsToday } from "./lessons-today";

vi.mock("~/hooks/use-journal-week", () => ({ useJournalWeek: vi.fn<typeof useJournalWeek>() }));
vi.mock("~/components/dashboard/route-link", () => ({
  RouteLink: ({ route, children }: { route: string; children: ReactNode }) => (
    <a href={route}>{children}</a>
  ),
}));
afterEach(() => vi.resetAllMocks());

const lesson = (firstHour: number, written: boolean): JournalLesson => ({
  day: "2027-02-12",
  firstHour,
  lastHour: firstHour + 1,
  teachingId: "t",
  classGroupId: "a",
  classGroupName: "4A",
  subjectName: "Matematika",
  staffId: "budi",
  planned: true,
  ...(written
    ? {
        entry: {
          lastHour: firstHour + 1,
          outcome: "taught",
          topic: "Pecahan",
          note: "",
          version: 1,
        },
      }
    : {}),
});
const week = (items: JournalLesson[], staffId = "budi"): JournalWeek => ({
  items,
  schoolDays: ["2027-02-12"],
  calendarConfirmed: true,
  scope: "own",
  staffId,
  today: "2027-02-12",
  writeFrom: "2027-01-29",
});
const show = (data: JournalWeek, canWrite = true) => {
  vi.mocked(useJournalWeek).mockReturnValue({
    query: { data, refetch: vi.fn<() => void>() },
  } as unknown as ReturnType<typeof useJournalWeek>);
  return render(
    <QueryClientProvider client={new QueryClient()}>
      <LessonsToday unit="u1" canWrite={canWrite} />
    </QueryClientProvider>,
  );
};

it("opens the journal of a lesson that has none yet", async () => {
  show(week([lesson(1, true), lesson(3, false)]));
  expect(screen.getByText("1 pelajaran belum ada jurnalnya")).toBeVisible();
  expect(screen.getByText("Terisi")).toBeVisible();
  fireEvent.click(
    screen.getByRole("button", { name: "Isi jurnal 4A, Matematika, Jam ke-3 sampai 4" }),
  );
  expect(await screen.findByRole("dialog", { name: "4A · Matematika" })).toBeVisible();
});

it("offers no journal to who may only read, and nothing to who does not teach", () => {
  show(week([lesson(1, false)]), false).unmount();
  expect(screen.queryByRole("button")).toBeNull();
  const { container } = show(week([lesson(1, false)], "cici"));
  expect(container).toBeEmptyDOMElement();
});
