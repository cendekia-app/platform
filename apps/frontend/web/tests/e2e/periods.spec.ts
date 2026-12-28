import { expect, test } from "@playwright/test";

import { pickDate } from "../pick-date";
import { openSchoolHome } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test("calendar setup at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/institution/periods?lens=kelola&unit=" + unit);
    const button = (name: string) => page.getByRole("button", { name, exact: true });
    async function press(name: string) {
      const target = button(name);
      await expect(target).toBeEnabled();
      await target.focus();
      await expect(target).toBeFocused();
      await page.keyboard.press("Enter");
    }
    await press("Isi tingkat bawaan");
    await expect(button("Arsipkan 6")).toBeVisible();
    await press("Arsipkan 6");
    await press("Ya, arsipkan");
    await expect(page.getByRole("dialog").getByText(/Tingkat ini masih dipakai/)).toBeVisible();
    await press("Batal");
    // The closing dialog hands focus back; moving on earlier would lose it.
    await expect(button("Arsipkan 6")).toBeFocused();
    await press("Tambah tahun ajaran");
    await page.getByLabel("Nama tahun ajaran").fill("2026/2027");
    const dates = page
      .getByRole("dialog")
      .getByRole("button", { name: /^Tanggal (mulai|selesai)$/ });
    for (const [i, date] of [
      "2026-07-01",
      "2027-06-30",
      "2026-07-01",
      "2026-12-31",
      "2027-01-01",
      "2027-06-30",
    ].entries())
      await pickDate(page, dates.nth(i), date);
    await page.getByLabel("Nama tahun ajaran").fill("2026/2028");
    await press("Simpan");
    await expect(page.getByText(/Gunakan dua tahun berurutan/)).toBeVisible();
    await page.getByLabel("Nama tahun ajaran").fill("2026/2027");
    await press("Simpan");
    await expect(page.getByText("Direncanakan")).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
      width,
    );
    await press("Aktifkan 2026/2027");
    await press("Ya, aktifkan");
    await expect(page.getByRole("heading", { name: "2026/2027 Aktif" })).toBeVisible();
  });
}
