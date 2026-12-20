import { expect, test } from "@playwright/test";

import { openSavings, openSchoolHome } from "./workspace-helpers";

test("open the inbox from the bell and follow a task", async ({ page, isMobile }) => {
  await page.goto("/");
  await openSavings(page, isMobile);
  await page
    .getByRole("button", { name: /^Notifikasi/ })
    .first()
    .click();
  await page.getByRole("link", { name: "Lihat semua notifikasi" }).click();
  await expect(page).toHaveURL(/\/notifications/);
  await page
    .getByRole("button", { name: /Buka tugas/ })
    .first()
    .click();
  await expect(page).toHaveURL(/\/tasks/);
});

test("confirm a failed delivery retry and keep the original", async ({ page }) => {
  const unit = await openSchoolHome(page);
  await page.goto("/deliveries?unit=" + unit);
  const retry = page.getByRole("button", { name: "Kirim ulang" });
  await retry.click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Kirim ulang" }).click();
  await expect(page.getByText("Dalam antrean", { exact: true })).toBeVisible();
  await expect(page.getByText("Gagal", { exact: true })).toBeVisible();
  await expect(retry).toHaveCount(1);
});
