import { type Browser, expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

for (const width of [360, 1280]) {
  test(`the school plans on one calendar that everyone reads at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(120_000);
    const title = `Pentas seni ${width}`;
    const month = `/calendar?unit=${school().units[0]}&month=2027-03`;

    // The office writes a day; the calendar shows it in the grid and in words.
    const office = await open(browser, "operator", width, month);
    await button(office, "Tambah kegiatan").first().click();
    const form = office.getByRole("dialog");
    await expect(form.getByText("1 Maret 2027")).toBeVisible();
    await form.getByRole("textbox", { name: "Nama kegiatan" }).fill(title);
    await form.getByRole("textbox", { name: "Keterangan" }).fill("Pukul 08.00 di aula");
    await shot(office, width, "isi");
    await form.getByRole("button", { name: "Simpan" }).click();
    await expect(form).toHaveCount(0);
    await expect(main(office).getByRole("listitem").filter({ hasText: title })).toContainText(
      "1 Maret 2027",
    );
    await expect(
      main(office).getByRole("button", { name: "1 Maret 2027, 1 catatan" }),
    ).toBeVisible();
    await shot(office, width, "operator");

    // A teacher reads the same month, can open a day, and changes nothing.
    const teacher = await open(browser, "teacher", width, month);
    await expect(main(teacher).getByRole("listitem").filter({ hasText: title })).toBeVisible();
    await expect(button(teacher, "Tambah kegiatan")).toHaveCount(0);
    await main(teacher)
      .getByRole("button", { name: /^2 Maret 2027/ })
      .click();
    await expect(main(teacher).getByRole("listitem").filter({ hasText: title })).toHaveCount(0);
    await main(teacher).getByRole("button", { name: "Lihat sebulan" }).click();
    await expect(main(teacher).getByRole("listitem").filter({ hasText: title })).toBeVisible();
    await shot(teacher, width, "guru");

    // The principal turns it into a two-day event, then takes it off for everyone.
    const principal = await open(browser, "principal", width, month);
    const row = main(principal).getByRole("button", { name: new RegExp(`${title}.*1 Maret`) });
    await row.click();
    const edit = principal.getByRole("dialog");
    await edit.getByRole("tab", { name: "Rapat" }).click();
    await edit.getByRole("button", { name: "Simpan" }).click();
    await expect(main(principal).getByRole("listitem").filter({ hasText: title })).toContainText(
      "Rapat",
    );
    await row.click();
    await edit.getByRole("button", { name: "Hapus kegiatan" }).click();
    await principal
      .getByRole("alertdialog")
      .getByRole("button", { name: "Hapus kegiatan" })
      .click();
    await expect(main(principal).getByRole("listitem").filter({ hasText: title })).toHaveCount(0);
    await teacher.reload();
    await expect(main(teacher).getByRole("heading", { name: "Maret 2027" }).first()).toBeVisible();
    await expect(main(teacher).getByRole("listitem").filter({ hasText: title })).toHaveCount(0);

    for (const page of [office, teacher, principal]) {
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
      await page.context().close();
    }
  });
}

const main = (page: Page) => page.getByRole("main");
const button = (page: Page, name: string) =>
  page.getByRole("button", { name }).filter({ visible: true });

async function open(browser: Browser, role: Role, width: number, path: string) {
  const page = await asRole(browser, role, { width });
  await page.goto(path);
  await expect(main(page).getByRole("heading", { name: "Kalender" })).toBeVisible();
  return page;
}

async function shot(page: Page, width: number, name: string) {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({ path: `${dir}/${width}-kalender-${name}.png`, animations: "disabled" });
}
