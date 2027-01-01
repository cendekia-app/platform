import { expect, type Page, test } from "@playwright/test";

import { pickDate } from "../pick-date";
import { asRole, school } from "./stack";

const unit = () => school().units[0];
const today = () =>
  new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Jakarta" }).format(new Date());

async function shot(page: Page, width: number, name: string) {
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
  if (!process.env.CDK_LIVE_SHOTS) return;
  await page.evaluate(() => document.fonts.ready.then(() => true));
  await page.screenshot({
    path: `${process.env.CDK_LIVE_SHOTS}/${width}-aid-${name}.png`,
    animations: "disabled",
  });
}

async function openRegister(page: Page, width: number, picture: string) {
  await page.goto(`/?unit=${unit()}`);
  const menu = page.getByRole("button", { name: "Buka menu" });
  if (width < 1024) await menu.click();
  await page.getByRole("button", { name: "Kesiswaan", exact: true }).click();
  if (width < 1024) {
    await expect(page.getByRole("dialog")).toHaveCount(0);
    await menu.click();
  }
  const link = page.getByRole("link", { name: /^Bantuan PIP$/i });
  await link.scrollIntoViewIfNeeded();
  await shot(page, width, picture);
  await link.click();
  await expect(page).toHaveURL(/\/student-affairs\/aid/);
}

// Runs first, while the register holds nothing.
test("the empty register offers the first proposal", async ({ browser }) => {
  for (const width of [360, 1280]) {
    const page = await asRole(browser, "operator", { width });
    await openRegister(page, width, "00-menu");
    await expect(page.getByRole("main").getByText("Belum ada usulan bantuan")).toBeVisible();
    await shot(page, width, "01-kosong");
    await page.context().close();
  }
});

