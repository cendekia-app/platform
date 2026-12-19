import { expect, test } from "@playwright/test";

test("switching the class keeps the choice in the URL and narrows the deposit list", async ({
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
  await page
    .getByRole("button", { name: "Tabungan", exact: true })
    .filter({ visible: true })
    .click();
  await expect(page).toHaveURL(/\/finance\/savings\?unit=/);

  const select = page.getByRole("combobox", { name: "Pilih kelas" });
  await expect(select).toBeVisible();
  await expect(page.getByRole("cell", { name: "4A", exact: true }).first()).toBeVisible();

  await select.click();
  await page.getByRole("option", { name: /Kelas 4B/ }).click();
  await expect(page).toHaveURL(/kelas=demo-class-4b/);
  await expect(select).toContainText("Kelas 4B");
  await expect(page.getByRole("cell", { name: "4B", exact: true }).first()).toBeVisible();
  await expect(page.getByRole("cell", { name: "4A", exact: true })).toHaveCount(0);

  // A shared link opens the same class, and an unknown id falls back to the default.
  await page.reload();
  await expect(page.getByRole("combobox", { name: "Pilih kelas" })).toContainText("Kelas 4B");
  await page.goto(page.url().replace(/kelas=[^&]+/, "kelas=unknown"));
  await expect(page.getByRole("combobox", { name: "Pilih kelas" })).toContainText("Semua kelas");
});
