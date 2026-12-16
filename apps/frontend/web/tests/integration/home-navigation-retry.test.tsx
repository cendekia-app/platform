import { m } from "@cendekia/i18n/messages";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { expect, it } from "vitest";

import { apiRepositories, type Repositories } from "~/api/repositories";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

it("keeps the new unit in place and offers recovery on Beranda when navigation fails", async () => {
  const store = createDemoStore(scenario.tenants[0]!);
  const repos = createDemoRepositories(store);
  const { shell } = repos;
  const sd = store.read().units.find((unit) => unit.key === "sd")!;
  const first = Promise.withResolvers<Awaited<ReturnType<Repositories["shell"]["getContext"]>>>();
  let reads = 0;
  const { router } = renderApp("/", {
    ...repos,
    shell: {
      ...shell,
      getContext: (unit) =>
        unit === sd.id && ++reads === 1 ? first.promise : shell.getContext(unit),
    },
  });
  const main = within(await screen.findByRole("main"));
  await main.findByText(m.dashboard_balance_by_institution());

  fireEvent.keyDown(
    screen.getByRole("button", { name: m.shell_pick_unit_current({ unit: m.shell_all_units() }) }),
    { key: "Enter" },
  );
  fireEvent.click(screen.getByRole("menuitemradio", { name: sd.name }));
  await waitFor(() => expect(reads).toBe(1));
  expect(await main.findByRole("status", { name: "Memuat Beranda" })).toBeVisible();
  expect(main.queryByRole("heading", { name: m.home_title() })).not.toBeInTheDocument();
  expect(main.queryByText(m.dashboard_balance_by_institution())).not.toBeInTheDocument();

  first.reject(new Error("Synthetic destination navigation failure"));
  expect(await main.findByRole("alert")).toHaveTextContent(m.error_title());
  const retry = main.getByRole("button", { name: m.list_retry() });
  expect(retry).toBeVisible();
  fireEvent.click(retry);

  expect(await main.findByText(m.dashboard_waiting_decision())).toBeVisible();
  expect(reads).toBe(2);
  expect(router.state.location.pathname).toBe("/");
  expect(router.state.location.search).toMatchObject({ unit: sd.id });
});

it("preserves the settled welcome when the API compatibility shell supplies no workspace scope", async () => {
  renderApp("/", apiRepositories);

  const main = within(await screen.findByRole("main"));
  expect(await main.findByRole("heading", { name: m.home_title() })).toBeVisible();
  expect(main.queryByRole("alert")).not.toBeInTheDocument();
  expect(main.queryByText(m.dashboard_balance_by_institution())).not.toBeInTheDocument();
});

it("AC-021: retries the same unit when the first Beranda context fails", async () => {
  const store = createDemoStore(scenario.tenants[0]!);
  const repos = createDemoRepositories(store);
  const { shell } = repos;
  const sd = store.read().units.find((unit) => unit.key === "sd")!;
  const initial = Promise.withResolvers<Awaited<ReturnType<Repositories["shell"]["getContext"]>>>();
  const attempts: (string | null)[] = [];
  const { router } = renderApp(`/?unit=${sd.id}`, {
    ...repos,
    shell: {
      ...shell,
      getContext: (unit) => {
        attempts.push(unit);
        return attempts.length === 1 ? initial.promise : shell.getContext(unit);
      },
    },
  });
  const main = within(await screen.findByRole("main"));
  await waitFor(() => expect(attempts).toEqual([sd.id]));
  expect(main.queryByText(m.dashboard_waiting_decision())).not.toBeInTheDocument();

  initial.reject(new Error("Synthetic initial context failure"));
  expect(await main.findByRole("alert")).toHaveTextContent(m.error_title());
  expect(router.state.location.href).toBe(`/?unit=${sd.id}`);
  fireEvent.click(main.getByRole("button", { name: m.list_retry() }));

  expect(await main.findByText(m.dashboard_waiting_decision())).toBeVisible();
  expect(attempts).toEqual([sd.id, sd.id]);
  expect(router.state.location.href).toBe(`/?unit=${sd.id}`);
  expect(main.queryByRole("alert")).not.toBeInTheDocument();
});
