import { expect, type Page, test } from "@playwright/test";

import { id, serveConsole } from "./console-api";

const day = (days: number) => new Date(Date.now() + days * 86_400_000).toISOString();

/** Answers one read instead of the shared business. */
const reads = (page: Page, path: RegExp, answer: () => unknown) =>
  page.route(path, (route) =>
    route.request().method() === "GET" ? route.fulfill({ json: answer() }) : route.fallback(),
  );

const agreement = {
  id: id(4, 0),
  foundationId: id(1, 0),
  reference: "PKS/2026/011",
  planCode: "dasar",
  studentQuota: 1000,
  startsOn: day(-200).slice(0, 10),
  endsOn: day(200).slice(0, 10),
  version: 3,
  createdAt: day(-200),
};
const activation = (n: number, module: string, state: string) => ({
  id: id(23, n),
  agreementId: agreement.id,
  unitId: id(3, 0),
  module,
  startsOn: agreement.startsOn,
  endsOn: agreement.endsOn,
  state,
  version: 1,
});

// 0006 AC-026 and UX-005.
test("an agreement shows its quota, the latest count and every module, and a stale save loads the newest", async ({
  page,
}) => {
  await serveConsole(page);
  let current = agreement;
  await reads(page, /\/console\/agreements(\?|$)/, () => ({ items: [current] }));
  await reads(page, /\/activations(\?|$)/, () => ({
    items: [activation(0, "finance", "active"), activation(1, "attendance", "read_only")],
  }));
  await reads(page, /\/modules(\?|$)/, () => ({
    items: [
      { key: "finance", title: "Keuangan" },
      { key: "attendance", title: "Kehadiran" },
    ],
  }));
  await reads(page, /\/quota-checks(\?|$)/, () => ({
    items: [
      {
        id: id(24, 0),
        agreementId: agreement.id,
        unitId: id(3, 0),
        activeCount: 642,
        adding: 2,
        limit: 1000,
        allowed: true,
        checkedAt: day(-1),
      },
    ],
  }));
  await page.route(`**/console/agreements/${agreement.id}`, (route) => {
    expect(route.request().headers()["if-match"]).toBe('"3"');
    current = { ...agreement, studentQuota: 1200, version: 4 };
    return route.fulfill({
      status: 412,
      contentType: "application/problem+json",
      json: { title: "Versi berbeda", status: 412 },
    });
  });
  await page.goto("/agreements");
  await page.getByRole("button", { name: /PKS\/2026\/011/ }).click();
  const sheet = page.getByRole("dialog", { name: agreement.reference });
  await expect(sheet).toContainText("Kuota murid1.000");
  await expect(sheet).toContainText("642 murid, menambah 2");
  await expect(sheet.getByRole("button", { name: /^Keuangan.*Aktif$/ })).toBeVisible();
  await expect(sheet.getByRole("button", { name: /^Kehadiran.*Hanya baca$/ })).toBeVisible();

  await sheet.getByRole("button", { name: "Ubah langganan" }).click();
  const form = page.getByRole("dialog", { name: "Ubah langganan" });
  await form.getByLabel("Kuota murid").fill("900");
  await form.getByRole("button", { name: "Simpan" }).click();
  await expect(form.getByRole("alert")).toBeVisible();
  await form.getByRole("button", { name: "Batal" }).click();
  await expect(sheet).toContainText("Kuota murid1.200");
});

// 0006 AC-026 and UX-006.
test("a feature shows its default, its value and the schools that differ, and changes only with a reason", async ({
  page,
}) => {
  const sent = await serveConsole(page);
  await reads(page, /\/flag-values(\?|$)/, () => ({
    items: [{ id: id(25, 0), key: "attendance.scan", unitId: id(3, 0), enabled: true, version: 2 }],
  }));
  await reads(page, /\/flag-changes(\?|$)/, () => ({
    items: [
      {
        id: id(26, 0),
        key: "attendance.scan",
        unitId: id(3, 0),
        newEnabled: true,
        reason: "Uji coba di satu sekolah",
        changedAt: day(-2),
      },
    ],
  }));
  await page.goto("/features");
  await page.getByRole("button", { name: /Absen dengan kartu QR/ }).click();
  const sheet = page.getByRole("dialog", { name: "Absen dengan kartu QR" });
  await expect(sheet).toContainText("Nilai bawaanMati");
  await expect(
    sheet.getByRole("listitem").filter({ hasText: "TK Al-Hikmah" }).first(),
  ).toContainText("Menyala");
  await expect(sheet).toContainText("Uji coba di satu sekolah");

  await sheet.getByRole("button", { name: "Matikan", exact: true }).click();
  const form = page.getByRole("dialog", { name: "Matikan" });
  await form.getByRole("button", { name: "Matikan" }).click();
  await expect(form.getByRole("alert")).toBeVisible();
  expect(sent).toHaveLength(0);
  await form.getByRole("textbox", { name: /Alasan/ }).fill("Uji coba selesai");
  await form.getByRole("button", { name: "Matikan" }).click();
  await expect.poll(() => sent.length).toBe(1);
  expect(sent[0]?.postDataJSON()).toEqual({ enabled: false, reason: "Uji coba selesai" });
  expect(sent[0]?.headers()["if-match"]).toBe('"2"');
});

// 0002 AC-023 and UX-002.
test("an empty console says where to start", async ({ page }) => {
  await serveConsole(page);
  await reads(page, /\/console\/(foundations|institutions|units|agreements)(\?|$)/, () => ({
    items: [],
  }));
  await page.goto("/foundations");
  await expect(page.getByText("Belum ada yayasan")).toBeVisible();
  await expect(page.getByText("Tambahkan yayasan pertama.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Tambah yayasan" }).first()).toBeEnabled();
});

// 0003 AC-021.
test("a board member is invited to the whole foundation", async ({ page }) => {
  const sent = await serveConsole(page);
  await page.goto(`/foundations/${id(1, 0)}?tab=board`);
  await page.getByRole("button", { name: "Undang pengurus" }).click();
  const form = page.getByRole("dialog", { name: "Undang pengurus" });
  await form.getByLabel("Email").fill("ketua@example.test");
  await form.getByRole("button", { name: "Kirim undangan" }).click();
  await expect.poll(() => sent.length).toBe(1);
  expect(sent[0]?.postDataJSON()).toEqual({
    foundationId: id(1, 0),
    email: "ketua@example.test",
  });
  expect(sent[0]?.headers()["idempotency-key"]).toBeTruthy();
  await expect(form).toBeHidden();
});
