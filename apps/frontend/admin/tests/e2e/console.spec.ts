import { expect, test } from "@playwright/test";

import { id, questionTicket, serveConsole } from "./console-api";

const pages = {
  "/": "Ringkasan",
  "/foundations": "Yayasan",
  "/agreements": "Langganan",
  "/support": "Tiket bantuan",
  "/invoices": "Tagihan langganan",
  "/plans": "Paket",
  "/credits": "Kredit layanan",
  "/activation": "Aktivasi uji coba",
  "/regional-checks": "Pemeriksaan aturan daerah",
  "/reconciliation-runs": "Riwayat pemeriksaan saldo",
  "/incidents": "Insiden data",
  "/features": "Fitur",
  "/audit": "Audit",
};

for (const [path, title] of Object.entries(pages))
  test(`${path} opens and fits the screen`, async ({ page }) => {
    await serveConsole(page);
    await page.goto(path);
    await expect(page.getByRole("heading", { level: 1 })).toContainText(title);
    await expect(page.getByText("Coba lagi")).toHaveCount(0);
    const spill = await page.evaluate(
      () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
    );
    expect(spill).toBeLessThanOrEqual(0);
  });

test("the overview puts legal deadlines and money before a waiting ticket", async ({ page }) => {
  await serveConsole(page);
  await page.goto("/");
  const work = page.locator("section").filter({ hasText: "Perlu ditindak" }).getByRole("listitem");
  await page.getByRole("button", { name: /7/ }).click(); // the seventh waits behind "show all"
  await expect(work).toContainText([
    "Pemberitahuan insiden belum dikirim",
    "Saldo tidak cocok",
    "Cek transfer Rp 500.000",
    "Cek transfer Rp 2.000.000",
    "Sekolah ingin bergabung",
    "Tiket belum dibalas",
    "Langganan segera habis",
  ]);
  await work.filter({ hasText: "Saldo tidak cocok" }).getByRole("link").click();
  await expect(page).toHaveURL(/reconciliation-runs/);
});

test("the overview names what it could not load instead of showing zero", async ({ page }) => {
  await serveConsole(page, { broken: "/incidents" });
  await page.goto("/");
  await expect(page.getByText("Belum dapat dimuat: Insiden data.")).toBeVisible({
    timeout: 20_000,
  });
});

test("a new foundation is saved and its page opens", async ({ page }) => {
  const sent = await serveConsole(page);
  await page.goto("/foundations");
  await page.getByRole("button", { name: "Tambah yayasan" }).click();
  const form = page.getByRole("dialog");
  await form.getByRole("button", { name: "Simpan" }).click();
  await expect(form.getByRole("alert")).toBeVisible();
  expect(sent).toHaveLength(0);
  await form.getByLabel("Nama yayasan").fill("Yayasan Contoh");
  await form.getByRole("button", { name: "Simpan" }).click();
  await expect(page).toHaveURL(new RegExp(`/foundations/${id(1, 0)}`));
  expect(sent[0]?.postDataJSON()).toEqual({ name: "Yayasan Contoh" });
  expect(sent[0]?.headers()["idempotency-key"]).toBeTruthy();
});

test("a new school number needs a look in the official register", async ({ page }) => {
  const sent = await serveConsole(page);
  await page.goto(`/foundations/${id(1, 0)}?tab=schools`);
  await page.getByRole("button", { name: "Tambah sekolah" }).click();
  const form = page.getByRole("dialog");
  await form.getByLabel("Nama sekolah").fill("SD Contoh");
  await form.getByRole("combobox", { name: "Jenjang" }).click();
  await page.getByRole("option", { name: "SD", exact: true }).click();
  await expect(form.getByLabel("Bentuk satuan")).toHaveCount(0);
  await form.getByLabel("NPSN").fill("20109999");
  await form.getByRole("combobox", { name: "Bentuk satuan" }).click();
  await page.getByRole("option", { name: "SD", exact: true }).click();
  await form.getByRole("button", { name: "Simpan" }).click();
  expect(sent).toHaveLength(0);
  await form.getByRole("checkbox").click();
  await form.getByRole("button", { name: "Simpan" }).click();
  await expect.poll(() => sent.length).toBe(1);
  expect(sent[0]?.postDataJSON()).toMatchObject({
    name: "SD Contoh",
    level: "sd",
    npsn: "20109999",
    identifierChecks: [{ namespace: "npsn", registryUnitType: "sd" }],
  });
});

