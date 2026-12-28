import { expect, type Page, test } from "@playwright/test";

import { gallery, shot } from "./family";
import { asRole, type Role, school } from "./stack";

const main = (p: Page) => p.getByRole("main");
const dialog = (p: Page) => p.locator("[role=dialog]:visible,[role=alertdialog]:visible").last();
const submit = (p: Page, name: string) =>
  dialog(p).getByRole("button", { name, exact: true }).click();
const click = (p: Page, name: string) => main(p).getByRole("button", { name, exact: true }).click();
async function pictures(p: Page, name: string) {
  const dir = process.env.CDK_LIVE_SHOTS;
  const viewport = p.viewportSize();
  if (!dir || !viewport) return;
  await gallery(p, 1280, name, true);
  const width = 360;
  async function phone(dark: boolean) {
    await p.evaluate((on) => document.documentElement.classList.toggle("dark", on), dark);
    await p.setViewportSize({ width, height: 800 });
    await p.evaluate(() => document.fonts.ready.then(() => true));
    await p.waitForTimeout(200);
    await p.screenshot({
      path: dir + "/" + name + "-" + width + "-" + (dark ? "dark" : "light") + ".png",
      animations: "disabled",
      fullPage: true,
    });
    expect(
      await p.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
    ).toBeLessThanOrEqual(0);
  }
  await phone(false);
  await phone(true);
  await p.evaluate(() => document.documentElement.classList.remove("dark"));
  await p.setViewportSize(viewport);
}

async function failure(page: Page, unit: string, path: string) {
  const route = "**/api/v1/events/" + path + "*";
  await page.route(route, (request) => request.abort("failed"));
  await page.goto("/events/" + path + "?unit=" + unit);
  const retry = main(page).getByRole("button", { name: "Muat ulang", exact: true });
  await expect(retry).toBeVisible({ timeout: 30000 });
  await pictures(page, path + "-error");
  await page.unroute(route);
  await retry.click();
}

const tab = (page: Page, name: string) =>
  main(page).getByRole("tab", { name, exact: true }).click();
