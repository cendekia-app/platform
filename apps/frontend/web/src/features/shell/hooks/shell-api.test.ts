import { describe, expect, it } from "vitest";

import { router } from "~/app/router";

import { navigationFor } from "../model/navigation";
import { routeAccess } from "../model/route-access";
import { keepRouted } from "../model/routed-navigation";
import { shellApi } from "./shell-api";
import type { ShellRoute } from "./use-shell";

describe("shellApi", () => {
  it("names no unit or person until the workspace is served", async () => {
    expect(await shellApi.getWorkspace()).toEqual({
      foundation: null,
      units: [],
      acrossUnits: false,
      person: null,
      trial: null,
    });
  });

  it("offers no request for a locked system, since nothing can deliver it yet", () => {
    expect(shellApi.requestSystem).toBeNull();
  });

  it("opens only the pages the app had before the shell, and leaves the rest to the real context", async () => {
    const context = await shellApi.getContext(null);
    const routes = new Set(Object.keys(router.routesByPath) as ShellRoute[]);
    const pages = keepRouted(navigationFor(context), routes).flatMap((s) =>
      s.groups.flatMap((g) => g.items.map((i) => i.route)),
    );
    expect(pages).toEqual(["/finance/savings"]);
    expect(routeAccess("/finance/savings", context)).toBe("open");
    expect(routeAccess("/class-savings/history", context)).not.toBe("open");
  });
});
