import { type APIRequestContext, expect, type Page, test } from "@playwright/test";

import { gallery, shot as shoot } from "./family";
import { asRole, school } from "./stack";

const shot = (page: Page, width: number, name: string, fullPage = false) =>
  shoot(page, "daftar", width, name, fullPage);
const main = (page: Page) => page.getByRole("main");

// A family without an account and the office take one child from the form to the seat (spec 0039, AC-010).
for (const width of [360, 1280]) {
  test(`a family applies online and takes its seat at ${width} px`, async ({ browser }) => {
    test.setTimeout(180_000);
    const unit = school().units[0];
    const [operator, principal, family] = await Promise.all([
      asRole(browser, "operator", { width }),
      asRole(browser, "principal", { width }),
      asRole(browser, "visitor", { width }),
    ]);
    for (const page of [operator, principal, family]) page.setDefaultTimeout(15_000);
    const waveName = `Gelombang online ${width}`;
    const wave = await openWave(operator.request, principal.request, unit, waveName);
    const child = `Dewi Contoh ${width}`;
    const address = `sd-contoh-${width}`;
    const form = operator.getByRole("dialog");

    // The school opens its page and gets the link.
    await operator.goto(`/admissions/waves?unit=${unit}`);
    await main(operator).getByRole("button", { name: "Atur halaman" }).click();
    await form.getByLabel("Alamat halaman").fill(address);
    const publish = form.getByRole("switch");
    if ((await publish.getAttribute("aria-checked")) === "false") await publish.click();
    await shot(operator, width, "1-atur-halaman");
    await form.getByRole("button", { name: "Simpan" }).click();
    await expect(form).toHaveCount(0);
    await expect(main(operator).getByText(`/daftar/${address}`)).toBeVisible();
    await shot(operator, width, "2-halaman-dibuka");

    // A visitor sees the school and its waves, nothing of the people in it.
    await family.goto("/daftar/sekolah-lain");
    await expect(family.getByText("Halaman ini tidak ditemukan")).toBeVisible();
    await family.goto(`/daftar/${address}`);
    await expect(family.getByRole("heading", { level: 1 })).toContainText("Daftar ke");
    await gallery(family, width, "formulir", true);
    await family.getByRole("button", { name: "Simpan dan lanjut" }).click();
    await expect(family.getByText("Wajib diisi.").first()).toBeVisible();
    await shot(family, width, "3-belum-lengkap", true);
    // A page with one open wave asks nothing about it.
    const choice = family.getByRole("radio", { name: waveName });
    if (await choice.count()) await choice.click();
    else await expect(family.getByText(waveName)).toBeVisible();
    await fillFamily(family, child);
    await family.getByRole("checkbox", { name: /Saya wali anak ini/ }).click();
    await shot(family, width, "4-formulir", true);
    await expect(family.getByText("Uang pangkal Rp 1.500.000")).toBeVisible();
    await next(family);
    await expect(family.getByText("Langkah pertama tersimpan")).toBeVisible();
    const code = (await family.getByText(/^[0-9A-Z]{4}(-[0-9A-Z]{4}){3}$/).textContent())!;
    await shot(family, width, "5-kode");
    await family.getByRole("link", { name: "Lanjutkan pendaftaran" }).click();

    // Step by step: a part about health needs its own agreement, and a reload goes on where the family stopped.
    await expect(family.getByText("Belum dikirim")).toBeVisible();
    await expect(family.getByText("Langkah 2 dari 5")).toBeVisible();
    await family.getByLabel("Nama panggilan").fill("Dewi");
    await shot(family, width, "6a-langkah", true);
    await gallery(family, width, "langkah", true);
    await next(family);
    await family.getByLabel("Kebutuhan khusus").fill("Memakai alat bantu dengar");
    await next(family);
    await expect(family.getByRole("alert")).toContainText("menyetujui");
    await shot(family, width, "6b-persetujuan", true);
    await family.getByRole("checkbox", { name: /data kesehatan/ }).click();
    await next(family);
    await expect(family.getByText("Langkah 4 dari 5")).toBeVisible();
    await family.reload();
    await expect(family.getByText("Langkah 4 dari 5")).toBeVisible();
    await next(family);
    await expect(family.getByText("Isi dulu sebelum mengirim")).toBeVisible();
    await expect(family.getByRole("button", { name: "Kirim pendaftaran" })).toBeDisabled();
    await shot(family, width, "6c-belum-lengkap", true);
    await family.getByRole("button", { name: "Kembali" }).click();
    await family.getByRole("combobox", { name: "Pilihan program" }).press("Enter");
    await family.getByRole("option", { name: "Tahfizh" }).press("Enter");
    await next(family);

    // The family adds the photo the school asks for and sends the form.
    await expect(family.getByText("1 foto belum ada")).toBeVisible();
    await family.getByLabel("Kartu keluarga", { exact: true }).setInputFiles({
      name: "kartu.png",
      mimeType: "image/png",
      buffer: await family.screenshot(),
    });
    await expect(family.getByText("Semua foto sudah diterima sekolah.")).toBeVisible();
    await shot(family, width, "6-foto", true);
    await family.getByRole("button", { name: "Kirim pendaftaran" }).click();
    await expect(family.getByText("Menunggu diperiksa sekolah")).toBeVisible();
    await gallery(family, width, "pendaftaran", true);

    // The office looks at the form and asks for a correction.
    await operator.goto(`/admissions/waves?unit=${unit}&gelombang=${wave}`);
    await expect(main(operator).getByText("Pendaftar online (1 menunggu)")).toBeVisible();
    await shot(operator, width, "7-antrean");
    await gallery(operator, width, "antrean");
    await main(operator)
      .getByRole("button", { name: new RegExp(child) })
      .click();
    const photo = form.getByRole("img", { name: "Buka foto Kartu keluarga" });
    await expect
      .poll(() => photo.evaluate((image) => (image as HTMLImageElement).naturalWidth))
      .toBeGreaterThan(0);
    await shot(operator, width, "8-formulir-masuk");
    await expect(form.getByText("alat bantu dengar")).toHaveCount(0);
    await form.getByRole("button", { name: "Buka Kesehatan" }).click();
    await expect(form.getByText("alat bantu dengar")).toBeVisible();
    await shot(operator, width, "8b-kesehatan");
    await form.getByRole("button", { name: "Tutup" }).click();
    await form.getByRole("button", { name: "Lihat Pertanyaan sekolah" }).click();
    await expect(form.getByText("Tahfizh")).toBeVisible();
    await form.getByRole("button", { name: "Tutup" }).click();
    await gallery(operator, width, "formulir-masuk");
    await form.getByRole("button", { name: "Minta perbaikan" }).click();
    await form.getByLabel("Yang perlu diperbaiki").fill("Tempat lahir belum diisi");
    await form.getByRole("button", { name: "Minta perbaikan" }).click();
    await expect(form.getByText("Diperbaiki keluarga")).toBeVisible();
    await operator.keyboard.press("Escape");

    await family.reload();
    await expect(family.getByText("Tempat lahir belum diisi")).toBeVisible();
    await shot(family, width, "9-perlu-diperbaiki", true);
    await family.getByLabel("Tempat lahir").fill("Bandung");
    for (const step of [2, 3, 4, 5]) {
      await next(family);
      await expect(family.getByText(`Langkah ${step} dari 5`)).toBeVisible();
    }
    await family.getByRole("button", { name: "Kirim lagi" }).click();
    await expect(family.getByText("Menunggu diperiksa sekolah")).toBeVisible();

    // The office takes the form in with the original in hand, and the principal decides.
    await operator.reload();
    await main(operator)
      .getByRole("button", { name: new RegExp(child) })
      .click();
    await expect(form.getByText(/Bandung/)).toBeVisible();
    await form.getByRole("button", { name: "Terima formulir" }).click();
    await form.getByRole("checkbox", { name: "Kartu keluarga" }).click();
    await shot(operator, width, "10-terima");
    await form.getByRole("button", { name: "Terima formulir" }).click();
    await expect(form.getByText("Siap diputuskan")).toBeVisible();
    await expect(form.getByText("Online", { exact: true })).toBeVisible();
    await operator.keyboard.press("Escape");
    await family.reload();
    await expect(family.getByText("Terdaftar", { exact: true })).toBeVisible();
    await main(operator).getByRole("button", { name: "Ajukan keputusan" }).click();
    await form.getByRole("button", { name: "Ajukan ke kepala sekolah" }).click();
    await expect(form).toHaveCount(0);
    await principal.goto(`/admissions/waves?unit=${unit}&gelombang=${wave}`);
    await main(principal).getByRole("button", { name: "Tinjau usulan" }).click();
    await principal.getByRole("button", { name: "Setujui" }).click();
    await expect(principal.getByRole("dialog")).toHaveCount(0);

    // The family takes the seat. The office sees who did it, and a new code ends the old one.
    await family.reload();
    await expect(family.getByText("Dapat kursi")).toBeVisible();
    await shot(family, width, "11-dapat-kursi", true);
    await letter(family, width, "mendapat kursi");
    await family.getByRole("button", { name: "Ambil kursi" }).click();
    await expect(family.getByText("Kursi sudah diambil")).toBeVisible();
    await expect(family.getByText(/Lengkapi daftar ulang di bawah/)).toBeVisible();
    await shot(family, width, "12-kursi-diambil", true);

    // The later part: a question, a statement of the school and one more paper.
    const part = family.getByRole("dialog");
    await family.getByRole("button", { name: "Isi Sekolah sebelumnya" }).click();
    await part.getByLabel("Kabupaten atau kota").fill("Depok");
    await part.getByRole("button", { name: "Simpan" }).click();
    await family.getByRole("button", { name: "Baca Tata tertib" }).click();
    await expect(part.getByText("Kami mengikuti tata tertib.")).toBeVisible();
    await shot(family, width, "12b-pernyataan");
    await part.getByRole("button", { name: "Saya setuju" }).click();
    await expect(family.getByText(/^Disetujui \d/)).toBeVisible();
    await family.getByLabel("Pas foto", { exact: true }).setInputFiles({
      name: "foto.png",
      mimeType: "image/png",
      buffer: await family.screenshot(),
    });
    await expect(family.getByText("Semua foto sudah diterima sekolah.")).toBeVisible();
    await expect(family.getByText(/Tunjukkan dokumen asli/)).toBeVisible();
    await gallery(family, width, "daftar-ulang", true);
    await letter(family, width, "kursinya sudah diambil");
    await operator.reload();
    await main(operator).getByRole("tab", { name: "Semua" }).click();
    const online = operator.locator('[data-slot="card"]').filter({ hasText: "Pendaftar online" });
    await online.getByRole("button", { name: new RegExp(child) }).click();
    await form.getByRole("button", { name: "Buat kode baru" }).click();
    const dialog = operator.getByRole("alertdialog");
    await dialog.getByRole("button", { name: "Buat kode baru" }).click();
    await expect(dialog.getByText(/^[0-9A-Z]{4}(-[0-9A-Z]{4}){3}$/)).toBeVisible();
    await shot(operator, width, "13-kode-baru");
    await dialog.getByRole("button", { name: "Selesai" }).click();
    await operator.keyboard.press("Escape");
    await family.goto("/pendaftaran");
    await family.getByLabel("Kode pendaftaran").fill(code);
    await family.getByRole("button", { name: "Buka pendaftaran" }).click();
    await expect(family.getByText("Kode pendaftaran tidak cocok")).toBeVisible();
    await shot(family, width, "14-kode-lama");
    expect(
      await family.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
    ).toBeLessThanOrEqual(0);

    // Without an account nothing of the office opens.
    const refused = await family.request.get(`/api/v1/admission/intakes/${wave}/submissions`, {
      headers: { "X-Unit-ID": unit },
    });
    expect(refused.status()).toBe(401);
    for (const page of [operator, principal, family]) await page.context().close();
  });
}

