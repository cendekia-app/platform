import { type Browser, expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

const policies = "/foundation-org/policies";
const audits = "/foundation-org/audit";

/** A day of the calendar is named in full: "1 Desember 2026". */
const dayName = (day: number) => new RegExp(`(^|\\s)${day} \\p{L}+ \\d{4}$`, "u");

async function as(browser: Browser, role: Role, unit: string | undefined, width: number) {
  const page: Page = await asRole(browser, role, { width });
  page.setDefaultTimeout(15_000);
  const main = page.getByRole("main");
  const dialog = page.getByRole("dialog").last();
  return {
    page,
    main,
    dialog,
    open: (to: string) => page.goto(unit ? `${to}?unit=${unit}` : to),
    press: (name: string) => main.getByRole("button", { name, exact: true }).first().click(),
    /** Sends the open window and waits until the page took the answer. */
    send: async (name: string) => {
      await page
        .getByRole("dialog")
        .or(page.getByRole("alertdialog"))
        .getByRole("button", { name, exact: true })
        .click();
      await expect(page.getByRole("dialog")).toHaveCount(0);
      await expect(page.getByRole("alertdialog")).toHaveCount(0);
    },
    day: async (label: string, day: number) => {
      await dialog.getByLabel(label, { exact: true }).click();
      await page
        .getByRole("button", { name: dayName(day) })
        .first()
        .click();
    },
    shot: async (name: string) => {
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
      const dir = process.env.CDK_LIVE_SHOTS;
      if (!dir) return;
      await page.waitForTimeout(400);
      await page.screenshot({
        path: `${dir}/kelola-${name}-${width}.png`,
        fullPage: true,
        animations: "disabled",
      });
    },
  };
}

// The office writes, the school confirms and answers, the board reads (spec 0055, AC-005).
for (const width of [360, 1280]) {
  test(`a foundation issues a policy and follows a finding at ${width} px`, async ({ browser }) => {
    test.setTimeout(240_000);
    const { office: officeUnit, paying } = school();
    const office = await as(browser, "office_principal", officeUnit, width);
    const head = await as(browser, "csr_principal", paying, width);
    const board = await as(browser, "csr_board", undefined, width);
    const rule = `Kas dihitung dua orang ${width}`;
    const subject = `Kas dan tabungan ${width}`;

    await office.open("/foundation-org/profile");
    await expect(office.main.getByRole("heading", { level: 1 })).toBeVisible();
    if (width === 360) {
      await office.press("Isi profil");
      await office.dialog.getByLabel("Nomor akta pendirian").fill("12");
      await office.dialog.getByLabel("NPWP").fill("01.234.567.8-901.234");
      await office.shot("01-isi-profil");
      await office.send("Simpan");
      await office.press("Tambah pengurus");
      await office.dialog.getByLabel("Nama", { exact: true }).fill("Hasyim Asnawi");
      await office.dialog.getByLabel("Jabatan", { exact: true }).fill("Ketua");
      await office.send("Simpan");
    }
    await expect(office.main).toContainText("012345678901234");
    await expect(office.main).toContainText("Hasyim Asnawi");
    await office.shot("02-profil");

    await office.open(policies);
    await office.press("Tulis kebijakan");
    await office.dialog.getByLabel("Judul").fill(rule);
    await office.dialog.getByLabel("Isi kebijakan").fill("Kas dihitung bendahara dan satu saksi.");
    await office.shot("03-tulis-kebijakan");
    await office.send("Simpan draf");
    const own = office.main.getByRole("button", { name: new RegExp(rule) });
    await expect(own).toContainText("Draf");
    await own.click();
    await office.dialog.getByRole("button", { name: "Terbitkan" }).click();
    await expect(office.dialog.getByLabel("SD Contoh Sejahtera")).toBeChecked();
    await office.shot("04-terbitkan");
    await office.send("Terbitkan");
    await expect(own).toContainText("Dibaca 0 dari 1 sekolah");

    // The principal finds it in the tasks and reads it once.
    await head.open("/tasks");
    await expect(head.main.getByText("1 kebijakan perlu dibaca")).toBeVisible();
    await head.open(policies);
    await head.press("Baca");
    await expect(head.dialog).toContainText("Kas dihitung bendahara dan satu saksi.");
    await head.shot("05-baca-kebijakan");
    await head.send("Saya sudah membaca");
    await expect(head.main.getByRole("button", { name: "Baca", exact: true })).toHaveCount(0);
    // A school has no profile page.
    await head.open("/foundation-org/profile");
    await expect(head.main.getByRole("heading", { name: "Profil yayasan" })).toHaveCount(0);

    await office.open(audits);
    await office.press("Rencanakan audit");
    await office.dialog.getByRole("button", { name: "Sekolah", exact: true }).click();
    await office.page.getByRole("option", { name: "SD Contoh Sejahtera" }).click();
    await office.dialog.getByLabel("Yang diperiksa").fill(subject);
    await office.dialog.getByLabel("Ketua pemeriksa").fill("Hasyim Asnawi");
    await office.day("Periksa data dari", 1);
    await office.day("Periksa data sampai", 1);
    await office.day("Hari pertama pemeriksaan", 1);
    await office.day("Hari terakhir pemeriksaan", 28);
    await office.shot("06-rencana-audit");
    await office.send("Simpan");
    await office.main.getByRole("button", { name: new RegExp(subject) }).click();
    await office.press("Catat temuan");
    await office.dialog.getByLabel("Judul temuan").fill("Kas tidak dihitung tiap hari");
    await office.dialog.getByLabel("Apa yang ditemukan").fill("Enam hari tanpa catatan.");
    await office.dialog.getByLabel("Seharusnya bagaimana").fill("Dihitung setiap sore.");
    await office.shot("07-temuan");
    await office.dialog.getByRole("button", { name: "Lanjut" }).click();
    await office.dialog.getByLabel("Yang harus diperbaiki").fill("Tunjuk petugas pengganti.");
    await office.dialog.getByLabel("Batas perbaikan").click();
    await office.page.getByRole("button", { name: "Bulan berikutnya" }).click();
    await office.page
      .getByRole("button", { name: dayName(15) })
      .first()
      .click();
    await office.dialog.getByRole("button", { name: "Lanjut" }).click();
    await office.shot("08-temuan-periksa");
    await office.send("Simpan draf");

    // A draft is not for the school.
    await head.open(audits);
    await head.main.getByRole("button", { name: new RegExp(subject) }).click();
    await expect(head.main.getByText("Belum ada temuan")).toBeVisible();
    await office.press("Kirim ke sekolah");
    await office.send("Kirim ke sekolah");

    await head.open("/tasks");
    await expect(head.main.getByText("1 temuan perlu dijawab")).toBeVisible();
    await head.open(audits);
    await head.press("Buka audit");
    await head.press("Jawab temuan");
    await head.dialog.getByLabel("Apa yang sudah dilakukan").fill("Wakil kepala menggantikan.");
    await head.send("Jawab temuan");
    await expect(head.main).toContainText("Diperiksa kantor yayasan");
    await head.shot("09-sekolah-menjawab");

    await office.open("/tasks");
    await expect(office.main.getByText("1 jawaban temuan perlu diperiksa")).toBeVisible();
    await office.open(audits);
    await office.shot("10-kantor-menunggu");
    await office.press("Buka audit");
    await office.press("Terima");
    await office.send("Terima");
    await office.press("Tutup audit");
    await office.dialog.getByLabel("Kesimpulan").fill("Pencatatan kas sudah tertib.");
    await office.send("Tutup audit");
    await expect(office.main).toContainText("Pencatatan kas sudah tertib.");
    await office.shot("11-audit-selesai");

    // The board reads all three and can change none of them.
    await board.open(policies);
    await expect(board.main.getByRole("button", { name: new RegExp(rule) })).toContainText(
      "Dibaca 1 dari 1 sekolah",
    );
    await expect(board.main.getByRole("button", { name: "Tulis kebijakan" })).toHaveCount(0);
    await board.shot("12-pengurus-kebijakan");
    await board.open(audits);
    await board.main.getByRole("button", { name: new RegExp(subject) }).click();
    await expect(board.main).toContainText("Wakil kepala menggantikan.");
    await expect(board.main.getByRole("button", { name: "Catat temuan" })).toHaveCount(0);
    await board.open("/foundation-org/profile");
    await expect(board.main).toContainText("Hasyim Asnawi");
    await board.shot("13-pengurus-profil");
    await Promise.all([office, head, board].map(({ page }) => page.context().close()));
  });
}
