import { expect, type Page, test } from "@playwright/test";

import { gallery, shot, openMail, nobodyElse } from "./family";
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
  const route = "**/api/v1/transport/" + path + "*";
  await page.route(route, (request) => request.abort("failed"));
  await page.goto("/transport/" + path + "?unit=" + unit);
  const retry = main(page).getByRole("button", { name: "Muat ulang", exact: true });
  await expect(retry).toBeVisible({ timeout: 30000 });
  await pictures(page, path + "-error");
  await page.unroute(route);
  await retry.click();
}

async function choose(p: Page, name: string, value: string) {
  await main(p).getByRole("button", { name }).click();
  await p.getByRole("option").filter({ hasText: value }).click();
  await expect(p.getByRole("listbox")).toHaveCount(0);
}
const trips = [
  { width: 360, group: "VII Khadijah", guardian: "ride_ktn_guardian" },
  { width: 1280, group: "VIII Aisyah", guardian: "ride_ktn_second_guardian" },
] as const;

for (const { width, group, guardian } of trips) {
  test(
    "attendant accounts for the passengers without a signal at " + width + " px",
    async ({ browser }) => {
      test.setTimeout(420000);
      const { canteen: unit, students, guardianPin } = school();
      const pupil = students[group]![1]!;
      const label = "Lintas Utara " + width;
      const url = "/transport/routes?unit=" + unit;
      const open = async (role: Role) => {
        const p = await asRole(browser, role, { width });
        p.setDefaultTimeout(20000);
        if (width === 360) await p.emulateMedia({ reducedMotion: "reduce" });
        return p;
      };
      const snap = async (page: Page, step: string) => {
        await shot(page, "transport", width, step, true);
        if (width === 1280) await pictures(page, "bus-" + step);
      };
      const office = await open("ktn_operator");
      if (width === 360) {
        const bills = await open("ktn_treasurer");
        await failure(bills, unit, "riders");
        await expect(main(bills).getByText("Belum ada rute")).toBeVisible();
        await pictures(bills, "bus-riders-empty");
        await bills.context().close();
        await failure(office, unit, "routes");
        await expect(main(office).getByText("Belum ada rute")).toBeVisible();
        await pictures(office, "bus-empty");
      } else await office.goto(url);
      await click(office, "Tambah rute");
      const field = (name: string) => main(office).locator('input[name="' + name + '"]');
      await click(office, "Simpan rute");
      await expect(field("label")).toBeFocused();
      if (width === 360) await pictures(office, "bus-invalid");
      await field("label").fill(label);
      await field("plate").fill("N " + width + " XB");
      await field("seats").fill("16");
      await choose(office, "Pengemudi", "Kepala Madrasah");
      await choose(office, "Pendamping", "Petugas Uang Saku");
      await field("registration").fill("30122030");
      await field("inspection").fill("30122030");
      await field("licence").fill("30122030");
      const classes = main(office).getByRole("combobox", { name: "Pilih murid dari rombel" });
      await classes.press("Enter");
      await office.getByRole("option", { name: group, exact: true }).press("Enter");
      await choose(office, "Murid", pupil.name);
      await field("stop0").fill("Balai desa");
      await snap(office, "entry");
      await click(office, "Simpan rute");
      await expect(main(office).getByRole("heading", { name: label })).toBeVisible();
      await expect(main(office).getByRole("button", { name: "Mulai perjalanan" })).toHaveCount(0);
      await snap(office, "plan");
      await click(office, "Kembali");
      await snap(office, "routes");
      await office.context().close();

      const { page: parent, link } = await openMail(
        browser,
        guardian,
        guardian + "@example.test",
        width,
      );
      const rides = "**/api/v1/transport/child*";
      if (width === 360) await parent.route(rides, (request) => request.abort("failed"));
      await parent.goto(link);
      await parent.getByLabel("PIN 6 angka dari loket sekolah").fill(guardianPin);
      const firstRead = width === 1280 ? parent.waitForResponse(rides) : undefined;
      await parent.getByRole("button", { name: "Buka data anak" }).click();
      await expect(parent).toHaveURL(/\/my-children$/);
      if (firstRead) expect((await firstRead).status()).toBe(200);
      const card = parent.getByRole("region", { name: "Antar jemput" });
      if (width === 360) {
        const retry = card.getByRole("button", { name: "Muat ulang" });
        await expect(retry).toBeVisible({ timeout: 30000 });
        await pictures(parent, "bus-family-error");
        await parent.unroute(rides);
        await retry.click();
      }
      await expect(card).toContainText("Belum ada catatan perjalanan.");
      if (width === 360) await pictures(parent, "bus-family-empty");

      const teacher = await open("ktn_keeper");
      await teacher.goto(url);
      await main(teacher).getByText(label, { exact: true }).click();
      await click(teacher, "Mulai perjalanan");
      await expect(dialog(teacher)).toBeVisible();
      await teacher.keyboard.press("Escape");
      await expect(main(teacher).getByRole("button", { name: "Mulai perjalanan" })).toBeFocused();
      await click(teacher, "Mulai perjalanan");
      await submit(teacher, "Mulai perjalanan");
      await expect(main(teacher).getByRole("button", { name: "Naik" })).toBeVisible();
      await snap(teacher, "roster");
      await teacher.context().setOffline(true);
      await click(teacher, "Naik");
      await expect(main(teacher).getByText("1 catatan belum terkirim")).toBeVisible();
      await expect(main(teacher).getByRole("button", { name: "Periksa kendaraan" })).toHaveCount(0);
      const encrypted = await teacher.evaluate(() =>
        Object.keys(localStorage)
          .filter((k) => k.startsWith("rides:"))
          .map((k) => localStorage.getItem(k))
          .join(""),
      );
      expect(encrypted.length).toBeGreaterThan(0);
      expect(encrypted).not.toContain(pupil.name);
      expect(encrypted).not.toContain(pupil.studentId);
      await snap(teacher, "offline");
      await click(teacher, "Koreksi");
      await click(teacher, "Naik");
      await click(teacher, "Turun");
      await expect(main(teacher).getByText("4 catatan belum terkirim")).toBeVisible();
      await teacher.context().setOffline(false);
      await click(teacher, "Periksa kendaraan");
      await submit(teacher, "Akhiri perjalanan");
      await expect(dialog(teacher).getByRole("alert")).toBeVisible();
      await dialog(teacher).getByRole("checkbox").click();
      await snap(teacher, "sweep");
      await submit(teacher, "Akhiri perjalanan");
      await expect(main(teacher).getByText("Selesai", { exact: true }).first()).toBeVisible();
      await snap(teacher, "complete");
      await teacher.context().close();

      await parent.reload();
      await expect(card).toContainText(/Naik .*Turun/);
      await expect(card).not.toContainText("Balai desa");
      await nobodyElse(parent, pupil.name);
      await card.scrollIntoViewIfNeeded();
      await snap(parent, "family");
      await parent.context().close();

      const treasury = await open("ktn_treasurer");
      await treasury.goto("/transport/riders?unit=" + unit);
      await expect(main(treasury).getByText(pupil.name)).toBeVisible();
      await expect(main(treasury).getByText("Balai desa")).toHaveCount(0);
      await snap(treasury, "riders");
      if (width === 1280) {
        await choose(treasury, "Biaya kegiatan", "Antar jemput semester ini");
        await click(treasury, "Periksa tagihan");
        await expect(main(treasury).getByText(/Total tagihan/)).toContainText("150.000");
        await snap(treasury, "preview");
        await click(treasury, "Terbitkan tagihan");
        await expect(dialog(treasury)).toContainText("1 murid");
        await submit(treasury, "Terbitkan tagihan");
        await expect(treasury.getByText("Tagihan diterbitkan.").first()).toBeVisible();
      }
      await treasury.context().close();
    },
  );
}