/** An open wave of one seat. Making one on the screen is the journey of the counter. */
async function openWave(
  operator: APIRequestContext,
  principal: APIRequestContext,
  unit: string,
  name: string,
) {
  const headers = { "X-Unit-ID": unit };
  const items = async (path: string) => {
    const answer = await operator.get(`/api/v1${path}?limit=20`, { headers });
    return ((await answer.json()) as { items: { id: string; name: string; status?: string }[] })
      .items;
  };
  const year = (await items("/roster/school-years")).find(({ status }) => status !== "closed")!;
  const grade = (await items("/roster/grade-levels")).find((level) => level.name === "Kelas 4")!;
  const today = new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Jakarta" }).format(new Date());
  const made = await operator.post("/api/v1/admission/intakes", {
    headers: { ...headers, "Idempotency-Key": crypto.randomUUID() },
    data: {
      name,
      schoolYearId: year.id,
      gradeLevelId: grade.id,
      opensOn: today,
      endsOn: today,
      seats: 1,
      order: "registered",
      documents: ["family_card"],
      laterDocuments: ["photo"],
      information: "Uang pangkal Rp 1.500.000",
      form: {
        asks: [
          { part: "child", field: "nickname", required: true },
          { part: "health", field: "needs", required: true },
          { part: "previous_school", field: "city", later: true, required: true },
        ],
        questions: [
          {
            kind: "choice",
            label: "Pilihan program",
            choices: ["Tahfizh", "Reguler"],
            required: true,
          },
        ],
        ownPapers: [],
        statements: [{ title: "Tata tertib", text: "Kami mengikuti tata tertib." }],
      },
    },
  });
  expect(made.status(), await made.text()).toBe(201);
  const { id, version } = (await made.json()) as { id: string; version: number };
  const opened = await principal.post(`/api/v1/admission/intakes/${id}/open`, {
    headers: { ...headers, "If-Match": `"${version}"` },
  });
  expect(opened.status(), await opened.text()).toBe(200);
  return id;
}

