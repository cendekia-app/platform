import { expect, test } from "@playwright/test";

test("pagination preserves keyboard focus at both ends without an extra tab stop", async ({
  page,
}) => {
  await page.goto("/");
  await page
    .getByRole("button", { name: /Semua lembaga/ })
    .filter({ visible: true })
    .first()
    .click();
  await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
  await expect(page).toHaveURL(/unit=/);
  const savings = new URL("/finance/savings", page.url());
  savings.search = new URL(page.url()).search;
  await page.goto(savings.href);
  await expect(page.getByRole("table", { name: "Rekening" })).toBeVisible();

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
