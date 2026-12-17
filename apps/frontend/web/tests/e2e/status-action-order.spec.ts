import { expect, test } from "@playwright/test";

test("UX-004: phone 404 actions follow their visual order when tabbing", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/tidak-ada");

  const status = page.getByRole("region", { name: "Halaman tidak ditemukan" });
  const heading = status.getByRole("heading", { level: 1 });
  const back = status.getByRole("button", { name: "Kembali" });
  const home = status.getByRole("link", { name: "Ke Beranda" });

  await expect(heading).toBeFocused();
  await expect(back).toBeVisible();
  await expect(home).toBeVisible();

  const backRect = await back.boundingBox();
  const homeRect = await home.boundingBox();
  expect(backRect).not.toBeNull();
  expect(homeRect).not.toBeNull();
  if (backRect && homeRect) expect(backRect.y + backRect.height).toBeLessThan(homeRect.y);

  await page.keyboard.press("Tab");
  await expect(back).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(home).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL((url) => url.pathname === "/");
});