/** The result on paper, for this family only. */
async function letter(page: Page, width: number, says: string) {
  await page.evaluate(() => {
    window.print = () => undefined;
  });
  await page.getByRole("button", { name: "Cetak surat hasil" }).click();
  await expect(page.locator(".doc-print .doc-sheet")).toContainText(says);
  if (process.env.CDK_LIVE_SHOTS)
    await page.pdf({
      path: `${process.env.CDK_LIVE_SHOTS}/surat-${says.split(" ")[0]}-${width}.pdf`,
      preferCSSPageSize: true,
    });
  await page.evaluate(() => window.dispatchEvent(new Event("afterprint")));
  await expect(page.locator(".doc-print")).toHaveCount(0);
}

const next = (page: Page) => page.getByRole("button", { name: "Simpan dan lanjut" }).click();

async function fillFamily(page: Page, child: string) {
  await page.getByRole("textbox", { name: "Nama lengkap" }).first().fill(child);
  await page.getByRole("radio", { name: "Perempuan" }).click();
  await page.getByRole("textbox", { name: "Tanggal lahir" }).pressSequentially("06052017");
  await page.getByRole("textbox", { name: "Nama lengkap" }).last().fill("Wali Contoh");
  await page.getByRole("combobox", { name: "Hubungan dengan anak" }).press("Enter");
  await page.getByRole("option", { name: "Ibu", exact: true }).press("Enter");
  await page.getByRole("textbox", { name: "Nomor HP" }).fill("0812 0000 5678");
}
