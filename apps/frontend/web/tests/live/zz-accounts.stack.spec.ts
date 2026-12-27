import { expect, type Page, test } from "@playwright/test";

import { asRole, school } from "./stack";

// Runs after the journeys that need every account open: this one freezes a student's account and opens it again.
for (const [index, width] of [360, 1280].entries()) {
  test(`an account is found, printed, frozen and reopened at ${width} px`, async ({ browser }) => {
    test.setTimeout(120_000);
    const { units, students } = school();
    const unit = units[0];
    const student = students["4A"]?.[index];
    if (!student) throw new Error("4A has no student at index " + String(index));
    let step = 0;
    const shot = async (page: Page, label: string) => {
      step += 1;
      const dir = process.env.CDK_LIVE_SHOTS;
      if (!dir) return;
      await page.waitForTimeout(350);
      await page.screenshot({
        path: `${dir}/${width}-rekening-${String(step).padStart(2, "0")}-${label}.png`,
        animations: "disabled",
      });
    };
    const find = async (page: Page) => {
      await page.goto(`/savings/accounts?unit=${unit}`);
      await page.getByRole("textbox", { name: "Cari nama atau kelas" }).fill(student.name);
    };
    const row = (page: Page) => page.getByRole("button", { name: new RegExp(student.name) });

    const treasurer = await asRole(browser, "treasurer", { width });
    treasurer.setDefaultTimeout(15_000);
    await treasurer.goto(`/savings/accounts?unit=${unit}`);
    await expect(row(treasurer)).toBeVisible();
    await shot(treasurer, "daftar");
    await find(treasurer);
    await row(treasurer).click();
    const sheet = treasurer.getByRole("dialog", { name: "Rekening tabungan" });
    await expect(sheet.getByText("Setoran tertunda")).toBeVisible();
    await expect(sheet.getByText(/^Setoran /).first()).toBeVisible();
    await shot(treasurer, "buku-tabungan");

    await sheet.getByRole("button", { name: "Cetak buku tabungan" }).click();
    await shot(treasurer, "cetak");
    const file = treasurer.waitForEvent("download");
    const printed = treasurer.waitForResponse(/\/passbook\?/);
    await treasurer.getByRole("menuitem", { name: "Bulan ini" }).click();
    const answer = await printed;
    expect(answer.status(), answer.ok() ? "" : await answer.text()).toBe(200);
    expect((await file).suggestedFilename()).toBe(`tabungan-${student.name}.pdf`);

    await sheet.getByRole("button", { name: "Kelola rekening" }).click();
    await shot(treasurer, "kelola");
    await treasurer.getByRole("menuitem", { name: "Bekukan rekening" }).click();
    const freeze = treasurer.getByRole("dialog", { name: "Bekukan rekening" });
    await freeze.getByLabel("Alasan").fill("Kartu dilaporkan hilang di sekolah");
    await shot(treasurer, "bekukan");
    await freeze.getByRole("button", { name: "Bekukan rekening" }).click();
    await expect(sheet.getByText("Rekening dibekukan")).toBeVisible();
    await expect(sheet.getByText("Kartu dilaporkan hilang di sekolah")).toBeVisible();
    await shot(treasurer, "beku");
    await treasurer.keyboard.press("Escape");

    // The treasurer looks for a student by name; one who has an account leads to it.
    await treasurer.getByRole("button", { name: "Buka rekening" }).click();
    const open = treasurer.getByRole("dialog", { name: "Buka rekening" });
    await open.getByLabel("Nama atau NIS murid").fill(student.name.slice(0, 5));
    await expect(open.getByRole("button", { name: new RegExp(student.name) })).toBeVisible();
    await shot(treasurer, "buka-rekening");
    await treasurer.context().close();

    const principal = await asRole(browser, "principal", { width });
    principal.setDefaultTimeout(15_000);
    await find(principal);
    // A principal opens the page to oversee, and changes the view to act.
    await principal.getByRole("button", { name: /Pantau/ }).click();
    await principal.getByRole("menuitemradio", { name: "Kelola" }).click();
    await principal.getByRole("tab", { name: /Beku/ }).click();
    await row(principal).click();
    await principal.getByRole("button", { name: "Kelola rekening" }).click();
    await principal.getByRole("menuitem", { name: "Buka kembali rekening" }).click();
    await principal
      .getByRole("dialog", { name: "Buka kembali rekening" })
      .getByRole("button", { name: "Buka kembali rekening" })
      .click();
    await expect(principal.getByText("Rekening dibekukan")).toHaveCount(0);
    await expect(principal.getByText("Perubahan tersimpan.")).toBeVisible();
    await shot(principal, "dibuka-kembali");
    await principal.context().close();
  });
}
