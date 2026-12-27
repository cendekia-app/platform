import { devices, expect, test } from "@playwright/test";

import { shot } from "./family";
import { asRole } from "./stack";

// The family portal as an app of its own (spec 0036, AC-010 and AC-011).
for (const width of [360, 1280]) {
  test(`the portal can be installed and says when it is offline at ${width} px`, async ({
    browser,
  }) => {
    const first = await asRole(browser, "guardian", { width });
    await first.goto("/my-children");
    const origin = new URL(first.url()).origin;
    await first.context().close();
    const context = await browser.newContext({
      ...devices["Desktop Chrome"],
      baseURL: origin,
      viewport: { width, height: 780 },
      locale: "id-ID",
      serviceWorkers: "allow",
    });
    const page = await context.newPage();
    await page.goto("/my-children");
    await expect(page.locator('link[rel="manifest"]')).toHaveCount(1);
    await page.evaluate(async () => (await navigator.serviceWorker.ready).active?.state);

    // The browser itself says what stands in the way of installing. A test window counts as private.
    const devtools = await context.newCDPSession(page);
    const { installabilityErrors } = await devtools.send("Page.getInstallabilityErrors");
    expect(
      installabilityErrors.map(({ errorId }) => errorId).filter((id) => id !== "in-incognito"),
    ).toEqual([]);
    const { errors } = await devtools.send("Page.getAppManifest");
    expect(errors).toEqual([]);

    await context.setOffline(true);
    await page.goto("/my-children").catch(() => undefined);
    await expect(page.getByRole("heading", { name: "Tidak terhubung" })).toBeVisible();
    await shot(page, "aplikasi", width, "1-tidak-terhubung");
    const kept = await page.evaluate(async () => {
      const names = await caches.keys();
      const requests = await Promise.all(
        names.map(async (name) => (await caches.open(name)).keys()),
      );
      return requests.flat().map(({ url }) => new URL(url).pathname);
    });
    expect(kept).toEqual(["/portal-offline.html"]);

    await context.setOffline(false);
    await page.getByRole("link", { name: "Coba lagi" }).click();
    await expect(page.getByRole("heading", { name: "Tidak terhubung" })).toHaveCount(0);
    await context.close();

    // The staff workspace offers no installation.
    const staff = await asRole(browser, "operator", { width });
    await staff.goto("/");
    await expect(staff.getByRole("main")).toBeVisible();
    await expect(staff.locator('link[rel="manifest"]')).toHaveCount(0);
    await staff.context().close();
  });
}
