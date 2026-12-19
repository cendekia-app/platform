import { getLocale, localStorageKey, setLocale } from "@cendekia/i18n/runtime";
import { cleanup, fireEvent, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { apiRepositories } from "~/api/repositories";

import { renderApp } from "../../../../tests/render-app";

vi.mock(import("@cendekia/i18n/runtime"), async (importOriginal) => {
  const runtime = await importOriginal();
  return {
    ...runtime,
    // Keep the actual locale strategy while jsdom cannot reload the document.
    setLocale: (locale: Parameters<typeof runtime.setLocale>[0]) =>
      runtime.setLocale(locale, { reload: false }),
  };
});

const route = "/my-account/appearance";

async function openLanguages() {
  const selector = await screen.findByRole("combobox", { name: "Bahasa" });
  selector.focus();
  fireEvent.keyDown(selector, { key: "Enter" });
  await screen.findByRole("listbox");
  return selector;
}

describe("Tampilan", () => {
  beforeEach(async () => {
    await setLocale("id");
    localStorage.setItem("cendekia-theme", "light");
  });

  afterEach(async () => {
    cleanup();
    vi.restoreAllMocks();
    await setLocale("id");
    localStorage.removeItem(localStorageKey);
    localStorage.removeItem("cendekia-theme");
    document.documentElement.classList.remove("dark");
  });

  it("shares the theme with the header and remembers it on this device", async () => {
    renderApp(route, apiRepositories);
    const light = await screen.findByRole("tab", { name: "Terang", selected: true });
    fireEvent.click(screen.getByRole("tab", { name: "Gelap" }));

    expect(light).toHaveAttribute("aria-selected", "false");
    expect(screen.getByRole("tab", { name: "Gelap", selected: true })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Ganti ke mode terang" })).toBeInTheDocument();
    expect(document.documentElement).toHaveClass("dark");
    expect(localStorage.getItem("cendekia-theme")).toBe("dark");
  });

  it("moves focus and selection with the theme arrow keys", async () => {
    renderApp(route, apiRepositories);
    const light = await screen.findByRole("tab", { name: "Terang", selected: true });
    light.focus();
    fireEvent.keyDown(light, { key: "ArrowRight" });
    const dark = screen.getByRole("tab", { name: "Gelap", selected: true });
    expect(dark).toHaveFocus();
    fireEvent.keyDown(dark, { key: "Home" });
    expect(light).toHaveFocus();
    expect(light).toHaveAttribute("aria-selected", "true");
  });

  it("changes the browser locale through the keyboard-accessible selector", async () => {
    renderApp(route, apiRepositories);
    const selector = await openLanguages();
    expect(selector).toHaveTextContent("Bahasa Indonesia");
    const english = screen.getByRole("option", { name: "English" });
    expect(screen.getByRole("option", { name: "العربية" })).toBeInTheDocument();
    english.focus();
    fireEvent.keyDown(english, { key: "Enter" });
    await waitFor(() => expect(screen.queryByRole("listbox")).not.toBeInTheDocument());
    expect(selector).toHaveFocus();
    expect(getLocale()).toBe("en");
    expect(localStorage.getItem(localStorageKey)).toBe("en");
  });

  it("labels the device-only scope when browser storage is refused", async () => {
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new DOMException("Storage access denied", "SecurityError");
    });
    renderApp(route, apiRepositories);

    expect(await screen.findByText("Berlaku di perangkat ini saja")).toBeVisible();
    const selector = await openLanguages();
    fireEvent.click(screen.getByRole("option", { name: "English" }));
    await waitFor(() => expect(screen.queryByRole("listbox")).not.toBeInTheDocument());
    expect(getLocale()).toBe("id");
    expect(selector).toHaveTextContent("Bahasa Indonesia");
  });
});
