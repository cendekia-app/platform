import { listLeaveNotices } from "@cendekia/api-client/attendance";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, expect, it, vi } from "vitest";

import { leavesToCheck } from "../hooks/leave-api";
import { LeavePage } from "./leave-page";

vi.mock("@cendekia/api-client/attendance", () => ({
  listLeaveNotices: vi.fn<typeof listLeaveNotices>(),
}));
vi.mock("@tanstack/react-router", () => ({
  Link: ({
    to,
    search,
    children,
  }: {
    to: string;
    search: Record<string, string>;
    children: ReactNode;
  }) => <a href={`${to}?${new URLSearchParams(search)}`}>{children}</a>,
}));

const notice = (id: string, studentName: string, daysToCheck: string[]) => ({
  id,
  studentId: `s-${id}`,
  studentName,
  classGroupId: "k1",
  classGroupName: "4A",
  kind: "sakit" as const,
  firstDay: "2027-01-11",
  lastDay: "2027-01-12",
  reason: "Demam tinggi",
  sentAt: "2027-01-11T00:30:00Z",
  daysToCheck,
});
const answer = (items: ReturnType<typeof notice>[]) =>
  vi
    .mocked(listLeaveNotices)
    .mockResolvedValue({ status: 200, data: { items }, headers: new Headers() });
afterEach(() => vi.resetAllMocks());

const open = () =>
  render(
    <QueryClientProvider client={new QueryClient()}>
      <LeavePage unit="u1" />
    </QueryClientProvider>,
  );

it("leads from a notice to the register that still disagrees with it", async () => {
  answer([notice("a", "Murid Satu", ["2027-01-11"]), notice("b", "Murid Dua", [])]);
  open();
  const first = await screen.findByRole("button", { name: /Murid Satu/ });
  expect(first).toHaveTextContent("Perlu dicek");
  expect(first).not.toHaveTextContent("Demam tinggi");
  expect(screen.getByRole("button", { name: /Murid Dua/ })).not.toHaveTextContent("Perlu dicek");
  fireEvent.click(first);
  const sheet = within(await screen.findByRole("dialog"));
  expect(sheet.getByText("Demam tinggi")).toBeVisible();
  expect(await screen.findByRole("dialog")).toHaveTextContent("4A");
  expect(sheet.getByRole("link", { name: "Buka presensi Senin, 11 Jan 2027" })).toHaveAttribute(
    "href",
    "/attendance/students?unit=u1&tanggal=2027-01-11&kelas=k1",
  );
});

it("says so when no guardian wrote, and counts only what needs a look", async () => {
  answer([]);
  open();
  expect(await screen.findByText("Belum ada surat izin")).toBeVisible();
  answer([notice("a", "Murid Satu", ["2027-01-11"]), notice("b", "Murid Dua", [])]);
  expect((await leavesToCheck("u1")).items).toHaveLength(1);
});
