import type { Student } from "@cendekia/api-client/people";
import { QueryClient, QueryClientProvider, onlineManager } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";

import { guardians, link, savePin } from "../hooks/guardian-api";
import { GuardianAddDialog } from "./guardian-add-dialog";
import { GuardianPinEntry } from "./guardian-pin-entry";

vi.mock("../hooks/guardian-api", () => ({
  savePin: vi.fn<typeof savePin>(),
  guardians: vi.fn<typeof guardians>(),
  link: vi.fn<typeof link>(),
}));

afterEach(() => {
  onlineManager.setOnline(true);
  vi.restoreAllMocks();
  vi.useRealTimers();
  vi.clearAllMocks();
});

const click = (name: string) => fireEvent.click(screen.getByRole("button", { name }));

function handOver() {
  const client = new QueryClient();
  render(
    <QueryClientProvider client={client}>
      <GuardianPinEntry
        unit="unit"
        guardian={{ id: "guardian", fullName: "Wali Contoh" }}
        reset={false}
        close={vi.fn<() => void>()}
      />
    </QueryClientProvider>,
  );
  click("Saya wali murid, mulai");
  for (const next of ["Lanjut", "Simpan PIN"]) {
    for (const key of "530219") fireEvent.keyDown(screen.getByRole("dialog"), { key });
    click(next);
  }
  return client;
}

it("does not queue an offline PIN or submit it on reconnect", async () => {
  vi.spyOn(navigator, "onLine", "get").mockReturnValue(false);
  onlineManager.setOnline(false);
  const client = handOver();
  expect(client.getMutationCache().getAll()).toHaveLength(0);
  expect(client.getQueryCache().getAll()).toHaveLength(0);
  expect(screen.getByText("Saya wali murid, mulai")).toBeVisible();
  await act(async () => onlineManager.setOnline(true));
  expect(savePin).not.toHaveBeenCalled();
});

it.each(["hide", "timeout"])("discards a pending PIN on %s", (event) => {
  vi.useFakeTimers();
  vi.mocked(savePin).mockImplementation(() => new Promise(() => {}));
  const client = handOver();
  if (event === "hide") {
    vi.spyOn(document, "hidden", "get").mockReturnValue(true);
    fireEvent(document, new Event("visibilitychange"));
  } else act(() => vi.advanceTimersByTime(60_000));
  expect(screen.getByText("Saya wali murid, mulai")).toBeVisible();
  expect(client.getMutationCache().getAll()).toHaveLength(0);
  expect(vi.mocked(savePin).mock.calls[0]?.at(-1)).toMatchObject({ aborted: true });
});

it("links an existing guardian in this unit without an identifier", async () => {
  vi.mocked(guardians).mockResolvedValue({
    items: [
      {
        id: "parent",
        fullName: "Wali Contoh",
        pinStatus: "not_set",
        linkedStudentCount: 1,
        version: 1,
      },
    ],
  });
  render(
    <QueryClientProvider client={new QueryClient()}>
      <GuardianAddDialog
        unit="unit"
        student={{ id: "sibling" } as Student}
        close={vi.fn<() => void>()}
      />
    </QueryClientProvider>,
  );
  click("Pilih wali di unit ini");
  fireEvent.change(screen.getByLabelText("Cari nama wali"), { target: { value: "Wali" } });
  click("Cari");
  fireEvent.click(await screen.findByRole("radio", { name: /Wali Contoh/ }));
  fireEvent.keyDown(screen.getByRole("combobox", { name: "Hubungan dengan murid" }), {
    key: "Enter",
  });
  fireEvent.click(await screen.findByRole("option", { name: "Ibu" }));
  click("Hubungkan");
  await waitFor(() =>
    expect(link).toHaveBeenCalledWith(
      "unit",
      "sibling",
      { guardianId: "parent", relationship: "mother", isPrimary: true },
      expect.any(String),
    ),
  );
});

it("renders leading icons on primary buttons in guardian PIN entry and dialogs", () => {
  const client = new QueryClient();
  render(
    <QueryClientProvider client={client}>
      <GuardianPinEntry
        unit="unit"
        guardian={{ id: "guardian", fullName: "Wali Contoh" }}
        reset={false}
        close={vi.fn<() => void>()}
      />
    </QueryClientProvider>,
  );
  const start = screen.getByRole("button", { name: "Saya wali murid, mulai" });
  expect(start.querySelector("svg")).not.toBeNull();
  fireEvent.click(start);
  expect(screen.getByRole("button", { name: "Lanjut" }).querySelector("svg")).not.toBeNull();
});
