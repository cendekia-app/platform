import { readdirSync } from "node:fs";
import { join } from "node:path";

import { expect, type Page, test } from "@playwright/test";
import axe from "axe-core";

import { openSchoolHome } from "./workspace-helpers";

const root = join(import.meta.dirname, "../../src/app/routes");
/** Every page of the app, by the folder that holds it. A new page is checked without anyone adding it here. */
const areas = readdirSync(root, { withFileTypes: true })
  .filter((entry) => entry.isDirectory() && !entry.name.startsWith("-"))
  .map(({ name }) => ({
    name,
    pages: readdirSync(join(root, name))
      .filter((file) => file.endsWith(".tsx") && !file.startsWith("-") && !file.includes("$"))
      .map((file) => `/${name}/${file.replace(".tsx", "")}`),
  }))
  .filter(({ pages }) => pages.length > 0);

/** What WCAG 2.2 AA forbids and a machine can see. */
async function violations(page: Page) {
  return page.evaluate(async () => {
    const { axe: check } = window as unknown as { axe: typeof axe };
    const found = await check.run({
      runOnly: ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"],
    });
    // A row that a floating button happens to cover is not small: look at it again in the middle of the page.
    const small = found.violations.find(({ id }) => id === "target-size");
    for (const node of small ? [...small.nodes] : []) {
      const target = document.querySelector(node.target.join(" "));
      target?.scrollIntoView({ block: "center" });
      const again = target && (await check.run(target, { runOnly: ["wcag22aa"] }));
      if (small && again?.violations.length === 0)
        small.nodes = small.nodes.filter((other) => other !== node);
    }
    const real = found.violations.filter(({ nodes }) => nodes.length > 0);
    return real.map(
      ({ id, nodes }) => `${id}: ${nodes.map(({ target }) => target.join(" ")).join(", ")}`,
    );
  });
}

for (const { name, pages } of areas)
  test(`0002 AC-032: the pages of ${name} pass the accessibility check`, async ({
    page,
    isMobile,
  }) => {
    test.slow();
    await page.setViewportSize({ width: isMobile ? 360 : 1280, height: 800 });
    await page.emulateMedia({ reducedMotion: "reduce" });
    const unit = await openSchoolHome(page);
    for (const path of pages)
      await test.step(path, async () => {
        await page.goto(`${path}?unit=${unit}`);
        await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
        await page.waitForLoadState("networkidle");
        await page.addScriptTag({ content: axe.source });
        expect.soft(await violations(page), path).toEqual([]);
        const { scroll, width } = await page.evaluate(() => ({
          scroll: document.documentElement.scrollWidth,
          width: window.innerWidth,
        }));
        expect.soft(scroll, `${path} scrolls sideways`).toBeLessThanOrEqual(width);
      });
  });
