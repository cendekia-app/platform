import { type Browser, expect, type Page, test } from "@playwright/test";

import { pickDate } from "../pick-date";
import { gallery, openMail, shot as shoot } from "./family";
import { asRole, school } from "./stack";

const today = new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Jakarta" }).format(new Date());
const main = (page: Page) => page.getByRole("main");
/** The open window, not the calendar that may still be closing beside it. */
const dialog = (page: Page) =>
  page.getByRole("dialog").filter({ has: page.getByRole("heading", { level: 2 }) });
const shot = (page: Page, width: number, name: string, fullPage = false) =>
  shoot(page, "satu-yayasan", width, name, fullPage);

// AC-008 of spec 0057: a class goes from the kindergarten to the primary school of the same foundation, the family takes
// the seat and the board sees it. Each width has a class, a guardian and a wave of its own.
for (const { width, group, guardian: role } of [
  { width: 360, group: "TK A", guardian: "tk_guardian" },
  { width: 1280, group: "TK B", guardian: "tk_second_guardian" },
] as const) {
  test(`a class goes on to the next school at ${width} px`, async ({ browser }) => {
    test.setTimeout(240_000);
    const { preschool, nextSchool, nextOffice, students } = school();
    const [mine, ...others] = students[group]!;
    const wave = `Jalur yayasan ${width}`;
    const operator = await asRole(browser, "tk_operator", { width });
    const principal = await asRole(browser, "next_principal", { width });
    const visitor = await asRole(browser, "visitor", { width });
    for (const page of [operator, principal, visitor]) page.setDefaultTimeout(15_000);
    const form = dialog(operator);
    const next = form.getByRole("button", { name: "Lanjut" });

    // The primary school opens its page, then keeps a wave for pupils of the foundation.
    await operator.goto(`/admissions/waves?unit=${nextSchool}`);
    await setPage(operator, `sd-tunas-${width}`);
    await operator.getByRole("button", { name: "Buat gelombang" }).first().click();
    await form.getByLabel("Nama gelombang").fill(wave);
    await form.getByRole("combobox", { name: "Masuk ke kelas" }).click();
    await operator.getByRole("option", { name: "Kelas 1" }).click();
    await form.getByRole("radio", { name: /Khusus murid yayasan/ }).click();
    await shot(operator, width, "01-gelombang-khusus");
    await next.click();
    await next.click();
    await pickDate(form, "Hari pertama", today);
    await pickDate(form, "Hari terakhir", today);
    await form.getByLabel("Jumlah kursi").fill("5");
    for (const step of ["Observasi", "Wawancara orang tua"])
      await form.getByRole("checkbox", { name: step }).click();
    await next.click();
    await expect(form).toContainText("Khusus murid yayasan");
    await form.getByRole("button", { name: "Simpan gelombang" }).click();
    await expect(form).toHaveCount(0);
    await operator.waitForURL(/gelombang=/);
    const waveUrl = operator.url();
    await principal.goto(new URL(waveUrl).pathname + new URL(waveUrl).search);
    await principal.getByRole("button", { name: "Buka pendaftaran" }).first().click();
    await principal
      .getByRole("alertdialog")
      .getByRole("button", { name: "Buka pendaftaran" })
      .click();
    await expect(main(principal).getByText("Dibuka", { exact: true }).first()).toBeVisible();

    // The office of the foundation puts its schools on one page. A wave for own pupils is not on it.
    await operator.goto(`/admissions/foundation-page?unit=${nextOffice}`);
    await setPage(operator, `yayasan-tunas-${width}`, "Yayasan Contoh Tunas");
    await shot(operator, width, "02-halaman-yayasan");
    await visitor.goto(`/daftar/yayasan/yayasan-tunas-${width}`);
    await expect(visitor.getByRole("heading", { level: 2, name: "SD Contoh Tunas" })).toBeVisible();
    await expect(visitor.getByText(wave)).toHaveCount(0);
    await shot(visitor, width, "03-halaman-keluarga", true);

    // The office shares the form of the primary school, and the kindergarten starts a wave from it (0059 FR-008).
    const share = main(operator).getByRole("switch", {
      name: `Bagikan formulir ${wave} dari SD Contoh Tunas`,
    });
    await share.click();
    await expect(share).toBeChecked();
    await share.scrollIntoViewIfNeeded();
    await shot(operator, width, "03b-formulir-bersama");
    await gallery(operator, width, "formulir-bersama", true);
    await operator.goto(`/admissions/waves?unit=${preschool}`);
    await operator.getByRole("button", { name: "Buat gelombang" }).first().click();
    await form.getByLabel("Nama gelombang").fill("Dari yayasan");
    await form.getByRole("combobox", { name: "Masuk ke kelas" }).click();
    await operator.getByRole("option", { name: group }).click();
    await next.click();
    const start = form.getByRole("combobox", { name: "Mulai dari" });
    await expect(start).toContainText("TK atau RA");
    await start.click();
    await operator
      .getByRole("option", { name: `Formulir bersama SD Contoh Tunas: ${wave}` })
      .click();
    await expect(start).toContainText(wave);
    await shot(operator, width, "03c-mulai-dari-bersama");

    // The kindergarten sends the class, without the child whose guardian does it alone.
    await operator.goto(`/admissions/onward?unit=${preschool}`);
    await main(operator).getByRole("button", { name: "Daftarkan murid" }).first().click();
    await form.getByRole("radio", { name: new RegExp(wave) }).click();
    await shot(operator, width, "04-tujuan");
    await next.click();
    await form.getByRole("combobox", { name: "Kelas" }).click();
    await operator.getByRole("option", { name: group }).click();
    for (const { name } of others) await form.getByRole("checkbox", { name }).click();
    await form.getByRole("checkbox", { name: /^Wali setiap murid/ }).click();
    await shot(operator, width, "05-murid");
    await gallery(operator, width, "satu-yayasan-murid");
    await next.click();
    await expect(form.getByRole("group", { name: "Periksa" })).not.toContainText(mine!.name);
    await form.getByRole("button", { name: `Daftarkan ${others.length} murid` }).click();
    const codes = operator.getByRole("alertdialog");
    await expect(codes.getByText(/^[0-9A-Z]{4}(-[0-9A-Z]{4}){3}$/)).toHaveCount(others.length);
    await shot(operator, width, "06-kode");
    await codes.getByRole("button", { name: "Selesai" }).click();
    for (const { name } of others) await expect(main(operator)).toContainText(name);
    await gallery(operator, width, "satu-yayasan-terkirim");

    // The guardian of the first child agrees once and types nothing.
    const guardian = await openPortal(browser, role, width);
    const card = guardian.getByRole("region", { name: "Lanjut ke sekolah berikutnya" });
    await card.scrollIntoViewIfNeeded();
    await shot(guardian, width, "07-kartu-wali");
    await card.getByRole("button", { name: `Daftarkan ${mine!.name}` }).click();
    const sheet = dialog(guardian);
    const choice = sheet.getByRole("radio", { name: new RegExp(wave) });
    await choice.click();
    await sheet.getByRole("checkbox").click();
    await shot(guardian, width, "08-setuju");
    await sheet.getByRole("button", { name: "Kirim pendaftaran" }).click();
    await expect(sheet).toContainText("sudah didaftarkan");
    await shot(guardian, width, "09-kode-wali");
    await sheet.getByRole("button", { name: "Selesai" }).click();
    const trip = card.getByRole("listitem").filter({ hasText: wave });
    await expect(trip).toContainText("Menunggu diperiksa sekolah");

    // The primary school reads where the form came from, takes it in and offers a seat.
    await operator.goto(new URL(waveUrl).pathname + new URL(waveUrl).search);
    await main(operator)
      .getByRole("button", { name: new RegExp(mine!.name) })
      .click();
    await expect(form.getByText("Dikirim lewat")).toBeVisible();
    await expect(form.getByText("TK Contoh Tunas").first()).toBeVisible();
    await shot(operator, width, "10-formulir-masuk");
    await form.getByRole("button", { name: "Terima formulir" }).click();
    for (const paper of ["Akta kelahiran", "Kartu keluarga"])
      await form.getByRole("checkbox", { name: paper }).click();
    await form.getByRole("button", { name: "Terima formulir" }).click();
    await expect(form.getByText("Siap diputuskan")).toBeVisible();
    await operator.keyboard.press("Escape");
    await main(operator).getByRole("button", { name: "Ajukan keputusan" }).click();
    await form.getByRole("button", { name: "Ajukan ke kepala sekolah" }).click();
    await expect(form).toHaveCount(0);
    await principal.reload();
    await main(principal).getByRole("button", { name: "Tinjau usulan" }).click();
    await principal.getByRole("button", { name: "Setujui" }).click();
    await expect(principal.getByRole("dialog")).toHaveCount(0);

    // The guardian takes the seat from the page of the child.
    await guardian.reload();
    await expect(trip).toContainText("Dapat kursi");
    await card.scrollIntoViewIfNeeded();
    await shot(guardian, width, "11-dapat-kursi");
    await gallery(guardian, width, "satu-yayasan-wali");
    await trip.getByRole("button", { name: "Ambil kursi" }).click();
    await expect(trip).toContainText("Kursi sudah diambil");

    // The kindergarten reads the outcome, and the board reads numbers without names.
    await operator.goto(`/admissions/onward?unit=${preschool}`);
    const row = main(operator).getByText(mine!.name);
    await expect(row).toBeVisible();
    await expect(main(operator)).toContainText("Kursi sudah diambil");
    await expect(main(operator)).toContainText("Didaftarkan wali");
    const board = await asRole(browser, "tk_board", { width });
    await board.goto("/foundation-org/admissions");
    await expect(main(board)).toContainText(wave, { timeout: 15_000 });
    for (const { name } of students[group]!) await expect(main(board)).not.toContainText(name);
    await shot(board, width, "12-pengurus", true);
    await gallery(board, width, "satu-yayasan-pengurus");
    for (const page of [operator, principal, visitor, guardian, board]) {
      expect(
        await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
      ).toBeLessThanOrEqual(0);
      await page.context().close();
    }
  });
}

