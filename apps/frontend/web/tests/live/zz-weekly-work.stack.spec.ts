import { expect, test } from "@playwright/test";

import { openMaths, teachToday } from "./lessons";
import { asRole, type Role, school } from "./stack";

for (const { width, group, homeroom, hour } of [
  { width: 360, group: "4A", homeroom: "homeroom_teacher", hour: 1 },
  { width: 1280, group: "4B", homeroom: "homeroom_4b", hour: 2 },
] as const) {
  test(`a planned lesson and its assignment for ${group} reach the grade book at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(180_000);
    const unit = school().units[0];
    const as = (role: Role) => asRole(browser, role, { width });
    const [operator, principal, own] = await Promise.all([
      as("operator"),
      as("principal"),
      as(homeroom),
    ]);
    await teachToday(
      operator,
      hour,
      await openMaths({ operator, principal, homeroom: own }, group),
    );

    const page = await as("teacher");
    const main = page.getByRole("main");
    const sheet = page.getByRole("dialog");
    const button = (name: string | RegExp) =>
      main.getByRole("button", { name }).filter({ visible: true });
    const shot = async (name: string, of = page) => {
      if (process.env.CDK_LIVE_SHOTS) {
        await of.waitForTimeout(350);
        await of.screenshot({
          path: `${process.env.CDK_LIVE_SHOTS}/${width}-belajar-${name}.png`,
          animations: "disabled",
        });
      }
      expect(await of.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    };
    const topic = `Pecahan senilai ${group}`;
    const field = (name: string | RegExp) => sheet.getByRole("textbox", { name });

    // From the lesson of today the teacher writes a plan, first unfinished.
    await page.goto(`/lms/plans?unit=${unit}`);
    await expect(main.getByText("Belum ada rencana").first()).toBeVisible();
    await shot("01-minggu");
    await button(`Pilih rencana Matematika ${group}`).first().click();
    await expect(sheet.getByRole("button", { name: "Tulis rencana" })).toBeVisible();
    await shot("02-pilih");
    await sheet.getByRole("button", { name: "Tulis rencana" }).click();
    await field("Topik").fill(topic);
    await field("Tujuan pembelajaran").fill("Murid menemukan pecahan yang senilai.");
    await shot("03-tulis");
    await sheet.getByRole("button", { name: "Simpan rencana" }).click();
    await expect(sheet).toHaveCount(0);
    await expect(main.getByText("Belum lengkap")).toBeVisible();
    await button(topic).click();
    await expect(main.getByText("Belum ditulis").first()).toBeVisible();
    await button("Cetak").click();
    await expect(main.getByText("DRAF")).toBeVisible();
    await button("Kembali ke rencana").click();

    // Then the rest of it, with a material that prints for the pupils.
    await button("Ubah").click();
    await field("Langkah pembelajaran").fill("Awal: melipat kertas.\nInti: membandingkan.");
    await field("Asesmen").fill("Tiga soal di akhir pertemuan.");
    await sheet.getByRole("button", { name: "Tambah bahan ajar" }).click();
    await field("Nama bahan 1").fill("Lembar kerja pecahan");
    await field("Isi bahan 1").fill("Lipat kertas menjadi dua bagian sama besar.");
    await shot("04-bahan");
    expect(await sheet.evaluate(({ scrollTop }) => scrollTop)).toBe(0);
    await sheet.getByRole("button", { name: "Simpan rencana" }).click();
    await expect(sheet).toHaveCount(0);
    await expect(main.getByText("Lengkap", { exact: true })).toBeVisible();
    await shot("05-rencana");
    await button("Cetak").click();
    await expect(main.getByText("DRAF")).toHaveCount(0);
    await expect(main.getByRole("article")).toContainText("Tiga soal di akhir pertemuan.");
    await shot("06-cetak");
    await main.getByRole("tab", { name: "Bahan ajar" }).click();
    await expect(main.getByRole("article")).toContainText("Lipat kertas");
    await shot("07-cetak-bahan");
    await button("Kembali ke rencana").click();
    await button("Kembali ke daftar rencana").click();
    await main.getByRole("tab", { name: "Semua rencana" }).click();
    await expect(button(new RegExp(topic))).toBeVisible();
    await shot("08-semua");

    // The principal sees who has planned, and reads.
    await principal.goto(`/lms/plans?unit=${unit}`);
    const head = principal.getByRole("main");
    await expect(head.getByRole("button", { name: /Tari Guru Mapel/ })).toBeVisible();
    await shot("09-kepala", principal);
    await head.getByRole("button", { name: /Tari Guru Mapel/ }).click();
    await head.getByRole("button", { name: topic }).click();
    await expect(head.getByText("Tiga soal di akhir pertemuan.")).toBeVisible();
    await expect(head.getByRole("button", { name: /^(Ubah|Salin)$/ })).toHaveCount(0);
    await shot("10-kepala-rencana", principal);

    // Work for the class: what came in, two exceptions and the scores.
    const title = `Latihan pecahan ${group}`;
    await page.goto(`/lms/assignments?unit=${unit}`);
    await button("Beri tugas").first().click();
    const box = sheet.getByRole("checkbox", { name: group });
    if (!(await box.isChecked())) await box.click();
    await field("Nama tugas").fill(title);
    await field("Materi yang dinilai").fill("pecahan senilai");
    await field("Petunjuk").fill("Kerjakan halaman 24 di buku tulis.");
    await shot("11-beri");
    await sheet.getByRole("button", { name: "Beri tugas" }).click();
    await expect(sheet).toHaveCount(0);
    await button(new RegExp(title)).click();
    await expect(main.getByRole("heading", { name: `${title}, ${group}` })).toBeVisible();
    await shot("12-kosong");
    await button("Kirim ke buku nilai").click();
    await expect(page.getByRole("alertdialog")).toContainText("murid belum lengkap");
    await page.getByRole("alertdialog").getByRole("button").click();
    await button("Semua mengumpulkan").click();
    const states = main.getByRole("combobox", { name: /^Pengumpulan / });
    const pick = async (row: number, state: string) => {
      await states.nth(row).press("Enter");
      await page.getByRole("option", { name: state, exact: true }).press("Enter");
    };
    await pick(0, "Belum mengumpulkan");
    await pick(1, "Terlambat");
    const scores = main.getByRole("textbox", { name: /^Nilai / });
    await scores.nth(1).click();
    const count = await scores.count();
    for (let i = 1; i < count; i++) {
      await page.keyboard.type(String(70 + ((i * 7) % 30)));
      await page.keyboard.press("Enter");
    }
    await shot("13-dicatat");
    await button("Simpan catatan").click();
    await expect(main.getByText(/perubahan belum disimpan/)).toHaveCount(0);
    await expect(main.getByText("Tercatat")).toBeVisible();
    await shot("14-tersimpan");
    await button("Kirim ke buku nilai").click();
    await shot("15-kirim");
    await sheet.getByRole("button", { name: "Kirim ke buku nilai" }).click();
    await expect(main.getByText("Di buku nilai")).toBeVisible();
    await button("Kembali ke daftar tugas").click();
    await expect(button(new RegExp(title))).toBeVisible();
    // Without its class column a phone would show the same work for two classes alike.
    if (width < 768)
      await expect(
        button(new RegExp(title)).getByText(group, { exact: true }).filter({ visible: true }),
      ).toBeVisible();
    await shot("16-daftar");

    // The office has no way in, and the grade book has the scores.
    await operator.goto(`/lms/assignments?unit=${unit}`);
    await expect(operator.getByText(title)).toHaveCount(0);
    await page.goto(`/assessment/gradebook?unit=${unit}`);
    await main
      .getByRole("button", { name: new RegExp(group) })
      .first()
      .click();
    if (width < 768) {
      await main.getByRole("combobox", { name: "Penilaian" }).press("Enter");
      await page.getByRole("option", { name: title }).press("Enter");
    }
    await expect(main.getByText(title).first()).toBeVisible();
    await shot("17-buku-nilai");
    for (const one of [operator, principal, own, page]) await one.context().close();
  });
}
