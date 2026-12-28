import { expect, type Page, test } from "@playwright/test";

import { gallery, shot } from "./family";
import { asRole, type Role, school } from "./stack";

const main = (p: Page) => p.getByRole("main");
const dialog = (p: Page) => p.locator("[role=dialog]:visible,[role=alertdialog]:visible").last();
const submit = (p: Page, name: string) =>
  dialog(p).getByRole("button", { name, exact: true }).click();
const click = (p: Page, name: string) => main(p).getByRole("button", { name, exact: true }).click();
const fill = (p: Page, name: string, value: string) =>
  dialog(p)
    .locator('input[name="' + name + '"]')
    .fill(value);
async function pick(page: Page, name: string, item?: string) {
  await dialog(page).getByRole("button", { name }).click();
  const list = page.getByRole("option");
  await (item ? list.filter({ hasText: item }) : list.first()).click();
}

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
  const route = "**/api/v1/procurement/" + path + "*";
  await page.route(route, (request) => request.abort("failed"));
  await page.goto("/procurement/" + path + "?unit=" + unit);
  const retry = main(page).getByRole("button", { name: "Muat ulang", exact: true });
  await expect(retry).toBeVisible({ timeout: 30000 });
  await pictures(page, path + "-error");
  await page.unroute(route);
  await retry.click();
}

async function attach(p: Page, broken: boolean) {
  const uri = await p.evaluate((cracked) => {
    const canvas = document.createElement("canvas");
    canvas.width = 260;
    canvas.height = 150;
    const ctx = canvas.getContext("2d");
    if (!ctx) throw new Error("missing canvas");
    ctx.fillStyle = "#e8e8e8";
    ctx.fillRect(0, 0, 260, 150);
    ctx.fillStyle = "#848484";
    ctx.fillRect(55, 15, 140, 125);
    ctx.fillStyle = "#e2eeee";
    ctx.fillRect(62, 21, 126, 112);
    ctx.beginPath();
    ctx.moveTo(95, 21);
    ctx.lineTo(122, 90);
    ctx.lineTo(135, 75);
    ctx.lineTo(150, 133);
    if (cracked) ctx.stroke();
    return canvas.toDataURL();
  }, broken);
  await dialog(p)
    .locator("input[type=file]")
    .setInputFiles({
      name: "kaca.png",
      mimeType: "image/png",
      buffer: Buffer.from(uri.split(",")[1] ?? "", "base64"),
    });
  await expect(dialog(p).getByRole("button", { name: "Ganti foto" })).toBeVisible();
}