/** Opens the page for families at an address, with its own name where it has one. */
async function setPage(page: Page, address: string, name?: string) {
  const form = dialog(page);
  await main(page).getByRole("button", { name: "Atur halaman" }).click();
  if (name) await form.getByLabel("Nama yang dibaca keluarga").fill(name);
  await form.getByLabel("Alamat halaman").fill(address);
  const publish = form.getByRole("switch");
  if ((await publish.getAttribute("aria-checked")) === "false") await publish.click();
  await form.getByRole("button", { name: "Simpan" }).click();
  await expect(form).toHaveCount(0);
  await expect(main(page).getByText(address)).toBeVisible();
}

/** The guardian's phone. The kindergarten journey may have used the link already; then the portal is open. */
async function openPortal(
  browser: Browser,
  role: "tk_guardian" | "tk_second_guardian",
  width: number,
) {
  const { page, link } = await openMail(browser, role, `${role}@example.test`, width);
  const { items } = (await (await page.request.get("/api/v1/access/my-children")).json()) as {
    items?: unknown[];
  };
  if (items?.length) {
    await page.goto("/my-children");
    return page;
  }
  await page.goto(link);
  await page.getByLabel("PIN 6 angka dari loket sekolah").fill(school().guardianPin);
  await page.getByRole("button", { name: "Buka data anak" }).click();
  await expect(page).toHaveURL(/\/my-children$/);
  return page;
}
