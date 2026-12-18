import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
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

describe("shell notifications", () => {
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
        expect(client.getQueryData(["shell", "notices", sd])).toEqual([newNotice]);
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
