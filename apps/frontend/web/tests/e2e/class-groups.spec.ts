import { expect, test } from "@playwright/test";

import { pickDate } from "../pick-date";
import { openSchoolHome, pick } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test("class group setup and homeroom history at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/institution/structure?lens=kelola&unit=" + unit);
    const press = async (name: string) => {
      const target = page.getByRole("button", { name, exact: true });
      await expect(target).toBeEnabled();
      await target.focus();
      await page.keyboard.press("Enter");
    };
    await expect(page.getByText("Wali kelas belum ditetapkan").first()).toBeVisible();
    await press("Tambah rombel");
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("Nama rombel").fill(" 4a ");
    await dialog.getByRole("combobox", { name: "Tingkat", exact: true }).press("Enter");
    await page.getByRole("option").first().press("Enter");
    await pick(dialog, "Wali kelas", "Rina");
    await press("Simpan");
    await expect(dialog.getByRole("alert")).toContainText("sudah dipakai");
    await dialog.getByLabel("Nama rombel").fill("4C");
    await press("Simpan");
    await page.getByRole("button", { name: /^4C/ }).press("Enter");
    await expect(dialog.getByRole("list").getByText("Rina", { exact: true })).toBeVisible();
    await pick(dialog, "Wali kelas", "Dedi");
    await pickDate(dialog, "Berlaku mulai", "2027-02-01");
    await press("Tetapkan wali kelas");
    await expect(dialog.getByRole("list").getByText("Dedi", { exact: true })).toBeVisible();
    await expect(dialog.getByRole("list").getByText("Rina", { exact: true })).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
      width,
    );
  });
}
