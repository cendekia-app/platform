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
  const route = "**/api/v1/meals/" + path + "*";
  await page.route(route, (request) => request.abort("failed"));
  await page.goto("/meals/" + path + "?unit=" + unit);
  const retry = main(page).getByRole("button", { name: "Muat ulang", exact: true });
  await expect(retry).toBeVisible({ timeout: 30000 });
  await pictures(page, path + "-error");
  await page.unroute(route);
  await retry.click();
}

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
  test("a duty officer reconciles class meals at " + width + " px", async ({ browser }) => {
    test.setTimeout(390000);
    const { canteen: unit, students } = school(),
      pupil = students[group]![1]!;
    const title = "Nasi, telur, tumis kangkung dan jeruk " + width,
      url = "/meals/servings?unit=" + unit;
    const open = async (role: Role) => {
      const p = await asRole(browser, role, { width });
      p.setDefaultTimeout(15000);
      if (width === 360) await p.emulateMedia({ reducedMotion: "reduce" });
      return p;
    };
    const snap = async (p: Page, step: string) => {
      await expect(p.locator("[data-sonner-toast]")).toHaveCount(0);
      await shot(p, "meals", width, step, true);
      if (width === 1280) await pictures(p, "meal-" + step);
    };

    const office = await open("ktn_operator");
    if (width === 360) {
      await failure(office, unit, "servings");
      await expect(main(office).getByText("Belum ada menu pada tanggal ini")).toBeVisible();
      await pictures(office, "meal-empty");
    } else await office.goto(url);
    const saved = await office.request.put(
      "/api/v1/people/students/" + pupil.studentId + "/sensitive-biodata/health",
      {
        headers: { "X-Unit-ID": unit, "If-Match": '"1"' },
        data: {
          answers: [
            { key: "allergy", value: "Kacang tanah" },
            { key: "medicine", value: "Rahasia" },
          ],
        },
      },
    );
    expect(saved.status()).toBe(200);
    let reads = 0;
    office.on("request", (r) => {
      if (r.url().endsWith("/allergies")) reads++;
    });
    await click(office, "Susun menu");
    if (width === 360) {
      await submit(office, "Lanjut");
      await expect(dialog(office).locator("[aria-invalid=true]").first()).toBeVisible();
      await pictures(office, "meal-validation");
    }
    await option(office, "Waktu makan", width === 360 ? "Makan siang" : "Sarapan", true);
    await option(office, "Asal makanan", width === 360 ? "MBG" : "Dapur sekolah", true);
    if (width === 360) await field(office, "supplier").fill("SPPG Sukamaju");
    await field(office, "menu").fill(title);
    await snap(office, "plan");
    await submit(office, "Lanjut");
    await option(office, "Tambah rombel", group);
    const total = dialog(office).locator("input[name^=total]");
    expect(Number(await total.inputValue())).toBeGreaterThan(1);
    await dialog(office).locator("input[name^=special]").fill("1");
    await field(office, "alternative").fill("Nasi, ikan kukus, bayam dan jeruk");
    await snap(office, "split");
    await submit(office, "Lanjut");
    await expect(dialog(office)).toContainText("1 khusus");
    await snap(office, "review");
    await submit(office, "Simpan menu");
    await expect(main(office)).toContainText(title);
    await click(office, "Menu sepekan");
    const row = main(office).getByRole("listitem").filter({ hasText: title });
    await expect(row).toBeVisible();
    await snap(office, "week");
    await row.getByRole("button", { name: "Buka pembagian" }).click();
    await expect(main(office)).toContainText(title);
    await snap(office, "batch");
    await click(office, "Periksa makanan");
    await field(office, "inregular").fill("35");
    await field(office, "inspecial").fill("2");
    await field(office, "outspecial").fill("1");
    await snap(office, "receipt");
    await submit(office, "Lanjut");
    await field(office, "time").fill("10:20");
    if (width === 360) await field(office, "reference").fill("BA-123");
    await field(office, "packaging").fill("Satu wadah tidak tertutup");
    await field(office, "notes").fill("Pemeriksaan sesuai prosedur. Satu wadah dikembalikan.");
    await dialog(office).getByRole("radio", { name: "Lanjutkan pembagian" }).click();
    await snap(office, "decision");
    await submit(office, "Lanjut");
    await expect(dialog(office)).toContainText("35 umum, 1 khusus");
    await snap(office, "confirm");
    await submit(office, "Catat pemeriksaan");
    await expect(main(office).getByText("Sedang dibagikan")).toBeVisible();
    expect(reads).toBe(0);
    await expect(main(office).getByRole("button", { name: "Catat porsi" })).toBeInViewport({
      ratio: 1,
    });
    await click(office, "Periksa alergi");
    await expect(dialog(office)).toContainText("Kacang tanah");
    await expect(dialog(office)).not.toContainText("Rahasia");
    expect(reads).toBe(1);
    await snap(office, "allergies");
    await office.keyboard.press("Escape");
    await expect(office.getByText("Kacang tanah")).toHaveCount(0);
    await snap(office, "handoff");
    await click(office, "Catat porsi");
    await dialog(office).getByRole("checkbox").click();
    await snap(office, "give");
    await submit(office, "Catat porsi");
    await expect(main(office).getByText("Semua rombel tercatat")).toBeVisible();
    await expect(main(office).getByRole("button", { name: "Periksa alergi" })).toHaveCount(0);
    await snap(office, "ready");
    await click(office, "Tutup pembagian");
    await field(office, "returns").fill("Wadah dan sisa kembali");
    await field(office, "followUp").fill("Wadah terbuka dilaporkan");
    await snap(office, "close");
    await submit(office, "Tutup pembagian");
    await expect(main(office).getByRole("button", { name: "Cetak laporan" })).toBeVisible();
    await office.context().close();
    const head = await open("ktn_principal");
    await head.goto(url);
    await main(head)
      .getByRole("listitem")
      .filter({ hasText: title })
      .getByRole("button", { name: "Buka pembagian" })
      .click();
    await expect(main(head).getByRole("button", { name: "Cetak laporan" })).toBeVisible();
    await expect(main(head)).toContainText("Wadah terbuka dilaporkan");
    await expect(main(head)).not.toContainText("Kacang tanah");
    await expect(main(head)).not.toContainText(pupil.name);
    await expect(main(head).getByRole("button", { name: "Salin menu" })).toHaveCount(0);
    await snap(head, "report");
    await head.context().close();
  });
}
