import { ApiError } from "@cendekia/api-client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi, type Mock } from "vitest";

import type { Repositories } from "~/api/repositories";
import { RepositoriesProvider } from "~/providers/repositories";

import type { AccessRepository, Member } from "../model/access-repository";
import { UsersPage } from "./users-page";

vi.mock("~/hooks", () => ({ useActiveUnit: () => ["unit-a"] }));

const member = (accountId: string, name: string, roles: Member["roles"]): Member => ({
  accountId,
  name,
  roles,
  readOnly: roles.includes("foundation_board"),
  active: true,
  version: 3,
});

const members = [
  member("me", "Hana Prameswari", ["principal"]),
  member("op", "Dewi Lestari", ["operator"]),
  member("tr", "Siti Rahmawati", ["treasurer"]),
  member("bd", "Alya Kusuma", ["foundation_board"]),
];

const problem = (status: number, title: string, code: string) =>
  new ApiError(status, title, undefined, `https://cendekia.app/problems/${code}`);

type Spies = {
  [K in keyof AccessRepository]: Mock<AccessRepository[K]>;
};

function setup(overrides: Partial<Spies> = {}, props = { canWrite: true }) {
  const spies: Spies = {
    listMembers: vi
      .fn<AccessRepository["listMembers"]>()
      .mockResolvedValue({ members, selfId: "me" }),
    changeRoles: vi.fn<AccessRepository["changeRoles"]>().mockResolvedValue(members[2]!),
    revoke: vi.fn<AccessRepository["revoke"]>().mockResolvedValue(undefined),
    ...overrides,
  };
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <RepositoriesProvider repositories={{ access: spies } as unknown as Repositories}>
        <UsersPage callerRoles={["principal"]} {...props} />
      </RepositoriesProvider>
    </QueryClientProvider>,
  );
  return spies;
}

const rejecting = <K extends keyof AccessRepository>(error: unknown) =>
  vi.fn<AccessRepository[K]>().mockRejectedValue(error);

const rowOf = async (name: string) =>
  within((await screen.findByText(name, { ignore: ".sr-only" })).closest("li")!);
const openMenu = async (name: string) =>
  fireEvent.keyDown(await screen.findByRole("button", { name: `Atur akses ${name}` }), {
    key: "Enter",
  });
const choose = async (name: string, action: string) => {
  await openMenu(name);
  fireEvent.click(await screen.findByRole("menuitem", { name: action }));
};

describe("UsersPage", () => {
  it("shows the role hierarchy, highest first", async () => {
    setup();
    await rowOf("Siti Rahmawati");
    const ranked = screen
      .getAllByRole("listitem")
      .map((item) => item.textContent ?? "")
      .filter((text) => /^\d/.test(text));
    expect(ranked).toHaveLength(8);
    expect(ranked[0]).toContain("Yayasan");
    expect(ranked[0]).toContain("Hanya lihat");
    expect(ranked[1]).toContain("Kepala sekolah");
    expect(ranked.filter((text) => text.includes("Guru mapel"))).toHaveLength(1);
    expect(ranked[7]).toContain("Orang tua/wali");
  });

  it("marks a read-only member and gives the caller's own row no actions", async () => {
    setup();
    const own = await rowOf("Hana Prameswari");
    expect(own.getByText("Anda")).toBeVisible();
    expect(own.queryByRole("button")).toBeNull();
    const board = await rowOf("Alya Kusuma");
    expect(board.getByText("Hanya lihat", { selector: "span" })).toBeVisible();
    expect(board.getByRole("button")).toBeVisible();
    await openMenu("Alya Kusuma");
    expect(await screen.findByRole("menuitem", { name: "Cabut akses" })).toBeVisible();
    expect(screen.queryByRole("menuitem", { name: "Ubah peran" })).toBeNull();
    fireEvent.keyDown(screen.getByRole("menu"), { key: "Escape" });
    await waitFor(() => expect(screen.queryByRole("menu")).toBeNull());
    await openMenu("Siti Rahmawati");
    expect(await screen.findByRole("menuitem", { name: "Ubah peran" })).toBeVisible();
    expect(screen.getByRole("menuitem", { name: "Cabut akses" })).toBeVisible();
  });

  it("hides every action without the write permission", async () => {
    setup({}, { canWrite: false });
    await rowOf("Siti Rahmawati");
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("offers a principal the principal role and sends the member's version", async () => {
    const access = setup();
    await choose("Siti Rahmawati", "Ubah peran");
    const sheet = await screen.findByRole("dialog");
    expect(within(sheet).getByRole("checkbox", { name: /Kepala sekolah/ })).toBeVisible();
    fireEvent.click(within(sheet).getByRole("checkbox", { name: /Teller|Petugas kas/ }));
    fireEvent.click(within(sheet).getByRole("button", { name: "Simpan peran" }));
    await waitFor(() =>
      expect(access.changeRoles).toHaveBeenCalledWith("tr", ["treasurer", "teller"], 3, "unit-a"),
    );
  });

  it.each([
    [
      "same-person-refused",
      422,
      "Persetujuan harus oleh orang lain",
      "Minta operator atau kepala sekolah lain",
    ],
    [
      "last-operator",
      422,
      "Unit harus punya setidaknya satu operator aktif",
      "Beri peran operator",
    ],
    ["role-not-grantable", 422, "Anda tidak bisa memberikan peran ini", "Pilih peran lain"],
    ["version-conflict", 412, "Akses ini baru saja diubah orang lain", "Daftar sudah dimuat ulang"],
  ])("tells a %s refusal in the sheet", async (code, status, title, hint) => {
    setup({ changeRoles: rejecting<"changeRoles">(problem(status, "x", code)) });
    await choose("Siti Rahmawati", "Ubah peran");
    const sheet = await screen.findByRole("dialog");
    fireEvent.click(within(sheet).getByRole("checkbox", { name: /Teller|Petugas kas/ }));
    fireEvent.click(within(sheet).getByRole("button", { name: "Simpan peran" }));
    const alert = await within(sheet).findByRole("alert");
    expect(alert).toHaveTextContent(title);
    expect(alert).toHaveTextContent(hint);
  });

  it("reports the last operator when revoking", async () => {
    const access = setup({
      revoke: rejecting<"revoke">(problem(422, "x", "last-operator")),
    });
    await choose("Dewi Lestari", "Cabut akses");
    const dialog = await screen.findByRole("alertdialog");
    fireEvent.click(within(dialog).getByRole("button", { name: "Cabut akses" }));
    expect(await within(dialog).findByRole("alert")).toHaveTextContent(
      "Unit harus punya setidaknya satu operator aktif",
    );
    await waitFor(() => expect(access.revoke).toHaveBeenCalledWith("op", 3, "unit-a"));
  });

  it("shows the empty state and the error state", async () => {
    setup({
      listMembers: vi
        .fn<AccessRepository["listMembers"]>()
        .mockResolvedValue({ members: [], selfId: "me" }),
    });
    expect(await screen.findByText("Belum ada pengguna")).toBeVisible();
  });

  it("offers a retry when the list fails", async () => {
    setup({ listMembers: rejecting<"listMembers">(new Error("down")) });
    expect(await screen.findByRole("button", { name: /Coba lagi/ })).toBeVisible();
  });
});
