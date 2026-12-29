import { expect, type Page, test } from "@playwright/test";

import { gallery, nobodyElse, openMail, shot as shoot } from "./family";
import { asRole, type Role, school } from "./stack";

// AC-010 of spec 0063: a dormitory goes home for a holiday and comes back. Runs after the journey that fills the dormitories.
const journeys = [
  { width: 360, group: "Wustha 1", guardian: "psn_guardian", mother: "Yuli Safitri" },
  { width: 1280, group: "Wustha 2", guardian: "psn_second_guardian", mother: "Nining Badriyah" },
] as const;
const companion = "Bagus Santoso";
const day = new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Jakarta" });

const main = (page: Page) => page.getByRole("main");
const dialog = (page: Page) => page.getByRole("dialog");
const button = (page: Page, name: string | RegExp) => main(page).getByRole("button", { name });
const send = (page: Page, name: string) =>
  dialog(page).getByRole("button", { name, exact: true }).click();
const confirm = (page: Page, name: string) =>
  page.getByRole("alertdialog").getByRole("button", { name, exact: true }).click();

async function choose(page: Page, field: string, name: string) {
  await dialog(page).getByRole("combobox", { name: field }).press("Enter");
  await page.getByRole("option", { name, exact: true }).press("Enter");
}

async function pickDay(page: Page, field: string, date: string) {
  await dialog(page).getByRole("button", { name: field, exact: true }).click();
  const cell = page.locator(`[data-date="${date}"]:enabled`);
  if ((await cell.count()) === 0)
    await page.getByRole("button", { name: "Bulan berikutnya" }).click();
  await cell.click();
  await expect(page.locator("[data-date]")).toHaveCount(0); // the popover fades out before the next one opens
}

/** A dormitory of its own for this width, through the office's own requests. */
async function housed(office: Page, unit: string, name: string, pupils: readonly string[]) {
  const headers = { "X-Unit-ID": unit };
  const call = async (method: "GET" | "POST" | "PUT", path: string, data?: object) => {
    const answer = await office.request.fetch(`/api/v1${path}`, {
      method,
      headers,
      ...(data && { data }),
    });
    expect(answer.ok(), `${path}: ${await answer.text()}`).toBe(true);
    return answer.status() === 204 ? {} : ((await answer.json()) as Record<string, unknown>);
  };
  type Staff = { id: string; fullName: string };
  const staff = (await call("GET", "/people/staff?limit=100")).items as Staff[];
  const staffId = staff.find((one) => one.fullName.startsWith("Halimah"))?.id;
  await call("POST", "/boarding/dormitories", {
    name,
    gender: "female",
    staffId,
    rooms: [{ name: "Kamar Anggrek", beds: pupils.length }],
  });
  type House = { name: string; rooms: { id: string }[] };
  const houses = (await call("GET", "/boarding/dormitories")).items as House[];
  const roomId = houses.find((house) => house.name === name)?.rooms[0]?.id;
  for (const pupil of pupils) await call("PUT", `/boarding/students/${pupil}/room`, { roomId });
}

