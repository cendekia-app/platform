import { m } from "@cendekia/i18n/messages";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { beforeAll, describe, expect, it, vi } from "vitest";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

function school() {
  const store = createDemoStore(scenario.tenants[0]!);
  const unit = store.read().units.find((u) => u.key === "sd")!.id;
  return { unit, repos: createDemoRepositories(store) };
}

async function openSearch() {
  const trigger = await screen.findByLabelText(m.shell_search(), { selector: "button" });
  expect(trigger).toHaveAccessibleName(m.shell_search());
  fireEvent.click(trigger);
  const palette = within(
    await screen.findByRole("dialog", { name: m.shell_search_label() }, { timeout: 3000 }),
  );
  const input = await palette.findByRole("combobox");
  return { palette, input };
}

describe("command search", () => {
  // The search loads on first open. Compiling it can outlast a query on a busy machine; command-palette.test.tsx
  // covers slow and failed loads.
  beforeAll(async () => {
    await Promise.all([
      import("~/features/shell/components/command-search"),
      import("~/app/routes/index"),
      import("~/app/routes/tasks"),
    ]);
  });

  it("opens tasks from home without a router destination mismatch", async () => {
    const warn = vi.spyOn(console, "warn");
    try {
      const { unit, repos } = school();
      const { router } = renderApp(`/?unit=${unit}`, repos);
      const href = `/tasks?unit=${unit}`;
      await waitFor(() => {
        const link = document.querySelector(`a[href="${href}"]`);
        expect(link).toBeVisible();
        expect(link).toHaveRole("link");
        expect(link).toHaveAccessibleName(new RegExp(m.nav_tasks()));
        expect(link).toHaveAttribute("href", href);
      });
      const { input } = await openSearch();
      fireEvent.change(input, { target: { value: m.nav_tasks() } });
      const task = await waitFor(() => {
        const option = input.closest('[role="dialog"]')?.querySelector('[data-value="/tasks"]');
        expect(option).toBeVisible();
        expect(option).toHaveRole("option");
        expect(option).toHaveAccessibleName(new RegExp(m.nav_tasks()));
        return option!;
      });
      fireEvent.click(task);
      await waitFor(() => expect(router.state.location.pathname).toBe("/tasks"));
      expect(router.state.location.search).toEqual({ unit });
      expect(warn).not.toHaveBeenCalledWith(expect.stringContaining("matched route"));
    } finally {
      warn.mockRestore();
    }
  });

  it("distinguishes the pupil directory from attendance and keeps the unit", async () => {
    const { unit, repos } = school();
    const { router } = renderApp(`/?unit=${unit}`, repos);
    const { palette, input } = await openSearch();
    const child = `${m.nav_students()} ${m.nav_people()}`;
    const own = `${m.nav_students()} ${m.nav_attendance()}`;

    fireEvent.change(input, { target: { value: m.nav_students() } });
    const childOption = await palette.findByRole("option", { name: child });
    const ownOption = palette.getByRole("option", { name: own });
    expect(within(childOption).getByText(m.nav_people())).toBeVisible();
    expect(within(ownOption).getByText(m.nav_attendance())).toBeVisible();
    expect(palette.queryByRole("option", { name: m.nav_students() })).toBeNull();

    fireEvent.change(input, { target: { value: "murid orang" } });
    await waitFor(() => expect(palette.getAllByRole("option")).toHaveLength(1));
    const selected = palette.getByRole("option", { name: child });
    fireEvent.keyDown(input, { key: "ArrowDown" });
    expect(selected).toHaveAttribute("aria-selected", "true");
    fireEvent.keyDown(input, { key: "Enter" });

    await waitFor(() => expect(router.state.location.pathname).toBe("/people-data/students"));
    expect(router.state.location.search).toEqual({ unit });
    expect(screen.queryByRole("dialog", { name: m.shell_search_label() })).toBeNull();
    expect(await screen.findByRole("heading", { name: m.nav_students() })).toBeVisible();
  });

  it("announces no matching pages and clears the status without losing search focus", async () => {
    const { unit, repos } = school();
    const { router } = renderApp(`/?unit=${unit}`, repos);
    const { palette, input } = await openSearch();

    const restoredPage = { name: m.nav_class_deposits() };
    expect(await palette.findByRole("option", restoredPage)).toBeVisible();
    expect(input).toHaveFocus();
    const idleStatus = palette.queryByRole("status");
    expect(idleStatus?.textContent ?? "").toBe("");
    fireEvent.change(input, { target: { value: "tidak-mungkin-cocok-734" } });
    await waitFor(() =>
      expect(palette.getByRole("listbox")).toHaveTextContent(m.shell_search_empty()),
    );
    const status = palette.getByRole("status");
    expect(status).toBe(idleStatus);
    expect(status).toHaveTextContent(m.shell_search_empty());
    expect(palette.queryByRole("option")).not.toBeInTheDocument();
    expect(input).toHaveFocus();

    fireEvent.keyDown(input, { key: "Enter" });
    expect(router.state.location.pathname).toBe("/");
    expect(router.state.location.search).toEqual({ unit });
    const clear = palette.getByRole("button", { name: m.toolbar_search_clear() });
    clear.focus();
    expect(clear).toHaveFocus();
    fireEvent.click(clear);
    expect(input).toHaveValue("");
    expect(input).toHaveFocus();
    expect(status).toBeEmptyDOMElement();
    expect(await palette.findByRole("option", restoredPage)).toBeVisible();
    expect(router.state.location.pathname).toBe("/");
    expect(router.state.location.search).toEqual({ unit });
  });

  it("keeps a unique staff result's established name and destination", async () => {
    const { unit, repos } = school();
    const { router } = renderApp(`/?unit=${unit}`, repos);
    const { palette, input } = await openSearch();

    fireEvent.change(input, { target: { value: m.nav_class_deposits() } });
    const deposits = await palette.findByRole("option", {
      name: m.nav_class_deposits(),
    });
    expect(deposits.textContent?.trim()).toBe(m.nav_class_deposits());
    fireEvent.click(deposits);

    await waitFor(() => expect(router.state.location.pathname).toBe("/finance/savings"));
    expect(router.state.location.search).toEqual({ unit });
  });

  it("finds people and opens the one chosen, without the name reaching the address", async () => {
    const { unit, repos } = school();
    const find = vi.fn<NonNullable<typeof repos.people>["find"]>((_unit, kind) =>
      kind === "staff"
        ? Promise.reject(new Error("offline"))
        : Promise.resolve(
            kind === "student" ? [{ id: "s-1", name: "Siti Aminah", note: "0012" }] : [],
          ),
    );
    const { router } = renderApp(`/?unit=${unit}`, {
      ...repos,
      people: { find },
      shell: {
        ...repos.shell,
        getContext: async (active) => ({
          ...(await repos.shell.getContext(active)),
          access: {
            roles: ["operator"],
            readOnly: false,
            permissions: ["student", "staff"].flatMap((kind) =>
              ["list", "read"].map((act) => ({
                key: `people.${kind}.${act}`,
                relation: "all" as const,
              })),
            ),
          },
        }),
      },
    });
    const { palette, input } = await openSearch();
    fireEvent.change(input, { target: { value: "s" } });
    fireEvent.change(input, { target: { value: "siti" } });
    const siti = await palette.findByRole("option", { name: /Siti Aminah/ });
    expect(await palette.findByRole("alert")).toHaveTextContent(m.shell_search_people_failed());
    // Guardians are not this person's to read, and one letter is never sent.
    expect(find.mock.calls.map(([, kind, term]) => [kind, term])).toEqual([
      ["student", "siti"],
      ["staff", "siti"],
    ]);
    fireEvent.click(siti);
    await waitFor(() => expect(router.state.location.pathname).toBe("/people-data/students"));
    expect(router.state.location.href).toBe(`/people-data/students?unit=${unit}`);
    expect(router.state.location.state.open).toBe("s-1");
    expect(JSON.stringify(router.state.location.state)).not.toContain("Siti");
  });
});