test("the office of a foundation has no school numbers", async ({ page }) => {
  const sent = await serveConsole(page);
  await page.goto(`/foundations/${id(1, 0)}?tab=schools`);
  await page.getByRole("button", { name: "Tambah sekolah" }).click();
  const form = page.getByRole("dialog");
  await form.getByLabel("Nama sekolah").fill("Kantor Yayasan Contoh");
  await form.getByRole("combobox", { name: "Jenjang" }).click();
  await page.getByRole("option", { name: "Kantor yayasan" }).click();
  await expect(form.getByLabel("NPSN")).toHaveCount(0);
  await form.getByRole("button", { name: "Simpan" }).click();
  await expect.poll(() => sent.length).toBe(1);
  expect(sent[0]?.postDataJSON()).toEqual({
    institutionId: expect.any(String),
    name: "Kantor Yayasan Contoh",
    level: "office",
    timeZone: "Asia/Jakarta",
  });
});

test("a ticket is answered against the version that was read", async ({ page }) => {
  const sent = await serveConsole(page);
  await page.goto("/support");
  await page.getByRole("button", { name: /Impor murid berhenti/ }).click();
  await page.getByRole("button", { name: "Catat balasan" }).click();
  await page.getByRole("dialog").last().getByRole("button", { name: "Simpan" }).click();
  await expect.poll(() => sent.length).toBe(1);
  expect(sent[0]?.url()).toContain("/respond");
  expect(sent[0]?.headers()["if-match"]).toBe('"1"');
});

test("a question from the app is answered in its conversation, once", async ({ page }) => {
  const sent = await serveConsole(page);
  await page.goto("/support");
  await page.getByRole("button", { name: /Struk setoran kelas tidak keluar/ }).click();
  const sheet = page.getByRole("dialog");
  await expect(sheet.getByText("Struk setoran tidak tercetak.")).toBeVisible();
  await expect(sheet.getByText("/finance/savings")).toBeVisible();
  await expect(sheet.getByRole("button", { name: "Catat balasan" })).toHaveCount(0);

  // The first answer is lost: the text is locked and the same request asks what happened.
  let lose = true;
  await page.route("**/support-tickets/*/messages", (route) => {
    if (route.request().method() !== "POST" || !lose) return route.fallback();
    lose = false;
    sent.push(route.request());
    return route.abort();
  });
  await sheet.getByLabel("Balasan").fill("Cetak lagi dari rincian setoran.");
  await sheet.getByRole("button", { name: "Kirim balasan" }).click();
  const check = sheet.getByRole("button", { name: "Periksa pengiriman" });
  await expect(check).toBeVisible();
  await expect(sheet.getByLabel("Balasan")).toHaveAttribute("readonly");
  await check.click();
  await expect(sheet.getByLabel("Balasan")).toHaveValue("");
  expect(sent).toHaveLength(2);
  expect(sent[1]?.postDataJSON()).toEqual({ text: "Cetak lagi dari rincian setoran." });
  expect(sent[1]?.headers()["idempotency-key"]).toBe(sent[0]?.headers()["idempotency-key"]);
});

