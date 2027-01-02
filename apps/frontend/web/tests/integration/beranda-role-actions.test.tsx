import { lockDayClose } from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";
import { QueryClientProvider } from "@tanstack/react-query";
import { act, renderHook, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { describe, expect, it } from "vitest";

import type { Access } from "~/features/shell";
import { useCashWrite } from "~/hooks/use-cash-write";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { server } from "../../mocks/server";
import { renderApp } from "../render-app";

describe("Beranda work links in a school unit", () => {
  it.each([200, 409])(
    "refreshes both cash views after a day lock with a warm %i summary",
    async (initial) => {
      const store = createDemoStore(scenario.tenants[0]!);
      const unit = store.read().units.find((candidate) => candidate.key === "sd")!.id;
      let locked = false;
      let reads = 0;
      server.use(
        http.post("*/api/v1/finance/savings/day-closes/today/lock", () => {
          locked = true;
          return HttpResponse.json({ status: "locked" });
        }),
        http.get("*/api/v1/finance/savings/reports/reconciliation", () => {
          reads++;
          if (!locked && initial === 409)
            return HttpResponse.json({ code: "no-closed-day" }, { status: 409 });
          return HttpResponse.json({
            asOfDate: locked ? "2026-01-02" : "2026-01-01",
            closeStatus: locked ? "locked" : "awaiting_close",
            studentSavingsTotal: locked ? 750000 : 300000,
            safeBalance: 300000,
            bankBalances: [],
            physicalDifference: locked ? -450000 : 0,
            differenceAmount: 0,
            responsibleRole: locked ? "principal" : "treasurer",
          });
        }),
      );
      const home = `/?unit=${unit}`;
      const { client, history } = renderApp(home, createDemoRepositories(store), (cache) =>
        cache.setDefaultOptions({ queries: { staleTime: 30000, retry: false } }),
      );
      expect(
        await screen.findByText(initial === 409 ? m.sr_missing() : m.sr_waiting()),
      ).toBeVisible();
      history.push(`/tasks?unit=${unit}`);
      await screen.findByRole("heading", { name: m.nav_tasks() });
      const { result } = renderHook(() => useCashWrite(unit), {
        wrapper: ({ children }) => (
          <QueryClientProvider client={client}>{children}</QueryClientProvider>
        ),
      });
      act(() =>
        result.current.send(
          (headers) => lockDayClose("today", { note: "Kas dihitung" }, { headers }),
          1,
        ),
      );
      await waitFor(() => expect(result.current.data).toMatchObject({ status: 200 }));
      history.push(home);
      expect(await screen.findByText("Kas dikunci sampai 2 Januari 2026")).toBeVisible();
      expect(screen.getByText(/450\.000/)).toBeVisible();
      expect(screen.getByTitle(/750\.000/)).toBeInTheDocument();
      expect(screen.queryByText(m.sr_waiting())).toBeNull();
      expect(reads).toBe(2);
    },
  );

  it.each([
    { role: "treasurer", finance: true, permitted: true },
    { role: "principal", finance: true, permitted: true },
    { role: "treasurer", finance: false, permitted: true },
    { role: "treasurer", finance: true, permitted: false },
    { role: "homeroom_teacher", finance: true, permitted: false },
  ] as const)(
    "checks reconciliation access for $role (finance: $finance, read: $permitted)",
    async ({ role, finance, permitted }) => {
      const requests: string[] = [];
      server.use(
        http.get("*/api/v1/finance/savings/reports/reconciliation", ({ request }) => {
          requests.push(request.headers.get("X-Unit-ID") ?? "");
          return HttpResponse.json({ code: "no-closed-day" }, { status: 409 });
        }),
      );
      const store = createDemoStore(scenario.tenants[0]!);
      const unit = store.read().units.find((candidate) => candidate.key === "sd")!.id;
      const repositories = createDemoRepositories(store);
      const { shell } = repositories;
      renderApp(`/?unit=${unit}`, {
        ...repositories,
        shell: {
          ...shell,
          getContext: async (id) => {
            const context = await shell.getContext(id);
            return {
              ...context,
              entitlements: context.entitlements.filter(
                (item) => finance || item.module !== "finance",
              ),
              access: {
                roles: [role],
                readOnly: false,
                permissions: permitted
                  ? [{ key: "finance.reconciliation.read", relation: "all" }]
                  : [],
              },
            };
          },
        },
      });
      const main = within(await screen.findByRole("main"));
      expect(await main.findByRole("heading", { level: 1 })).toBeVisible();
      const allowed = finance && permitted;
      if (allowed) await main.findByText(m.sr_missing());
      expect(new Set(requests)).toEqual(new Set(allowed ? [unit] : []));
      const link = main.queryByRole("link", { name: m.sr_recon() });
      expect(link?.getAttribute("href")).toBe(
        allowed ? `/bookkeeping/reconciliation?unit=${unit}` : undefined,
      );
    },
  );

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
      expect(await main.findByRole("heading", { level: 1 })).toBeVisible();
      expect(main.queryByText(m.dashboard_present_today())).toBeNull();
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