for (const { width, group } of [
  { width: 360, group: "4A" },
  { width: 1280, group: "4B" },
] as const) {
  test(`aid is followed from proposal to receipt at ${width} px`, async ({ browser }) => {
    test.setTimeout(180_000);
    const pupil = school().students[group]?.at(-1);
    if (!pupil) throw new Error(`The stack has pupils in ${group}`);
    const nisn = String(width).padStart(10, "0");
    const period = `Uji ${width}`;

    const office = await asRole(browser, "operator", { width });
    const main = office.getByRole("main");
    const dialog = office.getByRole("dialog").last();
    const button = (name: string) =>
      main.getByRole("button", { name, exact: true }).filter({ visible: true }).first();
    const row = () => main.getByRole("button", { name: new RegExp(pupil.name) });
    const choose = async (label: string, option: string) => {
      await dialog.getByRole("combobox", { name: label }).press("Enter");
      await office.getByRole("option", { name: option }).press("Enter");
    };
    const send = async (name: string) => {
      await dialog.getByRole("button", { name, exact: true }).click();
      await expect(office.getByRole("dialog")).toHaveCount(0);
    };

    // The official result is matched by NISN, which the school keeps in the pupil's biodata.
    const headers = { "X-Unit-ID": unit() };
    const path = `/api/v1/people/students/${pupil.studentId}`;
    const found = await office.request.get(path, { headers });
    expect(found.ok(), `Read pupil: ${found.status()}`).toBe(true);
    const { version } = (await found.json()) as { version: number };
    const patched = await office.request.patch(path, {
      headers: { ...headers, "If-Match": `"${version}"` },
      // Only a NISN checked against an official source is kept, and only that one can match.
      data: {
        nisn,
        identityChecks: [
          { kind: "nisn", source: "verval_pd", checkedOn: today(), result: "confirmed" },
        ],
      },
    });
    expect(patched.ok(), `Update pupil: ${patched.status()}`).toBe(true);

    await openRegister(office, width, "01-menu-operator");
    const primary = main
      .locator(width === 360 ? '[data-slot="action-dock"]' : '[data-slot="page-header"]')
      .getByRole("button", { name: "Catat usulan" });
    await expect(primary).toBeInViewport();

    const propose = async () => {
      await expect(primary).toBeVisible();
      await primary.click();
      await choose("Rombel", group);
      await dialog.getByRole("button", { name: "Murid", exact: true }).click();
      await office.getByRole("option", { name: pupil.name }).click();
      await dialog.getByRole("textbox", { name: "Periode" }).fill(period);
      await dialog.getByRole("textbox", { name: "Dasar usulan" }).fill("Pemegang KIP");
    };
    await propose();
    await expect(dialog.getByText("Status aktif di Dapodik belum dipastikan.")).toBeVisible();
    await expect(dialog.getByText(/Permendikdasmen 11\/2026 pasal 9/)).toBeVisible();
    await shot(office, width, "02-usulan");
    // The warning never blocks.
    await send("Simpan usulan");
    await expect(row()).toContainText("Menunggu keputusan");
    await shot(office, width, "03-daftar");

    // A second record of the same pupil and period is refused.
    await propose();
    await dialog.getByRole("button", { name: "Simpan usulan", exact: true }).click();
    await expect(dialog.getByText(/sudah dicatat/)).toBeVisible();
    await dialog.getByText(/sudah dicatat/).scrollIntoViewIfNeeded();
    await shot(office, width, "04-ganda-ditolak");
    await dialog.getByRole("button", { name: "Batal" }).click();
    const discard = office.getByRole("alertdialog");
    if (await discard.isVisible())
      await discard.getByRole("button", { name: /Buang|Tutup/ }).click();
    await expect(office.getByRole("dialog")).toHaveCount(0);

    await button("Tempel hasil resmi").click();
    await choose("Periode dan sumber", `${period}, PIP Kemendikdasmen`);
    await dialog
      .getByRole("textbox")
      .last()
      .fill(`NISN;Nominal\n${nisn};450.000\n${"9".repeat(10)};450000`);
    await expect(dialog.getByText("1 cocok, 1 dilewati")).toBeVisible();
    await expect(dialog.getByText("Tidak ada usulan dengan NISN ini")).toBeVisible();
    await dialog.locator('input[type="file"]').setInputFiles({
      name: "hasil.csv",
      mimeType: "text/csv",
      buffer: Buffer.from(`NISN,Nominal\r\n${nisn},"450000,00"\r\n${"9".repeat(10)},"450000,01"`),
    });
    await expect(dialog.getByRole("textbox").last()).toHaveValue(/"450000,00"/);
    await expect(dialog.getByText("1 cocok, 1 dilewati")).toBeVisible();
    await expect(dialog.getByText(/Rp\s*450\.000/)).toBeVisible();
    // The preview changes nothing: the server still holds the proposal as it was.
    const held = await office.request.get("/api/v1/affairs/aid", { headers });
    const { items } = (await held.json()) as { items: { period: string; decision: string }[] };
    expect(items.find((one) => one.period === period)?.decision).toBe("pending");
    await shot(office, width, "05-tempel");
    const imported = office.waitForRequest(
      (request) => request.method() === "PUT" && request.url().includes("/api/v1/affairs/aid/"),
    );
    await send("Simpan 1 keputusan");
    expect((await imported).postDataJSON().expectedNisn === nisn).toBe(true);
    await expect(row()).toContainText("Belum aktivasi");

    await row().click();
    await dialog.getByRole("button", { name: "Ubah" }).click();
    await pickDate(dialog, "Rekening aktif", today());
    await shot(office, width, "06-ubah");
    await send("Simpan catatan");
    await expect(row()).toContainText("Belum terima dana");
    await row().click();
    await expect(dialog.getByText("Belum dilaporkan")).toBeVisible();
    await shot(office, width, "07-rincian");

    const principal = await asRole(browser, "principal", { width });
    await openRegister(principal, width, "07-menu-kepala");
    const view = principal.getByRole("main");
    await view.getByRole("combobox", { name: "Tahap" }).press("Enter");
    await principal.getByRole("option", { name: /Belum terima dana/ }).press("Enter");
    await expect(view.getByRole("button", { name: new RegExp(pupil.name) })).toBeVisible();
    await expect(view.getByRole("button", { name: "Catat usulan" })).toHaveCount(0);
    await expect(view.getByRole("button", { name: "Tempel hasil resmi" })).toHaveCount(0);
    await shot(principal, width, "08-kepala-sekolah");
    await principal.context().close();

    await dialog.getByRole("button", { name: "Ubah" }).click();
    await pickDate(dialog, "Dana diterima", today());
    await send("Simpan catatan");
    await expect(row()).toContainText("Dana diterima");
    await openRegister(office, width, "08-menu-kembali");
    await expect(row()).toContainText("Dana diterima");
    await row().click();
    await expect(dialog.getByText(period, { exact: true })).toBeVisible();
    await expect(dialog.getByText(/Rp\s*450\.000/)).toBeVisible();
    await expect(dialog.getByText("Belum dilaporkan")).toHaveCount(0);
    await shot(office, width, "08-diterima");
    await office.context().close();

    // A teacher has neither the page nor the data behind it.
    const teacher = await asRole(browser, "teacher", { width });
    await teacher.goto(`/student-affairs/aid?unit=${unit()}`);
    await expect(teacher.getByRole("main").getByText("Tidak ditemukan").first()).toBeVisible();
    await expect(teacher.getByText(pupil.name)).toHaveCount(0);
    await shot(teacher, width, "09-ditolak");
    expect((await teacher.request.get("/api/v1/affairs/aid", { headers })).status()).toBe(403);
    await teacher.context().close();
  });
}
