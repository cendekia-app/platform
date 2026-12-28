import { expect, test } from "@playwright/test";

import { asRole, school } from "./stack";

// AC-012 to AC-014 of spec 0010: the office asks something of its own, a pupil gets an answer, the homeroom teacher reads it.
for (const [index, width] of [360, 1280].entries()) {
  test(`the office asks its own question and fills it in at ${width} px`, async ({ browser }) => {
    test.setTimeout(120_000);
    const unit = school().units[0];
    const child = school().students["4A"]![index]!.name;
    const label = `Jalur antar ${width}`;
    const page = await asRole(browser, "operator", { width });
    page.setDefaultTimeout(15_000);
    const main = page.getByRole("main");
    const dialog = page.getByRole("dialog");
    const shot = async (name: string) => {
      if (process.env.CDK_LIVE_SHOTS)
        await page.screenshot({
          path: `${process.env.CDK_LIVE_SHOTS}/${width}-${name}.png`,
          animations: "disabled",
        });
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    };

    await page.goto(`/configuration/custom-fields?unit=${unit}`);
    await main.getByRole("button", { name: "Tambah kolom" }).click();
    await dialog.getByRole("textbox", { name: "Nama kolom", exact: true }).fill(label);
    await dialog.getByRole("combobox", { name: "Jenis isian" }).click();
    await page.getByRole("option", { name: "Pilihan" }).click();
    await dialog.getByRole("textbox", { name: "Pilihan 1" }).fill("Utara");
    await dialog.getByRole("textbox", { name: "Pilihan 2" }).fill("Selatan");
    await shot("field-new");
    await dialog.getByRole("button", { name: "Simpan kolom" }).click();
    await expect(dialog).toHaveCount(0);
    await expect(main.getByText(label)).toBeVisible();
    await shot("field-list");

    const openPupil = async () => {
      await page.goto(`/people-data/students?unit=${unit}`);
      await main.getByRole("textbox", { name: "Nama, NIS, atau NISN" }).fill(child);
      await main.getByRole("button", { name: new RegExp(`^${child}`) }).click();
      await expect(main.getByText("Data diri")).toBeVisible();
    };
    await openPupil();
    await main.getByRole("button", { name: "Isi Data tambahan" }).click();
    await dialog.getByRole("combobox", { name: label }).click();
    await page.getByRole("option", { name: "Selatan" }).click();
    await dialog.getByRole("button", { name: "Simpan" }).click();
    await expect(dialog).toHaveCount(0);
    await openPupil();
    await expect(main.getByText("Selatan")).toBeVisible();
    await main.getByText("Selatan").scrollIntoViewIfNeeded();
    await shot("field-pupil");

    const teacher = await asRole(browser, "homeroom_teacher", { width });
    await teacher.goto(`/people-data/enrolments?unit=${unit}`);
    const list = teacher.getByRole("main");
    await list.getByRole("textbox", { name: "Nama, NIS, atau NISN" }).fill(child);
    await list.getByRole("button", { name: new RegExp(`^${child}`) }).click();
    await teacher.getByRole("button", { name: "Buka data murid" }).click();
    await expect(list.getByText("Selatan")).toBeVisible();
    await expect(teacher.getByRole("button", { name: /(Isi|Ubah) Data tambahan/ })).toHaveCount(0);

    // An archived question leaves the form.
    await page.goto(`/configuration/custom-fields?unit=${unit}`);
    await main.getByRole("listitem").filter({ hasText: label }).getByRole("button").click();
    await dialog.getByRole("button", { name: "Arsipkan kolom" }).click();
    await dialog.getByRole("button", { name: "Arsipkan kolom" }).click();
    await expect(dialog).toHaveCount(0);
    await openPupil();
    await expect(main.getByText("Selatan")).toHaveCount(0);
    for (const each of [page, teacher]) await each.context().close();
  });
}
