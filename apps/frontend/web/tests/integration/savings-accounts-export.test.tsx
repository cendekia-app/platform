import { m } from "@cendekia/i18n/messages";
import { onlineManager } from "@tanstack/react-query";
import { act, fireEvent, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { describe, expect, it, vi } from "vitest";

import { queryClient } from "~/api/query-client";
import { apiRepositories } from "~/api/repositories";
import type { SavingsRepository } from "~/features/savings/model/savings-repository";
import type { ShellRepository } from "~/features/shell/model/shell-repository";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { server } from "../../mocks/server";
import { renderApp } from "../render-app";

const rows = [
  { id: "sample-1", studentName: "Murid Contoh", nis: "001", classGroup: "A" },
  { id: "sample-2", studentName: "Murid Latihan", nis: "002", classGroup: "A" },
];

function renderReader(
  listAccounts: SavingsRepository["listAccounts"] = (unit) =>
    apiRepositories.savings.listAccounts(unit),
) {
  const store = createDemoStore(scenario.tenants[0]!);
  const id = store.read().units.find((unit) => unit.key === "sd")!.id;
  const { shell } = createDemoRepositories(store);
  const getContext: ShellRepository["getContext"] = async (unit) => ({
    ...(await shell.getContext(unit)),
    access: {
      roles: ["homeroom_teacher"],
      readOnly: true,
      permissions: [{ key: "finance.deposit.read", relation: "own" }],
    },
  });
  const record = vi.fn<SavingsRepository["recordCollectiveDeposit"]>();
  const app = renderApp("/finance/savings?unit=" + id, {
    ...apiRepositories,
    shell: { ...shell, getContext },
    savings: { listAccounts, recordCollectiveDeposit: record },
  });
  return { ...app, id, record };
}

const exportButton = () => screen.queryByRole("button", { name: m.kit_export() });

describe("savings account export availability", () => {
  it("does not export the API's unavailable list as an empty unit", async () => {
    queryClient.clear();
    server.use(
      http.get("*/savings/accounts", () =>
        HttpResponse.json(
          {
            status: 501,
            type: "https://cendekia.app/problems/not-implemented",
            title: "Fitur ini belum tersedia",
          },
          { status: 501, headers: { "Content-Type": "application/problem+json" } },
        ),
      ),
    );
    renderReader();
    expect(await screen.findByText(m.savings_accounts_unavailable())).toBeInTheDocument();
    expect(screen.queryByText(m.savings_accounts_empty())).not.toBeInTheDocument();
    expect(exportButton()).not.toBeInTheDocument();
  });

  it("does not export a confirmed empty unit", async () => {
    renderReader(() => Promise.resolve([]));
    expect(await screen.findByText(m.savings_accounts_empty())).toBeInTheDocument();
    expect(screen.queryByText(m.savings_accounts_unavailable())).not.toBeInTheDocument();
    expect(exportButton()).not.toBeInTheDocument();
  });

  it("offers export only after scoped rows load, and restores it when filters are cleared", async () => {
    const { promise, resolve } = Promise.withResolvers<typeof rows>();
    const listAccounts = vi.fn<SavingsRepository["listAccounts"]>(() => promise);
    const { id, record } = renderReader(listAccounts);
    await screen.findByText(m.savings_accounts_title());
    await waitFor(() => expect(listAccounts).toHaveBeenCalledExactlyOnceWith(id));
    expect(exportButton()).not.toBeInTheDocument();

    resolve(rows);
    await screen.findByRole("cell", { name: rows[0]!.studentName });
    expect(exportButton()).toBeEnabled();
    expect(screen.queryByRole("button", { name: m.deposit_submit() })).not.toBeInTheDocument();

    fireEvent.change(screen.getByRole("textbox", { name: m.savings_accounts_search() }), {
      target: { value: "unknown-fixture" },
    });
    expect(await screen.findByText(m.kit_grid_no_match())).toBeInTheDocument();
    expect(exportButton()).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: m.kit_grid_clear_filters() }));
    expect(await screen.findByRole("cell", { name: rows[1]!.studentName })).toBeInTheDocument();
    expect(exportButton()).toBeEnabled();
    expect(record).not.toHaveBeenCalled();
  });

  it("keeps cached rows visible but not exportable until an offline refresh settles", async () => {
    const wasOnline = onlineManager.isOnline();
    const { promise, resolve } = Promise.withResolvers<typeof rows>();
    const listAccounts = vi
      .fn<SavingsRepository["listAccounts"]>()
      .mockResolvedValueOnce(rows)
      .mockReturnValueOnce(promise);
    const refreshed = [{ ...rows[0]!, studentName: "Murid Setelah Penyegaran" }];

    onlineManager.setOnline(true);
    try {
      const { id, client, record } = renderReader(listAccounts);
      const queryKey = ["savings", "accounts", id];
      await screen.findByRole("cell", { name: rows[0]!.studentName });
      expect(exportButton()).toBeEnabled();

      act(() => {
        onlineManager.setOnline(false);
        void client.refetchQueries({ queryKey });
      });
      expect(client.getQueryState(queryKey)).toMatchObject({
        status: "success",
        fetchStatus: "paused",
      });
      expect(listAccounts).toHaveBeenCalledExactlyOnceWith(id);
      expect(screen.getByRole("cell", { name: rows[0]!.studentName })).toBeVisible();
      await waitFor(() => expect(exportButton()).not.toBeInTheDocument());

      act(() => onlineManager.setOnline(true));
      await waitFor(() => expect(listAccounts).toHaveBeenCalledTimes(2));
      expect(client.getQueryState(queryKey)).toMatchObject({
        status: "success",
        fetchStatus: "fetching",
      });
      expect(screen.getByRole("cell", { name: rows[0]!.studentName })).toBeVisible();
      expect(exportButton()).not.toBeInTheDocument();

      resolve(refreshed);
      expect(await screen.findByRole("cell", { name: refreshed[0]!.studentName })).toBeVisible();
      expect(client.getQueryState(queryKey)).toMatchObject({
        status: "success",
        fetchStatus: "idle",
      });
      expect(exportButton()).toBeEnabled();
      expect(record).not.toHaveBeenCalled();
    } finally {
      resolve(refreshed);
      onlineManager.setOnline(wasOnline);
    }
  });

  it("blocks a cached export while refreshing and after an error, then restores it on retry", async () => {
    const { promise, reject } = Promise.withResolvers<typeof rows>();
    const listAccounts = vi
      .fn<SavingsRepository["listAccounts"]>()
      .mockResolvedValueOnce(rows)
      .mockReturnValueOnce(promise)
      .mockResolvedValueOnce(rows);
    const { id, client, record } = renderReader(listAccounts);
    await screen.findByRole("cell", { name: rows[0]!.studentName });
    expect(exportButton()).toBeEnabled();

    act(() => {
      void client.refetchQueries({ queryKey: ["savings", "accounts", id] });
    });
    await waitFor(() => expect(exportButton()).not.toBeInTheDocument());

    reject(new Error("synthetic accounts read failed"));
    expect(await screen.findByText(m.list_error())).toBeInTheDocument();
    expect(exportButton()).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: m.list_retry() }));
    expect(await screen.findByRole("cell", { name: rows[0]!.studentName })).toBeInTheDocument();
    expect(exportButton()).toBeEnabled();
    expect(record).not.toHaveBeenCalled();
  });
});
