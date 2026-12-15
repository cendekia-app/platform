import { expect, test, type Locator, type Page } from "@playwright/test";

async function openDeposit(page: Page, width: number, theme: string) {
  await page.setViewportSize({ width, height: 900 });
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.addInitScript((value) => localStorage.setItem("cendekia-theme", value), theme);
  await page.goto("/");
  await page
    .getByRole("button", { name: /Semua lembaga/ })
    .filter({ visible: true })
    .first()
    .click();
  await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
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
  const account = page.getByLabel("ID rekening murid", { exact: true });
  const amount = page.getByLabel("Nominal", { exact: true });
  await account.first().focus();
  await page.keyboard.press("Tab");
  await expect(amount.first()).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(add).toBeFocused();

  if (isMobile) await add.tap();
  else await page.keyboard.press("Space");

  const firstAccount = page.getByLabel("ID rekening murid, baris 1", { exact: true });
  const firstAmount = page.getByLabel("Nominal, baris 1", { exact: true });
  const secondAccount = page.getByLabel("ID rekening murid, baris 2", { exact: true });
  const secondAmount = page.getByLabel("Nominal, baris 2", { exact: true });
  await Promise.all(
    [firstAccount, firstAmount, secondAccount, secondAmount].map(async (field) => {
      await expect(field).toHaveCount(1);
      const labelFits = await field.evaluate((input: HTMLInputElement) => {
        const label = input.labels?.[0];
        const form = input.closest("form");
        if (!form || !label) return false;
        const formBox = form.getBoundingClientRect();
        const range = document.createRange();
        range.selectNodeContents(label);
        const rects = Array.from(range.getClientRects());
        return (
          rects.length > 0 &&
          rects.every((rect) => rect.left >= formBox.left - 1 && rect.right <= formBox.right + 1)
        );
      });
      expect(labelFits).toBe(true);
    }),
  );
  await expect(account).toHaveCount(0);
  await expect(amount).toHaveCount(0);
  await Promise.all([assertActionFits(add), assertActionFits(submit)]);
  await expect(add).toBeFocused();
  await page.keyboard.press("Shift+Tab");
  await expect(secondAmount).toBeFocused();
  await page.keyboard.press("Shift+Tab");
  await expect(secondAccount).toBeFocused();
  await page.keyboard.press("Shift+Tab");
  await expect(firstAmount).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(secondAccount).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(secondAmount).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(add).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(submit).toBeFocused();
  await expect(submit).toBeInViewport({ ratio: 1 });
  // The blank rows fail validation. Keep #636's linked explanation without making a deposit.
  await page.keyboard.press("Enter");
  await expect(firstAccount).toHaveAccessibleDescription("Masukkan ID rekening murid yang valid.");
  await expect(page).toHaveURL(url);
});
