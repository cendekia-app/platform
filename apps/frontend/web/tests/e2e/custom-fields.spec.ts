import { expect, test, type Page } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

// AC-022 of 0010, the part about custom fields.
for (const width of [360, 1280]) {
  test("the office adds a field to its pupils and fills it in at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/configuration/custom-fields?unit=" + unit);
    const main = page.getByRole("main");
    await expect(main.getByRole("listitem").filter({ hasText: "Ukuran seragam" })).toContainText(
      "Pilihan",
    );
    await shoot(page, "kolom-" + width);

    await main.getByRole("button", { name: "Tambah kolom" }).press("Enter");
    const form = page.getByRole("dialog");
    await expect(form).toContainText("Jangan simpan data kesehatan");
    await form.getByRole("textbox", { name: "Nama kolom", exact: true }).fill("Jalur antar");
    await form.getByRole("combobox", { name: "Jenis isian" }).click();
    await page.getByRole("option", { name: "Pilihan" }).click();
    await form.getByRole("button", { name: "Simpan kolom" }).click();
    await expect(form.getByText("Isi sedikitnya dua pilihan.")).toBeVisible();
    await form.getByRole("textbox", { name: "Pilihan 1" }).fill("Utara");
    await form.getByRole("textbox", { name: "Pilihan 2" }).fill("Selatan");
    await expect(form.getByRole("region", { name: "Tampilan di formulir" })).toContainText(
      "Jalur antar",
    );
    await shoot(page, "tambah-" + width);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    await form.getByRole("button", { name: "Simpan kolom" }).click();
    await expect(form).toHaveCount(0);
    await expect(main).toContainText("Jalur antar");

    await main.getByRole("listitem").filter({ hasText: "Nomor loker" }).getByRole("button").click();
    await page.getByRole("dialog").getByRole("button", { name: "Arsipkan kolom" }).click();
    await page.getByRole("dialog").getByRole("button", { name: "Arsipkan kolom" }).click();
    await expect(page.getByRole("dialog")).toHaveCount(0);
    await expect(main.getByText("Arsip", { exact: true })).toBeVisible();

    await page.goto("/people-data/students?unit=" + unit);
    await main.getByRole("listitem").getByRole("button").first().click();
    await page.getByRole("button", { name: "Isi Data tambahan" }).click();
    const answers = page.getByRole("dialog", { name: "Data tambahan" });
    await answers.getByRole("textbox", { name: "Nomor loker" }).fill("Biru 7");
    await answers.getByRole("button", { name: "Simpan" }).click();
    await expect(answers).toContainText("Ukuran seragam");
    await expect(answers.locator("[aria-invalid=true]")).toHaveCount(1);
    await answers.getByRole("combobox", { name: "Ukuran seragam" }).click();
    await page.getByRole("option", { name: "M", exact: true }).click();
    await answers.getByRole("button", { name: "Simpan" }).click();
    await expect(answers).toHaveCount(0);
    await expect(page.getByText("Biru 7")).toBeVisible();
    await page.getByText("Biru 7").scrollIntoViewIfNeeded();
    await shoot(page, "siswa-" + width);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
  });
}

async function shoot(page: Page, name: string) {
  const dir = process.env.SHOTS;
  if (!dir) return;
  await page.waitForTimeout(400); // the window has settled
  await page.screenshot({
    path: `${dir}/${name}.png`,
    style: ".tsqd-parent-container,.TanStackRouterDevtools{visibility:hidden !important}",
  });
}
