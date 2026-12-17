import { m } from "@cendekia/i18n/messages";
import { fireEvent, screen, within } from "@testing-library/react";
import { expect, it } from "vitest";

import type { WorkspaceUnit } from "~/features/shell/model/shell-repository";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

const store = createDemoStore(scenario.tenants[0]!);
const [first, second, third] = store.read().units;
const unprefixed = { id: first!.id, name: "Unit Contoh A", level: "MTs" };
const prefixed = { id: second!.id, name: "MTs–Contoh B", level: "MTS" };
const noLevel = { id: third!.id, name: "Unit Contoh C" };

function openWorkspace(units: readonly WorkspaceUnit[], current: WorkspaceUnit) {
  const repositories = createDemoRepositories(store);
  const shell = repositories.shell;
  return renderApp(`/?unit=${encodeURIComponent(current.id)}`, {
    ...repositories,
    shell: {
      ...shell,
      getWorkspace: async () => ({ ...(await shell.getWorkspace()), units, foundation: null }),
    },
  });
}

it("describes the active unit with its level without renaming the menu options", async () => {
  const { router } = openWorkspace([unprefixed, prefixed, noLevel], unprefixed);
  const nav = within(await screen.findByRole("navigation", { name: m.shell_workspace() }));
  const trigger = await nav.findByRole("button", {
    name: m.shell_pick_unit_current({ unit: "MTs Unit Contoh A" }),
  });
  expect(trigger).toHaveTextContent("MTs Unit Contoh A");
  fireEvent.keyDown(trigger, { key: "Enter" });
  const choices = within(await screen.findByRole("menu"));
  expect(choices.getByRole("menuitemradio", { name: unprefixed.name })).toHaveAttribute(
    "aria-checked",
    "true",
  );
  expect(choices.getByRole("menuitemradio", { name: unprefixed.name })).toHaveAccessibleDescription(
    "MTs",
  );
  fireEvent.click(choices.getByRole("menuitemradio", { name: prefixed.name }));
  const next = await nav.findByRole("button", {
    name: m.shell_pick_unit_current({ unit: prefixed.name }),
  });
  expect(next.textContent).toBe(prefixed.name);
  expect(router.state.location.search).toMatchObject({ unit: prefixed.id });

  fireEvent.keyDown(next, { key: "Enter" });
  fireEvent.click(await screen.findByRole("menuitemradio", { name: noLevel.name }));
  expect(
    await nav.findByRole("button", { name: m.shell_pick_unit_current({ unit: noLevel.name }) }),
  ).toHaveTextContent(noLevel.name);
  expect(router.state.location.search).toMatchObject({ unit: noLevel.id });
});

it("shows the known level in the static one-unit label without adding a switcher", async () => {
  openWorkspace([unprefixed], unprefixed);
  const nav = within(await screen.findByRole("navigation", { name: m.shell_workspace() }));
  expect(await nav.findByText("MTs Unit Contoh A", { exact: true })).toBeInTheDocument();
  expect(nav.queryByRole("button")).toBeNull();
});
