import { expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

/** The first school's staff open their whole menu; staff of the other schools open what those did not have. */
const people = (): [Role, string, "all" | "new"][] => {
  const s = school();
  return [
    ["operator", s.units[0], "all"],
    ["treasurer", s.units[0], "all"],
    ["teller", s.units[0], "all"],
    ["homeroom_teacher", s.units[0], "all"],
    ["principal", s.units[0], "all"],
    ["foundation_board", s.units[0], "all"],
    ["counselor", s.units[0], "new"],
    ["librarian", s.units[0], "new"],
    ["tk_operator", s.preschool, "new"],
    ["tk_teacher", s.preschool, "new"],
    ["mi_operator", s.madrasah, "new"],
    ["mdt_operator", s.diniyah, "new"],
    ["psn_operator", s.pesantren, "new"],
    ["psn_keeper", s.pesantren, "new"],
    ["ink_operator", s.inclusive, "new"],
    ["ink_support", s.inclusive, "new"],
    ["lkp_operator", s.course, "new"],
    ["lkp_tutor", s.course, "new"],
    ["ktn_operator", s.canteen, "new"],
    ["ktn_cashier", s.canteen, "new"],
    ["ktn_treasurer", s.canteen, "new"],
    ["kop_operator", s.coop, "new"],
    ["smk_operator", s.vocational, "new"],
    ["smk_teacher", s.vocational, "new"],
    ["spk_operator", s.international, "new"],
    ["office_treasurer", s.office, "new"],
    ["office_principal", s.office, "new"],
  ];
};

/** Signing in is Clerk's, which the live stack does not have, so these two pages have nothing to show here. */
const needsClerk = new Set(["/my-account/profile", "/my-account/security"]);

/** Every page the search box offers with nothing typed, which is the person's whole menu. */
async function menu(page: Page, unit: string) {
  await page.goto(`/?unit=${unit}`);
  await page.getByRole("button", { name: "Cari", exact: true }).click();
  const options = page.getByRole("dialog").locator('[role="option"][data-value^="/"]');
  await expect(options.first()).toBeVisible();
  const routes = await options.evaluateAll((all) => all.map((o) => o.getAttribute("data-value")!));
  return routes.filter((route) => !needsClerk.has(route));
}

for (const width of [360, 1280]) {
  test(`every page in every menu opens at ${width} px`, async ({ browser }) => {
    test.setTimeout(20 * 60_000);
    const opened = new Set<string>();
    for (const [role, unit, which] of people()) {
      const page = await asRole(browser, role, { width });
      const refused: string[] = [];
      page.on("response", (r) => {
        if (r.url().includes("/api/") && r.status() >= 400)
          refused.push(`${r.status()} ${r.request().method()} ${new URL(r.url()).pathname}`);
      });
      page.on("pageerror", (e) => refused.push(e.message));
      const routes = await menu(page, unit);
      expect(routes.length, role).toBeGreaterThan(1);
      for (const route of routes) {
        if (which === "new" && opened.has(route)) continue;
        opened.add(route);
        refused.length = 0;
        await page.goto(`${route}?unit=${unit}`);
        const title = page.locator("main h1").first();
        await expect.soft(title, `${role} ${route}`).toBeVisible();
        await expect.soft(title, `${role} ${route}`).not.toHaveText("Halaman tidak ditemukan");
        await page.waitForLoadState("networkidle");
        expect.soft(refused, `${role} ${route}`).toEqual([]);
        const wide = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth);
        expect.soft(wide, `${role} ${route} scrolls sideways`).toBeLessThanOrEqual(0);
      }
      await page.context().close();
    }
  });
}
