import { expect, test } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test(
    "student registration, duplicate review and concurrent edits at " + width,
    async ({ page }) => {
      await page.setViewportSize({ width, height: 900 });
      const unit = await openSchoolHome(page);
      await page.goto("/people-data/students?lens=kelola&unit=" + unit);
      const button = (name: string) => page.getByRole("button", { name, exact: true });
      const dialog = page.getByRole("dialog");
      const add = button("Tambah murid");
      const save = button("Simpan");
      const rows = page.getByRole("main").getByRole("button", { name: /^murid contoh/i });
      await expect(rows).toHaveCount(1);
      await add.press("Enter");
      await dialog.getByLabel("Nama lengkap").fill("murid contoh");
      await dialog.getByRole("radio", { name: "Perempuan" }).press("Space");
      await dialog.getByLabel("Tanggal lahir").fill("2016-04-02");
      const nis = dialog.getByLabel(/^NIS\b/);
      await nis.fill("A B");
      await save.click();
      await expect(dialog.getByText(/Gunakan 1–20/)).toBeVisible();
      await nis.fill("24001");
      await save.click();
      await expect(dialog.getByText(/NIS ini sudah/)).toBeVisible();
      await nis.fill("24002");
      await save.click();
      await expect(dialog.getByRole("listitem").filter({ hasText: "Murid Contoh" })).toContainText(
        /NIS 24001.*Rombel 4A/,
      );
      await expect(save).toBeDisabled();
      if (process.env.STUDENT_SCREENSHOTS) {
        await expect(page.locator("[data-sonner-toast]")).toHaveCount(0);
        await page.screenshot({
          path: "../../../docs/specs/screenshots/0007-students-" + width + ".png",
          style: ".tsqd-parent-container,.TanStackRouterDevtools{visibility:hidden !important}",
        });
      }
      await dialog
        .getByRole("checkbox", { name: "Saya sudah memeriksa, ini murid yang berbeda" })
        .check();
      await save.click();
      await expect(add).toBeFocused();
      await expect(rows).toHaveCount(2);

      const location = () => page.evaluate(() => [window.location.href, history.length]);
      const before = await location();
      await page.getByRole("textbox", { name: "Nama, NIS, atau NISN" }).fill("24001");
      const edit = button("Ubah");
      await expect(rows).toHaveCount(1);
      expect(await location()).toEqual(before);
      await rows.press("Enter");
      await edit.press("Enter");
      const address = dialog.getByLabel(/Alamat/);
      await address.fill("Jalan Baru");
      const status = await page.evaluate(async (schoolId) => {
        const headers = { "X-Unit-ID": schoolId, "Content-Type": "application/json" };
        const url = "/api/v1/people/students";
        const row = (await (await fetch(url, { headers })).json()).items[0];
        return (
          await fetch(url + "/" + row.id, {
            method: "PATCH",
            headers: { ...headers, "If-Match": '"' + row.version + '"' },
            body: JSON.stringify({ address: "Jalan Lama" }),
          })
        ).status;
      }, unit);
      expect(status).toBe(200);
      await save.click();
      await expect(dialog.getByText(/Data ini baru saja/)).toBeVisible();
      await expect(address).toHaveValue("Jalan Baru");
      await button("Muat ulang").click();
      await expect(address).toHaveValue("Jalan Lama");
      await address.fill("Jalan Baru");
      await save.click();
      await expect(edit).toBeFocused();
      await expect(page.getByText("Data murid tersimpan.").first()).toBeVisible();
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
        width,
      );
    },
  );
}
