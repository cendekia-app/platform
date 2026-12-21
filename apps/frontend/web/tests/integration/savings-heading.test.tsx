import { m } from "@cendekia/i18n/messages";
import { fireEvent, screen, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import type { SavingsRepository } from "~/features/savings/model/savings-repository";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

const path = "/finance/savings";
const expiredCopy = "Masa aktif modul ini sudah berakhir. Setoran baru tidak dapat dicatat.";
const rows = [{ id: "sample", studentName: "Murid Contoh", nis: "001", classGroup: "A" }];

function openSavings(mode: "editor" | "reader" | "lapsed" | "off", pendingNext?: Promise<void>) {
  const store = createDemoStore(scenario.tenants[0]!);
  const unit = store.read().units.find((entry) => entry.key === "sd")!.id;
  const demo = createDemoRepositories(store);
  const record = vi.fn<SavingsRepository["recordCollectiveDeposit"]>();
  const { router } = renderApp(`${path}?unit=${unit}&lens=kelas`, {
    ...demo,
    shell: {
      ...demo.shell,
      async getContext(scopedUnit) {
        if (pendingNext && scopedUnit !== unit) await pendingNext;
        const context = await demo.shell.getContext(scopedUnit);
        const finance = context.entitlements.findIndex((row) => row.module === "finance");
        const state =
          scopedUnit === unit && mode === "lapsed"
            ? "read_only"
            : mode === "off"
              ? "not_active"
              : null;
        return {
          ...context,
          entitlements:
            state && finance >= 0
              ? context.entitlements.with(finance, { ...context.entitlements[finance]!, state })
              : context.entitlements,
          access: {
            roles: ["homeroom_teacher"],
            readOnly: mode === "reader",
            permissions: [
              { key: "finance.deposit.read", relation: "own" },
              ...(mode === "reader"
                ? []
                : [{ key: "finance.deposit.create", relation: "own" as const }]),
            ],
          },
        };
      },
    },
    savings: {
      listAccounts: async () => rows,
      recordCollectiveDeposit: record,
    },
  });
  return { router, unit, record };
}

describe("savings heading matches the visible task", () => {
  it.each(["editor", "reader", "lapsed"] as const)(
    "matches the active form or read view for %s",
    async (mode) => {
      const { router, unit, record } = openSavings(mode);
      const editor = mode === "editor";
      expect(await screen.findByRole("table", { name: m.savings_accounts_title() })).toBeVisible();
      expect(screen.queryAllByLabelText(m.deposit_account())).toHaveLength(editor ? 1 : 0);
      expect(screen.queryAllByRole("button", { name: m.deposit_submit() })).toHaveLength(
        editor ? 1 : 0,
      );
      expect(
        screen.getByRole("heading", {
          level: 1,
          name: editor ? m.nav_class_deposits() : m.savings_title(),
        }),
      ).toBeVisible();
      expect(
        screen.queryByRole("heading", {
          level: 1,
          name: editor ? m.savings_title() : m.nav_class_deposits(),
        }),
      ).not.toBeInTheDocument();
      expect(router.state.location.pathname).toBe(path);
      expect(router.state.location.search).toMatchObject({ unit, lens: "kelas" });
      expect(screen.queryAllByText(expiredCopy)).toHaveLength(mode === "lapsed" ? 1 : 0);
      expect(record).not.toHaveBeenCalled();
    },
  );

  it("keeps the existing inactive-module status page instead of opening savings", async () => {
    openSavings("off");
    expect(
      await screen.findByRole("heading", { level: 1, name: m.status_module_not_active_title() }),
    ).toBeVisible();
    expect(
      screen.queryByRole("heading", { level: 1, name: m.nav_class_deposits() }),
    ).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: m.deposit_submit() })).not.toBeInTheDocument();
    expect(screen.queryByText(expiredCopy)).not.toBeInTheDocument();
  });

  it("drops the expired notice while the destination unit loads, then shows its own state", async () => {
    const next = Promise.withResolvers<void>();
    const { record } = openSavings("lapsed", next.promise);
    expect((await screen.findByText(expiredCopy)).closest("output")).toBeVisible();
    const trigger = screen.getByRole("button", {
      name: m.shell_pick_unit_current({ unit: "SD Bina Bangsa" }),
    });
    fireEvent.keyDown(trigger, { key: "Enter" });
    fireEvent.click(await screen.findByRole("menuitemradio", { name: "SMP Bina Bangsa" }));
    const main = within(screen.getByRole("main"));
    await main.findByRole("status", { name: m.shell_nav_loading() });
    expect(main.queryByText(expiredCopy)).not.toBeInTheDocument();
    next.resolve();
    expect(
      await main.findByRole("heading", { level: 1, name: m.nav_class_deposits() }),
    ).toBeVisible();
    expect(main.queryByText(expiredCopy)).not.toBeInTheDocument();
    expect(record).not.toHaveBeenCalled();
  });
});
