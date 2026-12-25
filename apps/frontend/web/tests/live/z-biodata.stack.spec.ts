import { type Browser, expect, test } from "@playwright/test";

import { pickDate } from "../pick-date";
import { asRole, type Role, school } from "./stack";

// AC-001 and part of AC-010 of spec 0059: the office fills in the long biodata by part, health opens apart, the homeroom
// teacher only reads, and the master register prints it.
for (const [index, width] of [360, 1280].entries()) {
  test(`the office keeps the long biodata of a pupil at ${width} px`, async ({ browser }) => {
    test.setTimeout(120_000);
    const child = school().students["4A"]![index]!.name;
    const office = await openPupil(browser, "operator", width, child);
    const card = office.main.getByText("Biodata lengkap");
    await card.scrollIntoViewIfNeeded();
    await office.shot("1-kosong");

    // A wrong answer is named under its field before anything is sent.
    await office.press("Isi Alamat");
    await office.dialog.getByLabel("Kode pos").fill("40");
    await office.dialog.getByRole("button", { name: "Simpan" }).click();
    await expect(office.dialog.getByText("Isi 5 angka")).toBeVisible();
    await office.dialog.getByLabel("Kode pos").fill("40111");
    await office.dialog.getByLabel("Jalan dan nomor rumah").fill("Jl. Contoh No. 1");
    await office.dialog.getByLabel("Kabupaten atau kota").fill("Kota Contoh");
    await office.dialog.getByRole("combobox", { name: "Berangkat dengan" }).click();
    await office.page.getByRole("option", { name: "Jalan kaki" }).click();
    await office.shot("2-alamat");
    await office.dialog.getByRole("button", { name: "Simpan" }).click();
    await expect(office.dialog).toHaveCount(0);
    await expect(office.main.getByText("4 dari 12 terisi")).toBeVisible();

    await office.press("Isi Ibu");
    await office.dialog.getByLabel("Nama lengkap").fill("Ibu Contoh");
    await office.dialog.getByLabel("Nomor HP").fill("0812-0000-0001");
    await office.dialog.getByRole("button", { name: "Simpan" }).click();
    await expect(office.dialog).toHaveCount(0);

    await office.press("Buka Kesehatan");
    await office.dialog.getByLabel("Alergi").fill("Kacang tanah");
    await office.shot("3-kesehatan");
    await office.dialog.getByRole("button", { name: "Simpan" }).click();
    await expect(office.dialog).toHaveCount(0);
    await office.press("Buka Murid dari luar negeri");
    await pickDate(office.dialog, "Paspor berlaku sampai", "2030-02-01");
    await office.dialog.getByRole("button", { name: "Simpan" }).click();
    await expect(office.dialog).toHaveCount(0);

    // On a fresh page the answers come from the server, in the form they were kept.
    await office.open();
    await office.press("Ubah Ibu");
    await expect(office.dialog.getByLabel("Nomor HP")).toHaveValue("+6281200000001");
    await office.page.keyboard.press("Escape");
    await office.press("Buka Kesehatan");
    await expect(office.dialog.getByLabel("Alergi")).toHaveValue("Kacang tanah");
    await office.page.keyboard.press("Escape");
    await office.main.getByText("Biodata lengkap").scrollIntoViewIfNeeded();
    await office.shot("4-terisi");

    const teacher = await openPupil(browser, "homeroom_teacher", width, child);
    await expect(teacher.main.getByText("Kesehatan")).toHaveCount(0);
    await teacher.press("Lihat Alamat");
    await expect(teacher.dialog.getByText("Jalan kaki")).toBeVisible();
    await expect(teacher.dialog.getByRole("button", { name: "Simpan" })).toHaveCount(0);
    await teacher.shot("5-wali-kelas");

    await office.page.goto(`/administration/books?unit=${school().units[0]}`);
    await office.main.getByRole("textbox", { name: "Nama, NIS, atau NISN" }).fill(child);
    await office.main.getByRole("button", { name: new RegExp(child) }).click();
    await expect(office.main.getByText("Ibu Contoh")).toBeVisible();
    await expect(office.main.getByText("Kacang tanah")).toHaveCount(0);
    await office.shot("6-buku-induk");
    for (const { page } of [office, teacher]) await page.context().close();
  });
}

async function openPupil(browser: Browser, role: Role, width: number, name: string) {
  const page = await asRole(browser, role, { width });
  page.setDefaultTimeout(15_000);
  const main = page.getByRole("main");
  const open = async () => {
    // The office opens a pupil from the list of the school, a homeroom teacher from the class.
    const path = role === "operator" ? "students" : "enrolments";
    await page.goto(`/people-data/${path}?unit=${school().units[0]}`);
    await main.getByRole("textbox", { name: "Nama, NIS, atau NISN" }).fill(name);
    await main.getByRole("button", { name: new RegExp(`^${name}`) }).click();
    if (role !== "operator") await page.getByRole("button", { name: "Buka data murid" }).click();
    await expect(main.getByText("Biodata lengkap")).toBeVisible();
  };
  await open();
  return {
    page,
    open,
    main,
    dialog: page.getByRole("dialog").filter({ has: page.getByRole("heading") }),
    press: (label: string) => main.getByRole("button", { name: label, exact: true }).click(),
    shot: async (label: string) => {
      if (process.env.CDK_LIVE_SHOTS)
        await page.screenshot({
          path: `${process.env.CDK_LIVE_SHOTS}/${width}-biodata-${label}.png`,
          animations: "disabled",
        });
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    },
  };
}
