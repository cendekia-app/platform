import { execFileSync } from "node:child_process";

import { type Browser, expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

for (const width of [360, 1280]) {
  test(`the principal takes the school's own data at ${width} px`, async ({ browser }) => {
    test.setTimeout(120_000);
    const principal = await open(browser, "principal", width);
    await expect(main(principal).getByRole("heading", { name: "Salinan data" })).toBeVisible();
    const copies = main(principal).locator(".divide-y > li");
    // The principal of the other width has made one already.
    if (width === 1280) await expect(copies).toHaveCount(1);
    else await expect(principal.getByText("Belum ada salinan")).toBeVisible();
    const before = await copies.count();
    await checkExclusions(principal, width);
    await principal.getByRole("button", { name: "Buat salinan" }).filter({ visible: true }).click();
    await expect(principal.getByText("Salinan sedang dibuat")).toBeVisible();
    await expect(copies).toHaveCount(before + 1);
    const newest = copies.first();
    await expect(newest).toContainText("Siap diunduh", { timeout: 60_000 });
    await shot(principal, width);

    const [file] = await Promise.all([
      principal.waitForEvent("download"),
      newest.getByRole("button", { name: "Unduh" }).click(),
    ]);
    expect(file.suggestedFilename()).toMatch(/^salinan-data-sekolah-\d{4}-\d\d-\d\d\.zip$/);
    const path = await file.path();
    const read = (name: string) => execFileSync("unzip", ["-p", path, name]).toString();
    expect(read("BACA-DULU.txt")).toContain("SALINAN DATA SEKOLAH");
    const ours = school().students["4A"]?.[0];
    expect(read("data/siswa.csv").includes(ours!.name)).toBe(true);
    expect(/"08\d{8,11}"/.test(read("data/wali.csv"))).toBe(true);
    expect(read("data/profil-sekolah.csv").includes(school().units[0])).toBe(true);
    expect(read("data/profil-sekolah.csv").includes(school().units[1])).toBe(false);
    expect(read("data/baris-jurnal.csv").split("\r\n").length).toBeGreaterThan(2);

    const refused = await asRole(browser, "operator", { width });
    const answer = await refused.request.post("/api/v1/importer/exports", {
      headers: { "X-Unit-ID": school().units[0], "Idempotency-Key": crypto.randomUUID() },
      data: { source: "importer.school_copy", format: "zip" },
    });
    expect(answer.status()).toBe(403);
    await principal.context().close();
    await refused.context().close();
  });
}

test("a school copy includes recorded sensitive biodata but not its PIP register", async ({
  browser,
}) => {
  test.setTimeout(120_000);
  const unit = school().units[1];
  const pupil = school().students["7A"]?.[0];
  if (!pupil) throw new Error("Missing second-school fixture");
  const operator = await asRole(browser, "operator", { width: 1280 });
  const headers = { "X-Unit-ID": unit };
  const save = async (part: string, answers: Record<string, string>) => {
    const response = await operator.request.put(
      `/api/v1/people/students/${pupil.studentId}/sensitive-biodata/${part}`,
      {
        headers: { ...headers, "If-Match": '"1"' },
        data: { answers: Object.entries(answers).map(([key, value]) => ({ key, value })) },
      },
    );
    expect(response.status(), part).toBe(200);
  };
  await save("health", { illness: "TEST-ILLNESS", needs: "TEST-NEEDS" });
  await save("support", {
    father_income: "under_1m",
    kip_number: "TEST-KIP",
    kks_number: "TEST-KKS",
  });
  const period = "TEST-PIP-PERIOD";
  const ground = "TEST-PIP-GROUND";
  const created = await operator.request.post("/api/v1/affairs/aid", {
    headers: { ...headers, "Idempotency-Key": crypto.randomUUID() },
    data: {
      studentId: pupil.studentId,
      source: "kemendikdasmen",
      period,
      ground,
      proposedOn: "2026-01-01",
      decision: "awarded",
      decidedOn: "2026-01-02",
      amount: 456789,
    },
  });
  expect(created.status()).toBe(201);
  const { id } = (await created.json()) as { id: string };
  await operator.context().close();

  const principal = await asRole(browser, "smp_principal", { width: 1280 });
  const register = await principal.request.get("/api/v1/affairs/aid", { headers });
  expect(register.status()).toBe(200);
  const { items } = (await register.json()) as {
    items: { id: string; ground: string; amount: number }[];
  };
  expect(items.some((row) => row.id === id && row.ground === ground && row.amount === 456789)).toBe(
    true,
  );
  await principal.goto(`/relationship/export?unit=${unit}`);
  await main(principal).getByRole("button", { name: "Buat salinan" }).click();
  const download = main(principal).getByRole("button", { name: "Unduh" }).first();
  await expect(download).toBeVisible({ timeout: 60_000 });
  const [file] = await Promise.all([principal.waitForEvent("download"), download.click()]);
  const path = await file.path();
  const biodata = execFileSync("unzip", ["-p", path, "data/biodata-siswa.csv"]).toString();
  for (const line of [
    "Riwayat penyakit: TEST-ILLNESS",
    "Kebutuhan khusus: TEST-NEEDS",
    "Penghasilan ayah per bulan: Kurang dari Rp 1.000.000",
    "Nomor KIP: TEST-KIP",
    "Nomor KKS: TEST-KKS",
  ]) {
    expect(biodata.includes(line), line.split(":")[0]).toBe(true);
  }
  const archive = execFileSync("unzip", ["-p", path]).toString();
  for (const marker of [id, period, ground]) expect(archive.includes(marker)).toBe(false);
  await principal.context().close();
});

const main = (page: Page) => page.getByRole("main");

async function checkExclusions(page: Page, width: number) {
  const card = main(page).locator('[data-slot="card"]').filter({ hasText: "Isi salinan" });
  const button = card.getByRole("button", { name: "Lihat rincian dan alasannya" });
  const make = card.getByRole("button", { name: "Buat salinan" });
  const sensitive = card.getByRole("heading", { name: "Data sensitif yang bisa ikut disalin" });
  const review = main(page)
    .locator(width === 360 ? '[data-slot="action-dock"]' : '[data-slot="page-header"]')
    .getByRole("button", { name: "Tinjau isi salinan" });
  await expect(review).toBeInViewport();
  await review.press("Enter");
  await expect(sensitive).toBeFocused();
  await expect(sensitive).toBeInViewport();
  await expect(sensitive).toBeVisible();
  await expect(
    card.getByText(
      /riwayat kesehatan, kebutuhan khusus, penghasilan keluarga, serta nomor KIP dan KKS/,
    ),
  ).toBeVisible();
  await expect(card.getByText(/Usulan dan daftar penerima PIP/)).toBeVisible();
  await expect(card.getByText(/catatan kesehatan asrama/)).toBeVisible();
  await expect(button).toHaveAttribute("aria-expanded", "false");
  await expect(card.getByText("Akses terbatas")).toBeHidden();
  for (const state of ["tertutup", "terbuka"]) {
    if (state === "terbuka") {
      await button.press("Enter");
      await expect(button).toBeFocused();
      await expect(button).toHaveAttribute("aria-expanded", "true");
      for (const heading of [
        "Akses terbatas",
        "Keamanan dan berkas",
        "Data yang bisa dihitung kembali",
        "Catatan kerja sistem",
      ]) {
        await expect(card.getByRole("heading", { name: heading })).toBeVisible();
      }
    }
    const last = state === "tertutup" ? button : card.getByText(/antrean pesan sistem/);
    const bottom = await last.evaluate((el) => el.getBoundingClientRect().bottom);
    expect(await make.evaluate((el) => el.getBoundingClientRect().top)).toBeGreaterThanOrEqual(
      bottom,
    );
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    if (process.env.CDK_LIVE_SHOTS) {
      const viewport = page.viewportSize()!;
      await sensitive.evaluate((el) => el.scrollIntoView({ block: "start", behavior: "instant" }));
      await page.screenshot({
        path: `${process.env.CDK_LIVE_SHOTS}/${width}-layar-${state}.png`,
        animations: "disabled",
        mask: [page.locator("[data-desktop-sidebar]")],
        maskColor: "#e2e8f0",
      });
      const height = await card.evaluate((el) => {
        if (!(el instanceof HTMLElement)) throw new Error("Expected an HTML card");
        return el.offsetHeight;
      });
      await page.setViewportSize({ width, height: height + 240 });
      await card.screenshot({
        path: `${process.env.CDK_LIVE_SHOTS}/${width}-salinan-${state}.png`,
        animations: "disabled",
      });
      await page.setViewportSize(viewport);
    }
  }
  await button.press("Space");
  await expect(button).toBeFocused();
  await expect(button).toHaveAttribute("aria-expanded", "false");
  await expect(card.getByText("Akses terbatas")).toBeHidden();
}

async function open(browser: Browser, role: Role, width: number) {
  const page = await asRole(browser, role, { width });
  await page.goto(`/relationship/export?unit=${school().units[0]}`);
  return page;
}

async function shot(page: Page, width: number) {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({ path: `${dir}/${width}-salinan-data.png`, animations: "disabled" });
}
