import { m } from "@cendekia/i18n/messages";
import { setLocale, type Locale } from "@cendekia/i18n/runtime";
import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

describe("localized page names", () => {
  afterEach(async () => {
    await setLocale("id", { reload: false });
  });

  it.each<{ locale: Locale; query: string; label: string; route: string }>([
    {
      locale: "en",
      query: "my notifications",
      label: "My Notifications",
      route: "/my-account/notifications",
    },
    {
      locale: "en",
      query: "student affairs",
      label: "Student Affairs",
      route: "/dashboards/students",
    },
    {
      locale: "id",
      query: "notifikasi saya",
      label: "Notifikasi Saya",
      route: "/my-account/notifications",
    },
    {
      locale: "id",
      query: "kesiswaan",
      label: "Kesiswaan",
      route: "/dashboards/students",
    },
  ])('shows "$label" in $locale search and opens the same-named page', async (test) => {
    await setLocale(test.locale, { reload: false });
    const store = createDemoStore(scenario.tenants[0]!);
    const unit = store.read().units.find((u) => u.key === "sd")!.id;
    const { router } = renderApp(`/?unit=${unit}`, createDemoRepositories(store));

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
