import { expect, test } from "@playwright/test";

for (const path of ["/finance/savings", "/savings/accounts"]) {
  test(`pagination preserves keyboard focus at both ends at 360px and 200% on ${path}`, async ({
    page,
  }) => {
    await page.setViewportSize({ width: 360, height: 900 });
    await page.goto("/");
    await page
      .getByRole("button", { name: /Semua lembaga/ })
      .filter({ visible: true })
      .first()
      .click();
    await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
    await expect(page).toHaveURL(/unit=/);
    const savings = new URL(path, page.url());
    savings.search = new URL(page.url()).search;
    savings.searchParams.set("lens", "kelola");
    await page.goto(savings.href);
    await page.locator("html").evaluate((root) => {
      root.style.fontSize = "200%";
    });

    const previous = page.getByRole("button", { name: "Sebelumnya", exact: true });
    const next = page.getByRole("button", { name: "Berikutnya", exact: true });
    const first = page.getByRole("button", { name: "Halaman 1", exact: true });
    const last = page.getByRole("button", { name: /^Halaman \d+$/ }).last();
    await page.getByRole("button", { name: "Halaman 2", exact: true }).click();
    await previous.focus();
    await page.keyboard.press("Enter");

    await expect(first).toHaveAttribute("aria-current", "page");
    await expect(previous).toBeFocused();
    await expect(previous).toBeDisabled();
    await page.keyboard.press("Space");
    await page.keyboard.press("Enter");
    await expect(first).toHaveAttribute("aria-current", "page");
    await expect(previous).toBeFocused();
    await page.keyboard.press("Tab");
    await expect(first).toBeFocused();
    await page.keyboard.press("Shift+Tab");
    await expect(previous).not.toBeFocused();

    await last.click();
    await previous.click();
    await next.focus();
    await page.keyboard.press("Space");

    await expect(last).toHaveAttribute("aria-current", "page");
    await expect(next).toBeFocused();
    await expect(next).toBeDisabled();
    await page.keyboard.press("Enter");
    await page.keyboard.press("Space");
    await expect(last).toHaveAttribute("aria-current", "page");
    await expect(next).toBeFocused();
    await page.keyboard.press("Shift+Tab");
    await expect(last).toBeFocused();
    await page.keyboard.press("Tab");
    await expect(next).not.toBeFocused();
  });
}
