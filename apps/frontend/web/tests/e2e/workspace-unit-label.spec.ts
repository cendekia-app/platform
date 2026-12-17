import { expect, test } from "@playwright/test";

test("the current unit stays named when switching by keyboard at 360px", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 900 });
  await page.goto("/");
  const menuButton = (unit: string) =>
    page.getByRole("button", { name: new RegExp(unit), exact: false });
  const overview = menuButton("Semua lembaga").filter({ visible: true }).first();
  await overview.focus();
  await page.keyboard.press("Enter");
  const sd = page.getByRole("menuitemradio", { name: "SD Bina Bangsa", exact: true });
  await sd.focus();
  await page.keyboard.press("Enter");

  const current = menuButton("SD Bina Bangsa");
  await expect(current).toHaveAccessibleName(/SD Bina Bangsa/);
  await expect(current).toBeInViewport({ ratio: 1 });
  const label = current.getByText("SD Bina Bangsa", { exact: true });
  await expect(label).toBeVisible();
  expect(
    await label.evaluate((node) => {
      const box = node.getBoundingClientRect();
      const range = document.createRange();
      range.selectNodeContents(node);
      return Array.from(range.getClientRects()).every(
        (rect) => rect.left >= box.left - 1 && rect.right <= box.right + 1,
      );
    }),
  ).toBe(true);
  const sdUrl = page.url();
  await current.focus();
  await page.keyboard.press("Enter");
  await expect(sd).toHaveAttribute("aria-checked", "true");
  const smp = page.getByRole("menuitemradio", { name: "SMP Bina Bangsa", exact: true });
  await smp.focus();
  await page.keyboard.press("Enter");
  await expect(menuButton("SMP Bina Bangsa")).toHaveAccessibleName(/SMP Bina Bangsa/);
  await expect.poll(() => page.url()).not.toBe(sdUrl);
  await expect(page).toHaveURL(/unit=/);
});