const field = (p: Page, name: string) => dialog(p).locator('input[name="' + name + '"]');
const option = async (p: Page, name: string, value: string, combo = false) => {
  const scope = name === "Murid" ? dialog(p).getByRole("group", { name, exact: true }) : dialog(p);
  const trigger = scope.getByRole(combo ? "combobox" : "button", { name, exact: true });
  await trigger.press("Enter");
  await p.getByRole("option").filter({ hasText: value }).first().click();
  await expect(p.getByRole("listbox")).toHaveCount(0);
};
const scenes = [
  { width: 360, group: "VII Khadijah" },
  { width: 1280, group: "VIII Aisyah" },
] as const;
for (const { width, group } of scenes) {
  test("a committee closes an approved calendar event at " + width + " px", async ({ browser }) => {
    test.setTimeout(390000);
    const { canteen: unit, students } = school(),
      pupil = students[group]![1]!;
    const title = "Pentas kelas " + width,
      url = "/events/plans?unit=" + unit;
    const open = async (role: Role) => {
      const p = await asRole(browser, role, { width });
      p.setDefaultTimeout(15000);
      if (width === 360) await p.emulateMedia({ reducedMotion: "reduce" });
      return p;
    };
    const snap = async (p: Page, step: string) => {
      await shot(p, "events", width, step, true);
      if (width === 1280) await pictures(p, "event-" + step);
    };
    const read = async (p: Page) => {
      await p.goto(url);
      const row = main(p).getByRole("listitem").filter({ hasText: title });
      await row.getByRole("button", { name: "Buka acara" }).click();
      await expect(main(p).getByRole("heading", { name: title })).toBeVisible();
    };
    const office = await open("ktn_operator");
    if (width === 360) {
      await failure(office, unit, "plans");
      await expect(main(office).getByText("Belum ada acara")).toBeVisible();
      await pictures(office, "event-empty");
    } else await office.goto(url);
    await main(office).getByRole("link", { name: "Buka kalender" }).click();
    await main(office).getByRole("button", { name: "Tambah kegiatan" }).first().click();
    await dialog(office).getByRole("textbox", { name: "Nama kegiatan" }).fill(title);
    await submit(office, "Simpan");
    await expect(dialog(office)).toHaveCount(0);
    await office.goto(url);
    await click(office, "Susun acara");
    if (width === 360) {
      await submit(office, "Lanjut");
      await expect(dialog(office).locator("[aria-invalid=true]").first()).toBeVisible();
      await pictures(office, "event-validation");
    }
    await option(office, "Kegiatan atau rapat", title);
    await field(office, "venue").fill("Aula sekolah");
    await field(office, "proposal").fill("PR-7");
    await snap(office, "schedule");
    await submit(office, "Lanjut");
    await field(office, "capacity").fill("2");
    await field(office, "funding").fill("Kas sekolah");
    await field(office, "budget").fill("1250000");
    await snap(office, "funding");
    await submit(office, "Lanjut");
    await field(office, "work0").fill("Siapkan panggung dan kursi");
    await option(office, "Penanggung jawab", "Petugas Uang Saku");
    await snap(office, "committee");
    await submit(office, "Lanjut");
    await expect(dialog(office)).toContainText("1.250.000");
    await snap(office, "review");
    await submit(office, "Simpan rencana");
    await expect(main(office).getByRole("heading", { name: title })).toBeVisible();
    await click(office, "Daftar acara");
    await snap(office, "list");
    const principal = await open("ktn_principal");
    await read(principal);
    await snap(principal, "draft");
    await click(principal, "Buka pendaftaran");
    await dialog(principal).getByRole("checkbox").click();
    await snap(principal, "approve");
    await submit(principal, "Buka pendaftaran");
    await expect(main(principal).getByText("Pendaftaran dibuka", { exact: true })).toBeVisible();
    await principal.context().close();
    await read(office);
    await snap(office, "seats");
    await click(office, "Daftarkan murid");
    await option(office, "Pilih murid dari rombel", group, true);
    await option(office, "Murid", pupil.name);
    await snap(office, "pupil");
    await submit(office, "Lanjut");
    await option(office, "Wali", pupil.guardian, true);
    await field(office, "slip").fill("SP-543");
    await dialog(office).getByRole("checkbox").click();
    await snap(office, "permission");
    await submit(office, "Lanjut");
    await snap(office, "permit-review");
    await submit(office, "Daftarkan peserta");
    await expect(main(office).getByText(/SP-543/)).toBeVisible();
    await click(office, "Daftarkan tamu");
    await field(office, "ticket").fill("A-02");
    await snap(office, "guest");
    await submit(office, "Daftarkan tamu");
    await expect(main(office).getByText("Kuota penuh")).toBeVisible();
    await snap(office, "full");
    const teacher = await open("ktn_keeper");
    await read(teacher);
    await snap(teacher, "my-task");
    await click(teacher, "Tandai selesai");
    await expect(main(teacher).getByRole("button", { name: "Buka kembali" })).toBeVisible();
    await snap(teacher, "tasks");
    await main(teacher)
      .getByRole("tab", { name: /Peserta/ })
      .click();
    await expect(main(teacher).getByText(/SP-543/)).toHaveCount(0);
    const line = (who: string) => main(teacher).getByRole("listitem").filter({ hasText: who });
    await expect(main(teacher).getByText("Kuota penuh")).toHaveCount(0);
    await snap(teacher, "door");
    await line(pupil.name).getByRole("button", { name: "Hadir", exact: true }).click();
    await expect(line(pupil.name).getByRole("button", { name: "Hadir", exact: true })).toHaveCount(
      0,
    );
    await line("A-02").getByRole("button", { name: "Tidak hadir", exact: true }).click();
    await expect(
      line("A-02").getByRole("button", { name: "Tidak hadir", exact: true }),
    ).toHaveCount(0);
    await snap(teacher, "roll");
    await teacher.context().close();
    await click(office, "Muat ulang");
    await tab(office, "LPJ");
    await expect(main(office).getByText("Tugas dan kehadiran sudah lengkap.")).toBeVisible();
    await snap(office, "ready");
    await click(office, "Simpan LPJ");
    await expect(dialog(office).getByText(/tidak bisa diubah lagi/)).toBeInViewport({ ratio: 1 });
    await field(office, "spent").fill("1100000");
    await field(office, "evidence").fill("K-54");
    await field(office, "results").fill("Lima kelas tampil");
    await field(office, "obstacles").fill("Hujan deras");
    await field(office, "next").fill("Siapkan ruang tunggu");
    await snap(office, "close");
    await submit(office, "Simpan LPJ");
    await expect(main(office).getByRole("button", { name: "Cetak LPJ" })).toBeVisible();
    await expect(main(office)).toContainText("1.100.000");
    await snap(office, "report");
    await office.context().close();
  });
}
