import { formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { act, fireEvent, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { apiRepositories } from "~/api/repositories";
import type { SavingsRepository } from "~/features/savings/model/savings-repository";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

const rows = [{ id: "sample", studentName: "Murid Contoh", nis: "001", classGroup: "A" }];

function openAccounts(listAccounts: SavingsRepository["listAccounts"]) {
  const store = createDemoStore(scenario.tenants[0]!);
  const unit = store.read().units.find((item) => item.key === "sd")!.id;
  const demo = createDemoRepositories(store);
  const { client } = renderApp(`/finance/savings?unit=${unit}&lens=kelola`, {
    ...demo,
    savings: { ...demo.savings, listAccounts },
  });
  const key = ["savings", "accounts", unit];
  const timestamp = () => client.getQueryState(key)?.dataUpdatedAt ?? 0;
  return { client, key, timestamp };
}

const caption = (ms: number) => m.page_updated_at({ time: formatTime(new Date(ms)) });

describe("savings account freshness", () => {
  it("does not describe the API's successful unavailable result as updated data", async () => {
    const { client, key, timestamp } = openAccounts((unit) =>
      apiRepositories.savings.listAccounts(unit),
    );

    expect(await screen.findByText(m.savings_accounts_unavailable())).toBeVisible();
    expect(client.getQueryState(key)).toMatchObject({ status: "success", data: null });
    expect(timestamp()).toBeGreaterThan(0);
    expect(screen.queryByText(caption(timestamp()))).not.toBeInTheDocument();
  });

  it("shows the update time for a confirmed empty list", async () => {
    const { timestamp } = openAccounts(async () => []);

    expect(await screen.findByText(m.savings_accounts_empty())).toBeVisible();
    expect(timestamp()).toBeGreaterThan(0);
    expect(screen.getByText(caption(timestamp()))).toBeVisible();
  });

  it("retains the last visible rows' update time during refresh, hides it on error, and restores it on retry", async () => {
    const refresh = Promise.withResolvers<typeof rows>();
    const list = vi
      .fn<SavingsRepository["listAccounts"]>()
      .mockResolvedValueOnce(rows)
      .mockReturnValueOnce(refresh.promise)
      .mockResolvedValueOnce(rows);
    const { client, key, timestamp } = openAccounts(list);
    await screen.findByRole("cell", { name: rows[0]!.studentName });
    const lastLoaded = timestamp();
    expect(lastLoaded).toBeGreaterThan(0);
    expect(screen.getByText(caption(lastLoaded))).toBeVisible();

    act(() => {
      void client.refetchQueries({ queryKey: key });
    });
    await waitFor(() => expect(client.getQueryState(key)?.fetchStatus).toBe("fetching"));
    expect(screen.getByRole("cell", { name: rows[0]!.studentName })).toBeVisible();
    expect(timestamp()).toBe(lastLoaded);
    expect(screen.getByText(caption(lastLoaded))).toBeVisible();

    refresh.reject(new Error("Synthetic account refresh failed"));
    expect(await screen.findByText(m.list_error())).toBeVisible();
    expect(screen.queryByText(caption(lastLoaded))).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: m.list_retry() }));
    await screen.findByRole("cell", { name: rows[0]!.studentName });
    expect(screen.getByText(caption(timestamp()))).toBeVisible();
  });
});
