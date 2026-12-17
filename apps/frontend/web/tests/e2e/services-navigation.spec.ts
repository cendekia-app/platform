import { m } from "@cendekia/i18n/messages";
import { localStorageKey } from "@cendekia/i18n/runtime";
import { expect, test } from "@playwright/test";

for (const [locale, label, previous] of [
  ["id", "Layanan", "Akun Cendekia"],
  ["en", "Services", "Cendekia Account"],
  ["ar", "الخدمات", "حساب Cendekia"],
] as const) {
  test(`institutional services remain reachable in ${locale}`, async ({ page, isMobile }) => {
    const options = { locale };
    const menu = page.getByRole("button", { name: m.shell_open_menu({}, options) });
    await page.addInitScript(([key, value]) => localStorage.setItem(key, value), [
      localStorageKey,
      locale,
    ] as const);
    await page.setViewportSize({ width: isMobile ? 390 : 1440, height: 850 });
    await page.goto("/");
    if (isMobile) await menu.click();
    const rail = page.getByRole("navigation", { name: m.shell_systems({}, options), exact: true });
    const services = rail.getByRole("button", { name: label, exact: true });

    await expect(services).toBeVisible();
    await expect(rail.getByRole("button", { name: previous, exact: true })).toHaveCount(0);
    await services.press("Enter");
    await expect(page).toHaveURL(/\/subscription\/overview(?:\?|$)/);

    if (isMobile) await menu.click();
    await expect(services).toHaveAttribute("aria-current", "true");
    await expect(page.getByRole("heading", { level: 2, name: label, exact: true })).toBeVisible();
    const panel = page.getByRole("navigation", { name: label, exact: true });
    await expect(
      panel.getByRole("region", { name: m.nav_subscription({}, options), exact: true }),
    ).toBeVisible();
    const partnership = panel.getByRole("region", {
      name: m.nav_partnership({}, options),
      exact: true,
    });
    await partnership
      .getByRole("link", { name: m.nav_service_status({}, options), exact: true })
      .click();
    await expect(page).toHaveURL(/\/relationship\/status(?:\?|$)/);
  });
}
