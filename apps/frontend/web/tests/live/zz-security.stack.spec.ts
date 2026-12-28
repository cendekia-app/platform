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
  const route = "**/api/v1/security/" + path + "*";
  await page.route(route, (request) => request.abort("failed"));
  await page.goto("/security/" + path + "?unit=" + unit);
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
  test(
    "duty officer checks a visitor and an early pickup at " + width + " px",
    async ({ browser }) => {
      test.setTimeout(390000);
      const { canteen: unit, students } = school();
      const pupil = students[group]![1]!;
      const url = "/security/book?unit=" + unit;
      const open = async (role: Role) => {
        const p = await asRole(browser, role, { width });
        p.setDefaultTimeout(15000);
        if (width === 360) await p.emulateMedia({ reducedMotion: "reduce" });
        return p;
      };
      const snap = async (p: Page, step: string) => {
        await shot(p, "security", width, step, true);
        if (width === 1280) await pictures(p, "gate-" + step);
      };
      const office = await open("ktn_operator");
      if (width === 360) {
        await failure(office, unit, "book");
        await expect(main(office).getByText("Belum ada jadwal piket")).toBeVisible();
        await pictures(office, "gate-empty");
      } else await office.goto(url);
      await tab(office, "Piket");
      await click(office, "Jadwalkan piket");
      await submit(office, "Jadwalkan piket");
      await expect(field(office, "start")).toHaveAttribute("aria-invalid", "true");
      if (width === 360) await pictures(office, "gate-validation");
      await option(office, "Petugas piket", "Petugas Uang Saku");
      await field(office, "start").fill("00:00");
      await dialog(office).getByRole("checkbox", { name: "Sampai tengah malam" }).click();
      await snap(office, "plan");
      await submit(office, "Jadwalkan piket");
      await expect(main(office).getByText("Sedang piket")).toBeVisible();
      await snap(office, "duty");
      const guard = await open("ktn_keeper");
      await guard.goto(url);
      await click(guard, "Catat tamu");
      await field(guard, "name").fill("Adi Santoso");
      await option(guard, "Pegawai yang dituju", "Kepala Madrasah");
      await option(guard, "Tujuan", "Pertemuan", true);
      await dialog(guard).getByRole("checkbox").click();
      await snap(guard, "admit");
      await submit(guard, "Catat tamu");
      await expect(dialog(guard).getByRole("heading", { name: "Tanda masuk" })).toBeVisible();
      await expect(dialog(guard)).not.toContainText(pupil.name);
      await snap(guard, "pass");
      await guard.keyboard.press("Escape");
      await expect(
        main(guard).getByRole("button", { name: "Catat tamu", exact: true }),
      ).toBeFocused();
      await expect(main(guard).getByText("Adi Santoso")).toBeVisible();
      await snap(guard, "inside");
      await click(guard, "Catat keluar");
      await snap(guard, "departure");
      await submit(guard, "Catat keluar");
      await expect(main(guard).getByText("Adi Santoso")).toHaveCount(0);
      await tab(guard, "Kejadian");
      await click(guard, "Catat kejadian");
      await option(guard, "Jenis kejadian", "Kerusakan", true);
      await field(guard, "place").fill("Pagar depan");
      await field(guard, "action").fill("Tutup jalan masuk sebelah kiri");
      await snap(guard, "incident");
      await submit(guard, "Catat kejadian");
      await expect(main(guard).getByText("Belum ditangani")).toBeVisible();
      await office.reload();
      await tab(office, "Kejadian");
      await click(office, "Tindak lanjuti");
      await field(office, "followUp").fill("Pagar sudah diperbaiki");
      await snap(office, "resolve");
      await submit(office, "Tindak lanjuti");
      await expect(
        main(office).getByText("Pagar sudah diperbaiki", { exact: false }).first(),
      ).toBeVisible();
      await tab(office, "Pulang");
      await click(office, "Catat izin");
      await option(office, "Pilih murid dari rombel", group, true);
      await option(office, "Murid", pupil.name);
      await snap(office, "pupil");
      await submit(office, "Lanjut");
      await option(office, "Wali yang mengizinkan", pupil.guardian, true);
      await field(office, "name").fill("Rini Lestari");
      await dialog(office).getByRole("checkbox").click();
      await snap(office, "permission");
      await submit(office, "Lanjut");
      await expect(dialog(office)).toContainText(pupil.name);
      await snap(office, "review");
      await submit(office, "Catat izin");
      await expect(main(office).getByText("Menunggu penjemput")).toBeVisible();
      await guard.reload();
      await tab(guard, "Pulang");
      await expect(main(guard).getByText(pupil.name, { exact: true })).toBeVisible();
      await snap(guard, "awaiting");
      await click(guard, "Catat penjemputan");
      await field(guard, "name").fill("Deni");
      await dialog(guard).getByRole("checkbox").click();
      await submit(guard, "Catat penjemputan");
      await expect(dialog(guard).getByRole("alert")).toBeVisible();
      await snap(guard, "mismatch");
      await field(guard, "name").fill("Rini Lestari");
      await submit(guard, "Catat penjemputan");
      await expect(main(guard).getByText(pupil.name, { exact: true })).toHaveCount(0);
      await office.reload();
      await tab(office, "Pulang");
      await expect(main(office).getByText("Sudah dijemput").first()).toBeVisible();
      await expect(main(office).getByText("Rini Lestari", { exact: false })).toHaveCount(0);
      await snap(office, "collected");
      await tab(office, "Piket");
      await click(office, "Batalkan piket");
      await submit(office, "Batalkan piket");
      await expect(main(office).getByText("Sedang piket")).toHaveCount(0);
      await guard.reload();
      await expect(main(guard).getByRole("heading", { name: "Buku gerbang" })).toBeVisible();
      await expect(main(guard).getByRole("tab", { name: "Tamu" })).toHaveCount(0);
      await snap(guard, "off");
      await guard.context().close();
      await office.context().close();
    },
  );
}
