import { type Browser, expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

const shot = async (page: Page, width: number, name: string, fullPage = false) => {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({
    path: `${dir}/${width}-wali-${name}.png`,
    animations: "disabled",
    fullPage,
  });
};

/** The same screen at every width of the UI guide, in light and dark. Runs once, from the wide journey. */
const gallery = async (page: Page, width: number, name: string, fullPage = false) => {
  const dir = process.env.CDK_LIVE_SHOTS;
  const before = page.viewportSize();
  if (!dir || !before || width !== 1280) return;
  for (const dark of [false, true]) {
    await page.evaluate((on) => document.documentElement.classList.toggle("dark", on), dark);
    for (const size of [1440, 1024, 768, 390, 320]) {
      await page.setViewportSize({ width: size, height: 800 });
      await page.waitForTimeout(250);
      expect(
        await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
      ).toBeLessThanOrEqual(0);
      await page.screenshot({
        path: `${dir}/${name}-${size}-${dark ? "dark" : "light"}.png`,
        animations: "disabled",
        fullPage,
      });
    }
  }
  await page.evaluate(() => document.documentElement.classList.remove("dark"));
  await page.setViewportSize(before);
};

const widths = [
  { width: 360, role: "guardian", index: 2 },
  { width: 1280, role: "second_guardian", index: 3 },
] as const;

// Each width has a guardian of its own, so both start without access.
for (const { width, role, index } of widths) {
  test(`a guardian gets in, sees one child and loses access at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(120_000);
    const unit = school().units[0];
    const child = school().students["4B"]![index]!;
    const email = `${role}@example.test`;

    await fillRegister(browser, unit);

    // The office sees that only the consent is missing, records it, and invites.
    const office = await asRole(browser, "operator", { width });
    office.setDefaultTimeout(15_000);
    await openGuardian(office, unit, child.guardian);
    const card = office.locator('[data-slot="card"]').filter({ hasText: "Akses portal wali" });
    await expect(card).toContainText("Persetujuan belum dicatat");
    await expect(card.getByRole("button", { name: "Undang wali" })).toHaveCount(0);
    await card.scrollIntoViewIfNeeded();
    await shot(office, width, "1-belum-lengkap");
    await gallery(office, width, "kartu-akses");
    await card.getByRole("link", { name: "Catat persetujuan" }).click();
    await recordConsent(office, child.name);
    await openGuardian(office, unit, child.guardian);
    await card.getByRole("button", { name: "Undang wali" }).click();
    const dialog = office.getByRole("dialog");
    await dialog.getByLabel("Email wali").fill(email);
    await shot(office, width, "2-undang");
    await dialog.getByRole("button", { name: "Kirim undangan" }).click();
    await expect(card).toContainText("Menunggu");
    await card.scrollIntoViewIfNeeded();
    await shot(office, width, "3-menunggu");

    // The guardian opens the link from the email on their own phone and proves who they are with the desk PIN.
    const { page: guardian, link } = await openMail(browser, role, email, width);
    await guardian.goto(link);
    await expect(guardian.getByText(`SD Contoh Harapan mengundang`)).toBeVisible();
    expect(guardian.url()).not.toContain("token");
    await expect(guardian.getByText(child.name)).toHaveCount(0);
    await guardian.getByLabel("PIN 6 angka dari loket sekolah").fill("000111");
    await guardian.getByRole("button", { name: "Buka data anak" }).click();
    await expect(guardian.getByRole("alert")).toContainText("PIN salah. Sisa 4 percobaan.");
    await expect(guardian.getByText("PIN salah. Sisa 4 percobaan.")).toHaveCount(1);
    await shot(guardian, width, "4-pin-salah");
    await gallery(guardian, width, "undangan");
    await guardian.getByLabel("PIN 6 angka dari loket sekolah").fill(school().guardianPin);
    await guardian.getByRole("button", { name: "Buka data anak" }).click();
    await expect(guardian).toHaveURL(/\/my-children$/);
    await readsOnlyChild(guardian, child, width);
    await expect(guardian.getByRole("region", { name: "Tabungan" })).toContainText(
      `Saldo tabungan${await balanceAtSchool(browser, unit, child.accountId)}`,
    );
    await writesWithTeacher(browser, guardian, unit, child, width);
    await explainsAbsence(browser, guardian, unit, child.name, width);
    const students = await guardian.request.get("/api/v1/people/students", {
      headers: { "X-Unit-ID": unit },
    });
    expect(students.status()).toBe(403);

    // The link works once.
    await guardian.goto(link);
    await guardian.reload();
    await expect(guardian.getByRole("alert")).toContainText("Minta undangan baru ke sekolah.");
    await shot(guardian, width, "6-tautan-lama");

    // The school ends the access and the next look shows nothing, without a reason.
    await openGuardian(office, unit, child.guardian);
    await expect(card).toContainText("Bisa masuk");
    await card.scrollIntoViewIfNeeded();
    await shot(office, width, "7-bisa-masuk");
    await card.getByRole("button", { name: "Akhiri akses" }).click();
    await shot(office, width, "8-akhiri");
    await dialog.getByRole("button", { name: "Akhiri akses" }).click();
    await expect(card).toContainText("Belum punya akses");
    await guardian.goto("/my-children");
    await expect(guardian.getByText("Belum ada data anak yang bisa ditampilkan")).toBeVisible();
    await shot(guardian, width, "9-kosong");
    await guardian.context().close();
    await office.context().close();
  });
}

/** An only child opens at once: savings, days, the report card and the school's news, and nobody else's name. */
async function readsOnlyChild(page: Page, child: { name: string }, width: number) {
  await expect(page.getByRole("heading", { name: child.name, level: 1 })).toBeVisible();
  const part = (name: string) => page.getByRole("region", { name });
  await expect(part("Tabungan").getByText("Setoran").first()).toBeVisible();
  await expect(part("Presensi").getByRole("listitem")).toHaveCount(1);
  await expect(part("Presensi").getByText("Telat", { exact: true })).toBeVisible();
  await expect(part("Rapor").getByRole("button")).toHaveCount(1);
  const news = part("Pengumuman").getByRole("button", { name: /Libur semester 1280/ });
  await expect(news).toBeVisible();
  // The principal took this one back.
  await expect(page.getByText("Latihan pentas")).toHaveCount(0);
  await nobodyElse(page, child.name);
  await shot(page, width, "5-anak", true);
  await gallery(page, width, "anak", true);

  const sheet = page.getByRole("dialog");
  await part("Rapor").getByRole("button").click();
  await expect(sheet.getByRole("heading", { name: "Matematika" })).toBeVisible();
  await expect(sheet.getByText("Ketidakhadiran")).toBeVisible();
  await nobodyElse(page, child.name);
  await shot(page, width, "5b-rapor");
  await gallery(page, width, "rapor-anak");
  await sheet.getByRole("button", { name: "Tutup" }).click();
  await news.click();
  await expect(sheet.getByText("Murid masuk lagi hari Senin.")).toBeVisible();
  await shot(page, width, "5c-pengumuman");
  await sheet.getByRole("button", { name: "Tutup" }).click();
}

/** The homeroom teacher writes first; the guardian reads it at once and answers, which waits for the service hours. */
async function writesWithTeacher(
  browser: Browser,
  guardian: Page,
  unit: string,
  child: { name: string; guardian: string },
  width: number,
) {
  const inbox = `/messaging/inbox?unit=${unit}`;
  const question = `Besok ada kerja bakti, ${width}.`;
  const answer = `Baik, kami datang, ${width}.`;
  const teacher = await asRole(browser, "homeroom_4b", { width });
  teacher.setDefaultTimeout(15_000);
  await teacher.goto(inbox);
  await teacher.getByRole("button", { name: "Tulis pesan" }).first().click();
  const sheet = teacher.getByRole("dialog");
  const search = sheet.getByRole("searchbox", { name: "Murid" });
  await search.fill(child.name);
  await search.press("Enter");
  await sheet.getByRole("button", { name: new RegExp(child.name) }).click();
  await expect(sheet.getByRole("button", { name: child.guardian })).toBeVisible();
  await shot(teacher, width, "10-pilih-wali");
  await sheet.getByRole("button", { name: child.guardian }).click();
  await sheet.getByLabel("Pesan baru").fill(question);
  await sheet.getByRole("button", { name: "Kirim" }).click();
  await expect(sheet.getByRole("listitem")).toContainText(question);
  await sheet.getByRole("button", { name: "Tutup" }).click();

  await guardian.reload();
  const row = guardian.getByRole("region", { name: "Pesan" }).getByRole("button");
  await expect(row).toContainText("Baru");
  await expect(row).toContainText(question);
  await shot(guardian, width, "11-pesan-baru", true);
  await row.click();
  const conversation = guardian.getByRole("dialog");
  await expect(
    conversation.getByText(/Guru menerima pesan Senin–Jumat, 07.00–16.00/),
  ).toBeVisible();
  await conversation.getByLabel("Pesan baru").fill(answer);
  await conversation.getByRole("button", { name: "Kirim" }).click();
  const sent = conversation.getByRole("listitem").filter({ hasText: answer });
  await expect(sent).toHaveCount(1);
  const now = Date.now();
  const inbound = await guardian.request.get("/api/v1/communication/family/messages", {
    headers: { "X-Child-ID": await childID(guardian) },
  });
  const { items } = (await inbound.json()) as { items: { body: string; reachesAt: string }[] };
  const arrives = Date.parse(items.find(({ body }) => body === answer)!.reachesAt);
  const waits = arrives > now;
  await expect(sent.getByText(/Sampai ke guru/)).toHaveCount(waits ? 1 : 0);
  await shot(guardian, width, "12-percakapan-wali");
  await gallery(guardian, width, "percakapan-wali");
  await conversation.getByRole("button", { name: "Tutup" }).click();
  await expect(row).not.toContainText("Baru");

  // The teacher sees the answer when the school is open, and nothing of it before.
  await teacher.goto(inbox);
  const talk = teacher.getByRole("main").getByRole("button", { name: new RegExp(child.guardian) });
  await expect(talk).toBeVisible();
  await expect(talk.getByText("Baru", { exact: true })).toHaveCount(waits ? 0 : 1);
  await shot(teacher, width, "13-daftar-percakapan");
  await gallery(teacher, width, "daftar-percakapan");
  await talk.click();
  await expect(sheet.getByText(question)).toBeVisible();
  await expect(sheet.getByText(answer)).toHaveCount(waits ? 0 : 1);
  await shot(teacher, width, "14-percakapan-guru");
  await gallery(teacher, width, "percakapan-guru");
  await teacher.context().close();
}

/** The teacher records an absence without a reason; the guardian gives one, and the teacher corrects the register. */
async function explainsAbsence(
  browser: Browser,
  guardian: Page,
  unit: string,
  child: string,
  width: number,
) {
  const teacher = await asRole(browser, "homeroom_4b", { width });
  teacher.setDefaultTimeout(15_000);
  const main = teacher.getByRole("main");
  const pupil = main.getByRole("listitem").filter({ hasText: child });
  const correct = async (mark: string, reason: string) => {
    await main.getByRole("button", { name: "Koreksi" }).click();
    await pupil.getByText(mark, { exact: true }).click();
    await main.getByRole("combobox", { name: "Alasan koreksi" }).click();
    await teacher.getByRole("option", { name: reason }).click();
    await main.getByRole("button", { name: "Simpan koreksi" }).click();
    await expect(main.getByText(/^Dikoreksi /)).toBeVisible();
    await expect(main.getByRole("button", { name: "Koreksi" })).toBeVisible();
  };
  await teacher.goto(`/attendance/students?unit=${unit}`);
  await correct("Alpa", "Salah isi");

  await guardian.goto("/my-children");
  const alert = guardian.getByRole("alert").filter({ hasText: `${child} tercatat alpa` });
  await expect(alert).toBeVisible();
  await shot(guardian, width, "15-tercatat-alpa");
  await gallery(guardian, width, "tercatat-alpa");
  await alert.getByRole("button", { name: "Kirim surat izin" }).click();
  const sheet = guardian.getByRole("dialog");
  await expect(sheet.getByRole("radio", { name: "Sakit" })).toBeChecked();
  await sheet.getByLabel("Alasan").fill("Demam sejak semalam.");
  await shot(guardian, width, "16-surat-izin");
  await gallery(guardian, width, "surat-izin");
  await sheet.getByRole("button", { name: "Kirim surat izin" }).click();
  await expect(alert).toHaveCount(0);
  const letters = guardian.getByRole("region", { name: "Surat izin" });
  await expect(letters.getByRole("listitem")).toContainText("Demam sejak semalam.");

  await teacher.goto(`/tasks?unit=${unit}`);
  await expect(main.getByText("1 surat izin perlu dicek")).toBeVisible();
  await shot(teacher, width, "17-tugas");
  await main.getByRole("link", { name: "Buka Izin" }).click();
  const letter = main.getByRole("button", { name: new RegExp(child) });
  await expect(letter).toContainText("Perlu dicek");
  await shot(teacher, width, "18-daftar-izin");
  await gallery(teacher, width, "daftar-izin");
  await letter.click();
  const detail = teacher.getByRole("dialog");
  await expect(detail.getByText("Demam sejak semalam.")).toBeVisible();
  await shot(teacher, width, "19-izin");
  await gallery(teacher, width, "izin");
  await detail.getByRole("link", { name: /^Buka presensi / }).click();
  await expect(pupil).toContainText("Kabar wali: Sakit");
  await shot(teacher, width, "20-kabar-wali");
  await gallery(teacher, width, "kabar-wali");
  await correct("Sakit", "Kabar dari wali");
  await teacher.goto(`/attendance/leave?unit=${unit}`);
  await expect(letter).not.toContainText("Perlu dicek");
  await teacher.context().close();

  await guardian.reload();
  await expect(
    guardian.getByRole("region", { name: "Presensi" }).getByRole("listitem"),
  ).toContainText("Sakit");
  await letters.getByRole("listitem").getByRole("button").click();
  await sheet.getByRole("button", { name: "Batalkan surat izin" }).click();
  await expect(sheet.getByRole("button", { name: "Batalkan surat izin" })).toHaveCount(0);
  await shot(guardian, width, "21-dibatalkan");
  await sheet.getByRole("button", { name: "Tutup" }).click();
  await expect(letters.getByRole("listitem")).toContainText("Dibatalkan");
}

async function childID(guardian: Page) {
  const answer = await guardian.request.get("/api/v1/access/my-children");
  return ((await answer.json()) as { items: { id: string }[] }).items[0]!.id;
}

async function nobodyElse(page: Page, child: string) {
  const shown = await page.locator("body").innerText();
  for (const other of Object.values(school().students).flat())
    if (other.name !== child) expect(shown).not.toContain(other.name);
}

async function balanceAtSchool(browser: Browser, unit: string, account: string) {
  const treasurer = await asRole(browser, "treasurer", { width: 1280 });
  const answer = await treasurer.request.get(`/api/v1/finance/savings/accounts/${account}`, {
    headers: { "X-Unit-ID": unit },
  });
  const { balance } = (await answer.json()) as { balance: number };
  await treasurer.context().close();
  return new Intl.NumberFormat("id-ID", {
    style: "currency",
    currency: "IDR",
    maximumFractionDigits: 0,
  })
    .format(balance)
    .replace(/\s/g, " ");
}

/** The homeroom teacher sends today's register of 4B once, everybody late. The attendance journey opened the calendar. */
async function fillRegister(browser: Browser, unit: string) {
  const teacher = await asRole(browser, "homeroom_4b", { width: 1280 });
  const classGroupId = school().classes["4B"]!;
  const day = new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Jakarta" }).format(new Date());
  const headers = { "X-Unit-ID": unit, "Idempotency-Key": crypto.randomUUID() };
  const answer = await teacher.request.get(
    `/api/v1/attendance/class-groups/${classGroupId}/register-preview?day=${day}`,
    { headers },
  );
  const { accepted, basis, pupils } = (await answer.json()) as {
    accepted?: object;
    basis: string;
    pupils: { id: string }[];
  };
  if (!accepted) {
    const marks = pupils.map(({ id }) => ({ studentId: id, status: "hadir", late: true }));
    const sent = await teacher.request.post("/api/v1/attendance/registers", {
      headers,
      data: { classGroupId, day, basis, marks },
    });
    expect(sent.status(), await sent.text()).toBe(201);
  }
  await teacher.context().close();
}

async function openGuardian(page: Page, unit: string, name: string) {
  await page.goto(`/people-data/guardians?unit=${unit}`);
  const search = page.getByRole("textbox", { name: "Cari nama wali" });
  await search.fill(name);
  await search.press("Enter");
  await page
    .getByRole("button", { name: new RegExp(name) })
    .first()
    .click();
  await expect(page.getByRole("heading", { name, level: 1 })).toBeVisible();
}

async function recordConsent(page: Page, child: string) {
  await page.getByRole("tab", { name: "Persetujuan" }).click();
  await page.getByRole("searchbox", { name: "Murid" }).fill(child);
  await page.getByRole("button", { name: new RegExp(child) }).click();
  const row = page
    .getByRole("main")
    .getByRole("listitem")
    .filter({ hasText: "Melihat data anak di portal wali" });
  await row.getByRole("button").click();
  const sheet = page.getByRole("dialog");
  await sheet.getByRole("radio", { name: "Setuju", exact: true }).click();
  await sheet.getByRole("radio", { name: "Disaksikan langsung" }).click();
  await sheet.getByRole("button", { name: "Simpan jawaban" }).click();
  await expect(row).toContainText("Setuju");
}

async function openMail(browser: Browser, role: Role, email: string, width: number) {
  const page = await asRole(browser, role, { width });
  page.setDefaultTimeout(15_000);
  const answer = await page.request.get(`/_live/invitation?email=${email}`);
  const { link } = (await answer.json()) as { link: string };
  return { page, link };
}
