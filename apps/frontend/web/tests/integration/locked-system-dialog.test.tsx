import { m } from "@cendekia/i18n/messages";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { titleCase } from "~/features/shell/model/title-case";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { useMobileNavigation } from "../mobile-navigation";
import { renderApp } from "../render-app";

describe("locked system details", () => {
  it("names the dialog and explains the lock without leaving mobile navigation", async () => {
    useMobileNavigation();
    const store = createDemoStore(scenario.tenants[0]!);
    const sd = store.read().units.find(({ key }) => key === "sd")!;
    const repositories = createDemoRepositories(store);
    const { shell } = repositories;
    const requestSystem = vi.fn<NonNullable<typeof shell.requestSystem>>(async () => {});
    renderApp(`/?unit=${sd.id}`, {
      ...repositories,
      shell: {
        ...shell,
        requestSystem,
        getContext: async (unit) => ({
          ...(await shell.getContext(unit)),
          access: { roles: ["operator"], readOnly: false, permissions: [] },
        }),
      },
    });

    fireEvent.click(await screen.findByRole("button", { name: m.shell_open_menu() }));
    const menu = await screen.findByRole("dialog", { name: m.shell_menu() });
    const system = titleCase(m.nav_finance());
    const reason = m.shell_locked_role();
    const trigger = await within(menu).findByRole("button", {
      name: m.shell_locked({ system, reason }),
    });
    fireEvent.click(trigger);

    const details = await screen.findByRole("dialog", { name: system, description: reason });
    expect(details).toHaveTextContent(reason);
    fireEvent.keyDown(details, { key: "Escape" });

    await waitFor(() => expect(details).not.toBeInTheDocument());
    await waitFor(() => expect(trigger).toHaveFocus());
    expect(menu).toBeInTheDocument();
    expect(requestSystem).not.toHaveBeenCalled();
  });
});
