import { expect, test, type Page } from "@playwright/test";

import { expectMark, mark } from "../attendance-mark";
import { openSchoolHome } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test("a homeroom teacher marks, sends and corrects the class at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 800 });
    await page.clock.install({ time: new Date("2026-12-14T07:20:00+07:00") }); // a Monday morning
    const unit = await openSchoolHome(page);
    await page.goto("/attendance/students?persona=homeroom_teacher&unit=" + unit);
    const main = page.getByRole("main");
    await expect(main.getByRole("heading", { name: "Rombel 4A" })).toBeVisible();
    const rows = main.getByRole("listitem");
    await expect(rows).toHaveCount(28);
    // Everyone starts present; the whole class is on the page and each pupil is one finger-sized button.
    await expect(main.getByRole("button", { name: /: Hadir$/ })).toHaveCount(28);
    const seen = async () =>
      rows.evaluateAll(
        (list, bottom) =>
          list.filter((node) => {
            const row = node.getBoundingClientRect();
            const target = node.querySelector("button")!.getBoundingClientRect();
            return row.top >= 0 && row.bottom <= bottom && row.height >= 44 && target.height >= 44;
          }).length,
        (await main.locator("[data-register-bar]").boundingBox())!.y,
      );
    const enough = width === 360 ? 10 : 20;
    expect(await seen()).toBeGreaterThanOrEqual(enough);
    await shoot(page, "guru-awal-" + width);
    const ill = rows.filter({ hasText: "Aisyah Pratama" });
    // The first absence brings the totals and the reset into the bar, and still as many pupils show.
    await ill.getByRole("button").click();
    await expect(main.locator("[data-register-bar]")).toContainText("27 hadir, 1 sakit");
    expect(await seen()).toBeGreaterThanOrEqual(enough);
    await shoot(page, "guru-satu-" + width);
    await main.getByRole("button", { name: "Hadir semua" }).click();
    const all = main.getByRole("button", { name: "Hadir semua" });
    await expect(all).toHaveCount(0); // everyone already is
    await expect(main.getByRole("button", { name: "Kirim, semua hadir" })).toBeVisible();

    // One tap goes to the next letter, and the fifth is back at the start.
    for (const label of ["Sakit", "Izin", "Tanpa keterangan", "Telat", "Hadir"]) {
      await ill.getByRole("button").click();
      await expectMark(ill, label);
    }
    // On a keyboard the letter itself sets the mark.
    await ill.getByRole("button").press("a");
    await expectMark(ill, "Tanpa keterangan");
    await all.click();
    await expect(main.getByRole("button", { name: /: Hadir$/ })).toHaveCount(28);

    await mark(ill, "Sakit");
    await mark(rows.nth(3), "Telat");
    await mark(rows.nth(5), "Tanpa keterangan");
    await expect(main.locator("[data-register-bar]")).toContainText(
      "25 hadir, 1 sakit, 1 tanpa keterangan, 1 telat",
    );
    await expect(main.getByRole("button", { name: "Kirim, 2 tidak hadir" })).toBeVisible();
    await shoot(page, "guru-terisi-" + width);
    if (width === 360) {
      await page.setViewportSize({ width: 320, height: 800 });
      await shoot(page, "guru-terisi-320");
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(320);
      await page.setViewportSize({ width, height: 800 });
    }

    // Marks live in this tab only, so leaving asks first.
    await page.getByRole("button", { name: /Tanggal presensi/ }).click();
    await page.getByRole("button", { name: /12 Desember 2026/ }).click();
    const leave = page.getByRole("alertdialog");
    await expect(leave.getByText("Tanda yang belum dikirim akan hilang.")).toBeVisible();
    await leave.getByRole("button", { name: "Tetap di sini" }).click();
    await expectMark(rows.nth(3), "Telat");

    await main.getByRole("button", { name: "Kirim, 2 tidak hadir" }).click();
    await expect(page.getByText("Presensi rombel 4A terkirim")).toBeVisible();
    await expect(main.getByText(/^Terkirim /)).toBeVisible();
    // Who is away comes first once the class is sent.
    await expect(rows.nth(0)).toContainText("Tanpa keterangan");
    await expect(rows.nth(1)).toContainText("Sakit");
    await main.getByRole("heading", { name: "Rombel 4A" }).scrollIntoViewIfNeeded();
    await page.evaluate(() => window.scrollTo(0, 0));
    await page.waitForTimeout(2600);
    await shoot(page, "guru-terkirim-" + width);

    await main.getByRole("button", { name: "Koreksi" }).click();
    await mark(ill, "Izin");
    await expect(ill).toContainText("Tersimpan: Sakit");
    await main.getByRole("button", { name: "Simpan koreksi" }).click();
    await expect(main.getByRole("alert")).toHaveText("Pilih alasan koreksi.");
    await shoot(page, "guru-koreksi-" + width);
    await main.getByRole("combobox", { name: "Alasan koreksi" }).click();
    await page.getByRole("option", { name: "Kabar dari wali" }).click();
    await main.getByRole("button", { name: "Simpan koreksi" }).click();
    await expect(main.getByText(/^Dikoreksi /)).toBeVisible();
    await expect(ill).toContainText("Izin");
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
  });

  test("a lost connection keeps the marks and sends them once at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 800 });
    await page.clock.install({ time: new Date("2026-12-14T07:20:00+07:00") }); // a Monday morning
    const unit = await openSchoolHome(page);
    await page.goto("/attendance/students?persona=homeroom_teacher&unit=" + unit);
    const main = page.getByRole("main");
    await mark(main.getByRole("listitem").first(), "Izin");
    const keys: (string | null)[] = [];
    await page.exposeFunction("keepKey", (key: string | null) => keys.push(key));
    await page.evaluate(() => {
      const { keepKey } = window as unknown as { keepKey: (key: string | null) => void };
      const real = window.fetch;
      let dropped = false;
      window.fetch = (input, init) => {
        const request = new Request(input, init);
        if (request.method !== "POST" || !request.url.includes("/registers"))
          return real(input, init);
        keepKey(request.headers.get("Idempotency-Key"));
        if (dropped) return real(input, init);
        dropped = true;
        return Promise.reject(new TypeError("Failed to fetch"));
      };
    });
    await main.getByRole("button", { name: "Kirim, 1 tidak hadir" }).click();
    await expect(main.getByText(/tidak akan tercatat dua kali/)).toBeVisible();
    await expect(main.getByText("Belum dikirim", { exact: true })).toHaveCount(0);
    await expect(main.getByRole("listitem").first().getByRole("button")).toBeDisabled();
    await expect(main.getByRole("button", { name: "Hadir semua" })).toBeDisabled();
    await shoot(page, "guru-terputus-" + width);
    await page.evaluate(() => window.dispatchEvent(new Event("online")));
    await expect(main.getByText(/^Terkirim /)).toBeVisible();
    expect(keys).toHaveLength(2);
    expect(keys[0]).toBeTruthy();
    expect(new Set(keys).size).toBe(1);
  });

  test("a principal sees every class and the month at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 800 });
    await page.clock.install({ time: new Date("2026-12-14T07:20:00+07:00") }); // a Monday morning
    const unit = await openSchoolHome(page);
    await page.goto("/attendance/students?unit=" + unit);
    const main = page.getByRole("main");
    const rows = main.getByRole("listitem");
    // The class still to submit comes first.
    await expect(rows.nth(0)).toContainText("4A");
    await expect(rows.nth(0)).toContainText("Belum diisi");
    await shoot(page, "kepala-hari-" + width);
    // Going back, like the header's class selector, only changes the URL; unsent marks still ask first.
    await rows.nth(0).getByRole("button").click();
    await expect(main.getByRole("heading", { name: "Rombel 4A" })).toBeVisible();
    await mark(rows.nth(0), "Sakit");
    await expect(page).toHaveURL(/kelas=/);
    await page.goBack();
    const leave = page.getByRole("alertdialog");
    await leave.getByRole("button", { name: "Tetap di sini" }).click();
    await expect(main.getByRole("heading", { name: "Rombel 4A" })).toBeVisible();
    await expect(page).toHaveURL(/kelas=/);
    await page.goBack();
    await leave.getByRole("button", { name: "Tinggalkan" }).click();
    await expect(rows.nth(0)).toContainText("Belum diisi");
    await rows.nth(1).getByRole("button").click();
    await expect(main.getByRole("heading", { name: "Rombel 4B" })).toBeVisible();
    await expect(page).toHaveURL(/kelas=/); // the class is in the history before going back
    await shoot(page, "kepala-rombel-" + width);
    await page.goBack();
    await expect(rows.nth(0)).toContainText("4A");

    await main.getByRole("tab", { name: "Rekap bulanan" }).click();
    await expect(main.getByText(/catatan harian terisi/)).toBeVisible();
    await expect(main.getByText(/tidak dihitung sebagai alpa/)).toBeVisible();
    await page.waitForTimeout(1200); // the bar has grown to its shares
    await shoot(page, "kepala-bulan-" + width);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
  });
}

async function shoot(page: Page, name: string) {
  const dir = process.env.SHOTS;
  if (!dir) return;
  await page.waitForTimeout(400); // the page has settled
  await page.screenshot({
    path: `${dir}/${name}.png`,
    style: ".tsqd-parent-container,.TanStackRouterDevtools{visibility:hidden !important}",
  });
}
