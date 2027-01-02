import { expect, test, type Page, type Browser } from "@playwright/test";

import { openMail, recordConsent } from "./family";
import { asRole, school } from "./stack";

const shots = async (page: Page, width: number, name: string) => {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  const before = page.viewportSize()!;
  await page.emulateMedia({ reducedMotion: "reduce" });
  const sizes =
    name === "desk-empty"
      ? [1440, 1280, 1024, 768, 390, 360, 320]
      : width === 1280
        ? [1440, 1280, 1024, 768, 390, 320]
        : [360];
  const views = [false, true].flatMap((dark) => sizes.map((size) => ({ size, dark })));
  // Use one page in order. Parallel resizes would capture the wrong viewport.
  await views.reduce(async (previous, { size, dark }) => {
    await previous;
    await page.evaluate((value) => document.documentElement.classList.toggle("dark", value), dark);
    await page.setViewportSize({ width: size, height: 800 });
    await page.waitForTimeout(200);
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
      name,
    ).toBeLessThanOrEqual(0);
    await page.screenshot({
      path: dir + "/" + name + "-" + size + "-" + (dark ? "dark" : "light") + ".png",
      animations: "disabled",
    });
  }, Promise.resolve());
  await page.evaluate(() => document.documentElement.classList.remove("dark"));
  await page.setViewportSize(before);
};

const button = (page: Page, name: string) =>
  page.getByRole("button", { name, exact: true }).filter({ visible: true });

async function calendar(browser: Browser, office: Page, unit: string, width: number) {
  const teacher = await asRole(browser, "homeroom_teacher", { width });
  const day = await teacher.request.get("/api/v1/attendance/classes", {
    headers: { "X-Unit-ID": unit },
  });
  expect(day.status()).toBe(200);
  const result = (await day.json()) as { calendar: string };
  await teacher.context().close();
  if (result.calendar !== "unconfirmed") return;
  const title = "Kalender presensi dikonfirmasi";
  await office.goto("/configuration/policies?topik=attendance&unit=" + unit);
  await button(office, "Usulkan " + title).click();
  await office.getByRole("radio", { name: "Sudah dikonfirmasi", exact: true }).click();
  await office.getByLabel("Alasan").fill("Kalender sudah diperiksa.");
  await button(office, "Ajukan perubahan").click();
  await expect(office.getByText("Usulan terkirim")).toBeVisible();
  const principal = await asRole(browser, "principal", { width });
  await principal.goto("/tasks?unit=" + unit);
  await principal.getByRole("main").getByRole("link", { name: "Buka Kebijakan" }).click();
  await principal
    .getByRole("listitem", { name: title })
    .getByRole("button", { name: "Setujui" })
    .click();
  await expect(principal.getByText("Perubahan disetujui")).toBeVisible();
  await principal.context().close();
}

