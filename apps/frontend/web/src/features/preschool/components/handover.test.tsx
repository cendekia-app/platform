import type {
  createCollectorPermit,
  withdrawCollectorPermit,
} from "@cendekia/api-client/preschool";
import { listCollectors, recordPickup } from "@cendekia/api-client/preschool";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, expect, it, vi } from "vitest";

import { Handover } from "./handover";

vi.mock("@cendekia/api-client/preschool", () => ({
  createCollectorPermit: vi.fn<typeof createCollectorPermit>(),
  listCollectors: vi.fn<typeof listCollectors>(),
  recordPickup: vi.fn<typeof recordPickup>(),
  withdrawCollectorPermit: vi.fn<typeof withdrawCollectorPermit>(),
}));

const headers = new Headers();
const guardian = { id: "g1", name: "Ibu Contoh", relationship: "mother", verified: true };
const father = { id: "g2", name: "Bapak Belum", relationship: "father", verified: false };
const onHanded = vi.fn<(collector: string) => void>();

const show = (guardians = [guardian, father]) => {
  vi.mocked(listCollectors).mockResolvedValue({
    status: 200,
    headers,
    data: {
      today: "2027-02-12",
      guardians,
      permits: [],
      allowed: guardians.some(({ verified }) => verified)
        ? [
            { guardianId: "g1", name: "Ibu Contoh", relationship: "mother" },
            { permitId: "p1", name: "Bibi Contoh", relationship: "relative" },
          ]
        : [],
    },
  });
  render(
    <QueryClientProvider client={new QueryClient()}>
      <Handover
        unit="u1"
        pupil={{ studentId: "c1", studentName: "Anak Contoh", voided: [] }}
        can={{ record: true, void: true, allow: true, stop: true }}
        onHanded={onHanded}
      />
    </QueryClientProvider>,
  );
};

beforeEach(() => {
  vi.clearAllMocks();
  vi.mocked(recordPickup).mockResolvedValue({
    status: 201,
    headers,
    data: {
      id: "r1",
      kind: "pickup",
      recordedAt: "2027-02-12T03:00:00Z",
      collectorName: "Bibi Contoh",
      relationship: "relative",
    },
  });
});

it("offers nobody the school has not verified, and says why", async () => {
  show();
  expect(await screen.findByRole("radio", { name: /Ibu Contoh/ })).toBeVisible();
  expect(screen.queryByRole("radio", { name: /Bapak Belum/ })).toBeNull();
  expect(screen.getByText(/Bapak Belum belum diverifikasi/)).toBeVisible();
  expect(screen.queryByRole("button", { name: "Serahkan anak" })).toBeNull();
});

it("hands over to a named collector only after the identity check", async () => {
  show();
  fireEvent.click(await screen.findByRole("radio", { name: /Bibi Contoh/ }));
  const hand = screen.getByRole("button", { name: "Serahkan anak" });
  expect(hand).toBeDisabled();
  fireEvent.click(screen.getByRole("checkbox"));
  fireEvent.click(hand);
  await waitFor(() => expect(onHanded).toHaveBeenCalledExactlyOnceWith("Bibi Contoh"));
  expect(vi.mocked(recordPickup).mock.calls[0]?.[0]).toEqual({
    studentId: "c1",
    permitId: "p1",
    identityChecked: true,
  });
});

it("tells staff to keep the child when somebody unknown comes", async () => {
  show();
  fireEvent.click(await screen.findByRole("radio", { name: "Orang lain" }));
  expect(screen.getByRole("alert")).toHaveTextContent(/Jangan serahkan.*Hubungi wali dulu/);
  expect(screen.queryByRole("button", { name: "Serahkan anak" })).toBeNull();
  expect(screen.getByRole("button", { name: "Catat izin dari wali" })).toBeVisible();
});

it("takes nobody's word when no guardian is verified", async () => {
  show([father]);
  fireEvent.click(await screen.findByRole("radio", { name: "Orang lain" }));
  expect(screen.getByRole("alert")).toHaveTextContent(/Belum ada wali yang diverifikasi/);
  expect(screen.queryByRole("button", { name: "Catat izin dari wali" })).toBeNull();
});
