import { expect, test } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

test("the sidebar highlights the actual savings screen on a mixed-case deep link", async ({
  page,
  isMobile,
}) => {
  await page.setViewportSize({ width: isMobile ? 320 : 1280, height: 860 });
  const unit = await openSchoolHome(page);
  const address = `/Finance/Savings?unit=${encodeURIComponent(unit)}&lens=kelola#account-list`;
  await page.goto(address);
  const main = page.getByRole("main");
  await expect(
    main.getByRole("heading", { level: 1, name: "Setoran Kelas", exact: true }),
  ).toBeVisible();
  await expect(main.getByLabel("Nominal", { exact: true })).toBeVisible();
  if (isMobile) {
    await page.getByRole("button", { name: "Buka menu", exact: true }).press("Enter");
  }
  const navigation = isMobile
    ? page.getByRole("dialog", { name: "Menu", exact: true })
    : page.getByRole("complementary").filter({ visible: true });
  const link = navigation.getByRole("link", { name: /^Setoran Kelas\b/i });
  await expect(link).toHaveAttribute("aria-current", "page");
  await expect(navigation.locator('a[aria-current="page"]')).toHaveCount(1);
  const href = new URL((await link.getAttribute("href"))!, page.url());
  expect(href.pathname).toBe("/finance/savings");
  expect(href.searchParams.get("unit")).toBe(unit);
  expect(href.searchParams.get("lens")).toBe("kelola");
  await expect(page).toHaveURL(
    (url) => url.pathname === "/Finance/Savings" && url.hash === "#account-list",
  );

  if (isMobile) {
    await page.keyboard.press("Escape");
  } else {
    await page.getByRole("button", { name: "Ciutkan sidebar", exact: true }).click();
    await expect(link).toHaveAttribute("aria-current", "page");
    await expect(navigation.locator('a[aria-current="page"]')).toHaveCount(1);
  }
});
