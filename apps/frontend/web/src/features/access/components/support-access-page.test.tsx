import { ApiError } from "@cendekia/api-client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi, type Mock } from "vitest";

import type { Repositories } from "~/api/repositories";
import { RepositoriesProvider } from "~/providers/repositories";

import type { SupportGrant } from "../model/support-grant";
import type { SupportAccessRepository } from "../model/support-repository";
import { SupportAccessPage } from "./support-access-page";

vi.mock("~/hooks", async (importOriginal) => ({
  ...(await importOriginal<object>()),
  useActiveUnit: () => ["unit-a"],
}));

const live: SupportGrant = {
  id: "grant-1",
  level: "read",
  reason: "Memeriksa laporan setoran",
  startsAt: new Date(Date.now() - 3_600_000),
  expiresAt: new Date(Date.now() + 2 * 3_600_000),
  active: true,
};

type Spies = { [K in keyof SupportAccessRepository]: Mock<SupportAccessRepository[K]> };

const rejecting = <K extends keyof SupportAccessRepository>(error: unknown) =>
  vi.fn<SupportAccessRepository[K]>().mockRejectedValue(error);

function setup(overrides: Partial<Spies> = {}, canWrite = true) {
  const repo: Spies = {
    list: vi.fn<SupportAccessRepository["list"]>().mockResolvedValue([live]),
    create: vi.fn<SupportAccessRepository["create"]>().mockResolvedValue(live),
    revoke: vi.fn<SupportAccessRepository["revoke"]>().mockResolvedValue(undefined),
    ...overrides,
  };
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <RepositoriesProvider repositories={{ supportAccess: repo } as unknown as Repositories}>
        <SupportAccessPage canWrite={canWrite} />
      </RepositoriesProvider>
    </QueryClientProvider>,
  );
  return repo;
}

describe("SupportAccessPage", () => {
  it("shows the grant in force with its remaining time", async () => {
    setup();
    expect(await screen.findByText(/Sisa 1 jam 5\d menit|Sisa 2 jam/)).toBeInTheDocument();
    expect(screen.getByText("Memeriksa laporan setoran")).toBeInTheDocument();
  });

  it("asks before revoking and revokes the grant only after the confirm", async () => {
    const repo = setup();
    fireEvent.click(await screen.findByRole("button", { name: "Cabut" }));
    const dialog = await screen.findByRole("alertdialog");
    expect(repo.revoke).not.toHaveBeenCalled();
    fireEvent.click(within(dialog).getByRole("button", { name: "Cabut" }));
    await waitFor(() => expect(repo.revoke).toHaveBeenCalledWith("grant-1", "unit-a"));
  });

  it("keeps a refusal in the dialog", async () => {
    setup({
      revoke: rejecting<"revoke">(
        new ApiError(409, "x", undefined, "https://cendekia.app/problems/support-grant-ended"),
      ),
    });
    fireEvent.click(await screen.findByRole("button", { name: "Cabut" }));
    const dialog = await screen.findByRole("alertdialog");
    fireEvent.click(within(dialog).getByRole("button", { name: "Cabut" }));
    expect(await within(dialog).findByRole("alert")).toHaveTextContent("Akses ini sudah berakhir");
  });

  it("offers the form when nothing is in force and sends the level, hours and reason", async () => {
    const repo = setup({ list: vi.fn<SupportAccessRepository["list"]>().mockResolvedValue([]) });
    expect(await screen.findByText(/tidak punya akses/)).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Beri akses" }));
    expect(await screen.findByText(/paling sedikit 5 huruf/)).toBeInTheDocument();
    expect(repo.create).not.toHaveBeenCalled();
    fireEvent.change(screen.getByLabelText("Alasan"), { target: { value: "Cek laporan" } });
    fireEvent.click(screen.getByRole("radio", { name: /Bisa mengubah/ }));
    fireEvent.click(screen.getByRole("button", { name: "Beri akses" }));
    await waitFor(() =>
      expect(repo.create).toHaveBeenCalledWith(
        { level: "write", hours: 4, reason: "Cek laporan" },
        expect.any(String),
        "unit-a",
      ),
    );
  });

  it("hides the form and Cabut without the permission", async () => {
    setup({}, false);
    await screen.findByText("Memeriksa laporan setoran");
    expect(screen.queryByRole("button", { name: "Cabut" })).toBeNull();
  });

  it("says so when the grants cannot load", async () => {
    setup({ list: rejecting<"list">(new Error("down")) });
    expect(await screen.findByRole("button", { name: /Coba lagi/ })).toBeInTheDocument();
  });
});
