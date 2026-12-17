import { expect, test } from "@playwright/test";

for (const [width, theme] of [
  [320, "dark"],
  [390, "light"],
] as const) {
  test(`the savings no-match recovery fits at ${width}px without panning`, async ({
    page,
    isMobile,
  }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.addInitScript((initial) => localStorage.setItem("cendekia-theme", initial), theme);
    await page.goto("/");
    await page.getByRole("button", { name: /Pilih lembaga.*Semua lembaga/ }).click();
    await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
    await expect(page).toHaveURL(/unit=/);

    const scope = new URL(page.url());
    scope.pathname = "/finance/savings";
    scope.searchParams.set("lens", "kelola");
    await page.goto(scope.href);
    const rows = page.getByRole("table", { name: "Rekening" }).locator("tbody tr");
    await expect(rows.nth(1)).toBeVisible();

    const search = page.getByRole("textbox", { name: "Cari nama atau NIS" });
    const card = page.locator('[data-slot="card"]').filter({ has: search });
    await search.fill("unknown-fixture");
    const clear = card.getByRole("button", { name: "Hapus semua filter" });
    await expect(clear).toBeVisible();
    await card.scrollIntoViewIfNeeded();

    await expect(clear).toBeInViewport({ ratio: 1 });
    await expect(card.getByText("Tidak ada yang cocok", { exact: true })).toBeInViewport({
      ratio: 1,
    });
    await expect(card.getByText("Coba kata lain atau longgarkan filter.")).toBeInViewport({
      ratio: 1,
    });
    await expect(card.getByRole("button", { name: "Ekspor" })).toHaveCount(0);

    if (isMobile) {
      await clear.tap();
    } else {
      await card.getByRole("button", { name: "Tampilan" }).focus();
      await page.keyboard.press("Tab");
      await expect(clear).toBeFocused();
      await page.keyboard.press("Space");
    }
    await expect(search).toHaveValue("");
    await expect(rows.nth(1)).toBeVisible();
    await expect(card.getByRole("button", { name: "Ekspor" })).toBeEnabled();
    await expect(page).toHaveURL(scope.href);
  });
}
