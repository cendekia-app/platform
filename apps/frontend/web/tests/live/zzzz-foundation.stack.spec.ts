import { expect, test } from "@playwright/test";

import { asRole, school } from "./stack";

// Runs after the journeys that fill the two schools, so the board has something to compare (spec 0054, AC-005).
for (const width of [360, 1280]) {
  test(`the board reads its schools and their joint statements at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(120_000);
    const { units } = school();
    const board = await asRole(browser, "foundation_board", { width });
    board.setDefaultTimeout(15_000);
    const main = board.getByRole("main");
    const shot = async (name: string) => {
      expect(await board.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
      const dir = process.env.CDK_LIVE_SHOTS;
      if (!dir) return;
      await board.waitForTimeout(350);
      await board.screenshot({ path: `${dir}/yayasan-${name}-${width}.png`, fullPage: true });
    };
    const rows = main.getByRole("listitem").getByRole("button");

    // Beranda compares the schools, and says nothing about a pupil.
    await board.goto("/");
    await expect(main.getByRole("heading", { name: "Lembaga", exact: true })).toBeVisible();
    await expect(rows).toHaveCount(units.length);
    await expect(main.getByText("Murid", { exact: true }).first()).toBeVisible();
    await shot("1-beranda");

    await board.goto("/foundation-org/institutions");
    await expect(rows).toHaveCount(units.length);
    await shot("2-lembaga");

    await board.goto("/foundation-finance/finance");
    await expect(
      main.getByRole("heading", { level: 1, name: "Laporan keuangan yayasan" }),
    ).toBeVisible();
    // Only one of the two schools keeps books, and the page says so.
    await expect(main.getByText(/^Tidak termasuk /)).toBeVisible();
    await expect(main.getByRole("row", { name: /^Total aset neto/i }).first()).toBeVisible();
    await shot("3-laporan");
    await main.getByRole("tab", { name: "Arus kas" }).click();
    await shot("4-arus-kas");

    await board.goto("/foundation-finance/savings");
    await expect(main.getByRole("heading", { level: 1 })).toBeVisible();
    await shot("5-tabungan");

    // Opening a school leaves the foundation for that school alone.
    await board.goto("/foundation-org/institutions");
    await rows.first().click();
    await expect(board).toHaveURL((url) => units.includes(url.searchParams.get("unit") ?? ""));
    await board.context().close();
  });
}
