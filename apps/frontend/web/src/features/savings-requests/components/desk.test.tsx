import { ApiError } from "@cendekia/api-client";
import type { Withdrawal } from "@cendekia/api-client/finance";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";

import { Desk } from "./desk";

const api = vi.hoisted(() => ({
  approveWithdrawal: vi.fn<(...args: unknown[]) => Promise<unknown>>(),
  declineWithdrawal: vi.fn<(...args: unknown[]) => Promise<unknown>>(),
  approveDeduction: vi.fn<(...args: unknown[]) => Promise<unknown>>(),
  declineDeduction: vi.fn<(...args: unknown[]) => Promise<unknown>>(),
  getWithdrawal: vi.fn<(...args: unknown[]) => Promise<unknown>>(),
  getDeduction: vi.fn<(...args: unknown[]) => Promise<unknown>>(),
  listStudentGuardians: vi.fn<(...args: unknown[]) => Promise<unknown>>(),
  getUnitProfile: vi.fn<(...args: unknown[]) => Promise<unknown>>(),
}));

vi.mock("@cendekia/api-client/finance", () => ({
  approveWithdrawal: api.approveWithdrawal,
  declineWithdrawal: api.declineWithdrawal,
  approveDeduction: api.approveDeduction,
  declineDeduction: api.declineDeduction,
  getWithdrawal: api.getWithdrawal,
  getDeduction: api.getDeduction,
}));

vi.mock("@cendekia/api-client/people", () => ({
  listStudentGuardians: api.listStudentGuardians,
}));

vi.mock("@cendekia/api-client/org", () => ({
  getUnitProfile: api.getUnitProfile,
}));

afterEach(() => {
  vi.clearAllMocks();
});

const row = {
  id: "wd-1",
  studentId: "stu-1",
  status: "pending_approval",
  version: 2,
} as Withdrawal;

async function submitDeskPin(error: ApiError) {
  api.listStudentGuardians.mockResolvedValue({
    status: 200,
    data: {
      items: [
        {
          id: "link-1",
          guardianId: "guard-1",
          guardianName: "Wali Contoh",
          authorityStatus: "verified",
        },
      ],
    },
  });
  api.getUnitProfile.mockResolvedValue({
    status: 200,
    data: { timeZone: "Asia/Makassar" },
  });
  api.approveWithdrawal.mockRejectedValueOnce(error);

  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <Desk unit="unit-a" row={row} withdrawal canApprove />
    </QueryClientProvider>,
  );

  fireEvent.click(await screen.findByRole("combobox"));
  fireEvent.click(await screen.findByRole("option", { name: "Wali Contoh" }));
  for (const digit of "530219") {
    fireEvent.click(screen.getByRole("button", { name: digit }));
  }
  fireEvent.click(screen.getByRole("button", { name: "Setujui" }));
  return client;
}

it("shows the formatted unlock deadline in the unit time zone on a PIN lock without caching the PIN", async () => {
  const lockedUntil = "2027-01-03T03:45:00Z";
  const client = await submitDeskPin(
    new ApiError(
      429,
      "PIN terkunci",
      undefined,
      "https://cendekia.app/problems/pin-locked",
      [],
      [],
      lockedUntil,
    ),
  );

  expect(await screen.findByRole("alert")).toHaveTextContent(/PIN terkunci sampai 11[.:]45 WITA/);
  await waitFor(() => expect(api.getUnitProfile).toHaveBeenCalledTimes(1));
  expect(client.getMutationCache().getAll()).toHaveLength(0);
  expect(JSON.stringify(client.getQueryCache().getAll())).not.toContain("530219");
});

it("shows the generic error title on a distinct 429 rate-limit response without a PIN unlock time", async () => {
  await submitDeskPin(
    new ApiError(
      429,
      "Terlalu banyak permintaan",
      undefined,
      "https://cendekia.app/problems/rate-limited",
    ),
  );

  const alert = await screen.findByRole("alert");
  expect(alert).toHaveTextContent("Terlalu banyak permintaan");
  expect(alert).not.toHaveTextContent(/PIN terkunci sampai/);
  expect(api.getUnitProfile).not.toHaveBeenCalled();
});
