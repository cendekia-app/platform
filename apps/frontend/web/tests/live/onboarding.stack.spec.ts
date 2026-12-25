import { readFileSync } from "node:fs";

import { expect, test } from "@playwright/test";

import { asRole, school } from "./stack";

const guides = {
  operator: "/data-quality/import",
  treasurer: "/savings/handovers",
  teller: "/teller-desk/deposit",
  homeroom_teacher: "/finance/savings",
  principal: "/data-quality/readiness",
  foundation_board: "/configuration/credits",
} as const;

test("school guide examples", async ({ browser }) => {
  test.setTimeout(120000);
  for (const role of Object.keys(guides) as (keyof typeof guides)[]) {
    const page = await asRole(browser, role, { width: 1280 });
    try {
      await page.goto(guides[role] + "?unit=" + school().units[0]);
      const main = page.getByRole("main").first();
      await expect(main.getByRole("heading").first()).toBeVisible();
      await expect(main.locator("[aria-busy=true]")).toHaveCount(0);
      if (process.env.IMPORT_SHOTS) {
        await page.evaluate(async () => {
          await document.fonts.ready;
        });
        await main.screenshot({
          animations: "disabled",
          path: process.env.IMPORT_SHOTS + "/guides/" + role + ".png",
        });
      }
    } finally {
      await page.context().close();
    }
  }
});

test("each training sheet fits four A4 pages with its school example", async ({ page }) => {
  const kit = new URL("../../../../../docs/onboarding/", import.meta.url);
  const index = readFileSync(new URL("README.md", kit), "utf8");
  expect(index).toContain("Jangan kirim ke Cendekia");
  for (const role of Object.keys(guides)) {
    expect(index).toContain("(" + role + ".md)");
    const body = readFileSync(new URL(role + ".md", kit), "utf8");
    expect(body).toMatch(/uji coba/i);
    expect(body).not.toMatch(/\bpilot\b/i);
    const src = "images/" + role + ".png";
    expect(body).toContain("(" + src + ")");
    const image = readFileSync(new URL(src, kit)).toString("base64");
    await page.setContent(
      '<style>body{width:170mm;font:12pt/1.6 sans-serif;white-space:pre-wrap}img{width:100%}</style><img alt="" src="data:image/png;base64,' +
        image +
        '"><article></article>',
    );
    await page.locator("article").evaluate((node, text) => {
      node.textContent = text;
    }, body);
    const pdf = await page.pdf({
      format: "A4",
      margin: { top: "20mm", bottom: "20mm", left: "20mm", right: "20mm" },
    });
    const pages = pdf.toString("latin1").match(/\/Type\s*\/Page\b/g);
    expect(pages?.length).toBeGreaterThan(0);
    expect(pages?.length).toBeLessThanOrEqual(4);
  }
});
