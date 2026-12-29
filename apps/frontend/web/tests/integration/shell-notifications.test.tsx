import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { onlineManager, type QueryClient } from "@tanstack/react-query";
import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import type { Notice } from "~/features/shell/model/shell-repository";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

const syntheticNotice = (title: string): Notice => ({
  id: title,
  kind: "alert",
  title,
  body: "Synthetic notice",
  at: "2026-12-15T00:00:00Z",
  unread: true,
});

const unavailable = () => new ApiError(403, "Unit tidak dapat dibuka");

async function openWarmInbox(configureClient?: (client: QueryClient) => void) {
  const store = createDemoStore(scenario.tenants[0]!);
  const unit = store.read().units.find((u) => u.key === "smp")!.id;
  const repos = createDemoRepositories(store);
  const notice = syntheticNotice("Synthetic same-unit notice");
  const getNotices = vi.spyOn(repos.shell, "getNotices").mockResolvedValue([notice]);
  const { client } = renderApp(`/finance/savings?unit=${unit}`, repos, configureClient);
  await screen.findByLabelText(m.deposit_account());
  fireEvent.click(
    await screen.findByRole("button", { name: m.shell_notifications_unread({ count: 1 }) }),
  );
  const inbox = within(await screen.findByRole("dialog"));
  expect(await inbox.findByText(notice.title)).toBeVisible();
  return { client, getNotices, inbox, unit, notice };
}

