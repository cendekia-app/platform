import { ApiError } from "@cendekia/api-client";
import { getChildAttendance } from "@cendekia/api-client/attendance";
import { listChildAnnouncements } from "@cendekia/api-client/communication";
import { getChildSavings } from "@cendekia/api-client/finance";
import { listChildReportCards } from "@cendekia/api-client/grading";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";

import { ChildPage } from "./child-page";

vi.mock("@cendekia/api-client/attendance", () => ({
  getChildAttendance: vi.fn<typeof getChildAttendance>(),
}));
vi.mock("@cendekia/api-client/communication", () => ({
  listChildAnnouncements: vi.fn<typeof listChildAnnouncements>(),
}));
vi.mock("@cendekia/api-client/finance", () => ({
  getChildSavings: vi.fn<typeof getChildSavings>(),
}));
vi.mock("@cendekia/api-client/grading", () => ({
  listChildReportCards: vi.fn<typeof listChildReportCards>(),
}));

const child = {
  id: "c1",
  unitId: "u1",
  fullName: "Murid Contoh",
  className: "4A",
  unitName: "SD Contoh",
};
const ok = <T,>(data: T) => ({ status: 200 as const, data, headers: new Headers() });
const move = (id: string, amount: number, balanceAfter: number) => ({
  id,
  kind: "deposit" as const,
  postedOn: "2027-01-11",
  amount,
  balanceAfter,
});
const day = (date: string, status: "hadir" | "alpa", late = false) => ({ day: date, status, late });

beforeEach(() => {
  vi.mocked(getChildSavings).mockResolvedValue(
    ok({ balance: 20_000, status: "active", items: [move("m2", 10_000, 20_000)], nextCursor: "n" }),
  );
  vi.mocked(getChildAttendance).mockResolvedValue(
    ok({
      hadir: 5,
      sakit: 0,
      izin: 0,
      alpa: 1,
      late: 1,
      days: [
        day("2027-01-11", "hadir", true),
        ...[8, 7, 6, 5].map((n) => day(`2027-01-0${n}`, "hadir")),
        day("2027-01-04", "alpa"),
      ],
    }),
  );
  vi.mocked(listChildReportCards).mockResolvedValue(ok({ items: [] }));
  vi.mocked(listChildAnnouncements).mockResolvedValue(
    ok({
      items: [
        { id: "a1", title: "Libur", body: "Senin libur.", publishedAt: "2027-01-10T02:00:00Z" },
      ],
    }),
  );
});
afterEach(() => vi.resetAllMocks());

const open = () =>
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <ChildPage child={child} />
    </QueryClientProvider>,
  );
const part = (name: string) => within(screen.getByRole("region", { name }));

it("asks for the four parts of this child and never through the browser's cache", async () => {
  open();
  expect(await part("Tabungan").findByText("Setoran")).toBeVisible();
  const about = { cache: "no-store", headers: { "X-Child-ID": "c1" } };
  expect(getChildSavings).toHaveBeenCalledWith({ limit: 5 }, about);
  expect(listChildAnnouncements).toHaveBeenCalledWith({ limit: 5 }, about);
  expect(getChildAttendance).toHaveBeenCalledWith(about);
  expect(listChildReportCards).toHaveBeenCalledWith(about);
  expect(await part("Rapor").findByText("Belum ada rapor yang terbit.")).toBeVisible();
});

it("keeps the other parts when one fails and another is not used", async () => {
  vi.mocked(getChildAttendance).mockRejectedValue(
    new ApiError(403, "Presensi harian belum dibuka untuk sekolah ini"),
  );
  vi.mocked(listChildReportCards).mockRejectedValue(new ApiError(500, "x"));
  open();
  expect(await part("Presensi").findByText(/belum dibuka untuk sekolah ini/)).toBeVisible();
  expect(part("Presensi").queryByRole("alert")).toBeNull();
  expect(await part("Rapor").findByRole("button", { name: "Muat ulang" })).toBeVisible();
  expect(await part("Tabungan").findByText("Setoran")).toBeVisible();
  expect(await part("Pengumuman").findByText("Libur")).toBeVisible();
});

it("loads older savings below the newest and keeps them when the next page fails", async () => {
  open();
  const more = await part("Tabungan").findByRole("button", { name: "Tampilkan lagi" });
  vi.mocked(getChildSavings).mockRejectedValueOnce(new ApiError(500, "x"));
  fireEvent.click(more);
  expect(await part("Tabungan").findByRole("alert")).toBeVisible();
  expect(part("Tabungan").getByText("Setoran")).toBeVisible();
  vi.mocked(getChildSavings).mockResolvedValueOnce(
    ok({ balance: 20_000, status: "active", items: [move("m1", 10_000, 10_000)] }),
  );
  fireEvent.click(more);
  await waitFor(() => expect(part("Tabungan").getAllByText("Setoran")).toHaveLength(2));
  expect(getChildSavings).toHaveBeenLastCalledWith({ cursor: "n", limit: 20 }, expect.anything());
  expect(part("Tabungan").queryByRole("button")).toBeNull();
});

it("shows the newest days first and a late day as late, not absent", async () => {
  open();
  const attendance = part("Presensi");
  expect(await attendance.findByText("Telat")).toBeVisible();
  expect(attendance.getAllByRole("listitem")).toHaveLength(5);
  fireEvent.click(attendance.getByRole("button", { name: "Tampilkan lagi" }));
  expect(attendance.getAllByRole("listitem")[5]).toHaveTextContent("Alpa");
});

it("opens an announcement in full", async () => {
  open();
  fireEvent.click(await part("Pengumuman").findByRole("button", { name: /Libur/ }));
  expect(await screen.findByRole("dialog")).toHaveTextContent("Senin libur.");
});
