import { m } from "@cendekia/i18n/messages";
import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import type { Access } from "~/features/shell";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

describe("Beranda work links in a school unit", () => {
  it.each([
    { role: "foundation_board", readOnly: true, approvals: [] },
    { role: "principal", readOnly: false, approvals: ["/approvals"] },
    { role: "superadmin", readOnly: false, approvals: ["/approvals"] },
  ] as const)(
    "matches the $role work navigation without removing the school summary",
    async ({ role, readOnly, approvals }) => {
      const store = createDemoStore(scenario.tenants[0]!);
      const unit = store.read().units.find((candidate) => candidate.key === "sd")!.id;
      const repositories = createDemoRepositories(store);
      const { shell } = repositories;
      const access: Access = {
        roles: [role],
        readOnly,
        permissions: [{ key: "finance.account.read", relation: "all" }],
      };
      renderApp(`/?unit=${unit}`, {
        ...repositories,
        shell: {
          ...shell,
          getContext: async (id) => ({ ...(await shell.getContext(id)), access }),
        },
      });

      const main = within(await screen.findByRole("main"));
      expect(await main.findByText(m.dashboard_waiting_decision())).toBeVisible();
      expect(main.getByRole("button", { name: /^Periode(?: kehadiran)?:/ })).toBeVisible();
      expect(screen.getAllByRole("link", { name: /^Tugas/ })[0]).toHaveAttribute(
        "href",
        `/tasks?unit=${unit}`,
      );
      const sidebarApprovals = screen
        .queryAllByRole("link", { name: /^Persetujuan/ })
        .filter((link) => !link.closest("main"));
      expect(sidebarApprovals).toHaveLength(approvals.length);

      const links = main.queryAllByRole("link", { name: m.nav_approvals() }).map((link) => {
        const url = new URL(link.getAttribute("href")!, "http://example.test");
        expect(url.searchParams.get("unit")).toBe(unit);
        return url.pathname;
      });
      expect(links).toEqual(approvals);
    },
  );
});
