import { expect, test } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

const shots = process.env.SHOTS;

for (const width of [360, 1280]) {
  test(`hours, timetable and journal at ${width} px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 800 });
    const unit = await openSchoolHome(page);
    const shot = async (name: string) => {
      await expect(page.locator("[data-sonner-toast]")).toHaveCount(0, { timeout: 10_000 });
      if (shots) await page.screenshot({ path: `${shots}/${width}-${name}.png`, fullPage: true });
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    };
    const main = page.getByRole("main");

    // A shorter Monday to Thursday: the bell times follow the lengths.
    await page.goto(`/institution/hours?unit=${unit}`);
    await expect(main.getByRole("heading", { name: "Senin–Kamis" })).toBeVisible();
    await shot("jam");
    await main.getByRole("button", { name: "Ubah jam Senin, Selasa, Rabu, Kamis" }).click();
    const sheet = page.getByRole("dialog");
    await sheet.getByRole("button", { name: "Istirahat atau kegiatan" }).click();
    await expect(sheet.getByText("Selesai pukul 11.05")).toBeVisible();
    await shot("jam-ubah");
    await sheet.getByRole("button", { name: "Simpan" }).click();
    await expect(sheet).toHaveCount(0);
    await expect(main.getByText("10.50–11.05")).toBeVisible();

    // The week of a class: a taken teacher cannot be placed twice.
    await page.goto(`/curriculum/schedule?unit=${unit}`);
    await expect(main.getByRole("tab", { name: "Rombel" })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    if (width < 1024) await main.getByRole("tab", { name: "Senin" }).click();
    await shot("jadwal");
    // Every class on its own sheet for the wall.
    await page.evaluate(() => {
      window.print = () => undefined;
    });
    await main.getByRole("button", { name: "Cetak" }).click();
    await page.getByRole("menuitem", { name: "Semua rombel (2 lembar)" }).click();
    const sheets = page.locator(".doc-print article");
    await expect(sheets).toHaveCount(2);
    await expect(sheets.first()).toContainText("Jadwal Pelajaran 4A");
    await expect(sheets.first()).toContainText("Tahun ajaran 2026/2027");
    if (shots && width > 1000)
      await page.pdf({ path: `${shots}/jadwal.pdf`, preferCSSPageSize: true });
    await page.evaluate(() => window.dispatchEvent(new Event("afterprint")) && undefined);
    await expect(sheets).toHaveCount(0);
    await main.getByRole("button", { name: "Ubah jadwal" }).click();
    if (width < 1024) await main.getByRole("tab", { name: "Senin" }).click();
    await expect(main.getByRole("button", { name: /Mengajar di 4B/ }).first()).toBeDisabled();
    const save = main.getByRole("button", { name: "Simpan jadwal" });
    await expect(save).toBeDisabled();
    await main.getByRole("radio", { checked: false }).first().press("Space");
    await shot("jadwal-ubah");
    if (width < 1024) await main.getByRole("tab", { name: "Rabu" }).click();
    const placed = main.locator("button[aria-pressed=true]").first();
    const name = (await placed.getAttribute("aria-label"))?.split(",")[0] ?? "";
    await placed.click();
    await expect(main.getByRole("button", { name: `${name}, Kosong` })).toBeVisible();
    await save.click();
    await expect(page.getByText("Jadwal 4A disimpan")).toBeVisible();
    await expect(save).toHaveCount(0);
    await main.getByRole("tab", { name: "Guru", exact: true }).click();
    await shot("jadwal-guru");

    // Last week's journals: who still has to write, then one lesson.
    await page.goto(`/curriculum/journal?unit=${unit}`);
    await main.getByRole("button", { name: "Minggu sebelumnya" }).click();
    await expect(main.getByText(/pelajaran belum ada jurnalnya/)).toBeVisible();
    await shot("jurnal");
    await main.getByRole("button", { name: /\(Anda\)/ }).click();
    await main
      .getByRole("button", { name: /^Isi jurnal/ })
      .first()
      .click();
    const form = page.getByRole("dialog");
    await form.getByRole("button", { name: "Simpan jurnal" }).click();
    await expect(form.getByRole("textbox", { name: "Materi" })).toBeFocused();
    await form.getByRole("textbox", { name: "Materi" }).fill("Membandingkan pecahan");
    await shot("jurnal-isi");
    await form.getByRole("button", { name: "Simpan jurnal" }).click();
    await expect(main.getByText("Membandingkan pecahan")).toBeVisible();
    await shot("jurnal-guru");
  });
}
