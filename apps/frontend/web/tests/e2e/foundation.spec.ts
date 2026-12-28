import { expect, test } from "@playwright/test";

for (const width of [360, 1280]) {
  test(`the board compares its schools and reads their joint statements at ${width}`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 800 });
    await page.clock.setFixedTime(new Date("2026-12-24T09:00:00+07:00"));
    const shot = async (name: string) => {
      const dir = process.env["SHOTS"];
      if (dir) await page.screenshot({ path: `${dir}/yayasan-${name}-${width}.png` });
    };
    const main = page.getByRole("main");
    await page.goto("/foundation-org/institutions");
    const school = main.getByRole("button", { name: /^SD Bina Bangsa/ });
    await expect(school).toContainText("Kas terbuka sejak 23 Des 2026");
    await shot("lembaga");

    await page.goto("/foundation-finance/finance");
    await expect(
      main.getByRole("heading", { level: 1, name: "Laporan keuangan yayasan" }),
    ).toBeVisible();
    const cash = main.getByRole("row", { name: /^Kas dan setara kas/ });
    await expect(cash).toContainText("431.430.000");
    const picker = main.getByRole("combobox", { name: "Lembaga yang ditampilkan" });
    if (width === 360) {
      await expect(cash.getByRole("cell").filter({ visible: true })).toHaveCount(1);
      await picker.click();
      await page.getByRole("option", { name: "SD Bina Bangsa" }).click();
      await expect(cash).toContainText("143.810.000");
    } else {
      await expect(picker).toBeHidden();
      await expect(cash.getByRole("cell").filter({ visible: true })).toHaveCount(4);
    }
    await shot("laporan");
    await main.getByRole("tab", { name: "Arus kas" }).click();
    await expect(
      main.getByRole("row", { name: /^Kas dan setara kas pada akhir periode/ }),
    ).toBeVisible();
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
    ).toBeLessThanOrEqual(0);

    await page.goto("/foundation-org/institutions");
    await school.click();
    await expect(page).toHaveURL((url) => url.pathname === "/" && url.searchParams.has("unit"));
  });
}
