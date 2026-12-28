import { expect, test } from "@playwright/test";

for (const width of [320, 360, 390]) {
  test(`Setoran Kelas names the existing deposit task at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.goto("/");
    await page.getByRole("button", { name: /Pilih lembaga.*Semua lembaga/ }).click();
    await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
    await expect(page).toHaveURL(/unit=/);

    const scope = new URL(page.url());
    scope.pathname = "/finance/savings";
    scope.searchParams.set("lens", "kelola");
    await page.goto(scope.href);
    if (width === 360)
      await page.locator("html").evaluate((root) => {
        root.style.fontSize = "200%";
      });

    const task = page.getByRole("heading", { level: 1, name: "Setoran Kelas", exact: true });
    await expect(task).toBeInViewport({ ratio: 1 });
    await expect(
      page.getByRole("heading", { level: 1, name: "Tabungan", exact: true }),
    ).toHaveCount(0);
    await expect(page.getByText("Setoran kolektif", { exact: true })).toBeVisible();
    await expect(page.getByRole("button", { name: "Catat setoran", exact: true })).toBeVisible();
    await expect(page.getByRole("table", { name: "Rekening", exact: true })).toBeVisible();
    await page.evaluate(() => document.fonts.ready);
    expect(await page.evaluate(() => document.scrollingElement!.scrollWidth)).toBeLessThanOrEqual(
      width,
    );
    await expect(page).toHaveURL(scope.href);
  });
}
