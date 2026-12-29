import { expect, test } from "@playwright/test";

const widths = [1440, 1024, 768, 390, 320];
const paths = ["/", "/finance/savings", "/tidak-ada"];

for (const theme of ["light", "dark"]) {
  for (const width of widths) {
    for (const path of paths) {
      test(`AC-016: ${path} has no horizontal scroll at ${width} px in ${theme}`, async ({
        page,
        isMobile,
      }) => {
        test.skip(isMobile, "The desktop project sets every width itself.");
        await page.addInitScript((value) => localStorage.setItem("cendekia-theme", value), theme);
        await page.setViewportSize({ width, height: 900 });
        await page.goto(path);
        await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
        if (path === "/") {
          // The school comparison loads after the page heading.
          await expect(
            page.getByRole("main").getByRole("button", { name: /^TK Bina Bangsa/ }),
          ).toBeAttached();
        }
        await page.evaluate(() => document.fonts.ready);
        const scrollWidth = await page.evaluate(() => document.documentElement.scrollWidth);
        expect(scrollWidth).toBeLessThanOrEqual(width);
        // The page scrolls inside the shell's main panel, so a wide row would overflow there, not in the document.
        const main = page.getByRole("main");
        const [mainScroll, mainClient] = await main.evaluate((el) => [
          el.scrollWidth,
          el.clientWidth,
        ]);
        expect(mainScroll).toBeLessThanOrEqual(mainClient);
      });
    }
  }
}

for (const theme of ["light", "dark"]) {
  test(`AC-022: Beranda does not scroll horizontally at 200% text in ${theme}`, async ({
    page,
    isMobile,
  }) => {
    test.skip(isMobile, "The desktop project sets the target phone width itself.");
    await page.addInitScript((value) => localStorage.setItem("cendekia-theme", value), theme);
    await page.setViewportSize({ width: 412, height: 850 });
    await page.goto("/");
    const schoolRow = page.getByRole("main").getByRole("button", { name: /^TK Bina Bangsa/ });
    await expect(schoolRow).toBeAttached();
    await page.evaluate(() => {
      document.documentElement.style.fontSize = "200%";
      return document.fonts.ready;
    });
    await expect(schoolRow).toBeAttached();
    const main = page.getByRole("main");
    const [width, scroll] = await main.evaluate((el) => [el.clientWidth, el.scrollWidth]);
    expect(scroll).toBeLessThanOrEqual(width);
  });
}
