import { type Browser, expect, type Page, test } from "@playwright/test";

import { asRole, school } from "./stack";

const purpose = "Foto kegiatan di brosur sekolah";
const shot = async (page: Page, width: number, name: string) => {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({
    path: `${dir}/${width}-privasi-${name}.png`,
    animations: "disabled",
  });
};

// One child per width, so each run starts from an unanswered question.
for (const [index, width] of [360, 1280].entries()) {
  test(`privacy runs from the notice to a withdrawn consent at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(180_000);
    const unit = school().units[0];
    await publish(browser, width);

    const page = await asRole(browser, "operator", { width });
    page.setDefaultTimeout(15_000);
    const rows = page.getByRole("main").getByRole("listitem");
    const sheet = page.getByRole("dialog");
    const child = school().students["4A"]![index]!;

    // The office takes a request in and starts on it; the time left counts from when it came in.
    await page.goto(`/integration/privacy?unit=${unit}`);
    await page.getByRole("button", { name: "Catat permintaan" }).click();
    await page.getByRole("searchbox", { name: "Nama murid" }).fill(child.name);
    await sheet.getByRole("button", { name: new RegExp(child.name) }).click();
    await choose(page, "Permintaan", "Memperbaiki data");
    await choose(page, "Pemeriksaan identitas", "Kartu identitas diperiksa");
    await shot(page, width, "1-catat");
    await sheet.getByRole("button", { name: "Simpan permintaan" }).click();
    await expect(sheet).toHaveCount(0);
    await expect(rows.first()).toContainText("Jatuh tempo dalam 2 hari");
    await rows.last().getByRole("button").click();
    await expect(sheet.getByText(child.name)).toBeVisible();
    // Only the principal may refuse.
    await expect(sheet.getByRole("button", { name: "Tolak" })).toHaveCount(0);
    await sheet.getByRole("button", { name: "Mulai proses" }).click();
    await expect(sheet.getByText("Diproses")).toBeVisible();
    await shot(page, width, "2-proses");
    await page.keyboard.press("Escape");

    // A guardian agrees in person, then changes their mind.
    await page.getByRole("tab", { name: "Persetujuan" }).click();
    await page.getByRole("searchbox", { name: "Murid" }).fill(child.name);
    await page.getByRole("button", { name: new RegExp(child.name) }).click();
    await expect(page.getByRole("heading", { name: child.guardian })).toBeVisible();
    const row = rows.filter({ hasText: purpose });
    await expect(row).toContainText("Belum ditanya");
    await row.getByRole("button").click();
    await sheet.getByRole("radio", { name: "Setuju", exact: true }).click();
    await sheet.getByRole("radio", { name: "Disaksikan langsung" }).click();
    await shot(page, width, "3-jawaban");
    await sheet.getByRole("button", { name: "Simpan jawaban" }).click();
    await expect(row).toContainText("Setuju");
    await row.getByRole("button").click();
    await sheet.getByRole("radio", { name: "Disaksikan langsung" }).click();
    await sheet.getByRole("button", { name: "Cabut persetujuan" }).click();
    await expect(row).toContainText("Dicabut");
    await shot(page, width, "4-dicabut");
    await page.context().close();

    // The principal closes the request with its outcome.
    const principal = await asRole(browser, "principal", { width });
    principal.setDefaultTimeout(15_000);
    await principal.goto(`/integration/privacy?unit=${unit}`);
    const list = principal.getByRole("main").getByRole("listitem");
    await list.filter({ hasText: "Diproses" }).first().getByRole("button").click();
    const detail = principal.getByRole("dialog");
    await detail.getByRole("button", { name: "Tolak" }).click();
    await detail.getByRole("textbox", { name: "Alasan penolakan" }).fill("Data sudah sesuai akta.");
    await detail.getByRole("button", { name: "Tolak" }).click();
    await expect(detail.getByText("Data sudah sesuai akta.")).toBeVisible();
    await shot(principal, width, "5-ditolak");
    await principal.context().close();

    // A teacher reads the notice and nothing else.
    const teacher = await asRole(browser, "homeroom_teacher", { width });
    teacher.setDefaultTimeout(15_000);
    await teacher.goto(`/integration/privacy?unit=${unit}`);
    await expect(teacher.getByText(/^Versi \d+, berlaku mulai/)).toBeVisible();
    await expect(teacher.getByRole("tab")).toHaveCount(0);
    const download = teacher.waitForEvent("download");
    await teacher.getByRole("button", { name: "Unduh PDF" }).click();
    expect((await download).suggestedFilename()).toMatch(/^pemberitahuan-privasi-v\d+\.pdf$/);
    const answer = await teacher.request.get("/api/v1/privacy/data-subject-requests", {
      headers: { "X-Unit-ID": unit },
    });
    expect(answer.status()).toBe(403);
    await shot(teacher, width, "6-pemberitahuan");
    await teacher.context().close();
  });
}

/** Cendekia publishes the foundation's notice and the use of data that needs consent, once for both widths. */
async function publish(browser: Browser, width: number) {
  const page = await asRole(browser, "console", { width });
  page.setDefaultTimeout(15_000);
  await page.goto(`/foundations/${school().foundation}?tab=privacy`);
  await page.getByRole("button", { name: "Terbitkan versi baru" }).click();
  const form = page.getByRole("dialog");
  await form.getByLabel("Judul").fill("Pemberitahuan privasi untuk wali murid");
  await form
    .getByLabel("Isi pemberitahuan")
    .fill(
      "Sekolah menyimpan nama, kelas, dan tabungan murid untuk menyelenggarakan pendidikan.\n\nWali dapat meminta untuk “melihat” atau memperbaiki data anaknya di kantor tata usaha.",
    );
  await form.getByRole("button", { name: "Terbitkan" }).click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Terbitkan" }).click();
  await expect(form).toHaveCount(0);
  await expect(page.getByText("Berlaku", { exact: true })).toBeVisible();
  if ((await page.getByText(purpose).count()) === 0) {
    await page.getByRole("button", { name: "Tambah penggunaan data" }).click();
    await form.getByLabel("Judul").fill(purpose);
    await form.getByLabel("Penjelasan untuk wali").fill("Foto anak dipakai di brosur sekolah.");
    await form.getByLabel("Kode").fill("foto_kegiatan");
    await form.getByRole("button", { name: "Simpan" }).click();
    await expect(form).toHaveCount(0);
  }
  await expect(page.getByText(purpose)).toBeVisible();
  await shot(page, width, "0-konsol");
  await page.context().close();
}

async function choose(page: Page, label: string, option: string) {
  await page.getByRole("combobox", { name: label, exact: true }).click();
  await page.getByRole("option", { name: option, exact: true }).click();
}