for (const { width, group, guardian: role, mother } of journeys) {
  test(`pupils of ${group} go home for a holiday at ${width} px`, async ({ browser }) => {
    test.setTimeout(240_000);
    const { pesantren: unit, students, guardianPin } = school();
    const [child, friend, third] = students[group]!;
    const house = `Asrama Zainab ${width}`;
    const holiday = `Libur Semester ${width}`;
    const look = async (page: Page, name: string, fullPage = false) => {
      await shoot(page, "holiday", width, name, fullPage);
      await gallery(page, width, `libur-${name}`, fullPage);
    };
    const as = async (person: Role) => {
      const page = await asRole(browser, person, { width });
      page.setDefaultTimeout(15_000);
      return page;
    };

    // The office lets one dormitory go home from today.
    const office = await as("psn_operator");
    await housed(
      office,
      unit,
      house,
      [child!, friend!, third!].map(({ studentId }) => studentId),
    );
    await office.goto(`/boarding/leave?unit=${unit}`);
    await button(office, "Buat libur bersama").click();
    await dialog(office).getByLabel("Nama libur").fill(holiday);
    await expect(dialog(office).getByRole("checkbox", { name: house })).toBeVisible();
    // All boxes, so a position still means the same box after another one is unticked.
    for (const box of await dialog(office).getByRole("checkbox").all())
      await box.setChecked((await box.locator("xpath=..").innerText()).includes(house));
    await expect(dialog(office).getByRole("checkbox", { name: house })).toBeChecked();
    await expect(dialog(office).getByRole("checkbox", { checked: true })).toHaveCount(1);
    await pickDay(office, "Tanggal pulang", day.format(new Date()));
    await pickDay(office, "Tanggal kembali", day.format(Date.now() + 14 * 86_400_000));
    await dialog(office).getByLabel("Pesan untuk wali").fill("Jemput di gerbang timur.");
    await look(office, "buat");
    await send(office, "Simpan libur");
    const line = button(office, new RegExp(holiday));
    await expect(line).toContainText("Berlangsung");
    await look(office, "daftar", true);

    // The guardian says who comes.
    const { page: guardian, link } = await openMail(browser, role, `${role}@example.test`, width);
    await guardian.goto(link);
    const pin = guardian.getByLabel("PIN 6 angka dari loket sekolah");
    const used = guardian.getByText("Minta undangan baru ke sekolah.");
    await expect(pin.or(used)).toBeVisible({ timeout: 15_000 });
    if (await used.isVisible()) {
      // The link works once, and the boarding journey let this guardian in with it.
      await guardian.goto("/my-children");
    } else {
      await pin.fill(guardianPin);
      await guardian.getByRole("button", { name: "Buka data anak" }).click();
    }
    const card = guardian.getByRole("region", { name: "Libur bersama" });
    await expect(card).toContainText("Jemput di gerbang timur.", { timeout: 20_000 });
    await expect(card).toContainText("Penjemput belum diisi");
    await card.getByRole("button", { name: "Atur penjemput" }).click();
    await dialog(guardian).getByRole("radio", { name: "Dijemput orang lain" }).click();
    await dialog(guardian).getByLabel("Nama penjemput").fill(companion);
    await choose(guardian, "Hubungan dengan anak", "Kerabat");
    await look(guardian, "atur-penjemput");
    await send(guardian, "Simpan penjemput");
    await expect(card).toContainText(`Dijemput ${companion} (Kerabat)`);
    await card.scrollIntoViewIfNeeded();
    await look(guardian, "portal", true);

    // The caretaker reads who comes for the child, and hands the friend over to somebody the mother named by phone.
    const caretaker = await as("psn_caretaker");
    await caretaker.goto(`/boarding/leave?unit=${unit}`);
    await expect(button(caretaker, "Buat libur bersama")).toHaveCount(0);
    await button(caretaker, new RegExp(holiday)).click();
    await expect(main(caretaker).getByRole("tab", { name: /Belum pulang/ })).toContainText("3");
    await look(caretaker, "belum-pulang", true);
    await button(caretaker, new RegExp(child!.name)).click();
    await expect(dialog(caretaker)).toContainText(`Dijemput ${companion} (Kerabat)`);
    await send(caretaker, "Catat pulang");
    await expect(dialog(caretaker).getByRole("alert")).toContainText("Cocokkan dulu");
    await look(caretaker, "catat-pulang");
    await send(caretaker, "Batal");
    await button(caretaker, new RegExp(friend!.name)).click();
    await dialog(caretaker).getByRole("radio", { name: "Dijemput orang lain" }).click();
    await dialog(caretaker).getByLabel("Nama penjemput").fill("Rina Contoh");
    await choose(caretaker, "Hubungan dengan anak", "Kakak");
    await expect(dialog(caretaker).getByRole("combobox", { name: /Wali/ })).toContainText(mother);
    await dialog(caretaker).getByLabel("Penjemput sudah dicocokkan").click();
    await look(caretaker, "penjemput-lain", true);
    await send(caretaker, "Catat pulang");
    await expect(main(caretaker).getByRole("tab", { name: /Sedang pulang/ })).toContainText("1");

    // The guardian changes their mind: the child takes the bus. Only pupils nobody fetches leave as a group.
    await card.getByRole("button", { name: "Ubah penjemput" }).click();
    await dialog(guardian).getByRole("radio", { name: "Sendiri atau rombongan" }).click();
    await send(guardian, "Simpan penjemput");
    await expect(card).toContainText("Sendiri atau rombongan");
    await caretaker.reload();
    const view = (name: RegExp) => main(caretaker).getByRole("tab", { name }).click();
    await view(/Belum pulang/);
    await main(caretaker).getByRole("checkbox", { name: "Pilih semua" }).click();
    const bar = caretaker.getByRole("toolbar", { name: "Aksi untuk baris terpilih" });
    await expect(bar).toContainText("1 dipilih");
    await look(caretaker, "rombongan");
    await bar.getByRole("button", { name: "Catat pulang" }).click();
    await look(caretaker, "rombongan-tanya");
    await confirm(caretaker, "Catat pulang");
    await expect(main(caretaker).getByRole("tab", { name: /Sedang pulang/ })).toContainText("2");
    await expect(card).toBeVisible();
    await guardian.reload();
    await expect(card).toContainText(/Pulang \d/, { timeout: 20_000 });
    await expect(card.getByRole("button", { name: "Ubah penjemput" })).toHaveCount(0);

    // Nobody can call it off now, but the day of return can move.
    await line.click();
    await expect(button(office, "Batalkan libur")).toHaveCount(0);
    await button(office, "Ubah libur").click();
    await dialog(office).getByLabel("Jam kembali").fill("20:00");
    await look(office, "ubah");
    await send(office, "Simpan libur");
    await expect(main(office)).toContainText("20.00");
    await look(office, "halaman", true);
    await office.context().close();

    // Both come back at once.
    await caretaker.reload();
    await view(/Sedang pulang/);
    await look(caretaker, "sedang-pulang", true);
    await main(caretaker).getByRole("checkbox", { name: "Pilih semua" }).click();
    await bar.getByRole("button", { name: "Catat kembali" }).click();
    await confirm(caretaker, "Catat kembali");
    await view(/Sudah kembali/);
    await expect(main(caretaker).getByRole("tab", { name: /Sudah kembali/ })).toContainText("2");
    await expect(main(caretaker)).toContainText(child!.name);
    await look(caretaker, "sudah-kembali", true);
    await caretaker.context().close();
    await guardian.reload();
    await expect(card).toContainText(/Kembali \d/, { timeout: 20_000 });
    await nobodyElse(guardian, child!.name);
    await look(guardian, "portal-kembali", true);
    await guardian.context().close();
  });
}
