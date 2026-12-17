import { readFile } from "node:fs/promises";

import { expect, test } from "@playwright/test";

test("exports only the matching accounts from the unit after clearing an empty search", async ({
  page,
  isMobile,
}) => {
  await page.goto("/");
  await page
    .getByRole("button", { name: /Semua lembaga/ })
    .filter({ visible: true })
    .first()
    .click();
  await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
  await expect(page).toHaveURL(/unit=/);

  if (isMobile) await page.getByRole("button", { name: "Buka menu" }).click();
  await page.getByRole("button", { name: "Tabungan" }).filter({ visible: true }).first().click();
  await expect(page).toHaveURL(/\/finance\/savings/);

  const table = page.getByRole("table", { name: "Rekening" });
  const bodyRows = table.locator("tbody tr");
  await expect(bodyRows.nth(1)).toBeVisible();
  const selected = await bodyRows.first().getByRole("cell").allTextContents();
  const [student, nis, classGroup] = selected;
  expect(student).toBeTruthy();
  expect(nis).toBeTruthy();
  expect(classGroup).toBeTruthy();

  const search = page.getByRole("textbox", { name: "Cari nama atau NIS" });
  const exportButton = page.getByRole("button", { name: "Ekspor" });
  await search.fill("unknown-fixture");
  await expect(page.getByText("Tidak ada yang cocok")).toBeVisible();
  await expect(exportButton).toHaveCount(0);

  await page.getByRole("button", { name: "Hapus semua filter" }).click();
  await expect(exportButton).toBeEnabled();
  await search.fill(nis!);
  await expect(bodyRows).toHaveCount(1);
  await expect(bodyRows.first()).toContainText(student!);

  await exportButton.click();
  const menu = page.getByRole("menu");
  await expect(menu.getByText("Tampilan ini", { exact: true })).toBeVisible();
  await expect(menu.getByText("Semua data", { exact: true })).toBeVisible();
  const downloaded = page.waitForEvent("download");
  await menu.getByRole("menuitem", { name: /^CSV/ }).first().click();
  const csv = await downloaded;
  expect(csv.suggestedFilename()).toMatch(/\.csv$/);
  expect(await readFile(await csv.path(), "utf8")).toBe(
    "\uFEFFMurid,NIS,Rombel\r\n" + selected.join(","),
  );

  await page
    .getByRole("button", { name: /sekarang SD Bina Bangsa/ })
    .filter({ visible: true })
    .first()
    .click();
  await page.getByRole("menuitemradio", { name: "SMP Bina Bangsa" }).click();
  await expect(
    page
      .getByRole("button", { name: /sekarang SMP Bina Bangsa/ })
      .filter({ visible: true })
      .first(),
  ).toBeVisible();
  await search.fill(nis!);
  await expect(page.getByText("Tidak ada yang cocok")).toBeVisible();
  await expect(exportButton).toHaveCount(0);

  await page.getByRole("button", { name: "Hapus semua filter" }).click();
  await expect(bodyRows.nth(1)).toBeVisible();
  await expect(exportButton).toBeEnabled();
});
