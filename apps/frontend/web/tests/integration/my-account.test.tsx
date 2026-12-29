import { m } from "@cendekia/i18n/messages";
import { fireEvent, screen, within, waitFor } from "@testing-library/react";
import { it, expect } from "vitest";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

function openAccount(section: string) {
  const repositories = createDemoRepositories(createDemoStore(scenario.tenants[0]!));
  renderApp("/my-account/" + section, repositories);
  return repositories.account!;
}

it("saves a profile and records the action without copying contact details into history", async () => {
  const account = openAccount("profile");
  const email = await screen.findByLabelText(m.account_email());
  await waitFor(() => expect(screen.getByLabelText(m.account_name())).not.toHaveValue(""));
  fireEvent.change(email, { target: { value: "updated@example.test" } });
  fireEvent.click(screen.getByRole("button", { name: m.account_save() }));
  expect(account.read().profile.email).toBe("updated@example.test");
  fireEvent.click(screen.getByRole("button", { name: new RegExp(m.account_history()) }));
  const history = within(await screen.findByRole("dialog"));
  expect(history.getByText(m.account_saved())).toBeVisible();
  expect(history.queryByText("updated@example.test")).toBeNull();
});

it("requires matching PINs, clears the dialog and limits sign-out to the other device", async () => {
  const account = openAccount("security");
  const change = await screen.findByRole("button", { name: m.account_change() });
  fireEvent.click(change);
  const repeat = await screen.findByLabelText(m.account_repeat());
  const save = screen.getByRole("button", { name: m.account_save_pin() });
  fireEvent.change(screen.getByLabelText(m.account_new_pin()), { target: { value: "123456" } });
  fireEvent.change(repeat, { target: { value: "123450" } });
  expect(screen.getByRole("alert")).toHaveTextContent(m.account_mismatch());
  expect(save).toBeDisabled();
  fireEvent.change(repeat, { target: { value: "123456" } });
  fireEvent.click(save);
  expect(account.read().pinChanged).toBe(true);
  fireEvent.click(change);
  expect(await screen.findByLabelText(m.account_new_pin())).toHaveValue("");
  fireEvent.click(screen.getByRole("button", { name: m.account_cancel() }));
  fireEvent.click(screen.getByRole("switch", { name: m.account_factor() }));
  expect(screen.getByText("50%")).toBeVisible();
  fireEvent.click(screen.getByRole("button", { name: m.account_end() }));
  expect(screen.getByText(m.account_current())).toBeVisible();
  expect(screen.queryByText(m.account_mobile())).toBeNull();
});