describe("shell notifications", () => {
  it.each([
    ["a role without an inbox", { roles: ["teacher" as const], readOnly: false, permissions: [] }],
    [
      "someone who only reads the unit, such as the foundation board",
      {
        roles: ["foundation_board" as const],
        readOnly: true,
        permissions: [{ key: "notify.notification.read", relation: "own" as const }],
      },
    ],
  ])("shows no bell to %s, and no failure either", async (_, access) => {
    const store = createDemoStore(scenario.tenants[0]!);
    const unit = store.read().units.find((u) => u.key === "smp")!.id;
    const repos = createDemoRepositories(store);
    const context = await repos.shell.getContext(unit);
    vi.spyOn(repos.shell, "getContext").mockResolvedValue({ ...context, access });
    vi.spyOn(repos.shell, "getNotices").mockRejectedValue(new ApiError(403, "Tidak punya akses"));
    renderApp(`/notifications?unit=${unit}`, repos);
    expect(await screen.findByRole("heading", { level: 1, name: m.not_found() })).toBeVisible();
    expect(screen.queryByRole("button", { name: m.shell_notifications() })).toBeNull();
  });

  it("shows last data for an offline refresh of the same unit and removes the label after retry", async () => {
    const wasOnline = onlineManager.isOnline();
    const reply = Promise.withResolvers<Notice[]>();
    const { client, getNotices, inbox, unit, notice } = await openWarmInbox();
    const key = ["shell", "notices", unit] as const;

    try {
      getNotices.mockReturnValueOnce(reply.promise);
      const refresh = client.invalidateQueries({ queryKey: key, exact: true });
      await waitFor(() => expect(getNotices).toHaveBeenCalledTimes(2));
      act(() => onlineManager.setOnline(false));
      const next = syntheticNotice("Refreshed same-unit notice");
      getNotices.mockResolvedValue([next]);
      reply.reject(new TypeError("Failed to fetch"));
      await refresh;

      expect(await inbox.findByRole("status")).toHaveTextContent("Menampilkan data terakhir");
      expect(inbox.getByText(notice.title)).toBeVisible();
      expect(inbox.queryByRole("button", { name: m.shell_mark_read() })).not.toBeInTheDocument();

      fireEvent.click(inbox.getByRole("button", { name: m.shell_nav_retry() }));
      await waitFor(() => expect(client.getQueryState(key)?.fetchStatus).toBe("paused"));
      act(() => onlineManager.setOnline(true));
      expect(await inbox.findByText(next.title)).toBeVisible();
      expect(inbox.queryByText(notice.title)).not.toBeInTheDocument();
      expect(inbox.queryByText("Menampilkan data terakhir")).not.toBeInTheDocument();
      expect(inbox.getByRole("button", { name: m.shell_mark_read() })).toBeVisible();
    } finally {
      reply.resolve([notice]);
      act(() => onlineManager.setOnline(wasOnline));
    }
  });

  it("keeps stale notices read-only after reconnect until the fresh same-unit result arrives", async () => {
    const wasOnline = onlineManager.isOnline();
    const reply = Promise.withResolvers<Notice[]>();
    const { client, getNotices, inbox, unit, notice } = await openWarmInbox();
    const key = ["shell", "notices", unit] as const;
    try {
      getNotices.mockReturnValueOnce(reply.promise);
      act(() => onlineManager.setOnline(false));
      const refresh = client.invalidateQueries({ queryKey: key, exact: true });
      await waitFor(() => expect(client.getQueryState(key)?.fetchStatus).toBe("paused"));
      expect(await inbox.findByRole("status")).toHaveTextContent(m.shell_notifications_stale());
      expect(inbox.getByText(notice.title)).toBeVisible();
      expect(inbox.queryByRole("button", { name: m.shell_mark_read() })).not.toBeInTheDocument();

      act(() => onlineManager.setOnline(true));
      await waitFor(() => expect(getNotices).toHaveBeenCalledTimes(2));
      expect(inbox.getByRole("status")).toHaveTextContent(m.shell_notifications_stale());
      expect(inbox.getByText(notice.title)).toBeVisible();
      expect(inbox.queryByRole("button", { name: m.shell_mark_read() })).not.toBeInTheDocument();

      const next = syntheticNotice("Fresh same-unit result");
      reply.resolve([next]);
      await refresh;
      expect(await inbox.findByText(next.title)).toBeVisible();
      expect(inbox.queryByRole("status")).not.toBeInTheDocument();
      expect(inbox.getByRole("button", { name: m.shell_mark_read() })).toBeVisible();
    } finally {
      reply.resolve([notice]);
      act(() => onlineManager.setOnline(wasOnline));
    }
  });

  it("refreshes a fresh cache on reconnect and accepts an identical new response", async () => {
    const wasOnline = onlineManager.isOnline();
    const reply = Promise.withResolvers<Notice[]>();
    const { getNotices, inbox, unit, notice } = await openWarmInbox((client) =>
      client.setQueryDefaults(["shell", "notices"], { staleTime: Infinity }),
    );
    try {
      getNotices.mockReturnValueOnce(reply.promise);
      act(() => onlineManager.setOnline(false));
      expect(await inbox.findByRole("status")).toHaveTextContent(m.shell_notifications_stale());
      act(() => onlineManager.setOnline(true));
      await waitFor(() => expect(getNotices.mock.calls).toEqual([[unit], [unit]]));
      expect(inbox.getByRole("status")).toHaveTextContent(m.shell_notifications_stale());
      const identical = [{ ...notice }];
      reply.resolve(identical);
      expect(await inbox.findByRole("button", { name: m.shell_mark_read() })).toBeVisible();
      expect(inbox.queryByRole("status")).not.toBeInTheDocument();
      expect(getNotices).toHaveBeenCalledTimes(2);
    } finally {
      reply.resolve([notice]);
      act(() => onlineManager.setOnline(wasOnline));
    }
  });

  it("refreshes a snapshot if the connection dropped before unit context was ready", async () => {
    const wasOnline = onlineManager.isOnline();
    const store = createDemoStore(scenario.tenants[0]!);
    const unit = store.read().units.find((u) => u.key === "smp")!.id;
    const repos = createDemoRepositories(store);
    const originalGetContext = repos.shell.getContext.bind(repos.shell);
    const context = Promise.withResolvers<void>();
    const freshRead = Promise.withResolvers<Notice[]>();
    vi.spyOn(repos.shell, "getContext").mockImplementation(async (selected) => {
      if (selected === unit) await context.promise;
      return originalGetContext(selected);
    });
    const old = syntheticNotice("Old synthetic notice before context");
    const next = syntheticNotice("Fresh synthetic notice after context");
    const getNotices = vi
      .spyOn(repos.shell, "getNotices")
      .mockResolvedValueOnce([old])
      .mockReturnValue(freshRead.promise);
    const { client } = renderApp(`/finance/savings?unit=${unit}`, repos, (queryClient) =>
      queryClient.setQueryDefaults(["shell", "notices"], { staleTime: Infinity }),
    );
    const key = ["shell", "notices", unit] as const;
    try {
      await waitFor(() => expect(client.getQueryState(key)?.status).toBe("success"));
      act(() => onlineManager.setOnline(false));
      act(() => onlineManager.setOnline(true));
      expect(getNotices).toHaveBeenCalledExactlyOnceWith(unit);

      context.resolve();
      await screen.findByLabelText(m.deposit_account());
      fireEvent.click(
        await screen.findByRole("button", { name: m.shell_notifications_unread({ count: 1 }) }),
      );
      const inbox = within(await screen.findByRole("dialog"));
      expect(await inbox.findByRole("status")).toHaveTextContent(m.shell_notifications_stale());
      expect(inbox.queryByRole("button", { name: m.shell_mark_read() })).not.toBeInTheDocument();
      await waitFor(() => expect(getNotices.mock.calls).toEqual([[unit], [unit]]));

      freshRead.resolve([next]);
      expect(await inbox.findByText(next.title)).toBeVisible();
      expect(inbox.getByRole("button", { name: m.shell_mark_read() })).toBeVisible();
    } finally {
      context.resolve();
      freshRead.resolve([next]);
      act(() => onlineManager.setOnline(wasOnline));
    }
  });

  it("does not treat an online TypeError as a reason to show cached rows", async () => {
    const { client, getNotices, inbox, unit, notice } = await openWarmInbox();
    getNotices.mockRejectedValue(new TypeError("fixture programming error"));
    await client.invalidateQueries({ queryKey: ["shell", "notices", unit], exact: true });
    expect(await inbox.findByRole("alert")).toHaveTextContent(m.shell_notifications_failed());
    expect(inbox.queryByText(notice.title)).not.toBeInTheDocument();
    expect(inbox.queryByRole("status")).not.toBeInTheDocument();
  });

  it.each([401, 403])(
    "does not keep cached rows, unread count or read action after HTTP %s",
    async (status) => {
      const { client, getNotices, inbox, unit, notice } = await openWarmInbox();
      getNotices.mockRejectedValue(new ApiError(status, "Tidak dapat membuka pemberitahuan"));
      await client.invalidateQueries({ queryKey: ["shell", "notices", unit], exact: true });
      expect(await inbox.findByRole("alert")).toHaveTextContent(m.shell_notifications_failed());
      expect(inbox.queryByText(notice.title)).not.toBeInTheDocument();
      expect(inbox.queryByText("Menampilkan data terakhir")).not.toBeInTheDocument();
      expect(inbox.queryByRole("button", { name: m.shell_mark_read() })).not.toBeInTheDocument();
      expect(
        screen.queryByRole("button", { name: m.shell_notifications_unread({ count: 1 }) }),
      ).not.toBeInTheDocument();
    },
  );

  it("never restores rows from before a refusal when a later read loses connectivity", async () => {
    const wasOnline = onlineManager.isOnline();
    const reply = Promise.withResolvers<Notice[]>();
    const { client, getNotices, inbox, unit, notice } = await openWarmInbox();
    const key = ["shell", "notices", unit] as const;
    try {
      getNotices.mockRejectedValueOnce(new ApiError(403, "Tidak dapat membuka pemberitahuan"));
      await client.invalidateQueries({ queryKey: key, exact: true });
      expect(await inbox.findByRole("alert")).toHaveTextContent(m.shell_notifications_failed());

      getNotices.mockReturnValueOnce(reply.promise);
      fireEvent.click(inbox.getByRole("button", { name: m.shell_nav_retry() }));
      await waitFor(() => expect(getNotices).toHaveBeenCalledTimes(3));
      act(() => onlineManager.setOnline(false));
      reply.reject(new TypeError("Failed to fetch"));
      await waitFor(() => expect(client.getQueryState(key)?.fetchStatus).toBe("idle"));

      expect(inbox.getByRole("alert")).toHaveTextContent(m.shell_notifications_failed());
      expect(inbox.queryByText(notice.title)).not.toBeInTheDocument();
      expect(inbox.queryByRole("status")).not.toBeInTheDocument();
      expect(
        screen.queryByRole("button", { name: m.shell_notifications_unread({ count: 1 }) }),
      ).not.toBeInTheDocument();

      const refreshed = syntheticNotice("New notice after permission restored");
      getNotices.mockResolvedValue([refreshed]);
      act(() => onlineManager.setOnline(true));
      if (inbox.queryByRole("alert"))
        fireEvent.click(inbox.getByRole("button", { name: m.shell_nav_retry() }));
      expect(await inbox.findByText(refreshed.title)).toBeVisible();
      expect(inbox.queryByText(notice.title)).not.toBeInTheDocument();
    } finally {
      reply.resolve([]);
      act(() => onlineManager.setOnline(wasOnline));
    }
  });

  it("does not show an empty inbox when a switch fails after the destination notices arrived", async () => {
    const store = createDemoStore(scenario.tenants[0]!);
    const [smp, sd] = ["smp", "sd"].map((key) => store.read().units.find((u) => u.key === key)!.id);
    const repos = createDemoRepositories(store);
    const readContext = repos.shell.getContext.bind(repos.shell);
    const firstContext = Promise.withResolvers<void>();
    const retriedContext = Promise.withResolvers<void>();
    let sdReads = 0;
    const getContext = vi.spyOn(repos.shell, "getContext").mockImplementation(async (unit) => {
      if (unit === sd) {
        if (sdReads++ === 0) {
          await firstContext.promise;
          throw unavailable();
        }
        await retriedContext.promise;
      }
      return readContext(unit);
    });
    const oldNotice = syntheticNotice("Previous unit notice");
    const newNotice = syntheticNotice("Destination unit notice");
    const getNotices = vi
      .spyOn(repos.shell, "getNotices")
      .mockImplementation(async (unit) => (unit === smp ? [oldNotice] : [newNotice]));
    const { client } = renderApp(`/finance/savings?unit=${smp}`, repos);

    try {
      const unreadBell = await screen.findByRole("button", {
        name: m.shell_notifications_unread({ count: 1 }),
      });
      fireEvent.click(unreadBell);
      expect(await screen.findByText(oldNotice.title)).toBeVisible();
      fireEvent.click(unreadBell);
      fireEvent.keyDown(
        screen.getByRole("button", {
          name: m.shell_pick_unit_current({ unit: "SMP Bina Bangsa" }),
        }),
        { key: "Enter" },
      );
      fireEvent.click(screen.getByRole("menuitemradio", { name: "SD Bina Bangsa" }));

      await waitFor(() => {
        expect(getContext).toHaveBeenCalledWith(sd);
        expect(client.getQueryData(["shell", "notices", sd])).toEqual({
          kind: "available",
          items: [newNotice],
          unread: 1,
        });
      });
      fireEvent.click(screen.getByRole("button", { name: m.shell_notifications() }));
      const inbox = within(screen.getByRole("dialog"));
      expect(inbox.getByRole("status", { name: m.shell_notifications_loading() })).toHaveAttribute(
        "aria-busy",
        "true",
      );
      expect(inbox.queryByText(oldNotice.title)).not.toBeInTheDocument();
      expect(inbox.queryByText(newNotice.title)).not.toBeInTheDocument();
      expect(inbox.queryByText(m.shell_no_notifications())).not.toBeInTheDocument();
      expect(inbox.queryByRole("button", { name: m.shell_mark_read() })).not.toBeInTheDocument();

      firstContext.resolve();
      const main = within(screen.getByRole("main"));
      await main.findByRole("button", { name: m.error_retry() });
      expect(inbox.getByRole("alert")).toHaveTextContent(m.shell_notifications_failed());
      expect(inbox.queryByText(m.shell_no_notifications())).not.toBeInTheDocument();
      expect(inbox.queryByText(oldNotice.title)).not.toBeInTheDocument();
      expect(inbox.queryByText(newNotice.title)).not.toBeInTheDocument();
      expect(inbox.queryByRole("button", { name: m.shell_mark_read() })).not.toBeInTheDocument();

      fireEvent.click(inbox.getByRole("button", { name: m.shell_nav_retry() }));
      expect(
        await inbox.findByRole("status", { name: m.shell_notifications_loading() }),
      ).toHaveAttribute("aria-busy", "true");
      expect(getContext.mock.calls.filter(([unit]) => unit === sd)).toHaveLength(2);
      expect(getNotices.mock.calls.filter(([unit]) => unit === sd)).toHaveLength(1);
      expect(inbox.queryByText(oldNotice.title)).not.toBeInTheDocument();
      expect(inbox.queryByText(newNotice.title)).not.toBeInTheDocument();

      retriedContext.resolve();
      expect(await inbox.findByText(newNotice.title)).toBeVisible();
      expect(inbox.queryByText(oldNotice.title)).not.toBeInTheDocument();
      expect(inbox.queryByRole("alert")).not.toBeInTheDocument();
      expect(inbox.getByRole("button", { name: m.shell_mark_read() })).toBeVisible();
    } finally {
      firstContext.resolve();
      retriedContext.resolve();
    }
  });

  it("retries the notice query for a notice-only failure and shows empty only after a successful empty read", async () => {
    const store = createDemoStore(scenario.tenants[0]!);
    const smp = store.read().units.find((u) => u.key === "smp")!.id;
    const repos = createDemoRepositories(store);
    const getContext = vi.spyOn(repos.shell, "getContext");
    const getNotices = vi.spyOn(repos.shell, "getNotices").mockResolvedValue([]);
    getNotices.mockRejectedValueOnce(unavailable());
    renderApp(`/finance/savings?unit=${smp}`, repos);
    await screen.findByLabelText(m.deposit_account());

    fireEvent.click(screen.getByRole("button", { name: m.shell_notifications() }));
    const inbox = within(screen.getByRole("dialog"));
    expect(await inbox.findByRole("alert")).toHaveTextContent(m.shell_notifications_failed());
    fireEvent.click(inbox.getByRole("button", { name: m.shell_nav_retry() }));
    expect(await inbox.findByText(m.shell_no_notifications())).toBeVisible();
    expect(getNotices.mock.calls).toEqual([[smp], [smp]]);
    expect(getContext.mock.calls).toEqual([[smp]]);
  });
});
