import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  createMemoryHistory,
  createRootRoute,
  createRouter,
  RouterProvider,
} from "@tanstack/react-router";
import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { reporter } from "~/lib/reporter";

import { RouteError } from "./route-error";

const problem = (code: string) => `https://cendekia.app/problems/${code}`;

/** A route whose page throws `error`, caught by RouteError. */
function renderFailing(error: unknown) {
  const root = createRootRoute({
    component: () => {
      throw error;
    },
    errorComponent: RouteError,
  });
  const router = createRouter({ routeTree: root, history: createMemoryHistory() });
  render(
    <QueryClientProvider client={new QueryClient()}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
}

describe("RouteError", () => {
  it.each([
    [
      "a module that is off",
      new ApiError(403, "Judul server", undefined, problem("module-not-active")),
    ],
    ["a missing permission", new ApiError(403, "Judul server", undefined, problem("forbidden"))],
    ["another unit's record", new ApiError(404, "Judul server")],
  ])("shows the same 404 screen for %s", async (_, error) => {
    renderFailing(error);
    expect(
      await screen.findByRole("heading", { level: 1, name: m.not_found() }),
    ).toBeInTheDocument();
    expect(screen.getByText("404")).toBeInTheDocument();
    expect(screen.queryByText("Judul server")).not.toBeInTheDocument();
  });

  it("reports a crash once and shows the 500 screen with a retry", async () => {
    const capture = vi.spyOn(reporter, "capture").mockImplementation(() => {});
    renderFailing(new Error("boom"));
    expect(
      await screen.findByRole("heading", { level: 1, name: m.error_title() }),
    ).toBeInTheDocument();
    expect(screen.getByText("500")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: m.error_retry() })).toBeInTheDocument();
    expect(capture).toHaveBeenCalledTimes(1);
  });
});
