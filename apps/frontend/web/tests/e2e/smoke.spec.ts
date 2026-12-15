import { expect, test } from "@playwright/test";

test("home page loads and, inside a unit, the Tabungan system opens on its class deposits page", async ({
  page,
  isMobile,
}) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  // The demo superadmin opens Tabungan inside a unit, not in the yayasan view, as in the prototype.
  await page
    .getByRole("button", { name: /Semua lembaga/ })
    .filter({ visible: true })
    .first()
    .click();
  await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
  await expect(page).toHaveURL(/unit=/);
  if (isMobile) await page.getByRole("button", { name: "Buka menu" }).click();
  // Picking a system opens its first page, as in the prototype; on a phone the menu closes behind it.
  await page.getByRole("button", { name: "Tabungan" }).filter({ visible: true }).first().click();
  await expect(page).toHaveURL(/\/finance\/savings/);
  if (!isMobile)
    await expect(page.getByRole("link", { name: "Setoran Kelas" })).toHaveAttribute(
      "aria-current",
      "page",
    );
});
