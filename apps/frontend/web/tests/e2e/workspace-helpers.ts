import { expect, type Page } from "@playwright/test";

export async function selectSchool(page: Page) {
  await page
    .getByRole("button", { name: /Semua lembaga/ })
    .filter({ visible: true })
    .first()
    .click();
  await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
}

export async function openSavings(page: Page, isMobile: boolean) {
  await selectSchool(page);
  await expect(page).toHaveURL(/unit=/);
  if (isMobile) await page.getByRole("button", { name: "Buka menu" }).click();
  await page.getByRole("button", { name: "Tabungan" }).filter({ visible: true }).first().click();
  await expect(page).toHaveURL(/\/finance\/savings/);
}

export async function openSchoolHome(page: Page) {
  await page.goto("/");
  await selectSchool(page);
  await expect(page).toHaveURL(/unit=/);
  const unit = new URL(page.url()).searchParams.get("unit");
  if (!unit) throw new Error("Expected the selected synthetic unit");
  return unit;
}

export async function setTextLayout(page: Page, text: number, rtl: boolean) {
  await page.locator("html").evaluate(
    (root, settings) => {
      root.style.fontSize = `${settings.text}%`;
      if (settings.rtl) root.setAttribute("dir", "rtl");
    },
    { text, rtl },
  );
}
