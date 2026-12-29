import { type Browser, expect, type Page } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

/** What the journeys of a guardian and of a student share. */

/** One screen of a journey, as `<width>-<who>-<name>.png`. */
export const shot = async (
  page: Page,
  who: string,
  width: number,
  name: string,
  fullPage = false,
) => {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({
    path: `${dir}/${width}-${who}-${name}.png`,
    animations: "disabled",
    fullPage,
  });
};

/** The same screen at every width of the UI guide, in light and dark. Runs once, from the wide journey. */
export const gallery = async (page: Page, width: number, name: string, fullPage = false) => {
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

/** Nobody but this pupil is named on the page. */
export async function nobodyElse(page: Page, child: string) {
  const shown = await page.locator("body").innerText();
  for (const other of Object.values(school().students).flat())
    if (other.name !== child) expect(shown).not.toContain(other.name);
}

/**
 * Today's register of class 4B, everybody late, unless it exists. The attendance and report card journeys run first:
 * they confirm the calendar and publish the cards the portal shows.
 */
export async function fillRegister(browser: Browser, unit: string) {
  const teacher = await asRole(browser, "homeroom_4b", { width: 1280 });
  const classGroupId = school().classes["4B"]!;
  const day = new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Jakarta" }).format(new Date());
  const headers = { "X-Unit-ID": unit, "Idempotency-Key": crypto.randomUUID() };
  const answer = await teacher.request.get(
    `/api/v1/attendance/class-groups/${classGroupId}/register-preview?day=${day}`,
    { headers },
  );
  expect(answer.status(), await answer.text()).toBe(200);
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

/** The office notes the guardian's yes to one purpose, on the privacy page. */
export async function recordConsent(page: Page, child: string, purpose: string) {
  await page.getByRole("tab", { name: "Persetujuan" }).click();
  await page.getByRole("searchbox", { name: "Murid" }).fill(child);
  // The pupil with a student number: an admission journey registers a namesake without one.
  await page.getByRole("button", { name: new RegExp(`${child}.*\\d`) }).click();
  // Each guardian has a row; the one the school checked comes first.
  const row = page.getByRole("main").getByRole("listitem").filter({ hasText: purpose }).first();
  await row.getByRole("button").click();
  const sheet = page.getByRole("dialog");
  await sheet.getByRole("radio", { name: "Setuju", exact: true }).click();
  await sheet.getByRole("radio", { name: "Disaksikan langsung" }).click();
  await sheet.getByRole("button", { name: "Simpan jawaban" }).click();
  await expect(row).toContainText("Setuju");
}

/** The person's own phone, and the newest link sent to their address. */
export async function openMail(browser: Browser, role: Role, email: string, width: number) {
  const page = await asRole(browser, role, { width });
  page.setDefaultTimeout(15_000);
  const answer = await page.request.get(`/_live/invitation?email=${email}`);
  const { link } = (await answer.json()) as { link: string };
  return { page, link };
}

/** Every pupil of the seeded school is born on this day. */
const born = "04032016";

/** The student has their account: the office notes the consent when it is missing and invites them. */
export async function letStudentIn(browser: Browser, role: Role, child: string, width: number) {
  const unit = school().units[0];
  const office = await asRole(browser, "operator", { width: 1280 });
  office.setDefaultTimeout(15_000);
  const main = office.getByRole("main");
  const card = office.locator('[data-slot="card"]').filter({ hasText: "Akun siswa" });
  const open = async () => {
    await office.goto(`/people-data/students?unit=${unit}`);
    await main.getByRole("textbox").first().fill(child);
    await main.getByRole("button", { name: new RegExp(child) }).click();
  };
  await open();
  const consent = card.getByRole("link", { name: "Catat persetujuan" });
  const invite = card.getByRole("button", { name: "Undang siswa" });
  await expect(consent.or(invite)).toBeVisible();
  if (await consent.isVisible()) {
    await consent.click();
    await recordConsent(office, child, "Akun siswa");
    await open();
  }
  await invite.click();
  const email = `${role}@example.test`;
  await office.getByRole("dialog").getByLabel("Email siswa").fill(email);
  await office.getByRole("dialog").getByRole("button", { name: "Kirim undangan" }).click();
  await expect(card).toContainText("Menunggu");
  await office.context().close();
  const { page, link } = await openMail(browser, role, email, width);
  await page.goto(link);
  await page.getByLabel("Tanggal lahir").pressSequentially(born);
  await page.getByRole("button", { name: "Buka data saya" }).click();
  await expect(page).toHaveURL(/\/my-children$/);
  return page;
}
