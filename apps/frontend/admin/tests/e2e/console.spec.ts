import { expect, test } from "@playwright/test";

import { id, serveConsole } from "./console-api";

const pages = {
  "/": "Ringkasan",
  "/foundations": "Yayasan",
  "/agreements": "Langganan",
  "/support": "Tiket bantuan",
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
  await expect(work).toContainText([
    "Pemberitahuan insiden belum dikirim",
    "Saldo tidak cocok",
    "Cek transfer Rp 500.000",
    "Cek transfer Rp 2.000.000",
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
