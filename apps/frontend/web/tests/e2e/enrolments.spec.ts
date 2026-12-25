import { expect, test } from "@playwright/test";

import { pickDate } from "../pick-date";
import { openSchoolHome, pick } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test("class list and enrolment by keyboard at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/people-data/enrolments?lens=kelola&unit=" + unit);
    const add = page.getByRole("button", { name: "Tambahkan murid" });
    const dialog = page.getByRole("dialog");
    const fit = async () =>
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
        width,
      );
    const choose = async () => {
      await add.press("Enter");
      await pick(dialog, "Rombel", "4A");
      const input = dialog.getByRole("searchbox");
      await input.fill("contoh");
      await input.press("Enter");
      await dialog.getByRole("radio", { name: /Murid Contoh/ }).press("Space");
      await fit();
      await dialog.getByRole("button", { name: "Simpan" }).press("Enter");
    };
    await choose();
    await expect(add).toBeFocused();
    await expect(page.getByText("Murid sudah masuk daftar kelas.")).toBeVisible();
    await fit();
    await choose();
    await expect(dialog.getByRole("alert")).toContainText("sudah terdaftar");
    await expect(dialog.getByRole("radio")).toBeChecked();
    await page.keyboard.press("Escape");
    await expect(add).toBeFocused();
    const before = page.url();
    await page.getByRole("textbox", { name: "Nama, NIS, atau NISN" }).fill("contoh");
    await expect(
      page.getByRole("main").getByRole("listitem").filter({ hasText: "4A" }),
    ).toHaveCount(1);
    const move = page.getByRole("button", { name: /^Murid Contoh/ });
    const send = async (date: string) => {
      await pickDate(dialog, "Berlaku mulai", date);
      await dialog.getByRole("button", { name: "Pindah rombel" }).press("Enter");
    };
    await move.press("Enter");
    await pick(dialog, "Rombel tujuan", "5A");
    await send("2027-01-04");
    await expect(dialog.getByRole("alert")).toContainText("setelah penempatan terakhir");
    await fit();
    await send("2027-02-10");
    await expect(page.getByText("Murid sudah pindah rombel.")).toBeVisible();
    await expect(move).toBeFocused();
    await expect(
      page.getByRole("main").getByRole("listitem").filter({ hasText: "5A" }),
    ).toHaveCount(1);
    await pick(page, "Rombel", "4B");
    await expect(page.getByText("Tidak ada murid yang cocok.")).toBeVisible();
    expect(page.url() === before).toBe(true);
    await fit();
  });
}
