import { expect, test } from "@playwright/test";

import { asRole, school } from "./stack";

for (const width of [360, 1280]) {
  test(`the homeroom teacher searches the class list at ${width} px`, async ({ browser }) => {
    const { units, students } = school();
    const own = students["4A"];
    const other = students["4B"];
    if (!own?.[0] || !own[1] || !other?.[0]) throw new Error("Expected two seeded classes");
    const page = await asRole(browser, "homeroom_teacher", { width });
    try {
      await page.goto("/people-data/enrolments?unit=" + units[0]);
      const main = page.getByRole("main");
      await expect(main.getByRole("button", { name: own[0].name })).toBeVisible();
      await expect(main.getByRole("button", { name: own[1].name })).toBeVisible();
      await expect(main.getByRole("button", { name: other[0].name })).toHaveCount(0);
      await expect(page.getByRole("button", { name: "Tambahkan murid" })).toHaveCount(0);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
        width,
      );
      const dir = process.env.CDK_LIVE_SHOTS;
      if (dir) await page.screenshot({ path: `${dir}/${width}-kelas.png`, animations: "disabled" });
      const search = main.getByRole("textbox", { name: "Nama, NIS, atau NISN" });
      await search.fill(own[0].name.slice(0, 3).toLowerCase());
      await expect(main.getByRole("button", { name: own[1].name })).toHaveCount(0);
      await expect(main.getByRole("button", { name: own[0].name })).toBeVisible();
      expect(page.url()).not.toContain(own[0].name.slice(0, 3).toLowerCase());
    } finally {
      await page.context().close();
    }
  });
}
