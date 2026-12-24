import type { StudentAccess } from "@cendekia/api-client/auth";
import type { Student } from "@cendekia/api-client/people";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, expect, it, vi } from "vitest";

import { endAccess, invite, studentAccess } from "../hooks/student-account-api";
import { StudentAccountCard } from "./student-account-card";

vi.mock("../hooks/student-account-api", () => ({
  studentAccess: vi.fn<typeof studentAccess>(),
  invite: vi.fn<typeof invite>(),
  cancelInvitation: vi.fn<() => Promise<void>>(),
  endAccess: vi.fn<typeof endAccess>(),
}));
vi.mock("@tanstack/react-router", () => ({
  Link: ({ to, children }: { to: string; children: ReactNode }) => <a href={to}>{children}</a>,
}));
afterEach(() => vi.resetAllMocks());

const student = { id: "s1", fullName: "Murid Contoh" } as Student;
const open = (access: Partial<StudentAccess>) => {
  vi.mocked(studentAccess).mockResolvedValue({ studentId: "s1", standing: "ready", ...access });
  render(
    <QueryClientProvider client={new QueryClient()}>
      <StudentAccountCard
        unit="u1"
        student={student}
        can={{ invite: true, end: true, recordConsent: true }}
      />
    </QueryClientProvider>,
  );
};

it("sends the office to the consent before any invitation", async () => {
  open({ standing: "consent_missing" });
  expect(await screen.findByText(/Butuh persetujuan wali/)).toBeVisible();
  expect(screen.getByRole("link", { name: "Catat persetujuan" })).toHaveAttribute(
    "href",
    "/integration/privacy",
  );
  expect(screen.queryByRole("button", { name: "Undang siswa" })).toBeNull();
});

it("invites the student at the address the office types", async () => {
  vi.mocked(invite).mockResolvedValue(undefined);
  open({});
  fireEvent.click(await screen.findByRole("button", { name: "Undang siswa" }));
  const dialog = within(screen.getByRole("dialog"));
  fireEvent.change(dialog.getByLabelText("Email siswa"), {
    target: { value: "murid@example.test" },
  });
  fireEvent.click(dialog.getByRole("button", { name: "Kirim undangan" }));
  await waitFor(() =>
    expect(invite).toHaveBeenCalledExactlyOnceWith(
      "u1",
      "s1",
      "murid@example.test",
      expect.any(String),
    ),
  );
});

it("still lets the office end an account that is paused", async () => {
  vi.mocked(endAccess).mockResolvedValue(undefined);
  open({
    standing: "consent_missing",
    link: { id: "l1", studentId: "s1", linkedAt: "2026-12-24T00:00:00Z" },
  });
  expect(await screen.findByText("Belum bisa dipakai")).toBeVisible();
  fireEvent.click(screen.getByRole("button", { name: "Akhiri akses" }));
  fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Akhiri akses" }));
  await waitFor(() => expect(endAccess).toHaveBeenCalledExactlyOnceWith("u1", "l1"));
});
