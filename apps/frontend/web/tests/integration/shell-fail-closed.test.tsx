import { m } from "@cendekia/i18n/messages";
import { screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { describe, expect, it } from "vitest";

import { queryClient } from "~/api/query-client";
import { apiRepositories } from "~/api/repositories";

import { server } from "../../mocks/server";
import { renderApp } from "../render-app";

const UNIT = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a01";

function problem(status: number, type: string, title: string) {
  return HttpResponse.json(
    { status, type: `https://cendekia.app/problems/${type}`, title },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );
}

describe("shell fail-closed access bootstrap (#863)", () => {
  const quietNotify = () => [
    http.get("*/api/v1/notify/notifications", () => HttpResponse.json({ items: [] })),
    http.get("*/api/v1/notify/notifications/unread-count", () => HttpResponse.json({ unread: 0 })),
  ];

  it("shows unavailable state and no finance menu or deposit action when getMyAccess returns 501", async () => {
    queryClient.clear();
    let accessCalls = 0;
    server.use(
      ...quietNotify(),
      http.get("*/api/v1/access/me/access", () => {
        accessCalls += 1;
        return problem(501, "not-implemented", "Fitur ini belum tersedia");
      }),
    );
    renderApp(`/finance/savings?unit=${UNIT}`, apiRepositories);

    const main = within(await screen.findByRole("main"));
    expect(await main.findByRole("alert", {}, { timeout: 10_000 })).toHaveTextContent(
      m.error_title(),
    );
    expect(accessCalls).toBeGreaterThan(0);
    expect(await screen.findByText(m.shell_nav_failed(), {}, { timeout: 10_000 })).toBeVisible();
    expect(screen.queryByRole("link", { name: m.nav_class_deposits() })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: m.nav_savings() })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: m.deposit_submit() })).not.toBeInTheDocument();
  });

  it("shows unavailable state and no active module when listUnitEntitlements returns 500 or fails", async () => {
    queryClient.clear();
    let entitlementCalls = 0;
    server.use(
      ...quietNotify(),
      http.get("*/api/v1/access/me/access", () =>
        HttpResponse.json({
          unitId: UNIT,
          roles: ["treasurer"],
          readOnly: false,
          permissions: [{ key: "finance.deposit.create", relation: "all" }],
        }),
      ),
      http.get("*/api/v1/entitlement/entitlements", () => {
        entitlementCalls += 1;
        return problem(500, "internal", "Gagal memuat modul");
      }),
    );
    renderApp(`/finance/savings?unit=${UNIT}`, apiRepositories);

    const main = within(await screen.findByRole("main"));
    expect(await main.findByRole("alert", {}, { timeout: 10_000 })).toHaveTextContent(
      m.error_title(),
    );
    expect(entitlementCalls).toBeGreaterThan(0);
    expect(await screen.findByText(m.shell_nav_failed(), {}, { timeout: 10_000 })).toBeVisible();
    expect(screen.queryByRole("link", { name: m.nav_class_deposits() })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: m.deposit_submit() })).not.toBeInTheDocument();
  });

  it("shows unavailable state and no active module when listUnitEntitlements hits a network error", async () => {
    queryClient.clear();
    let entitlementCalls = 0;
    server.use(
      ...quietNotify(),
      http.get("*/api/v1/access/me/access", () =>
        HttpResponse.json({
          unitId: UNIT,
          roles: ["treasurer"],
          readOnly: false,
          permissions: [{ key: "finance.deposit.create", relation: "all" }],
        }),
      ),
      http.get("*/api/v1/entitlement/entitlements", () => {
        entitlementCalls += 1;
        return HttpResponse.error();
      }),
    );
    renderApp(`/finance/savings?unit=${UNIT}`, apiRepositories);

    const main = within(await screen.findByRole("main"));
    expect(await main.findByRole("alert", {}, { timeout: 10_000 })).toHaveTextContent(
      m.error_title(),
    );
    expect(entitlementCalls).toBeGreaterThan(0);
    expect(await screen.findByText(m.shell_nav_failed(), {}, { timeout: 10_000 })).toBeVisible();
    expect(screen.queryByRole("link", { name: m.nav_class_deposits() })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: m.deposit_submit() })).not.toBeInTheDocument();
  });
});
