import { m } from "@cendekia/i18n/messages";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import type { Repositories } from "~/api/repositories";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

it("keeps the home tab brand-only until its navigation is ready", async () => {
  const repos = createDemoRepositories(createDemoStore(scenario.tenants[0]!));
  const firstRead =
    Promise.withResolvers<Awaited<ReturnType<Repositories["shell"]["getContext"]>>>();
  const getContext = vi.spyOn(repos.shell, "getContext").mockReturnValueOnce(firstRead.promise);
  renderApp("/", repos);

  await waitFor(() => expect(getContext).toHaveBeenCalledWith(null));
  expect(document.title).toBe("Cendekia");

  firstRead.reject(new Error("Synthetic navigation failure"));
  const main = within(await screen.findByRole("main"));
  const retry = await main.findByRole("button", { name: m.list_retry() });
  expect(document.title).toBe("Cendekia");

  fireEvent.click(retry);
  await waitFor(() => expect(document.title).toBe("Ringkasan | Cendekia"));
  expect(getContext).toHaveBeenCalledTimes(2);
});

it("keeps the home tab brand-only when workspace discovery fails before navigation", async () => {
  const repos = createDemoRepositories(createDemoStore(scenario.tenants[0]!));
  vi.spyOn(repos.shell, "getWorkspace").mockRejectedValueOnce(
    new Error("Synthetic workspace failure"),
  );
  const getContext = vi.spyOn(repos.shell, "getContext");
  renderApp("/", repos);

  const main = within(await screen.findByRole("main"));
  const retry = await main.findByRole("button", { name: m.list_retry() });
  expect(getContext).not.toHaveBeenCalled();
  expect(document.title).toBe("Cendekia");

  fireEvent.click(retry);
  await waitFor(() => expect(document.title).toBe("Ringkasan | Cendekia"));
  expect(getContext).toHaveBeenCalledWith(null);
});
