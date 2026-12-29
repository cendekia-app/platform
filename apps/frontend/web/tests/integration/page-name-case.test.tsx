import { m } from "@cendekia/i18n/messages";
import { setLocale, type Locale } from "@cendekia/i18n/runtime";
import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { cashHandlers } from "../../mocks/demo/cash";
import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { server } from "../../mocks/server";
import { renderApp } from "../render-app";

describe("localized page names", () => {
  afterEach(async () => {
    await setLocale("id", { reload: false });
  });

  it.each<{ locale: Locale; query: string; label: string; route: string }>([
    {
      locale: "en",
      query: "calendar",
      label: "Calendar",
      route: "/calendar",
    },
    {
      locale: "en",
      query: "tasks",
      label: "Tasks",
      route: "/tasks",
    },
    {
      locale: "id",
      query: "kalender",
      label: "Kalender",
      route: "/calendar",
    },
    {
      locale: "id",
      query: "tugas",
      label: "Tugas",
      route: "/tasks",
    },
  ])('shows "$label" in $locale search and opens the same-named page', async (test) => {
    await setLocale(test.locale, { reload: false });
    const store = createDemoStore(scenario.tenants[0]!);
    const unit = store.read().units.find((u) => u.key === "sd")!.id;
    const repositories = createDemoRepositories(store);
    server.use(...cashHandlers(store, repositories.settings)); // the generated answer holds thousands of random rows
    const { router } = renderApp(`/?unit=${unit}`, repositories);

    fireEvent.click(await screen.findByRole("button", { name: m.shell_search() }));
    // The first open lazy-loads CommandSearch. Wait for its import before querying the dialog.
    await act(() => vi.dynamicImportSettled());
    const dialog = within(await screen.findByRole("dialog", { name: m.shell_search_label() }));
    const input = await dialog.findByRole("combobox");
    fireEvent.change(input, { target: { value: test.query } });
    fireEvent.click(await dialog.findByRole("option", { name: test.label }));

    await waitFor(() => expect(router.state.location.pathname).toBe(test.route));
    expect(router.state.location.search).toEqual({ unit });
    expect(await screen.findByRole("heading", { level: 1, name: test.label })).toBeVisible();
  });
});
