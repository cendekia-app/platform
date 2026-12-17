import { m } from "@cendekia/i18n/messages";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

async function renderAccountsRetry() {
  const store = createDemoStore(scenario.tenants[0]!);
  const unit = store.read().units.find((u) => u.key === "smp")!.id;
  const repositories = createDemoRepositories(store);
  const syntheticAccounts = await repositories.savings.listAccounts(unit);
  const deferred = Promise.withResolvers<typeof syntheticAccounts>();
  const listAccounts = vi
    .spyOn(repositories.savings, "listAccounts")
    .mockRejectedValueOnce(new Error("fixture read failed"))
    .mockReturnValue(deferred.promise);
  renderApp(`/finance/savings?unit=${unit}`, repositories);
  const alert = await screen.findByText(m.list_error());
  const retry = within(alert.parentElement!).getByRole("button", { name: m.list_retry() });
  return { retry, listAccounts, recover: () => deferred.resolve(syntheticAccounts) };
}

describe("Savings accounts retry focus", () => {
  it("restores a nearby focus target when an activated retry disappears", async () => {
    const { retry, listAccounts, recover } = await renderAccountsRetry();
    retry.focus();
    expect(retry).toHaveFocus();
    fireEvent.click(retry, { detail: 0 });
    await waitFor(() => expect(listAccounts).toHaveBeenCalledTimes(2));
    const heading = screen.getByRole("heading", { level: 2, name: m.savings_accounts_title() });
    expect(heading).toHaveFocus();
    recover();
    await screen.findByRole("table", { name: m.savings_accounts_title() });
    expect(heading).toHaveFocus();
  });

  it("leaves focus alone if the person moves away before the retry returns", async () => {
    const { retry, listAccounts, recover } = await renderAccountsRetry();
    retry.focus();
    fireEvent.click(retry, { detail: 0 });
    await waitFor(() => expect(listAccounts).toHaveBeenCalledTimes(2));
    const elsewhere = screen.getByRole("textbox", { name: m.savings_accounts_search() });
    elsewhere.focus();
    recover();
    await screen.findByRole("table", { name: m.savings_accounts_title() });
    expect(elsewhere).toHaveFocus();
  });
});
