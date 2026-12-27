import { expect, test, type Page } from "@playwright/test";

import { openSchoolHome, pick } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test(
    "a school announcement is written, published and withdrawn at " + width,
    async ({ page, context }) => {
      await context.grantPermissions(["clipboard-read", "clipboard-write"]);
      await page.setViewportSize({ width, height: 900 });
      const unit = await openSchoolHome(page);
      const main = page.getByRole("main");
      const dialog = page.getByRole("dialog");
      await page.goto(`/messaging/announcements?unit=${unit}`);
      await expect(main.getByText("Pembagian rapor semester 1")).toBeVisible();
      await shoot(page, "1-daftar-" + width);
      await fits(page, width);

      await button(page, "Tulis pengumuman").click();
      await dialog.getByRole("button", { name: "Simpan draf" }).click();
      await expect(dialog.getByText("Wajib diisi.").first()).toBeVisible();
      await dialog.getByRole("radio", { name: /Satu kelas/ }).click();
      await pick(dialog, "Kelas", "4B");
      await dialog.getByRole("textbox", { name: "Judul" }).fill("Latihan pentas seni");
      await dialog
        .getByRole("textbox", { name: "Isi" })
        .fill("Latihan hari Kamis pukul 13.00 di aula.\n\nMurid membawa bekal.");
      await shoot(page, "2-tulis-" + width);
      await dialog.getByRole("button", { name: "Simpan draf" }).click();
      await expect(dialog.getByRole("heading", { name: "Latihan pentas seni" })).toBeVisible();
      await shoot(page, "3-draf-" + width);
      await dialog.getByRole("button", { name: "Terbitkan" }).click();
      await expect(page.getByRole("alertdialog")).toContainText("wali kelas 4B");
      await shoot(page, "4-terbitkan-" + width);
      await page.getByRole("alertdialog").getByRole("button", { name: "Terbitkan" }).click();
      await dialog.getByRole("button", { name: "Salin teks" }).click();
      await expect(page.getByText("Teks disalin")).toBeVisible();
      expect(await page.evaluate(() => navigator.clipboard.readText())).toContain(
        "*Latihan pentas seni*\n\nLatihan hari Kamis",
      );
      await shoot(page, "5-terbit-" + width);
      await fits(page, width);

      await dialog.getByRole("button", { name: "Tarik pengumuman" }).click();
      await dialog.getByRole("textbox", { name: "Alasan" }).fill("Jadwal latihan berubah");
      await shoot(page, "6-tarik-" + width);
      await dialog.getByRole("button", { name: "Tarik pengumuman" }).click();
      await expect(main.getByText("Latihan pentas seni")).toHaveCount(0);
      await main.getByRole("tab", { name: "Ditarik" }).click();
      await main.getByText("Latihan pentas seni").click();
      await expect(dialog.getByText("Jadwal latihan berubah")).toBeVisible();
      await shoot(page, "7-ditarik-" + width);
    },
  );
}

const button = (page: Page, name: string) =>
  page.getByRole("button", { name }).filter({ visible: true }).first();

async function shoot(page: Page, name: string) {
  const dir = process.env.SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({ path: `${dir}/pengumuman-${name}.png` });
}

async function fits(page: Page, width: number) {
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
}