// Pupils who stay: the payout journey pays out the fourth and fifth of 4A as leavers.
for (const { width, index, role } of [
  { width: 360, index: 2, role: "gate_guardian" },
  { width: 1280, index: 0, role: "gate_second_guardian" },
] as const) {
  test("school gate arrival at " + width + " px", async ({ browser }) => {
    test.setTimeout(360000);
    const unit = school().units[0];
    const child = school().students["4A"]![index]!;
    const chip = String(width).padStart(10, "0");
    const office = await asRole(browser, "operator", { width });
    office.setDefaultTimeout(15000);
    await calendar(browser, office, unit, width);
    await office.addInitScript(() => {
      window.print = () => undefined;
    });
    await office.goto("/people-data/cards?unit=" + unit);
    await office.getByRole("combobox", { name: "Rombel" }).press("Enter");
    await office.getByRole("option", { name: "4A", exact: true }).press("Enter");
    await office
      .getByRole("button", { name: /^Cetak kartu 4A/ })
      .filter({ visible: true })
      .click();
    await expect(office.locator(".doc-print .doc-card").first()).toBeAttached();
    await office.evaluate(() => window.dispatchEvent(new Event("afterprint")));
    await button(office, "Daftarkan cip").click();
    const heading = office.getByRole("main").locator("form h2");
    await expect(heading).toBeVisible();
    const findCard = async (remaining: number): Promise<void> => {
      if (remaining <= 0 || (await heading.textContent()) === child.name) return;
      await button(office, "Lewati murid").click();
      return findCard(remaining - 1);
    };
    await findCard(school().students["4A"]!.length);
    expect((await heading.textContent()) === child.name).toBe(true);
    await shots(office, width, "chips");
    await office.getByLabel("Nomor cip").fill("12");
    await office.getByLabel("Nomor cip").press("Enter");
    await expect(office.locator('input[name="chip"]')).toHaveAttribute("aria-invalid", "true");
    await shots(office, width, "chips-error");
    await office.getByLabel("Nomor cip").fill(chip);
    await office.getByLabel("Nomor cip").press("Enter");
    await expect(office.getByText("Cip terdaftar")).toBeVisible();
    const desk = "/attendance/devices?unit=" + unit;
    await office.goto(desk);
    await expect(button(office, "Tambah perangkat")).toBeVisible();
    if (width === 360) {
      await expect(office.getByText("Belum ada perangkat", { exact: true })).toBeVisible();
      await shots(office, width, "desk-empty");
    }
    const change = button(office, "Ubah aturan");
    await change.click();
    await office.keyboard.press("Escape");
    await expect(change).toBeFocused();
    await change.click();
    await office.getByLabel("Batas jam masuk").fill("00:00");
    await office.getByRole("checkbox", { name: /Wali bisa/ }).check();
    await shots(office, width, "rules");
    await button(office, "Simpan aturan").click();
    await expect(office.getByText("Ditampilkan", { exact: true })).toBeVisible();
    await button(office, "Tambah perangkat").click();
    const label =
      width === 1280
        ? "Gerbang timur gedung sekolah dasar dekat ruang guru piket"
        : "Gerbang barat";
    await button(office, "Daftarkan perangkat").click();
    await expect(office.getByLabel("Nama perangkat")).toBeFocused();
    await shots(office, width, "register-invalid");
    await office.getByLabel("Nama perangkat").fill(label);
    await shots(office, width, "register-device");
    await button(office, "Daftarkan perangkat").click();
    const dialog = office.getByRole("dialog");
    await expect(dialog.getByText("Kode penghubung", { exact: true })).toBeVisible();
    const code = await dialog.locator(".select-all").innerText();
    await button(office, "Tutup").last().click();
    const kiosk = await asRole(browser, "visitor", { width });
    await kiosk.goto("/kiosk");
    const input = kiosk.locator("#pair-code");
    await expect(input).toBeAttached();
    await shots(kiosk, width, "pair");
    await button(kiosk, "Hubungkan perangkat").click();
    await expect(kiosk.getByText(/Periksa 16/)).toBeVisible();
    await shots(kiosk, width, "pair-invalid");
    await input.fill(code);
    await button(kiosk, "Hubungkan perangkat").click();
    const scan = kiosk.getByLabel("Nomor cip atau kode kartu");
    await expect(scan).toBeFocused();
    await expect(scan).toHaveAttribute("inputmode", "none");
    await kiosk.mouse.click(5, 5);
    await expect(scan).toBeFocused();
    await shots(kiosk, width, "ready");
    await button(kiosk, "Ketik kode").click();
    await expect(scan).toBeFocused();
    await expect(button(kiosk, "Catat kedatangan")).toBeVisible();
    await expect(kiosk.getByRole("heading", { name: "Ketik kode" })).toBeVisible();
    await shots(kiosk, width, "manual");
    await button(kiosk, "Kembali ke pemindai").click();
    await expect(scan).toBeFocused();
    await button(kiosk, "Ketik kode").click();
    await scan.fill("0000000009");
    await button(kiosk, "Catat kedatangan").click();
    await expect(kiosk.getByText(/Temui guru piket/)).toBeVisible();
    await expect(scan).toHaveAttribute("inputmode", "none");
    await expect(scan).toBeFocused();
    await expect(kiosk.getByRole("heading", { name: "Tempelkan kartu" })).toBeVisible();
    await button(kiosk, "Kartu saya tidak terbaca").click();
    await expect(kiosk.getByText(/Temui guru piket/)).toBeVisible();
    await kiosk.context().setOffline(true);
    await scan.fill(chip);
    await scan.press("Enter");
    await expect(kiosk.getByText(/1 pemindaian tersimpan/)).toBeVisible();
    await shots(kiosk, width, "queued");
    await kiosk.context().setOffline(false);
    await expect(kiosk.getByText(/pemindaian tersimpan/)).toHaveCount(0);
    await scan.fill(chip);
    await scan.press("Enter");
    await expect(kiosk.getByText(/^Tercatat /)).toBeVisible();
    await expect(scan).toBeFocused();
    const dir = process.env.CDK_LIVE_SHOTS;
    if (dir) await kiosk.screenshot({ path: dir + "/feedback-" + width + "-light.png" });
    // A new card may arrive before the previous pupil's confirmation clears.
    await kiosk.keyboard.type("0000000009");
    await kiosk.keyboard.press("Enter");
    await expect(kiosk.getByText(/Temui guru piket/)).toBeVisible();
    await expect(kiosk.getByText(/^Tercatat /)).toHaveCount(0);
    await expect(scan).toBeFocused();
    await kiosk.keyboard.type(chip);
    await kiosk.keyboard.press("Enter");
    await expect(kiosk.getByText(/^Tercatat /)).toBeVisible();
    await expect(kiosk.getByText(/^Tercatat /)).toHaveCount(0);
    await office.reload();
    const row = office.getByRole("listitem").filter({ hasText: label });
    await expect(row.getByText("Terhubung", { exact: true })).toBeVisible();
    await shots(office, width, "desk");
    const principal = await asRole(browser, "principal", { width });
    await principal.goto("/attendance/students?unit=" + unit);
    await expect(principal.getByText(/^Gerbang: [1-9] murid tercatat$/).first()).toBeVisible();
    await shots(principal, width, "classes");
    await principal.context().close();
    const teacher = await asRole(browser, "homeroom_teacher", { width });
    await teacher.goto("/attendance/students?unit=" + unit);
    await expect(teacher.getByText(/^Tiba /).first()).toBeVisible();
    await teacher
      .getByText(/^Tiba /)
      .last()
      .scrollIntoViewIfNeeded();
    await shots(teacher, width, "register");
    await teacher.context().close();

    const guardianEmail = role + "@example.test";
    const open = async () => {
      await office.goto("/people-data/guardians?unit=" + unit);
      const search = office.getByRole("textbox", { name: "Cari nama wali" });
      await search.fill(child.guardian);
      await search.press("Enter");
      await office
        .getByRole("button", { name: new RegExp(child.guardian) })
        .first()
        .click();
      await expect(office.getByText("Akses portal wali")).toBeVisible();
    };
    await open();
    const consent = office.getByRole("link", { name: "Catat persetujuan" });
    const invite = button(office, "Undang wali");
    const end = button(office, "Akhiri akses");
    await expect(consent.or(invite).or(end)).toBeVisible();
    if (await end.isVisible()) {
      // Another journey let this guardian in; this one starts from the invitation.
      await end.click();
      await office.getByRole("dialog").getByRole("button", { name: "Akhiri akses" }).click();
      await expect(consent.or(invite)).toBeVisible();
    }
    if (await consent.isVisible()) {
      await consent.click();
      await recordConsent(office, child.name, "Melihat data anak di portal wali");
      await open();
    }
    await invite.click();
    await office.getByLabel("Email wali").fill(guardianEmail);
    await button(office, "Kirim undangan").click();
    await expect(office.getByText("Menunggu", { exact: true }).first()).toBeVisible();
    const { page: guardian, link } = await openMail(browser, role, guardianEmail, width);
    await guardian.goto(link);
    await guardian.getByLabel("PIN 6 angka dari loket sekolah").fill(school().guardianPin);
    await button(guardian, "Buka data anak").click();
    const time = guardian.getByText(/^Tiba di sekolah/);
    await expect(time).toBeVisible();
    await time.scrollIntoViewIfNeeded();
    await shots(guardian, width, "guardian");
    await guardian.context().close();

    await office.goto(desk);
    await row.getByRole("button", { name: "Putuskan akses" }).click();
    await expect(office.getByRole("alertdialog")).toBeVisible();
    await shots(office, width, "revoke");
    await office.getByRole("alertdialog").getByRole("button", { name: "Putuskan akses" }).click();
    await expect(row.getByText("Diputus", { exact: true })).toBeVisible();
    await scan.fill(chip);
    await scan.press("Enter");
    await expect(kiosk.getByText(/Perangkat terputus/)).toBeVisible();
    await shots(kiosk, width, "revoked");
    await kiosk.context().close();
    await office.context().close();
  });
}
