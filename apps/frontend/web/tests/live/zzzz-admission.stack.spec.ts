import { type Browser, expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

const shot = async (page: Page, width: number, name: string) => {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({ path: `${dir}/${width}-spmb-${name}.png`, animations: "disabled" });
};

for (const [index, width] of [360, 1280].entries()) {
  test(`a family goes from the counter to the student list at ${width} px`, async ({ browser }) => {
    test.setTimeout(180_000);
    const { units, students } = school();
    const unit = units[0];
    const url = `/admissions/waves?unit=${unit}`;
    const wave = `Gelombang ${width}`;
    const operator = await as(browser, "operator", width);
    const principal = await as(browser, "principal", width);
    const form = operator.getByRole("dialog");

    // The operator prepares a wave of two seats and cannot open it.
    await operator.goto(url);
    await button(operator, "Buat gelombang").click();
    await form.getByRole("textbox", { name: "Nama gelombang" }).fill(wave);
    await choose(operator, "Masuk ke kelas", "Kelas 4");
    await form.getByRole("button", { name: "Lanjut" }).click();

    // The usual form of this kind of school is chosen already. The school adds one question of its own.
    await expect(form.getByRole("combobox", { name: "Mulai dari" })).toContainText("SD atau MI");
    await form.getByRole("button", { name: /^Pertanyaan \d/ }).click();
    await expect(
      form.getByRole("combobox", { name: "Kapan Nama panggilan ditanya" }),
    ).toContainText("Saat mendaftar");
    await shot(operator, width, "1a-pertanyaan");
    await form.getByRole("button", { name: /^Pertanyaan buatan sekolah/ }).click();
    await form.getByRole("button", { name: "Tambah pertanyaan" }).click();
    await form.getByRole("button", { name: "Lanjut" }).click();
    await expect(form.getByRole("alert")).toContainText("Tulis semua pertanyaan");
    await form
      .getByRole("textbox", { name: "Pertanyaan", exact: true })
      .fill("Tahu sekolah ini dari mana");
    await shot(operator, width, "1b-pertanyaan-sekolah");
    await form.getByRole("button", { name: /^Dokumen/ }).click();
    await shot(operator, width, "1c-dokumen");
    await form.getByRole("button", { name: /^Pernyataan wali/ }).click();
    await expect(form.getByLabel("Isi pernyataan").first()).toHaveValue(/tata tertib|berkas/);
    await shot(operator, width, "1e-pernyataan");
    await form.getByRole("button", { name: "Lanjut" }).click();
    await today(operator, "Hari pertama");
    await today(operator, "Hari terakhir");
    await form.getByRole("textbox", { name: "Jumlah kursi" }).fill("2");
    // The first grade of a primary school takes no test and no score. This school decides without steps.
    await expect(form.getByRole("radio", { name: /^Nilai seleksi/ })).toBeDisabled();
    await expect(form.getByRole("checkbox", { name: /^Tes tertulis/ })).toBeDisabled();
    await shot(operator, width, "1d-seleksi");
    for (const step of ["Observasi", "Wawancara orang tua"])
      await form.getByRole("checkbox", { name: step }).click();
    await form.getByRole("button", { name: "Lanjut" }).click();
    await shot(operator, width, "1-buat");
    await form.getByRole("button", { name: "Simpan gelombang" }).click();
    await expect(form).toHaveCount(0);
    await expect(
      main(operator).getByText("Menunggu kepala sekolah membuka pendaftaran"),
    ).toBeVisible();
    await expect(button(operator, "Buka pendaftaran")).toHaveCount(0);

    await principal.goto(url);
    await main(principal)
      .getByRole("button", { name: new RegExp(wave) })
      .click();
    await shot(principal, width, "2-tinjau");
    await button(principal, "Buka pendaftaran").click();
    await principal
      .getByRole("alertdialog")
      .getByRole("button", { name: "Buka pendaftaran" })
      .click();
    await expect(main(principal).getByText("Belum ada pendaftar")).toBeVisible();
    await expect(button(principal, "Daftarkan anak")).toHaveCount(0);

    // Three families come. The second child looks like a pupil the school already has; the answer to the first
    // registration is lost once and the retry keeps one number.
    const known = students["4A"]![index + 1]!;
    const pupil = (await (
      await operator.request.get(`/api/v1/people/students/${known.studentId}`, {
        headers: { "X-Unit-ID": unit },
      })
    ).json()) as { fullName: string; birthDate: string };
    const [first, third] = [`Arum Contoh ${width}`, `Cakra Contoh ${width}`];
    await operator.reload();
    await button(operator, "Daftarkan anak").click();
    await operator.route(
      "**/applications",
      async (route) => {
        await route.fetch();
        await route.abort();
      },
      { times: 1 },
    );
    await fill(operator, first, "2017-05-06", ["Akta kelahiran", "Kartu keluarga"]);
    await form.getByRole("button", { name: "Daftarkan", exact: true }).click();
    await expect(form.getByRole("alert")).toBeVisible();
    await form.getByRole("button", { name: "Daftarkan", exact: true }).click();
    await expect(form.getByText("1", { exact: true })).toBeVisible();
    await shot(operator, width, "3-nomor");
    await form.getByRole("button", { name: "Isi Pertanyaan sekolah" }).click();
    await form.getByLabel("Tahu sekolah ini dari mana").fill("Tetangga");
    await form.getByRole("button", { name: "Simpan" }).click();
    await expect(form.getByRole("button", { name: "Ubah Pertanyaan sekolah" })).toBeVisible();
    await form.getByRole("button", { name: "Daftarkan berikutnya" }).click();
    await fill(operator, pupil.fullName, pupil.birthDate, ["Akta kelahiran", "Kartu keluarga"]);
    await form.getByRole("button", { name: "Daftarkan", exact: true }).click();
    await form.getByRole("button", { name: "Daftarkan berikutnya" }).click();
    await fill(operator, third, "2017-08-09", ["Akta kelahiran"]);
    await form.getByRole("button", { name: "Daftarkan", exact: true }).click();
    await expect(form.getByText(/1 dokumen belum ditunjukkan/)).toBeVisible();
    await form.getByRole("button", { name: "Selesai" }).click();
    await expect(main(operator).getByText("2 pendaftar siap diputuskan")).toBeVisible();

    // The family comes back with the missing paper.
    await row(operator, third).click();
    await form.getByRole("button", { name: "Ubah data" }).click();
    await form.getByRole("checkbox", { name: "Kartu keluarga" }).click();
    await form.getByRole("button", { name: "Simpan" }).click();
    await expect(form.getByText("Sudah dilihat", { exact: true })).toHaveCount(2);
    await operator.keyboard.press("Escape");
    await expect(main(operator).getByText("3 pendaftar siap diputuskan")).toBeVisible();

    // One proposal, decided once by the principal.
    await button(operator, "Ajukan keputusan").click();
    await shot(operator, width, "4-ajukan");
    await form.getByRole("button", { name: "Ajukan ke kepala sekolah" }).click();
    await button(operator, "Lihat usulan").click();
    await expect(form.getByText("Ditawari kursi (2)")).toBeVisible();
    await expect(form.getByRole("button", { name: "Setujui" })).toHaveCount(0);
    await operator.keyboard.press("Escape");
    await principal.reload();
    await button(principal, "Tinjau usulan").click();
    await expect(principal.getByText("Menjadi cadangan (1)")).toBeVisible();
    await shot(principal, width, "5-keputusan");
    await principal.getByRole("button", { name: "Setujui" }).click();
    await expect(principal.getByRole("dialog")).toHaveCount(0);

    // The first family gives up, so its seat goes to the reserve.
    await operator.reload();
    await row(operator, first).click();
    await form.getByRole("button", { name: "Mundur" }).click();
    await form.getByRole("textbox", { name: "Alasan" }).fill("Pindah kota");
    await form.getByRole("button", { name: "Mundur" }).click();
    await expect(form.getByText("Pindah kota")).toBeVisible();
    await operator.keyboard.press("Escape");
    await button(operator, "Tawarkan kursi").click();
    await form.getByRole("button", { name: "Tawarkan kursi" }).click();
    await expect(operator.getByText(`Kursi ditawarkan ke ${third}`)).toBeVisible();
    for (const name of [pupil.fullName, third]) {
      await row(operator, name).click();
      await form.getByRole("button", { name: "Catat kursi diambil" }).click();
      await expect(form.getByText("Kursi diambil", { exact: true }).first()).toBeVisible();
      await expect(form.getByRole("button", { name: "Mundur" })).toBeEnabled(); // saved, so the window may close
      if (name === third) await reRegister(operator, width);
      await operator.keyboard.press("Escape");
      await expect(form).toHaveCount(0);
    }
    await shot(operator, width, "6-daftar-ulang");

    // One becomes a student at once; the other waits until the operator says it is another child.
    await button(operator, "Jadikan murid").click();
    await expect(form.getByText(/belum lengkap/)).toHaveCount(2);
    await shot(operator, width, "6c-jadikan-murid");
    await form.getByRole("button", { name: "Jadikan 2 murid" }).click();
    await expect(form.getByRole("alert")).toHaveText(/Sudah ada murid dengan nama/);
    await shot(operator, width, "7-mirip");
    await form.getByRole("checkbox", { name: /Ini anak lain/ }).click();
    await form.getByRole("button", { name: "Jadikan 1 murid" }).click();
    await expect(form).toHaveCount(0);
    await expect(main(operator).getByText("Langkah berikutnya")).toHaveCount(0);
    expect(await operator.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    await shot(operator, width, "8-selesai");

    await operator.goto(`/people-data/students?unit=${unit}`);
    await main(operator).getByRole("textbox").first().fill(third);
    await expect(row(operator, third)).toHaveCount(1);

    // Whoever has no part in the intake reads nothing of it.
    const teller = await as(browser, "teller", width);
    const refused = await teller.request.get("/api/v1/admission/intakes", {
      headers: { "X-Unit-ID": unit },
    });
    expect(refused.status()).toBe(403);
    for (const page of [operator, principal, teller]) await page.context().close();
  });
}

/** The guardian brings the photo and agrees to the statements at the counter. One question stays open. */
async function reRegister(page: Page, width: number) {
  const form = page.getByRole("dialog");
  await expect(form.getByText("4 belum lengkap")).toBeVisible();
  await shot(page, width, "6a-kursi-diambil");
  await form.getByRole("button", { name: "Catat daftar ulang" }).click();
  await form.getByRole("checkbox", { name: "Pas foto" }).click();
  await form.getByRole("checkbox", { name: "Data dan berkas benar" }).click();
  await form.getByRole("checkbox", { name: "Tata tertib sekolah" }).click();
  await expect(form.getByLabel("Nama wali yang menyetujui")).toHaveValue("Wali Contoh");
  await shot(page, width, "6b-daftar-ulang-loket");
  await form.getByRole("button", { name: "Simpan" }).click();
  await expect(form.getByText("1 belum lengkap")).toBeVisible();
  await expect(form.getByText(/^Disetujui Wali Contoh/)).toHaveCount(2);
  await expect(form.getByRole("button", { name: "Cetak surat hasil" })).toBeVisible();
}

const as = (browser: Browser, role: Role, width: number) => asRole(browser, role, { width });
const main = (page: Page) => page.getByRole("main");
const button = (page: Page, name: string) =>
  main(page).getByRole("button", { name }).filter({ visible: true });
const row = (page: Page, name: string) =>
  main(page).getByRole("button", { name: new RegExp(name) });

async function choose(page: Page, label: string, option: string) {
  await page.getByRole("dialog").getByRole("combobox", { name: label }).press("Enter");
  await page.getByRole("option", { name: option, exact: true }).press("Enter");
}

async function today(page: Page, label: string) {
  await page
    .getByRole("dialog")
    .getByRole("button", { name: new RegExp(`^${label}`) })
    .click();
  const day = page.locator('button[aria-current="date"]');
  await day.click();
  await expect(day).toHaveCount(0);
}

async function fill(page: Page, name: string, birthDate: string, papers: string[]) {
  const form = page.getByRole("dialog");
  await form.getByRole("textbox", { name: "Nama lengkap" }).first().fill(name);
  await form.getByRole("radio", { name: "Perempuan" }).click();
  await form
    .getByRole("textbox", { name: "Tanggal lahir" })
    .pressSequentially(birthDate.split("-").toReversed().join(""));
  await form.getByRole("textbox", { name: "Nama lengkap" }).last().fill("Wali Contoh");
  await choose(page, "Hubungan dengan anak", "Ibu");
  await form.getByRole("textbox", { name: "Nomor HP" }).fill("0812 0000 1234");
  for (const paper of papers) await form.getByRole("checkbox", { name: paper }).click();
  await form.getByRole("checkbox", { name: /Wali setuju/ }).click();
}