test("solving a question is refused when the person wrote meanwhile, and shows what they wrote", async ({
  page,
}) => {
  const sent = await serveConsole(page);
  let written = false;
  const newest = "Sudah dicoba, masih kosong.";
  await page.route("**/support-tickets/**", async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname;
    if (request.method() === "POST" && path.endsWith("/resolve") && !written) {
      written = true;
      return route.fulfill({
        status: 412,
        contentType: "application/problem+json",
        body: JSON.stringify({
          type: "https://cendekia.app/problems/version-conflict",
          title: "Data sudah berubah",
          status: 412,
        }),
      });
    }
    if (request.method() !== "GET" || !written) return route.fallback();
    if (path.endsWith("/messages"))
      return route.fulfill({
        json: {
          items: [{ id: "m2", fromSchool: true, text: newest, sentAt: "2026-12-28T02:00:00Z" }],
        },
      });
    return route.fulfill({ json: { ...questionTicket, status: "open", version: 7 } });
  });
  await page.goto("/support");
  await page.getByRole("button", { name: /Struk setoran kelas tidak keluar/ }).click();
  await page.getByRole("button", { name: "Selesaikan" }).click();
  const solve = page.getByRole("dialog").last();
  await solve.getByRole("button", { name: "Selesaikan" }).click();
  await expect(solve.getByRole("alert")).toBeVisible();
  expect(written).toBe(false);
  const last = solve.getByLabel("Pesan terakhir", { exact: true });
  await last.fill("Senang bisa membantu.");
  await solve.getByRole("button", { name: "Selesaikan" }).click();
  await expect(solve.getByText(/Penanya baru saja menulis/)).toBeVisible();
  await expect(solve.getByText(newest)).toBeVisible();
  await expect(last).toHaveValue("Senang bisa membantu.");

  await solve.getByRole("button", { name: "Selesaikan" }).click();
  await expect.poll(() => sent.length).toBe(1);
  expect(sent[0]?.headers()["if-match"]).toBe('"7"');
  expect(sent[0]?.postDataJSON()).toEqual({ resolution: "Senang bisa membantu." });
});

test("a transfer is shown once more before it is matched", async ({ page }) => {
  const sent = await serveConsole(page);
  await page.goto("/credits");
  await page.getByRole("button", { name: /TOP-201/ }).click();
  await page.getByRole("button", { name: "Verifikasi" }).click();
  const form = page.getByRole("dialog").last();
  await form.locator('[name="receivedAmount"]').fill("2.000.000");
  await form.locator('[name="bankReference"]').fill("BCA-778");
  await form.getByRole("button", { name: "Tanggal diterima" }).click();
  await page
    .getByRole("button", {
      name: new Intl.DateTimeFormat("id-ID", {
        dateStyle: "long",
        timeZone: "Asia/Jakarta",
      }).format(new Date()),
    })
    .click();
  await form.locator('button[type="submit"]').click();
  await expect(form.getByText("Rp 2.000.000").last()).toBeVisible();
  expect(sent).toHaveLength(0);
  await form.getByRole("button", { name: "Konfirmasi" }).click();
  await expect.poll(() => sent.length).toBe(1);
  expect(sent[0]?.postDataJSON()).toMatchObject({ receivedAmount: 2_000_000 });
});

test("an invoice shows its amount before it is issued and is issued at that amount", async ({
  page,
}) => {
  const sent = await serveConsole(page);
  await page.goto("/invoices");
  await page.getByRole("button", { name: "Buat tagihan" }).click();
  const form = page.getByRole("dialog");
  await form.getByRole("button", { name: "Perjanjian" }).click();
  await page.getByRole("option", { name: /Al-Hikmah/ }).click();
  await form.getByRole("combobox", { name: "Dari bulan" }).click();
  await page.getByRole("option").last().click();
  await expect(form.getByText("Rp 621.000")).toHaveCount(2);
  await form.getByRole("button", { name: "Terbitkan" }).click();
  const ask = page.getByRole("alertdialog");
  await expect(ask).toContainText("sebesar Rp 621.000");
  expect(sent).toHaveLength(0);
  await ask.getByRole("button", { name: "Terbitkan" }).click();
  await expect.poll(() => sent.length).toBe(1);
  expect(sent[0]?.postDataJSON()).toMatchObject({ total: 621_000, agreementId: id(4, 0) });
});

