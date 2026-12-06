import { m } from "@cendekia/i18n/messages";
import {
  createMemoryHistory,
  createRootRoute,
  createRouter,
  RouterProvider,
} from "@tanstack/react-router";
import { render, screen } from "@testing-library/react";
import { NuqsTestingAdapter } from "nuqs/adapters/testing";
import { describe, expect, it } from "vitest";

import { AppShell } from "./app-shell";

describe("AppShell", () => {
  it("shows the savings menu", async () => {
    const rootRoute = createRootRoute({
      component: () => (
        <NuqsTestingAdapter>
          <AppShell>content</AppShell>
        </NuqsTestingAdapter>
      ),
    });
    const router = createRouter({
      routeTree: rootRoute,
      history: createMemoryHistory({ initialEntries: ["/"] }),
    });
    render(<RouterProvider router={router} />);
    expect((await screen.findAllByRole("link", { name: m.nav_savings() })).length).toBeGreaterThan(
      0,
    );
  });
});
