import { m } from "@cendekia/i18n/messages";
import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { expect, it } from "vitest";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { accountsOf } from "../../mocks/demo/savings";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

const findSearch = () => screen.findByLabelText(m.savings_accounts_search());

it("clears an old unit's account search when moving to a warm savings page, but keeps table preferences", async () => {
  const store = createDemoStore(scenario.tenants[0]!);
  const snapshot = store.read();
  const sd = snapshot.units.find((unit) => unit.key === "sd")!;
  const smp = snapshot.units.find((unit) => unit.key === "smp")!;
  const sdAccounts = accountsOf(snapshot, sd.id);
  const smpAccounts = accountsOf(snapshot, smp.id);
  const matched = sdAccounts.find(
    (account) =>
      account.classGroup === "6C" &&
      smpAccounts.every(
        (other) => other.nis !== account.nis && other.studentName !== account.studentName,
      ),
  )!;
  const repos = createDemoRepositories(store);
  const prefsKey = "cendekia-grid:savings-accounts";
  const originalPrefs = localStorage.getItem(prefsKey);
  localStorage.setItem(prefsKey, JSON.stringify({ hidden: ["nis"], density: "compact" }));

  try {
    const { client, router, history } = renderApp(`/finance/savings?unit=${sd.id}`, repos);
    const table = await screen.findByRole("table", { name: m.savings_accounts_title() });
    const search = await findSearch();
    const filter = screen.getByRole("button", { name: /^Filter/ });
    fireEvent.click(filter);
    const classSelect = await screen.findByRole("combobox", { name: m.savings_accounts_class() });
    fireEvent.keyDown(classSelect, { key: "Enter" });
    fireEvent.click(await screen.findByRole("option", { name: "6C" }));
    fireEvent.click(screen.getByRole("button", { name: m.kit_filter_apply() }));
    await waitFor(() => expect(filter).toHaveAttribute("aria-pressed", "true"));
    fireEvent.change(search, { target: { value: matched.nis } });
    await waitFor(() => expect(within(table).getAllByRole("row")).toHaveLength(2));
    expect(within(table).getByText(matched.studentName)).toBeInTheDocument();

    const warm = async (unit: string) => {
      const [context, accounts] = await Promise.all([
        repos.shell.getContext(unit),
        repos.savings.listAccounts(unit),
      ]);
      client.setQueryData(["shell", "context", unit], context);
      client.setQueryData(["savings", "accounts", unit], accounts);
    };
    await warm(smp.id);
    act(() => history.push(`/finance/savings?unit=${smp.id}`));
    await waitFor(() => expect(router.state.location.search).toMatchObject({ unit: smp.id }));
    const destination = await screen.findByRole("table", { name: m.savings_accounts_title() });
    expect(await findSearch()).toHaveValue("");
    expect(screen.getByRole("button", { name: /^Filter/ })).not.toHaveAttribute(
      "aria-pressed",
      "true",
    );
    await waitFor(() => expect(within(destination).getAllByRole("row").length).toBeGreaterThan(2));
    expect(within(destination).queryByText(matched.studentName)).not.toBeInTheDocument();
    expect(
      within(destination).queryByRole("columnheader", { name: m.savings_accounts_nis() }),
    ).not.toBeInTheDocument();

    fireEvent.keyDown(screen.getByRole("button", { name: m.kit_grid_view() }), { key: "Enter" });
    const compact = await screen.findByRole("menuitemradio", {
      name: m.kit_grid_density_compact(),
    });
    expect(compact).toHaveAttribute("aria-checked", "true");
    fireEvent.keyDown(compact, { key: "Escape" });
    await warm(sd.id);
    act(() => history.back());
    await waitFor(() => expect(router.state.location.search).toMatchObject({ unit: sd.id }));
    expect(await findSearch()).toHaveValue("");
    await warm(smp.id);
    act(() => history.forward());
    await waitFor(() => expect(router.state.location.search).toMatchObject({ unit: smp.id }));
    expect(await findSearch()).toHaveValue("");
  } finally {
    if (originalPrefs === null) localStorage.removeItem(prefsKey);
    else localStorage.setItem(prefsKey, originalPrefs);
  }
});
