import { type Browser, expect, type Page, test } from "@playwright/test";

import { pickDate } from "../pick-date";
import { asRole, type Role, school } from "./stack";

const today = new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Jakarta" }).format(new Date());
const monthLabel = new Intl.DateTimeFormat("id-ID", {
  timeZone: "Asia/Jakarta",
  month: "long",
  year: "numeric",
});
const first = new Date(`${today.slice(0, 8)}01`);
const currentMonth = monthLabel.format(first);
const nextMonth = monthLabel.format(Date.UTC(first.getUTCFullYear(), first.getUTCMonth() + 1, 1));

const at = (page: Page, width: number) => {
  const main = page.getByRole("main");
  const sheet = page.getByRole("dialog").last();
  const choose = async (scope: typeof main, label: string, option: string | RegExp) => {
    await scope.getByRole("combobox", { name: label }).press("Enter");
    await page.getByRole("option", { name: option }).first().press("Enter");
  };
  return {
    page,
    main,
    sheet,
    open: (path: string) => page.goto(`${path}?unit=${school().units[0]}`),
    button: (name: string | RegExp) =>
      main.getByRole("button", { name }).filter({ visible: true }).first(),
    tab: (name: string) => main.getByRole("tab", { name, exact: true }).click(),
    field: (name: string) => sheet.getByRole("textbox", { name, exact: true }),
    /** An amount on the page itself, not in a sheet. */
    amount: (name: string) => main.getByRole("textbox", { name, exact: true }),
    choose: (label: string, option: string | RegExp) => choose(sheet, label, option),
    pick: (label: string, option: string | RegExp) => choose(main, label, option),
    press: (name: string) => sheet.getByRole("button", { name, exact: true }).click(),
    send: async (name: string) => {
      await sheet.getByRole("button", { name, exact: true }).click();
      await expect(page.getByRole("dialog")).toHaveCount(0);
    },
    confirm: async (name: string) => {
      await page.getByRole("alertdialog").getByRole("button", { name, exact: true }).click();
      await expect(page.getByRole("alertdialog")).toHaveCount(0);
    },
    /** Sends paper to the printer without a dialog, and reads what is on it. */
    printed: async (print: () => Promise<void>, name: string) => {
      await page.evaluate(() => {
        window.print = () => undefined;
      });
      await print();
      const sheets = page.locator(".doc-print");
      await expect(sheets).toBeAttached();
      const text = (await sheets.textContent()) ?? "";
      // Making the PDF ends the print job as a printer does.
      if (process.env.CDK_LIVE_SHOTS)
        await page.pdf({
          path: `${process.env.CDK_LIVE_SHOTS}/${width}-${name}.pdf`,
          preferCSSPageSize: true,
        });
      else await page.evaluate(() => window.dispatchEvent(new Event("afterprint")));
      await expect(sheets).toHaveCount(0);
      return text;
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

async function component(desk: Desk, name: string, kind: string) {
  await desk.button("Tambah komponen").click();
  await desk.field("Nama komponen").fill(name);
  await desk.choose("Jenis", kind);
  await desk.send("Simpan");
  await expect(desk.main.getByText(name, { exact: true })).toBeVisible();
}

/** Opens somebody's pay, types their amounts and saves. */
async function paySetup(desk: Desk, name: string, amounts: Record<string, string>) {
  await desk.button(new RegExp(name)).click();
  for (const [label, value] of Object.entries(amounts)) await desk.amount(label).fill(value);
  await desk.button("Simpan").click();
  await expect(desk.page.getByText("Pengaturan gaji tersimpan").first()).toBeVisible();
}

const opensMonth = async (desk: Desk) => {
  await desk.button("Proses gaji baru").click();
  await desk.press("Hitung gaji");
};

for (const { width, extra } of [
  { width: 360, extra: true },
  // The second month keeps the setup and starts new rates.
  { width: 1280, extra: false },
]) {
  test(`the school pays its staff at ${width} px`, async ({ browser }) => {
    test.setTimeout(180_000);
    const treasurer = await as(browser, "treasurer", width);
    await treasurer.open("/payroll/components");

    if (extra) {
      await expect(treasurer.main.getByText("Belum ada komponen gaji")).toBeVisible();
      await treasurer.shot("01-kosong");
      await treasurer.tab("Komponen");
      await component(treasurer, "Gaji pokok", "Tetap");
      await component(treasurer, "Honor mengajar", "Honor per jam mengajar");
      await component(treasurer, "Tunjangan hari raya", "Tidak tetap");
      await component(treasurer, "Cicilan koperasi", "Potongan");
      // The same name twice would make two lines nobody can tell apart.
      await treasurer.button("Tambah komponen").click();
      await treasurer.field("Nama komponen").fill("gaji pokok");
      await treasurer.press("Simpan");
      await expect(treasurer.sheet.getByRole("alert").first()).toBeVisible();
      await treasurer.shot("02-nama-sama");
      await treasurer.press("Batal");
      await treasurer.shot("03-komponen");
      await treasurer.tab("Pegawai");
      await paySetup(treasurer, "Tari Guru Mapel", { "Gaji pokok": "4000000" });
      await treasurer.shot("04-orang");
    } else {
      await treasurer.button(/Tari Guru Mapel/).click();
      await expect(treasurer.amount("Gaji pokok")).toHaveValue(/4\.000\.000/);
      await treasurer.amount("Cicilan koperasi").fill("250000");
      // Work that was not saved holds the page.
      await treasurer.button("Kembali ke daftar pegawai").click();
      await expect(treasurer.page.getByText("Perubahan belum disimpan")).toBeVisible();
      await treasurer.shot("04-belum-disimpan");
      await treasurer.page
        .getByRole("alertdialog")
        .getByRole("button", { name: "Tetap di sini" })
        .click();
      await expect(treasurer.amount("Cicilan koperasi")).toHaveValue(/250\.000/);
      await treasurer.button("Simpan").click();
      await expect(treasurer.page.getByText("Pengaturan gaji tersimpan").first()).toBeVisible();
      await treasurer.shot("05-orang");
      await treasurer.button("Kembali ke daftar pegawai").click();
      await paySetup(treasurer, "Wati Wali Kelas", { "Gaji pokok": "12000000" });
      await treasurer.button("Kembali ke daftar pegawai").click();
      await treasurer.shot("06-pegawai");
    }

    // No pay without the rates of the school.
    if (extra) {
      await treasurer.open("/payroll/runs");
      await treasurer.shot("10-belum-ada-gaji");
      await opensMonth(treasurer);
      await expect(treasurer.sheet.getByRole("alert").first()).toContainText(/tarif/i);
      await treasurer.shot("11-tanpa-tarif");
    }
    await treasurer.open("/payroll/tax");
    await treasurer.tab("Tarif");
    await expect(treasurer.main.getByRole("link").first()).toBeVisible();
    await treasurer.button("Tambah tarif").click();
    const month = extra ? currentMonth : nextMonth;
    await treasurer.choose("Berlaku mulai", month);
    await treasurer.field("Batas upah Jaminan Pensiun").fill("10547400");
    await treasurer.field("Upah minimum daerah").fill(extra ? "3000000" : "3200000");
    await treasurer.field("Dasar angka").fill("Angka contoh untuk uji");
    await treasurer.shot("12-tarif-baru");
    await treasurer.send("Simpan");
    await treasurer.shot("13-tarif");

    // The month: calculated, one slip changed, handed in.
    await treasurer.open("/payroll/runs");
    await opensMonth(treasurer);
    const net = extra ? /3\.840\.000/ : /3\.590\.000/;
    await expect(treasurer.button(/Tari Guru Mapel/)).toContainText(net);
    await treasurer.shot("14-draf");
    await treasurer.button(/Tari Guru Mapel/).click();
    await treasurer.shot("15-slip");
    await treasurer.press("Ubah slip");
    await treasurer.choose("Tambah komponen", "Tunjangan hari raya");
    await treasurer.field("Tunjangan hari raya").fill("1000000");
    await treasurer.shot("16-ubah-slip");
    await treasurer.send("Simpan");
    const raised = extra ? /4\.840\.000/ : /4\.590\.000/;
    await expect(treasurer.button(/Tari Guru Mapel/)).toContainText(raised);
    await treasurer.button("Ajukan").click();
    await treasurer.shot("17-ajukan");
    await treasurer.confirm("Ajukan");
    await expect(treasurer.main.getByText("Menunggu persetujuan")).toBeVisible();

    // The principal finds it among the tasks, sends it back once, and then approves.
    const head = await as(browser, "principal", width);
    await head.open("/tasks");
    await expect(head.main.getByText(/gaji menunggu persetujuan/)).toBeVisible();
    await head.open("/payroll/runs");
    await head.shot("20-daftar");
    await head.button(/Menunggu persetujuan/).click();
    await expect(head.button("Setujui")).toBeVisible();
    await head.shot("21-periksa");
    await head.button("Kembalikan").click();
    await head.field("Alasan").fill("Tunjangan hari raya perlu dicek lagi");
    await head.send("Kembalikan");
    await treasurer.page.reload();
    await expect(treasurer.main.getByText("Tunjangan hari raya perlu dicek lagi")).toBeVisible();
    await treasurer.shot("22-dikembalikan");
    await treasurer.button("Ajukan").click();
    await treasurer.confirm("Ajukan");
    await head.page.reload();
    await head.button("Setujui").click();
    await head.confirm("Setujui");
    await expect(head.main.getByText("Siap dibayar")).toBeVisible();

    // A payslip shows once the money went out.
    const teacher = await as(browser, "teacher", width);
    await teacher.open("/payroll/payslips");
    await expect(teacher.main.getByRole("heading", { name: "Slip gaji" })).toBeVisible();
    await expect(teacher.main.getByText(month)).toHaveCount(0);
    await treasurer.page.reload();
    await treasurer.button("Tandai dibayar").click();
    await pickDate(treasurer.sheet, "Tanggal dibayar", today);
    await treasurer.shot("23-dibayar");
    // Pay of a coming month cannot be marked as paid yet: its tax belongs to that month.
    if (extra) await treasurer.send("Tandai dibayar");
    else {
      await treasurer.press("Tandai dibayar");
      await expect(treasurer.sheet.getByRole("alert")).toContainText("awal bulan gaji ini");
      await treasurer.press("Batal");
    }
    const state = extra ? "Sudah dibayar" : "Siap dibayar";
    await expect(treasurer.main.getByText(state)).toBeVisible();
    await treasurer.shot("24-dibayar");
    await treasurer.main.getByText("Jurnal gaji").scrollIntoViewIfNeeded();
    await treasurer.shot("25-jurnal");
    await teacher.page.reload();
    await teacher.shot("30-slip-saya");
    await expect(teacher.main.getByText(nextMonth)).toHaveCount(0);
    await teacher.button(currentMonth).click();
    await expect(teacher.main.getByText(/4\.840\.000/).first()).toBeVisible();
    await teacher.shot("31-slip");
    const paper = await teacher.printed(() => teacher.button("Cetak slip").click(), "slip");
    expect(paper).toContain("Tari Guru Mapel");
    expect(paper).toMatch(/4\.840\.000/);

    // What goes to the tax office and BPJS.
    await treasurer.open("/payroll/tax");
    await expect(treasurer.main.getByText("Tari Guru Mapel")).toBeVisible();
    await treasurer.shot("40-pph");
    await treasurer.tab("BPJS");
    await treasurer.shot("41-bpjs");

    // A teacher reads nobody else's pay; the principal reads the setup without changing it.
    await teacher.open("/payroll/runs");
    await expect(teacher.main.getByText("Tidak ditemukan").first()).toBeVisible();
    await head.open("/payroll/components");
    await head.button(/Tari Guru Mapel/).click();
    await expect(head.main.getByText(/4\.000\.000/)).toBeVisible();
    await expect(head.main.getByRole("button", { name: "Simpan" })).toHaveCount(0);
    await head.shot("42-pengaturan-kepala");
    await Promise.all([treasurer, head, teacher].map(({ page }) => page.context().close()));
  });
}
