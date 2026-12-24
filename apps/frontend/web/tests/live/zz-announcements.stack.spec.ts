import { type Browser, expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

const journeys: { width: number; name: string; homeroom: Role; colleague: Role }[] = [
  { width: 360, name: "4A", homeroom: "homeroom_teacher", colleague: "homeroom_4b" },
  { width: 1280, name: "4B", homeroom: "homeroom_4b", colleague: "homeroom_teacher" },
];

for (const { width, name, homeroom, colleague } of journeys) {
  test(`the school and class ${name} get their announcements at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(120_000);
    const path = `/messaging/announcements?unit=${school().units[0]}`;
    const forAll = `Libur semester ${width}`;
    const forClass = `Latihan pentas ${name}`;

    // The principal tells the whole school.
    const principal = await open(browser, "principal", width, path);
    await write(principal, forAll, () =>
      principal
        .getByRole("dialog")
        .getByRole("radio", { name: /Seluruh sekolah/ })
        .click(),
    );
    await publish(principal);

    // A homeroom teacher has one class to write to, and it is filled in.
    const teacher = await open(browser, homeroom, width, path);
    await expect(main(teacher).getByText(forAll)).toBeVisible();
    await write(teacher, forClass, async () => {
      await expect(teacher.getByRole("dialog").getByRole("radio")).toHaveCount(0);
      await expect(
        teacher.getByRole("dialog").getByRole("combobox", { name: "Kelas" }),
      ).toContainText(name);
    });
    await publish(teacher);
    await shot(teacher, width, "wali-kelas");

    // Colleagues read what is for the school, not what another class got, and write nothing here.
    const other = await open(browser, colleague, width, path);
    await expect(main(other).getByText(forAll)).toBeVisible();
    await expect(main(other).getByText(forClass)).toHaveCount(0);
    const treasurer = await open(browser, "treasurer", width, path);
    await expect(main(treasurer).getByText(forClass)).toHaveCount(0);
    await expect(button(treasurer, "Tulis pengumuman")).toHaveCount(0);
    await main(treasurer).getByText(forAll).click();
    const read = treasurer.getByRole("dialog");
    await expect(read.getByText("Murid masuk lagi hari Senin.")).toBeVisible();
    await expect(read.getByRole("button", { name: "Tarik pengumuman" })).toHaveCount(0);
    await shot(treasurer, width, "bendahara");

    // The home page brings it to them, also when the address names no school, and only what is theirs to read.
    await treasurer.goto("/");
    await expect(main(treasurer).getByRole("link", { name: "Lihat semua" })).toBeVisible();
    await expect(main(treasurer).getByText(forClass)).toHaveCount(0);
    await shot(treasurer, width, "beranda");
    await main(treasurer)
      .getByRole("link", { name: new RegExp(forAll) })
      .click();
    await expect(read.getByText("Murid masuk lagi hari Senin.")).toBeVisible();

    // The principal reads every class and takes one back; its writer sees why.
    await principal.goto(path);
    await main(principal).getByText(forClass).click();
    const sheet = principal.getByRole("dialog");
    await sheet.getByRole("button", { name: "Tarik pengumuman" }).click();
    await sheet.getByRole("textbox", { name: "Alasan" }).fill("Aula dipakai kegiatan lain");
    await sheet.getByRole("button", { name: "Tarik pengumuman" }).click();
    await expect(main(principal).getByText(forClass)).toHaveCount(0);
    await teacher.goto(path);
    await expect(main(teacher).getByText(forAll)).toBeVisible();
    await expect(main(teacher).getByText(forClass)).toHaveCount(0);
    await main(teacher).getByRole("tab", { name: "Ditarik" }).click();
    await main(teacher).getByText(forClass).click();
    await expect(teacher.getByRole("dialog").getByText("Aula dipakai kegiatan lain")).toBeVisible();
    await shot(teacher, width, "ditarik");

    for (const page of [principal, teacher, other, treasurer]) {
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
  await expect(main(page).getByRole("heading", { name: "Pengumuman" })).toBeVisible();
  return page;
}

async function write(page: Page, title: string, address: () => Promise<void>) {
  const form = page.getByRole("dialog");
  await button(page, "Tulis pengumuman").first().click();
  await address();
  await form.getByRole("textbox", { name: "Judul" }).fill(title);
  await form.getByRole("textbox", { name: "Isi" }).fill("Murid masuk lagi hari Senin.");
  await form.getByRole("button", { name: "Simpan draf" }).click();
  await expect(form.getByRole("heading", { name: title })).toBeVisible();
}

async function publish(page: Page) {
  await page.getByRole("dialog").getByRole("button", { name: "Terbitkan" }).click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Terbitkan" }).click();
  await expect(page.getByRole("dialog").getByRole("button", { name: "Salin teks" })).toBeVisible();
}

async function shot(page: Page, width: number, name: string) {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({
    path: `${dir}/${width}-pengumuman-${name}.png`,
    animations: "disabled",
  });
}