test("only an open invoice takes a payment, and only an unpaid one can be cancelled", async ({
  page,
}) => {
  const sent = await serveConsole(page);
  await page.goto("/invoices");
  await page.getByRole("button", { name: /Cahaya Ilmu/ }).click();
  const sheet = page.getByRole("dialog").first();
  await expect(sheet.getByText("Rata-rata 107 murid")).toBeVisible();
  await expect(sheet.getByRole("button", { name: "Catat pembayaran" })).toHaveCount(0);
  await page.keyboard.press("Escape");
  await page.getByRole("button", { name: /Bina Insani/ }).click();
  await expect(sheet.getByText("BCA-101")).toBeVisible();
  await expect(sheet.getByRole("button", { name: "Batalkan tagihan" })).toHaveCount(0);
  await sheet.getByRole("button", { name: "Catat pembayaran" }).click();
  const form = page.getByRole("dialog").last();
  await expect(form.getByLabel("Jumlah diterima")).toHaveValue("421000");
  await form.getByLabel("Referensi bank").fill("BCA-102");
  await form.getByRole("button", { name: "Simpan" }).click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Simpan" }).click();
  await expect.poll(() => sent.length).toBe(1);
  expect(sent[0]?.postDataJSON()).toMatchObject({ amount: 421_000, bankReference: "BCA-102" });
});

test("a public notice is never offered as the way to tell the authority", async ({ page }) => {
  await serveConsole(page);
  await page.goto("/incidents");
  await page.getByRole("button", { name: /Daftar kelas terkirim/ }).click();
  await expect(page.getByRole("button", { name: "Tambah pengumuman publik" })).toBeVisible();
  await page.getByRole("button", { name: "Catat terkirim" }).click();
  await page.getByRole("dialog").last().getByRole("combobox", { name: "Cara kirim" }).click();
  await expect(page.getByRole("option")).toHaveText(["Email", "Surat", "Portal pemerintah"]);
});

test("a notice is published once it is confirmed, and a use of data is closed", async ({
  page,
}) => {
  const sent = await serveConsole(page);
  await page.goto(`/foundations/${id(1, 0)}?tab=privacy`);
  await expect(page.getByRole("button", { name: /Versi 2/ })).toContainText("Berlaku");
  await expect(page.getByRole("button", { name: /Versi 3/ })).toContainText("Terjadwal");
  await page.getByRole("button", { name: "Terbitkan versi baru" }).click();
  const form = page.getByRole("dialog");
  // A new version starts from the words of the last one.
  await expect(form.getByLabel("Isi pemberitahuan")).toHaveValue(/^Sekolah menyimpan data murid/);
  await form.getByRole("button", { name: "Terbitkan" }).click();
  const question = page.getByRole("alertdialog");
  await expect(question).toContainText("tidak bisa diubah");
  expect(sent).toHaveLength(0);
  await question.getByRole("button", { name: "Terbitkan" }).click();
  await expect.poll(() => sent.length).toBe(1);
  expect(sent[0]?.postDataJSON()).toMatchObject({
    title: "Pemberitahuan privasi untuk wali murid",
  });
  await expect(form).toHaveCount(0);

  await page.getByRole("button", { name: "Tutup", exact: true }).click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Tutup" }).click();
  await expect.poll(() => sent.length).toBe(2);
  expect(sent[1]?.url()).toContain(`/consent-purposes/${id(16, 0)}/deactivate`);
});

