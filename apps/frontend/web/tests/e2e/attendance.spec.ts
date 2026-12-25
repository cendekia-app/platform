import { expect, test, type Page } from "@playwright/test";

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
    // Nobody is assumed present (UX-001): sending an open class names what is missing and goes there.
    await expect(main.getByRole("radio", { checked: true })).toHaveCount(0);
    await shoot(page, "guru-kosong-" + width);
    const ill = rows.filter({ hasText: "Aisyah Pratama" });
    await ill.getByText("Sakit").click();
    await main.getByRole("button", { name: "Kirim presensi" }).click();
    await expect(main.getByRole("alert")).toHaveText("27 murid belum diberi tanda.");
    await expect(rows.nth(0).getByRole("radio", { name: "Hadir" })).toBeFocused();

    await main.getByRole("button", { name: "Tandai sisanya hadir" }).click();
    await expect(rows.nth(1).getByRole("radio", { name: "Sakit" })).toBeChecked();
    await rows.nth(3).getByText("Telat").click();
    await shoot(page, "guru-terisi-" + width);

    // Marks live in this tab only, so leaving asks first.
    await page.getByRole("button", { name: /Tanggal presensi/ }).click();
    await page.getByRole("button", { name: /12 Desember 2026/ }).click();
    const leave = page.getByRole("alertdialog");
    await expect(leave.getByText("Tanda yang belum dikirim akan hilang.")).toBeVisible();
    await leave.getByRole("button", { name: "Tetap di sini" }).click();
    await expect(rows.nth(3).getByRole("radio", { name: "Telat" })).toBeChecked();

    await main.getByRole("button", { name: "Kirim presensi" }).click();
    await expect(page.getByText("Presensi rombel 4A terkirim")).toBeVisible();
    await expect(main.getByText(/^Terkirim /)).toBeVisible();
    // Who is away comes first once the class is sent.
    await expect(rows.nth(0)).toContainText("Sakit");
    await shoot(page, "guru-terkirim-" + width);

    await main.getByRole("button", { name: "Koreksi" }).click();
    await ill.getByText("Izin").click();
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
    await main.getByRole("button", { name: "Tandai sisanya hadir" }).click();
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
    await main.getByRole("button", { name: "Kirim presensi" }).click();
    await expect(main.getByText(/tidak akan tercatat dua kali/)).toBeVisible();
    await expect(main.getByRole("radio", { name: "Hadir" }).first()).toBeDisabled();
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
    await main.getByRole("button", { name: "Tandai sisanya hadir" }).click();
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
