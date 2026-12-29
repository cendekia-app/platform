import { m } from "@cendekia/i18n/messages";
import { expect, type Page, type Response, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

/** Staff of every kind of school, each with the unit they work in. */
const people = (): [Role, string][] => {
  const s = school();
  return [
    ["operator", s.units[0]],
    ["treasurer", s.units[0]],
    ["teller", s.units[0]],
    ["homeroom_teacher", s.units[0]],
    ["principal", s.units[0]],
    ["foundation_board", s.units[0]],
    ["counselor", s.units[0]],
    ["librarian", s.units[0]],
    ["tk_operator", s.preschool],
    ["tk_teacher", s.preschool],
    ["mi_operator", s.madrasah],
    ["mdt_operator", s.diniyah],
    ["psn_operator", s.pesantren],
    ["psn_keeper", s.pesantren],
    ["ink_operator", s.inclusive],
    ["ink_support", s.inclusive],
    ["lkp_operator", s.course],
    ["lkp_tutor", s.course],
    ["ktn_operator", s.canteen],
    ["ktn_cashier", s.canteen],
    ["ktn_treasurer", s.canteen],
    ["kop_operator", s.coop],
    ["smk_operator", s.vocational],
    ["smk_teacher", s.vocational],
    ["spk_operator", s.international],
    ["office_treasurer", s.office],
    ["office_principal", s.office],
  ];
};

/** Signing in is Clerk's, which the live stack does not have, so these two pages have nothing to show here. */
const needsClerk = new Set(["/my-account/profile", "/my-account/security"]);

/** Refusals a page expects and explains in words, with their problem type. Any other answer of 400 or more fails. */
const explained = [
  // The bell asks before the person's rights are known, and hides for a role without an inbox.
  /^403 GET \/api\/v1\/notify\/notifications\S* forbidden$/,
  // No subscription yet: the page offers the plans.
  /^404 GET \/api\/v1\/billing\/plans\/lookup plan-not-found$/,
  // The check of the books waits while a cash count is open.
  /^409 GET \/api\/v1\/finance\/savings\/reports\/reconciliation count-pending$/,
  // Open to the staff the school names for it, not to a whole role.
  /^403 GET \/api\/v1\/affairs\/counselling affairs-counsellors-only$/,
  /^403 GET \/api\/v1\/boarding\/health\/visits health-keepers-only$/,
  /^403 GET \/api\/v1\/inclusive\/pupils support-teachers-only$/,
  /^403 GET \/api\/v1\/canteen\/pupils keeper-only$/,
];

/** An answer in words: status, method, path and problem type. */
async function wordsOf(r: Response) {
  const problem = (await r.json().catch(() => ({}))) as { type?: string };
  const type = problem.type?.split("/").pop() ?? "untyped";
  return `${r.status()} ${r.request().method()} ${new URL(r.url()).pathname} ${type}`;
}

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
    test.setTimeout(60 * 60_000);
    for (const [role, unit] of people()) {
      const page = await asRole(browser, role, { width });
      let answers: Promise<string>[] = [];
      page.on("response", (r) => {
        if (r.url().includes("/api/") && r.status() >= 400) answers.push(wordsOf(r));
      });
      page.on("pageerror", (e) => answers.push(Promise.resolve(e.message)));
      const routes = await menu(page, unit);
      expect(routes.length, role).toBeGreaterThan(1);
      for (const route of routes) {
        answers = [];
        await page.goto(`${route}?unit=${unit}`);
        const title = page.locator("main h1").first();
        await expect.soft(title, `${role} ${route}`).toBeVisible();
        await page.waitForLoadState("networkidle");
        for (const broken of [m.error_title(), m.not_found()])
          await expect.soft(title, `${role} ${route}`).not.toHaveText(broken);
        const refused = (await Promise.all(answers)).filter(
          (answer) => !explained.some((e) => e.test(answer)),
        );
        expect.soft(refused, `${role} ${route}`).toEqual([]);
        const wide = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth);
        expect.soft(wide, `${role} ${route} scrolls sideways`).toBeLessThanOrEqual(0);
      }
      await page.context().close();
    }
  });
}

for (const role of ["guardian", "student"] as const)
  test(`a ${role} has the family portal instead of the staff menu`, async ({ browser }) => {
    const page = await asRole(browser, role, { width: 360 });
    await page.goto("/");
    await expect(page).toHaveURL(/\/my-children$/);
    await expect(page.locator("main h1").first()).toBeVisible();
    await expect(page.getByRole("button", { name: m.shell_open_menu() })).toHaveCount(0);
    await page.context().close();
  });
