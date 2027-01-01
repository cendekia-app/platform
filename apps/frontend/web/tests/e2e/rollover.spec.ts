import { expect, test, type Page } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test("the operator prepares the next school year at " + width, async ({ page }) => {
    test.setTimeout(90_000);
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto(`/people-data/promotion?unit=${unit}`);
    const main = page.getByRole("main");
    const sheet = page.getByRole("dialog");
    await expect(main.getByText("Siapkan tahun ajaran 2027/2028")).toBeVisible();
    await shoot(page, "mulai-" + width);
    await main.getByRole("button", { name: "Siapkan kenaikan kelas" }).click();

    // Two classes that finish school and one pupil without a class are left to decide.
    await expect(main.getByText("17 murid belum diputuskan")).toBeVisible();
    const submit = main.getByRole("button", { name: "Ajukan ke kepala sekolah" });
    await expect(submit.filter({ visible: true })).toBeDisabled();
    await shoot(page, "draf-" + width);
    await fits(page, width);

    for (const name of ["6A", "6B"]) {
      await main.getByRole("button", { name: new RegExp("^" + name) }).click();
      if (name === "6A") await shoot(page, "rombel-" + width);
      await sheet.getByRole("button", { name: "Putuskan semua" }).click();
      await sheet.getByRole("button", { name: "Simpan keputusan" }).click();
      await expect(sheet.getByText("Wajib diisi.").first()).toBeVisible();
      await sheet.getByRole("button", { name: /Tanggal lulus/ }).click();
      const today = page.locator('button[aria-current="date"]');
      await expect(today).toBeEnabled();
      await today.click();
      await sheet.getByRole("textbox", { name: "Nomor surat keputusan" }).fill("SK 421.2/015/2027");
      if (name === "6A") await shoot(page, "lulus-" + width);
      await sheet.getByRole("button", { name: "Simpan keputusan" }).click();
      await expect(sheet.getByText("8 lulus")).toBeVisible();
      await page.keyboard.press("Escape");
      await expect(sheet).toHaveCount(0);
    }

    // One pupil stays in the same grade, with the school's reason and letter.
    await main.getByRole("button", { name: /^4A/ }).click();
    await sheet.getByRole("listitem").nth(1).getByRole("button").click();
    await sheet.getByRole("radio", { name: "Tinggal kelas" }).click();
    await expect(sheet.getByRole("combobox", { name: "Rombel tujuan" })).toHaveText("4A");
    await sheet.getByRole("combobox", { name: "Alasan" }).click();
    await page.getByRole("option", { name: "Keputusan rapat dewan guru" }).click();
    await sheet.getByRole("textbox", { name: "Nomor keputusan" }).fill("Rapat 12/2027");
    await shoot(page, "tinggal-" + width);
    await sheet.getByRole("button", { name: "Simpan keputusan" }).click();
    await expect(sheet.getByText("8 naik, 1 tinggal")).toBeVisible();
    await page.keyboard.press("Escape");

    await main.getByRole("button", { name: /^Belum punya rombel/ }).click();
    await sheet.getByRole("listitem").getByRole("button").click();
    await sheet.getByRole("button", { name: "Simpan keputusan" }).click();
    await expect(sheet.getByText("Pilih rombel tujuan.")).toBeVisible();
    await sheet.getByRole("combobox", { name: "Rombel tujuan" }).click();
    await page.getByRole("option", { name: "5B", exact: true }).click();
    await sheet.getByRole("button", { name: "Simpan keputusan" }).click();
    await expect(sheet.getByText("Masuk 5B")).toBeVisible();
    await page.keyboard.press("Escape");

    await expect(main.getByText("Harus selesai")).toHaveCount(0);
    await shoot(page, "siap-" + width);
    await submit.filter({ visible: true }).click();
    await expect(main.getByText("Diajukan", { exact: true })).toBeVisible();
    await expect(main.getByText(/Anda ikut menyusun rencana ini/)).toBeVisible();
    await expect(main.getByRole("button", { name: "Buka tahun ajaran" })).toHaveCount(0);
    await shoot(page, "diajukan-" + width);
    await fits(page, width);

    await main.getByRole("button", { name: "Kembalikan" }).filter({ visible: true }).click();
    await page.getByRole("alertdialog").getByRole("button", { name: "Kembalikan" }).click();
    await expect(main.getByText("Draf", { exact: true })).toBeVisible();

    await main.getByRole("link", { name: "Atur rombel 2027/2028" }).click();
    await expect(page).toHaveURL(/institution\/structure.*tahun=/);
  });
}

async function fits(page: Page, width: number) {
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
}
async function shoot(page: Page, name: string) {
  const dir = process.env.SHOTS;
  if (!dir) return;
  await page.waitForTimeout(400); // the sheet has settled
  await page.screenshot({
    path: `${dir}/${name}.png`,
    style: ".tsqd-parent-container,.TanStackRouterDevtools{visibility:hidden !important}",
  });
}
