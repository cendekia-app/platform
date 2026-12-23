import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import type { Repositories } from "~/api/repositories";
import { RepositoriesProvider } from "~/providers/repositories";

import { createDemoStaffAccounts } from "../../../../mocks/demo/staff-accounts";
import type { Member } from "../model/access-repository";
import type { StaffRights } from "../model/staff-access";
import { StaffAccounts } from "./staff-accounts";

const all: StaffRights = {
  accountsAllowed: true,
  invitesAllowed: true,
  invite: true,
  reset: true,
  enable: true,
  disable: true,
  resend: true,
  revoke: true,
};
const member = (accountId: string, name: string, roles: Member["roles"]): Member => ({
  accountId,
  name,
  roles,
  readOnly: false,
  active: true,
  version: 1,
});
const members = [
  member("demo-self", "Hana", ["principal"]),
  member("demo-operator", "Dewi", ["operator"]),
  member("demo-treasurer", "Siti", ["treasurer"]),
];

type Identity = Repositories["identity"];
function show(rights: Partial<StaffRights> = {}, change?: Identity["change"]) {
  const demo = createDemoStaffAccounts(
    () => new Date("2026-12-09T02:00:00Z"),
    () => "new",
  );
  const spy = vi.fn<Identity["change"]>(change ?? demo.change);
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <RepositoriesProvider
        repositories={{ identity: { ...demo, change: spy } } as unknown as Repositories}
      >
        <StaffAccounts
          unit="u"
          self="demo-self"
          members={members}
          roles={["principal"]}
          rights={{ ...all, ...rights }}
        />
      </RepositoriesProvider>
    </QueryClientProvider>,
  );
  return spy;
}
const choose = async (name: string, item: string) => {
  fireEvent.keyDown(await screen.findByRole("button", { name: m.entry_manage({ name }) }), {
    key: "Enter",
  });
  fireEvent.click(await screen.findByRole("menuitem", { name: item }));
  return within(await screen.findByRole("alertdialog"));
};

it("offers nothing on the reader's own account and never switches off the last operator", async () => {
  show();
  fireEvent.keyDown(await screen.findByRole("button", { name: m.entry_manage({ name: "Dewi" }) }), {
    key: "Enter",
  });
  expect(await screen.findByRole("menuitem", { name: m.entry_reset() })).toBeVisible();
  expect(screen.queryByRole("menuitem", { name: m.entry_disable() })).toBeNull();
  expect(screen.queryByRole("button", { name: m.entry_manage({ name: "Hana" }) })).toBeNull();
});

it("switches an account off only after saying what it does", async () => {
  const change = show();
  const dialog = await choose("Siti", m.entry_disable());
  expect(dialog.getByText(m.entry_disable_effect({ name: "Siti" }))).toBeVisible();
  expect(change).not.toHaveBeenCalled();
  fireEvent.click(dialog.getByRole("button", { name: m.entry_disable() }));
  await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull());
  expect(change).toHaveBeenCalledWith(
    "u",
    { action: "disable", id: "demo-treasurer", version: 1 },
    expect.any(String),
  );
});

it("keeps the dialog open after a failure, and the same try carries the same key", async () => {
  const change = show({}, () => Promise.reject(new ApiError(503, "Belum bisa")));
  const dialog = await choose("Siti", m.entry_reset());
  const send = dialog.getByRole("button", { name: m.entry_reset() });
  const email = dialog.getByLabelText(m.entry_new_email());
  fireEvent.change(email, { target: { value: "siti" } });
  expect(send).toBeDisabled();
  fireEvent.change(email, { target: { value: "" } });
  for (const times of [1, 2]) {
    fireEvent.click(send);
    await waitFor(() => expect(change).toHaveBeenCalledTimes(times));
    await waitFor(() => expect(send).toBeEnabled());
  }
  fireEvent.change(email, { target: { value: "siti@example.invalid" } });
  fireEvent.click(send);
  await waitFor(() => expect(change).toHaveBeenCalledTimes(3));
  const keys = change.mock.calls.map((call) => call[2]);
  expect(keys[1]).toBe(keys[0]);
  expect(keys[2]).not.toBe(keys[0]);
});

it("names what an invitation still needs, and leaves out staff who are already invited", async () => {
  const change = show();
  fireEvent.click(await screen.findByRole("button", { name: m.entry_invite() }));
  const dialog = within(await screen.findByRole("dialog"));
  fireEvent.click(dialog.getByRole("button", { name: m.entry_invite_send() }));
  expect(await dialog.findAllByText(m.entry_required())).toHaveLength(3);
  expect(change).not.toHaveBeenCalled();
  fireEvent.keyDown(dialog.getByRole("combobox", { name: m.entry_person() }), { key: "Enter" });
  expect(await screen.findByRole("option", { name: "Maya Anjani" })).toBeVisible();
  expect(screen.queryByRole("option", { name: "Rani Kartika" })).toBeNull();
});

it("shows a reader the accounts without any action", async () => {
  show({
    invite: false,
    reset: false,
    enable: false,
    disable: false,
    resend: false,
    revoke: false,
  });
  expect((await screen.findAllByText(m.entry_active())).length).toBeGreaterThan(0);
  expect(screen.queryByRole("button")).toBeNull();
});