for (const width of [360, 1280])
  test(`a fee rule is decided by someone else and copied from its decree at ${width}`, async ({
    page,
  }) => {
    const shot = async (name: string) => {
      const dir = process.env.SHOTS;
      if (!dir) return;
      await page.waitForTimeout(400); // the sheet has settled
      await page.screenshot({ path: `${dir}/izin-${name}-${width}.png` });
    };
    await page.setViewportSize({ width, height: 900 });
    const sent = await serveConsole(page);
    await page.goto(`/foundations/${id(1, 0)}?tab=fees`);
    await expect(page.getByRole("tab", { name: "Izin biaya" })).toBeInViewport({ ratio: 1 });
    const first = page.getByRole("button", { name: /TK Al-Hikmah/ });
    await expect(
      page
        .getByRole("row", { name: /TK Al-Hikmah/ })
        .or(first)
        .first(),
    ).toContainText("Menunggu keputusan");
    await shot("daftar");
    await first.click();
    const sheet = page.getByRole("dialog");
    await expect(sheet.getByText("013/SK/2026")).toBeVisible();
    await shot("rincian");
    await sheet.getByRole("button", { name: "Setujui" }).click();
    const form = sheet.last();
    await form.getByLabel("Catatan").fill("SK asli sudah dicocokkan.");
    await shot("setujui");
    await form.getByRole("button", { name: "Setujui" }).click();
    await expect.poll(() => sent.length).toBe(1);
    expect(sent[0]?.url()).toContain(`/fee-authorities/${id(17, 1)}/decide`);
    expect(sent[0]?.headers()["if-match"]).toBe('"1"');
    await expect(sheet).toHaveCount(1);
    await sheet.getByRole("button", { name: "Tutup" }).click();
    await expect(sheet).toHaveCount(0);

    // The second school has nothing yet. A compulsory fee needs an approved relief scheme.
    await page.getByRole("button", { name: /RA Al-Hikmah/ }).click();
    await sheet.getByRole("button", { name: "Catat izin" }).click();
    await form.getByRole("checkbox", { name: "SPP bulanan" }).click();
    for (const [name, day] of [
      ["from", "2026-07-01"],
      ["through", "2027-06-30"],
      ["decreedOn", "2026-06-20"],
    ] as const)
      await form.locator(`input[name="${name}"]`).fill(day);
    await form.getByLabel("Nomor SK").fill("014/SK/2026");
    await form.getByLabel("Ditandatangani oleh").fill("Ketua Pengurus Yayasan");
    await form.getByLabel("Rujukan aturan").fill("Dinas Pendidikan Contoh");
    await form.getByRole("button", { name: "Ajukan" }).click();
    await expect(form.getByText(/skema keringanan disetujui/).last()).toBeVisible();
    expect(sent).toHaveLength(1);
    await form.getByRole("checkbox", { name: "Skema keringanan disetujui" }).click();
    await shot("catat");
    await form.getByRole("button", { name: "Ajukan" }).click();
    await expect.poll(() => sent.length).toBe(2);
    expect(sent[1]?.postDataJSON()).toMatchObject({
      ownership: "private",
      educationStream: "madrasah",
      allowedFeeKinds: ["spp"],
      reliefApproved: true,
      openingApproved: false,
      validFrom: "2026-07-01",
      validThrough: "2027-06-30",
    });
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
  });

for (const width of [360, 1280])
  test(`a school that wants to join is accepted and prepared at ${width}`, async ({ page }) => {
    const shot = async (name: string) => {
      const dir = process.env.SHOTS;
      if (!dir) return;
      await page.waitForTimeout(400); // the sheet has settled
      await page.screenshot({ path: `${dir}/pendaftaran-${name}-${width}.png` });
    };
    await page.setViewportSize({ width, height: 900 });
    const sent = await serveConsole(page);
    await page.goto("/sign-ups");
    const row = page.getByRole("button", { name: /Yayasan Tunas Harapan/ });
    await expect(row).toBeVisible();
    await expect(page.getByText("Yayasan Mentari")).toHaveCount(0);
    await shot("daftar");
    await row.click();
    const sheet = page.getByRole("dialog");
    // The second school's number belongs to a customer already; staff read that before they accept.
    await expect(
      sheet.getByText("Nomor ini sudah dipakai RA Al-Hikmah di Yayasan Al-Hikmah."),
    ).toBeVisible();
    // 180 students at Rp 3.000; 40 students fall under the floor of Rp 250.000.
    await expect(sheet.getByText(/790\.000/)).toBeVisible();
    await shot("permohonan");

    await sheet.getByRole("button", { name: "Tolak" }).click();
    const form = sheet.last();
    await form.getByRole("button", { name: "Tolak" }).click();
    expect(sent).toHaveLength(0);
    await form.getByRole("button", { name: "Batal" }).click();

    await sheet.getByRole("button", { name: "Terima" }).click();
    await expect(form.getByText("Buat baru: Yayasan Tunas Harapan")).toBeVisible();
    await shot("terima");
    await form.getByRole("button", { name: "Terima" }).click();
    await expect.poll(() => sent.length).toBe(3);
    expect(
      sent.map((request) => new URL(request.url()).pathname.replace(/^.*console/, "")),
    ).toEqual(["/foundations", "/institutions", `/signups/${id(20, 0)}/accept`]);
    expect(sent[2]?.headers()["if-match"]).toBe('"1"');
    expect(sent[2]?.postDataJSON()).toEqual({ foundationId: id(1, 0) });
    await expect(sheet).toHaveCount(1);
    await sheet.getByRole("button", { name: "Tutup" }).click();
    await expect(sheet).toHaveCount(0);
  });

