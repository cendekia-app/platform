import { expect, type Page, test } from "@playwright/test";

import { expectMark, mark } from "../attendance-mark";
import { gallery } from "./family";
import { asRole, school } from "./stack";

const shot = async (page: Page, width: number, name: string) => {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  await page.waitForTimeout(1200); // figures and bars have settled
  await page.screenshot({ path: `${dir}/${width}-presensi-${name}.png`, animations: "disabled" });
};
const waiting = "Kalender presensi dikonfirmasi";

test("the daily register runs from an unconfirmed calendar to the principal's month", async ({
  browser,
}) => {
  test.setTimeout(240_000);
  const unit = school().units[0];
  const pupils = school().students["4A"]!;

  // Until the principal confirms the calendar nobody can mark a class.
  const teacher = await asRole(browser, "homeroom_teacher", { width: 360 });
  teacher.setDefaultTimeout(15_000);
  await teacher.goto(`/attendance/students?unit=${unit}`);
  await expect(teacher.getByText("Kalender sekolah belum dikonfirmasi").first()).toBeVisible();
  await shot(teacher, 360, "1-kalender");

  const operator = await asRole(browser, "operator", { width: 1280 });
  operator.setDefaultTimeout(15_000);
  await operator.goto(`/configuration/policies?topik=attendance&unit=${unit}`);
  await operator.getByRole("button", { name: `Usulkan ${waiting}` }).click();
  const sheet = operator.getByRole("dialog");
  await sheet.getByRole("radio", { name: "Sudah dikonfirmasi", exact: true }).click();
  await sheet.getByLabel("Alasan").fill("Kalender dinas sudah dicocokkan.");
  await shot(operator, 1280, "2-usul");
  await sheet.getByRole("button", { name: "Ajukan perubahan" }).click();
  await expect(sheet.getByText("Usulan terkirim")).toBeVisible();
  await operator.context().close();

  const principal = await asRole(browser, "principal", { width: 360 });
  principal.setDefaultTimeout(15_000);
  await principal.goto(`/tasks?unit=${unit}`);
  await principal.getByRole("main").getByRole("link", { name: "Buka Kebijakan" }).click();
  const proposal = principal.getByRole("listitem", { name: waiting });
  await expect(proposal.getByText(/Rina Operator/)).toBeVisible();
  await shot(principal, 360, "3-setujui");
  await proposal.getByRole("button", { name: "Setujui" }).click();
  await expect(principal.getByText("Perubahan disetujui")).toBeVisible();
  await principal.context().close();

  // The teacher sends the class: one pupil ill, one late, the rest present.
  const main = teacher.getByRole("main");
  await teacher.goto(`/tasks?unit=${unit}`);
  await expect(main.getByText("1 kelas belum dicatat hari ini")).toBeVisible();
  await shot(teacher, 360, "3b-tugas");
  await main.getByRole("link", { name: "Buka Presensi" }).click();
  await expect(main.getByRole("heading", { name: "Rombel 4A" })).toBeVisible();
  const row = (page: Page, i: number) =>
    page.getByRole("main").getByRole("listitem").filter({ hasText: pupils[i]!.name });
  await shot(teacher, 360, "3c-daftar");
  await mark(row(teacher, 0), "Sakit");
  await mark(row(teacher, 1), "Telat");
  await expectMark(row(teacher, 2), "Hadir");
  const send = main.getByRole("button", { name: "Kirim, 1 tidak hadir" });
  await expect(send).toBeInViewport();
  await main.getByRole("button", { name: "Hadir semua" }).click();
  await expectMark(row(teacher, 0), "Hadir");
  await mark(row(teacher, 0), "Sakit");
  await mark(row(teacher, 1), "Telat");
  await shot(teacher, 360, "4-terisi");
  await send.click();
  await expect(main.getByText(/^Terkirim /)).toBeVisible();
  await teacher.goto(`/tasks?unit=${unit}`);
  await expect(main.getByText("Tidak ada yang menunggu Anda")).toBeVisible();
  await shot(teacher, 360, "4b-tugas-kosong");
  await teacher.goBack();
  await teacher.reload();
  await expect(main.getByText(/^Terkirim /)).toBeVisible();
  await expect(row(teacher, 0)).toContainText("Sakit");
  await expect(row(teacher, 1)).toContainText("Telat");
  await teacher.context().close();

  // Later, at a computer, a guardian's message turns the illness into a permitted absence.
  const desk = await asRole(browser, "homeroom_teacher", { width: 1280 });
  desk.setDefaultTimeout(15_000);
  await desk.goto(`/attendance/students?unit=${unit}`);
  await desk.getByRole("button", { name: "Koreksi" }).click();
  await mark(row(desk, 0), "Izin");
  await desk.getByRole("combobox", { name: "Alasan koreksi" }).click();
  await desk.getByRole("option", { name: "Kabar dari wali" }).click();
  await shot(desk, 1280, "5-koreksi");
  await gallery(desk, 1280, "koreksi-presensi");
  await desk.getByRole("button", { name: "Simpan koreksi" }).click();
  await expect(desk.getByText(/^Dikoreksi /)).toBeVisible();
  // Another class stays closed to this teacher, whatever the address says.
  const other = await desk.request.get(
    `/api/v1/attendance/class-groups/${school().classes["4B"]}/register-preview?day=${today()}`,
    { headers: { "X-Unit-ID": unit } },
  );
  expect(other.status()).toBe(404);
  await desk.context().close();

  async function checkPrincipal(width: number) {
    const page = await asRole(browser, "principal", { width });
    page.setDefaultTimeout(15_000);
    await page.goto(`/attendance/students?unit=${unit}`);
    const rows = page.getByRole("main").getByRole("listitem");
    await expect(rows.nth(0)).toContainText("4B");
    await expect(rows.nth(0)).toContainText("Belum diisi");
    await expect(page.getByText("4 dari 5 murid")).toBeVisible();
    await shot(page, width, "6-hari");
    await page.getByRole("tab", { name: "Rekap bulanan" }).click();
    await expect(page.getByText(/5 dari \d+ catatan harian terisi/)).toBeVisible();
    await expect(page.getByText("1 kali telat")).toBeVisible();
    await shot(page, width, "7-bulan");
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    await page.context().close();
  }
  await checkPrincipal(360);
  await checkPrincipal(1280);
});

/** Today at the school, which is hours ahead of a server clock on UTC. */
function today() {
  return new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Jakarta" }).format(new Date());
}
