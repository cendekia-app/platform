import { expect, test, type Page } from "@playwright/test";

import { pickDate } from "../pick-date";
import { openSchoolHome, pick } from "./workspace-helpers";

async function shoot(page: Page, name: string) {
  if (!process.env.SHOTS) return;
  await page.waitForTimeout(1000);
  await page.screenshot({ path: `${process.env.SHOTS}/${name}.png` });
}

for (const width of [360, 1280]) {
  test("class list and enrolment by keyboard at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/people-data/enrolments?lens=kelola&unit=" + unit);
    await pick(page.getByRole("main"), "Semester", "2026/2027 · Semester 2");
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

for (const width of [360, 1280]) {
  test("semester 2 takes over the classes of semester 1 at " + width, async ({ page }) => {
    await page.clock.install({ time: new Date("2027-01-05T08:00:00+07:00") });
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/people-data/enrolments?unit=" + unit);
    const main = page.getByRole("main");
    const dialog = page.getByRole("dialog");
    await pick(main, "Semester", "2026/2027 · Semester 1");
    await expect(main.getByRole("button", { name: "Lanjutkan dari semester 1" })).toHaveCount(0);
    await main.getByRole("button", { name: "Tambahkan murid" }).click();
    await pick(dialog, "Rombel", "4A");
    await dialog.getByRole("searchbox").fill("contoh");
    await dialog.getByRole("searchbox").press("Enter");
    await dialog.getByRole("radio", { name: /Murid Contoh/ }).click();
    await dialog.getByRole("button", { name: "Simpan" }).click();
    await expect(main.getByRole("listitem").filter({ hasText: "Murid Contoh" })).toHaveCount(1);
    await expect(dialog).toHaveCount(0); // a closing dialog takes the focus back and would shut the next list

    await pick(main, "Semester", "2026/2027 · Semester 2");
    await expect(main.getByText("Murid Contoh")).toHaveCount(0);
    await shoot(page, `semester-2-${width}`);
    const carry = main.getByRole("button", { name: "Lanjutkan dari semester 1" });
    const ask = page.getByRole("alertdialog");
    await carry.click();
    await shoot(page, `semester-2-tanya-${width}`);
    await ask.getByRole("button", { name: "Lanjutkan dari semester 1" }).click();
    await expect(page.getByText("1 murid masuk semester 2")).toBeVisible();
    await expect(main.getByRole("listitem").filter({ hasText: "Murid Contoh" })).toContainText(
      "4A",
    );

    await carry.click();
    await ask.getByRole("button", { name: "Lanjutkan dari semester 1" }).click();
    await expect(page.getByText("Semua murid sudah ada di semester 2")).toBeVisible();
  });
}
