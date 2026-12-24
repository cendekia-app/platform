import { type Browser, expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

const shot = async (page: Page, width: number, name: string) => {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({ path: `${dir}/${width}-wali-${name}.png`, animations: "disabled" });
};

/** The same screen at every width of the UI guide, in light and dark. Runs once, from the wide journey. */
const gallery = async (page: Page, width: number, name: string) => {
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
    await expect(guardian.getByRole("heading", { name: child.name })).toBeVisible();
    await expect(guardian.getByRole("listitem")).toHaveCount(1);
    await shot(guardian, width, "5-anak");
    await gallery(guardian, width, "anak");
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
