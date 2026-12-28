import { type Browser, expect, type Page, test } from "@playwright/test";

import { pickDate } from "../pick-date";
import { asRole, type Role, school } from "./stack";

const today = new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Jakarta" }).format(new Date());
const plus = (days: number, from = today) =>
  new Date(Date.parse(from) + days * 86_400_000).toISOString().slice(0, 10);
/** Days of leave have to stay in this year, so what is left is counted together. */
const anchor = plus(12).slice(0, 4) === today.slice(0, 4) ? today : plus(-20);

const at = (page: Page, width: number) => {
  const main = page.getByRole("main");
  const sheet = page.getByRole("dialog").last();
  return {
    page,
    main,
    sheet,
    ask: page.getByRole("alertdialog"),
    open: (path: string) => page.goto(`${path}?unit=${school().units[0]}`),
    button: (name: string | RegExp) =>
      main.getByRole("button", { name }).filter({ visible: true }).first(),
    tab: (name: string | RegExp) => main.getByRole("tab", { name }).click(),
    field: (name: string) => sheet.getByRole("textbox", { name, exact: true }),
    choose: async (label: string, option: string | RegExp) => {
      await sheet.getByRole("combobox", { name: label }).press("Enter");
      await page.getByRole("option", { name: option }).first().press("Enter");
    },
    press: (name: string) => sheet.getByRole("button", { name, exact: true }).click(),
    send: async (name: string) => {
      await sheet.getByRole("button", { name, exact: true }).click();
      await expect(page.getByRole("dialog")).toHaveCount(0);
    },
    shot: async (name: string) => {
      if (process.env.CDK_LIVE_SHOTS) {
        await page.waitForTimeout(350);
        await page.screenshot({
          path: `${process.env.CDK_LIVE_SHOTS}/${width}-${name}.png`,
          animations: "disabled",
        });
      }
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    },
  };
};
type Desk = ReturnType<typeof at>;
const as = async (browser: Browser, role: Role, width: number) =>
  at(await asRole(browser, role, { width }), width);

/** Fills in a request for leave and leaves the sheet open. */
async function ask(desk: Desk, first: string, last: string, reason: string) {
  await desk.button("Ajukan cuti").click();
  await pickDate(desk.sheet, "Hari pertama cuti", first);
  await pickDate(desk.sheet, "Hari terakhir cuti", last);
  await expect(desk.sheet.getByText(/^\d+ hari sekolah$/)).toBeVisible();
  await desk.field("Alasan").fill(reason);
}
/** Annual leave that is left, as the page says it. */
const left = async (desk: Desk) => {
  const text = desk.main.getByText(/^\d+ hari$/).first();
  await expect(text).toBeVisible();
  return Number.parseInt((await text.textContent()) ?? "", 10);
};

