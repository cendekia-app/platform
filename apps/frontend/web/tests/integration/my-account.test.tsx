import { m } from "@cendekia/i18n/messages";
import { screen, within } from "@testing-library/react";
import { expect, it } from "vitest";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

it.each(["profile", "security"])(
  "shows the signed-in person on %s without offering local credential changes",
  async (section) => {
    const repositories = createDemoRepositories(createDemoStore(scenario.tenants[0]!));
    const workspace = await repositories.shell.getWorkspace();
    renderApp("/my-account/" + section, repositories);
    const heading = await screen.findByRole("heading", {
      name: section === "security" ? m.nav_security() : m.shell_account(),
    });
    expect(heading).toBeVisible();
    const main = within(heading.closest("main")!);
    expect(await main.findByText(workspace.person!)).toBeVisible();
    expect(screen.queryByRole("textbox")).toBeNull();
  },
);
