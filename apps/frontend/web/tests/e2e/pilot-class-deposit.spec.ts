import { expect, test } from "@playwright/test";

test("wali kelas goes from the class roll to a recorded deposit and on to the handover", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto("/");
  await page
    .getByRole("button", { name: /Semua lembaga/ })
    .filter({ visible: true })
    .first()
    .click();
  await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
  await page.goto(page.url().replace(/\/[^/?]*\?/, "/class-savings/balances?"));

  await expect(page.getByRole("textbox", { name: "Cari nama atau kelas" })).toBeVisible();
  await page.goto(page.url().replace("/class-savings/balances", "/finance/savings"));
  await expect(page).toHaveURL(/\/finance\/savings\?unit=/);

  const account = page.getByLabel("Nama murid", { exact: true });
  await expect(account).toHaveAttribute("list", /.+/);
  const list = await account.getAttribute("list");
  const first = page.locator(`[id="${list}"] option`).first();
  await account.fill((await first.getAttribute("value")) ?? "");
  await page.getByLabel("Nominal", { exact: true }).fill("10000");
  await page.getByRole("button", { name: "Catat setoran" }).click();
  await expect(page.getByText("Setoran 1 murid tercatat")).toBeVisible();

  // The header and an empty queue both link to closing.
  await page.goto(page.url().replace("/finance/savings", "/savings/handovers"));
  await page.getByRole("link", { name: "Lanjut ke Tutup Buku" }).first().click();
  await expect(page).toHaveURL(/\/savings\/closing\?unit=/);
});