for (const width of [360, 1280]) {
  test("the school repairs a broken window at " + width + " px", async ({ browser }) => {
    test.setTimeout(420000);
    const unit = school().canteen;
    const url = "/procurement/repairs?unit=" + unit;
    const issue = "Kaca pecah di ruang " + width;
    const task = "Periksa pendingin ruang " + width;
    const open = async (role: Role) => {
      const page = await asRole(browser, role, { width });
      page.setDefaultTimeout(15000);
      if (width === 360) await page.emulateMedia({ reducedMotion: "reduce" });
      return page;
    };
    const snap = (p: Page, name: string) => shot(p, "repairs", width, name);
    const teacher = await open("ktn_keeper");
    if (width === 360) {
      await failure(teacher, unit, "repairs");
      await expect(
        main(teacher).getByText("Belum ada laporan atau jadwal perawatan"),
      ).toBeVisible();
      await pictures(teacher, "repairs-empty");
    } else await teacher.goto(url);
    await expect(main(teacher).getByRole("button", { name: "Jadwalkan perawatan" })).toHaveCount(0);
    const start = main(teacher).getByRole("button", { name: "Laporkan kerusakan", exact: true });
    await start.click();
    await expect(dialog(teacher)).toBeVisible();
    await teacher.keyboard.press("Escape");
    await expect(start).toBeFocused();
    await start.press("Enter");
    await submit(teacher, "Kirim laporan");
    await expect(dialog(teacher).locator("input[name=place]")).toBeFocused();
    if (width === 1280) await pictures(teacher, "repairs-invalid");
    const began = Date.now();
    await fill(teacher, "place", "Laboratorium");
    await fill(teacher, "issue", issue);
    await dialog(teacher).getByRole("checkbox").click();
    await expect(dialog(teacher).getByText(/Segera beri tahu/)).toBeVisible();
    await attach(teacher, true);
    await snap(teacher, "lapor");
    if (width === 1280) await pictures(teacher, "repairs-lapor");
    await submit(teacher, "Kirim laporan");
    await expect(main(teacher).getByText(issue)).toBeVisible();
    expect(Date.now() - began).toBeLessThan(60000);
    await main(teacher).getByText(issue).click();
    await expect(dialog(teacher).getByAltText("Foto kerusakan")).toBeVisible();
    await expect(dialog(teacher).getByRole("button", { name: "Tugaskan petugas" })).toHaveCount(0);
    await teacher.keyboard.press("Escape");
    const operator = await open("ktn_operator");
    await operator.goto(url);
    await expect(main(operator).getByText(issue)).toBeVisible();
    await click(operator, "Jadwalkan perawatan");
    await fill(operator, "place", "Aula");
    await fill(operator, "issue", task);
    await pick(operator, "Petugas");
    await fill(operator, "due", "30122030");
    await snap(operator, "jadwal");
    if (width === 1280) await pictures(operator, "repairs-jadwal");
    await submit(operator, "Jadwalkan perawatan");
    await expect(main(operator).getByText(task)).toBeVisible();
    await expect(main(operator).getByRole("listitem").first()).toContainText(issue);
    if (width === 1280) await pictures(operator, "repairs-queue");
    await main(operator).getByRole("combobox", { name: "Antrean" }).press("Enter");
    await operator.getByRole("option", { name: "Kalender" }).press("Enter");
    await expect(main(operator).getByText(task)).toBeVisible();
    await expect(main(operator).getByText(issue)).toHaveCount(0);
    await snap(operator, "kalender");
    if (width === 1280) await pictures(operator, "repairs-kalender");
    await operator.reload();
    const action = async (name: string) => {
      await main(operator).getByText(issue).click();
      await submit(operator, name);
    };
    await action("Tugaskan petugas");
    await pick(operator, "Petugas");
    await snap(operator, "tugas");
    if (width === 1280) await pictures(operator, "repairs-tugas");
    await submit(operator, "Simpan penugasan");
    await expect(dialog(operator)).toHaveCount(0);
    const rules = await operator.request.get("/api/v1/procurement/requests", {
      headers: { "X-Unit-ID": unit },
    });
    expect(rules.status()).toBe(200);
    const current = (await rules.json()) as { rules?: unknown };
    if (!current.rules) {
      const principal = await open("ktn_principal");
      await principal.goto("/procurement/requests?unit=" + unit);
      await principal.getByRole("button", { name: /Pantau/ }).click();
      await principal.getByRole("menuitemradio", { name: "Kelola" }).click();
      await main(principal)
        .getByRole("button", { name: /Catat aturan|Aturan pembelian/ })
        .click();
      await fill(principal, "reference", "SK-F");
      const noLimit = async (name: string) => {
        await dialog(principal).getByRole("combobox", { name }).press("Enter");
        await principal.getByRole("option", { name: "Tanpa batas ini" }).press("Enter");
      };
      await noLimit("Persetujuan yayasan di atas");
      await noLimit("Bandingkan penawaran di atas");
      await submit(principal, "Simpan aturan");
      await expect(principal.getByText(/Aturan tersimpan/)).toBeVisible();
      await principal.context().close();
    }
    await action("Ajukan suku cadang");
    await main(operator).locator("input[name=budget]").fill("Pemeliharaan");
    await expect(main(operator).locator("input[name=reason]")).toHaveValue(
      "Laboratorium, " + issue,
    );
    await main(operator).locator("input[name=item1]").fill("Kaca pengganti");
    await main(operator).locator("input[name=price1]").fill("50000");
    await click(operator, "Ajukan pembelian");
    await expect(main(operator).getByText(issue)).toBeVisible();
    await main(operator).getByText(issue).click();
    await expect(dialog(operator).getByText(/Pengajuan suku cadang tercatat/)).toBeVisible();
    await submit(operator, "Selesaikan pekerjaan");
    await fill(operator, "result", "Kaca sudah diganti dan lantai sudah dibersihkan");
    await submit(operator, "Selesaikan pekerjaan");
    await expect(dialog(operator).getByText(/Periksa keamanan lokasi/)).toBeVisible();
    if (width === 1280) await pictures(operator, "repairs-safety");
    await dialog(operator).getByRole("checkbox").click();
    await attach(operator, false);
    await snap(operator, "selesai");
    if (width === 1280) await pictures(operator, "repairs-selesai");
    await submit(operator, "Selesaikan pekerjaan");
    await expect(dialog(operator)).toHaveCount(0);
    await teacher.reload();
    await main(teacher).getByText(issue).click();
    await expect(dialog(teacher).getByText(/Kaca sudah diganti/)).toBeVisible();
    await expect(dialog(teacher).getByAltText("Foto hasil pekerjaan")).toBeVisible();
    await snap(teacher, "hasil");
    if (width === 1280) await pictures(teacher, "repairs-result");
    await teacher.context().close();
    await operator.context().close();
  });
}