for (const { width, employee, asker, name, shift } of [
  { width: 360, employee: "Budi Bendahara", asker: "teacher", name: "Tari Guru Mapel", shift: 0 },
  { width: 1280, employee: "Tono Teller", asker: "counselor", name: "Kemal Guru BK", shift: 5 },
] as const) {
  test(`the office keeps contracts and leave at ${width} px`, async ({ browser }) => {
    test.setTimeout(180_000);
    const office = await as(browser, "operator", width);

    // The page opens on people whose record nobody filled in.
    await office.open("/hris/employees");
    await expect(office.main.getByText("Belum diisi").first()).toBeVisible();
    await office.shot("01-pegawai");
    await office.button(new RegExp(employee)).click();
    await office.button("Ubah data").click();
    await office.choose("Status kepegawaian", "Kontrak");
    await pickDate(office.sheet, "Mulai bekerja", "2024-07-01");
    await office.choose("Pendidikan terakhir", "S1 atau D4");
    await office.shot("02-data");
    await office.send("Simpan");

    // A contract over five years is refused, and so is a second one in the same days.
    await office.button("Tambah kontrak atau SK").click();
    await office.field("Nomor").fill(`0${width}/PK/2024`);
    await office.field("Tugas").fill("Tata usaha keuangan");
    await pickDate(office.sheet, "Hari pertama", "2024-07-01");
    await pickDate(office.sheet, "Hari terakhir", "2029-07-02");
    await office.press("Simpan");
    await expect(office.sheet.getByRole("alert")).toContainText("paling lama 5 tahun");
    await office.shot("03-terlalu-lama");
    await pickDate(office.sheet, "Hari terakhir", plus(30));
    await office.send("Simpan");
    await expect(office.main.getByText("Berlaku", { exact: true })).toBeVisible();
    await office.shot("04-berkas");
    await office.button("Tambah kontrak atau SK").click();
    await pickDate(office.sheet, "Hari pertama", plus(-10));
    await pickDate(office.sheet, "Hari terakhir", plus(90));
    await office.press("Simpan");
    await expect(office.sheet.getByRole("alert")).toContainText("bertabrakan");
    await office.press("Batal");

    // It ends within sixty days, so the list asks for attention.
    await office.button("Kembali ke pegawai").click();
    await expect(office.button(new RegExp(employee))).toContainText("Berakhir");
    await office.shot("05-perlu-dicek");
    await office.button(new RegExp(employee)).click();
    await office.button(/Kontrak kerja/).click();
    await office.shot("06-kontrak");
    await office.press("Akhiri lebih awal");
    await pickDate(office.sheet, "Hari terakhir", today);
    await office.field("Alasan").fill("Diangkat menjadi pegawai tetap");
    await office.shot("07-akhiri");
    await office.send("Akhiri");

    // An appointment may run on without a last day.
    await office.button("Tambah kontrak atau SK").click();
    await office.sheet
      .getByRole("tab", { name: "SK" })
      .or(office.sheet.getByRole("radio", { name: "SK" }))
      .click();
    await office.field("Nomor").fill(`SK-${width}`);
    await pickDate(office.sheet, "Hari pertama", plus(1));
    await office.send("Simpan");
    await expect(office.main.getByText(/^Sejak /)).toBeVisible();
    await office.shot("08-riwayat");

    // A teacher sees what is left and asks from a phone.
    const [first, last] = [plus(1 + shift, anchor), plus(3 + shift, anchor)];
    const staff = await as(browser, asker, width);
    await staff.open("/hris/leave");
    const before = await left(staff);
    await staff.shot("10-cuti-saya");
    await ask(staff, plus(shift + 1, anchor), plus(shift + 40, anchor), "Pulang kampung");
    await staff.press("Ajukan cuti");
    await expect(staff.sheet.getByRole("alert")).toContainText("Sisa cuti tahunan tidak cukup");
    await staff.shot("11-tidak-cukup");
    await staff.press("Batal");
    await ask(staff, first, last, "Pernikahan adik di Malang");
    await staff.field("Digantikan oleh").fill("Wati Wali Kelas");
    const length = await staff.sheet.getByText(/^\d+ hari sekolah$/).textContent();
    const taken = Number.parseInt(length ?? "", 10);
    expect(taken).toBeGreaterThan(0);
    await staff.shot("12-ajukan");
    await staff.send("Ajukan cuti");
    await expect.poll(() => left(staff)).toBe(before - taken);
    await ask(staff, first, last, "Tanggal yang sama");
    await staff.press("Ajukan cuti");
    await expect(staff.sheet.getByRole("alert")).toContainText("Sudah ada cuti lain");
    await staff.press("Batal");
    await staff.shot("13-menunggu");

    // The principal finds it among the tasks, and decides.
    const head = await as(browser, "principal", width);
    await head.open("/tasks");
    await expect(head.main.getByText(/cuti menunggu keputusan/)).toBeVisible();
    await head.shot("20-tugas");
    await head.open("/hris/leave");
    await head.shot("21-semua-cuti");
    await head.button(new RegExp(name)).click();
    await expect(head.sheet.getByText("Pernikahan adik di Malang")).toBeVisible();
    await head.shot("22-permintaan");
    await head.press("Setujui");
    await head.shot("23-setujui");
    await head.ask.getByRole("button", { name: "Setujui" }).click();
    await expect(head.main.getByRole("button", { name: new RegExp(name) })).toHaveCount(0);

    // An approval can be taken back, with a reason the teacher reads.
    await head.tab("Disetujui");
    await head.button(new RegExp(name)).click();
    await head.press("Batalkan persetujuan");
    await head.press("Batalkan persetujuan");
    await expect(head.page.getByRole("dialog")).toHaveCount(1);
    await head.field("Alasan").fill("Ada asesmen di tanggal itu");
    await head.shot("24-batalkan");
    await head.send("Batalkan persetujuan");
    await staff.page.reload();
    await staff.button(/Dibatalkan/).click();
    await expect(staff.sheet.getByText("Ada asesmen di tanggal itu")).toBeVisible();
    await staff.shot("14-keputusan");
    await staff.press("Tutup");
    expect(await left(staff)).toBe(before);

    // A request can be withdrawn while nobody decided.
    await ask(staff, first, last, "Mengurus surat");
    await staff.send("Ajukan cuti");
    await staff.button(/Menunggu/).click();
    await staff.press("Tarik pengajuan");
    await staff.ask.getByRole("button", { name: "Tarik pengajuan" }).click();
    await expect(staff.main.getByText("Ditarik", { exact: true })).toBeVisible();

    // Nobody else's leave, and nobody's contract.
    await expect(staff.main.getByText("Semua pegawai")).toHaveCount(0);
    await staff.open("/hris/employees");
    await expect(staff.main.getByText("Tidak ditemukan").first()).toBeVisible();

    // The principal's own leave: they cannot decide on it. The office writes down what the foundation decided.
    await ask(head, first, last, "Umrah bersama keluarga");
    await head.send("Ajukan cuti");
    await head.tab("Menunggu");
    await head.button(/Sri Kepala Sekolah/).click();
    await expect(head.sheet.getByRole("button", { name: "Setujui" })).toHaveCount(0);
    await head.press("Tutup");
    await office.open("/hris/leave");
    await office.button(/Sri Kepala Sekolah/).click();
    await office.press("Setujui");
    await office.field("Diputuskan oleh").fill("Ketua yayasan");
    await office.shot("30-keputusan-yayasan");
    await office.send("Setujui");
    await office.tab("Disetujui");
    await office.button(/Sri Kepala Sekolah/).click();
    await expect(office.sheet.getByText("Ketua yayasan")).toBeVisible();
    await office.press("Tutup");

    // The office asks for somebody without an account.
    await office.button("Ajukan cuti").click();
    await office.sheet.getByRole("button", { name: /Pegawai/ }).click();
    await office.shot("31-pilih-pegawai");
    await office.page.getByRole("option", { name: new RegExp(employee) }).click();
    await office.choose("Jenis cuti", "Sakit");
    await pickDate(office.sheet, "Hari pertama cuti", first);
    await pickDate(office.sheet, "Hari terakhir cuti", last);
    await office.field("Alasan").fill("Demam");
    await office.send("Ajukan cuti");

    // The school may give more leave than the law asks for.
    await head.open("/hris/leave");
    await head.button("Aturan cuti").click();
    await head.sheet
      .getByRole("spinbutton")
      .first()
      .fill(String(12 + width / 40));
    await head.shot("32-aturan");
    await head.send("Simpan");
    await staff.open("/hris/leave");
    expect(await left(staff)).toBeGreaterThan(before);
    await Promise.all([office, staff, head].map(({ page }) => page.context().close()));
  });
}
