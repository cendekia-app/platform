import { expect, test, type Locator, type Page } from "@playwright/test";

import { selectSchool } from "./workspace-helpers";

async function openDeposit(page: Page, width: number, theme: string) {
  await page.setViewportSize({ width, height: 900 });
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.addInitScript((value) => localStorage.setItem("cendekia-theme", value), theme);
  await page.goto("/");
  await selectSchool(page);
  if (width < 1024) await page.getByRole("button", { name: "Buka menu" }).click();
  await page
    .getByRole("button", { name: "Tabungan", exact: true })
    .filter({ visible: true })
    .click();
  await expect(page).toHaveURL(/\/finance\/savings\?unit=/);
  await page.evaluate(() => document.fonts.ready);
  return {
    add: page.getByRole("button", { name: "Tambah murid" }),
    submit: page.getByRole("button", { name: "Catat setoran" }),
  };
}

async function assertActionFits(action: Locator) {
  await expect(action).toBeVisible();
  const geometry = await action.evaluate((button) => {
    const form = button.closest("form")!.getBoundingClientRect();
    const box = button.getBoundingClientRect();
    const range = document.createRange();
    range.selectNodeContents(button);
    return {
      insideForm: box.left >= form.left - 1 && box.right <= form.right + 1,
      insideViewport: box.left >= 0 && box.right <= document.documentElement.clientWidth + 1,
      contentFits: Array.from(range.getClientRects()).every(
        (rect) =>
          rect.left >= box.left - 1 &&
          rect.right <= box.right + 1 &&
          rect.top >= box.top - 1 &&
          rect.bottom <= box.bottom + 1,
      ),
      pageFits: document.documentElement.scrollWidth === document.documentElement.clientWidth,
    };
  });
  expect(geometry).toEqual({
    insideForm: true,
    insideViewport: true,
    contentFits: true,
    pageFits: true,
  });
}

async function setTextSize(page: Page, size: "100%" | "200%") {
  await page.evaluate((value) => {
    document.documentElement.style.fontSize = value;
  }, size);
  await expect(page.locator("html")).toHaveCSS("font-size", size === "200%" ? "32px" : "16px");
}

for (const width of [320, 390, 768, 1024, 1440]) {
  for (const theme of ["light", "dark"]) {
    test(`UX-006: class deposit actions fit at ${width}px in ${theme} with larger text`, async ({
      page,
    }) => {
      const { add, submit } = await openDeposit(page, width, theme);
      await setTextSize(page, "100%");
      await Promise.all([assertActionFits(add), assertActionFits(submit)]);
      await setTextSize(page, "200%");
      await Promise.all([assertActionFits(add), assertActionFits(submit)]);
    });
  }
}

test("UX-006: class deposit actions keep their touch and keyboard order at 200%", async ({
  page,
  isMobile,
}) => {
  const { add, submit } = await openDeposit(page, 320, "dark");
  const url = page.url();
  await setTextSize(page, "200%");
  await assertActionFits(add);
  const account = page.getByLabel("Nama murid", { exact: true });
  const amount = page.getByLabel("Nominal", { exact: true });
  await account.first().focus();
  await page.keyboard.press("Tab");
  await expect(amount.first()).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(add).toBeFocused();

  if (isMobile) await add.tap();
  else await page.keyboard.press("Space");

  const rows = page.getByLabel(/^Nama murid, baris \d+$/);
  const amounts = page.getByLabel(/^Nominal, baris \d+$/);
  await expect(rows).toHaveCount(2);
  await expect(rows.first()).toHaveAccessibleName("Nama murid, baris 1");
  await expect(rows.last()).toHaveAccessibleName("Nama murid, baris 2");
  await expect(rows.last()).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(amounts.last()).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(add).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(submit).toBeFocused();
  await expect(submit).toBeInViewport({ ratio: 1 });
  // The blank rows fail validation. Keep #636's linked explanation without making a deposit.
  await page.keyboard.press("Enter");
  await expect(rows.first()).toHaveAccessibleDescription("Pilih murid dari daftar.");
  await expect(page).toHaveURL(url);
});

for (const width of [360, 1280]) {
  test(`#727: adding a collective deposit row focuses the new account at ${width}px`, async ({
    page,
  }) => {
    const { add, submit } = await openDeposit(page, width, "light");
    let depositsPosted = 0;
    await page.route("**/savings/deposits/collective", (route) => {
      depositsPosted += 1;
      return route.abort();
    });

    await page.getByLabel("Nominal", { exact: true }).fill("15000");
    await add.focus();
    await page.keyboard.press("Space");

    const rows = page.getByLabel(/^Nama murid, baris \d+$/);
    const amounts = page.getByLabel(/^Nominal, baris \d+$/);
    await expect(rows).toHaveCount(2);
    await expect(rows.last()).toBeFocused();
    await expect(amounts.first()).toHaveValue("15000");
    await page.keyboard.press("Tab");
    await expect(amounts.last()).toBeFocused();
    await page.keyboard.press("Tab");
    await expect(add).toBeFocused();
    await page.keyboard.press("Tab");
    await expect(submit).toBeFocused();
    expect(depositsPosted).toBe(0);
  });
}