for (const width of [360, 1280])
  test(`an accepted school shows what is left and fills the forms at ${width}`, async ({
    page,
  }) => {
    const shot = async (name: string) => {
      const dir = process.env.SHOTS;
      if (!dir) return;
      await page.waitForTimeout(400); // the sheet has settled
      await page.screenshot({ path: `${dir}/pendaftaran-${name}-${width}.png` });
    };
    await page.setViewportSize({ width, height: 900 });
    const sent = await serveConsole(page);
    await page.goto("/sign-ups");
    await page
      .getByRole("tab", { name: "Diterima" })
      .or(page.getByRole("radio", { name: "Diterima" }))
      .first()
      .click();
    const sheet = page.getByRole("dialog");
    const form = sheet.last();

    // The licence comes first and starts with the plan and the students the school asked for.
    await page.getByRole("button", { name: /Yayasan Harapan Bangsa/ }).click();
    await expect(sheet.getByText("Catat langganannya dulu")).toBeVisible();
    await sheet.getByRole("button", { name: "Catat langganan" }).click();
    await expect(form.getByLabel("Kuota murid")).toHaveValue("310");
    await shot("langganan");
    await form.getByRole("button", { name: "Batal" }).click();
    await sheet.getByRole("button", { name: "Tutup" }).click();

    await page.getByRole("button", { name: /Yayasan Bina Insani/ }).click();
    await expect(sheet.getByText("Belum ada undangan yang berlaku")).toBeVisible();
    await shot("persiapan");
    // Without its basic data nobody can be recorded in a school.
    await sheet.getByRole("button", { name: "Nyalakan data dasar" }).click();
    await page
      .getByRole("alertdialog")
      .getByRole("button", { name: "Nyalakan", exact: true })
      .click();
    await expect.poll(() => sent.length).toBe(1);
    expect(sent[0]?.postDataJSON()).toMatchObject({ module: "core", unitId: id(3, 3) });

    // A school starts with its own words, but its number is still looked up in the register.
    await sheet.getByRole("button", { name: "Tambah sekolah" }).click();
    await expect(form.locator('input[name="npsn"]')).toHaveValue("20101091");
    await expect(form.getByText(/^Cocokkan nomor dengan data resmi/)).toBeVisible();
    await shot("sekolah");
    await form.getByRole("button", { name: "Batal" }).click();

    await sheet.getByRole("button", { name: "Undang operator" }).click();
    await expect(form.getByLabel("Nama lengkap")).toHaveValue("Rahmat Hidayat");
    await form.getByRole("combobox", { name: "Jenis kelamin" }).click();
    await page.getByRole("option", { name: "Laki-laki" }).click();
    await shot("operator");
    await form.getByRole("button", { name: "Kirim undangan" }).click();
    await expect.poll(() => sent.length).toBe(4);
    expect(sent[1]?.url()).toContain(`/units/${id(3, 2)}/onboarding-grants`);
    for (const request of sent.slice(2)) expect(request.headers()["x-unit-id"]).toBe(id(3, 2));
    expect(sent[3]?.postDataJSON()).toMatchObject({
      email: "rahmat@example.test",
      roles: ["operator"],
    });
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
  });
