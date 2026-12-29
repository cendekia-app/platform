import { expect, test } from "@playwright/test";

import { id, serveConsole } from "./console-api";

const foundationId = id(1, 0);
const url = `/foundations/${foundationId}?tab=reports`;
const report = {
  id: id(5, 0),
  foundationId,
  month: "2027-01",
  availability: 9987,
  backupDaysSucceeded: 31,
  restoreDrillOutcome: "passed",
  version: 1,
  createdAt: "2027-02-01T00:00:00Z",
  createdBy: id(2, 2),
  figures: {
    weeks: [],
    incidents: {
      month: "2027-01",
      criticalOpened: 0,
      criticalOverThreeWorkingDays: 0,
      maxCriticalAgeWorkingDays: 0,
    },
    supportContacts: 0,
    medianFirstResponseWorkingMinutes: null,
    completeness: [],
  },
};
test.beforeEach(async ({ page }, info) => {
  await page.setViewportSize({ width: info.project.name === "mobile" ? 360 : 1280, height: 800 });
  await serveConsole(page);
  await page.clock.setFixedTime(new Date("2027-02-15T07:00:00Z"));
});

test("report list shows loading, empty, refusal and retry", async ({ page }) => {
  let release!: () => void;
  const pending = new Promise<void>((resolve) => {
    release = resolve;
  });
  let status = 200;
  await page.route("**/console/client-reports?*", async (route) => {
    await pending;
    await route.fulfill({
      status,
      json: status === 200 ? { items: [] } : { status, title: "Error" },
    });
  });
  await page.goto(url);
  const panel = page.getByRole("tabpanel");
  await expect(panel.locator('[aria-busy="true"]')).toBeVisible();
  release();
  await expect(panel.getByText("Belum ada laporan bulanan")).toBeVisible();
  status = 403;
  await page.reload();
  await expect(panel.getByText("Akun ini tidak memiliki akses ke halaman ini.")).toBeVisible();
  await expect(panel.getByRole("button", { name: "Buat laporan" })).toHaveCount(0);
  status = 503;
  await page.reload();
  await expect(panel.getByRole("alert")).toBeVisible();
  status = 200;
  await panel.getByRole("button", { name: "Coba lagi" }).click();
  await expect(panel.getByText("Belum ada laporan bulanan")).toBeVisible();
});

test("report detail distinguishes unmeasured values, download refusal and read-only delivery", async ({
  page,
}) => {
  let status = 503;
  let delivered = false;
  let release!: () => void;
  const pending = new Promise<void>((resolve) => {
    release = resolve;
  });
  await page.route("**/console/client-reports?*", (route) =>
    route.fulfill({ json: { items: [report] } }),
  );
  await page.route("**/console/client-reports/*?*", async (route) => {
    await pending;
    const pdf = route.request().headers().accept === "application/pdf";
    if (pdf || status !== 200)
      return route.fulfill({
        status: pdf ? 403 : status,
        json: { title: "Error", status: pdf ? 403 : status },
      });
    return route.fulfill({
      json: delivered
        ? { ...report, sentAt: "2027-02-02T00:00:00Z", sentChannel: "email", version: 2 }
        : report,
    });
  });
  await page.goto(url);
  const panel = page.getByRole("tabpanel");
  await panel.getByText("Januari 2027").click();
  await expect(panel.locator('[aria-busy="true"]')).toBeVisible();
  release();
  await expect(panel.getByRole("alert")).toBeVisible();
  status = 403;
  await panel.getByRole("button", { name: "Coba lagi" }).click();
  await expect(panel.getByText("Akun ini tidak memiliki akses ke halaman ini.")).toBeVisible();
  status = 200;
  await panel.getByRole("button", { name: "Coba lagi" }).click();
  await expect(panel.getByText("99,87%")).toBeVisible();
  await expect(panel.getByText("belum terukur", { exact: true })).toHaveCount(3);
  await panel.getByRole("button", { name: "Unduh PDF" }).click();
  await expect(panel.getByText("Akun ini tidak memiliki akses ke halaman ini.")).toBeVisible();
  await expect(panel.getByRole("button", { name: "Catat pengiriman" })).toBeVisible();
  delivered = true;
  await page.reload();
  await panel.getByText("Januari 2027").click();
  await expect(panel.getByText(/Dikirim melalui Email/)).toBeVisible();
  await expect(panel.getByRole("button", { name: "Catat pengiriman" })).toHaveCount(0);
});

test("duplicate report preserves the submitted figures", async ({ page }) => {
  await page.route("**/console/client-reports?*", (route) =>
    route.fulfill({ json: { items: [] } }),
  );
  await page.route("**/console/client-reports", (route) => {
    expect(route.request().postDataJSON()).toMatchObject({
      availability: 9987,
      backupDaysSucceeded: 31,
      month: "2027-01",
      foundationId,
    });
    return route.fulfill({
      status: 409,
      json: { status: 409, title: "Laporan bulan ini sudah dibuat" },
    });
  });
  await page.goto(url);
  await page.getByRole("button", { name: "Buat laporan" }).click();
  const form = page.getByRole("dialog");
  await form.getByLabel("Ketersediaan layanan").fill("99,87");
  await form.getByLabel("Hari pencadangan berhasil").fill("31");
  await form.getByRole("combobox", { name: "Uji pemulihan" }).click();
  await page.getByRole("option", { name: "Berhasil", exact: true }).click();
  await form.getByRole("button", { name: "Buat laporan" }).click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Buat laporan" }).click();
  await expect(form.getByText("Laporan bulan ini sudah dibuat")).toBeVisible();
  await expect(form.getByLabel("Ketersediaan layanan")).toHaveValue("99,87");
});

test("delivery keeps the channel when the server refuses a second sender", async ({ page }) => {
  let release!: () => void;
  const pending = new Promise<void>((resolve) => {
    release = resolve;
  });
  await page.route("**/console/client-reports?*", (route) =>
    route.fulfill({ json: { items: [report] } }),
  );
  await page.route(`**/console/client-reports/${report.id}?*`, (route) =>
    route.fulfill({ json: report }),
  );
  await page.route("**/console/client-reports/*/sent?*", async (route) => {
    expect(route.request().headers()["if-match"]).toBe('"1"');
    expect(route.request().postDataJSON()).toMatchObject({ sentChannel: "email" });
    await pending;
    await route.fulfill({ status: 409, json: { status: 409, title: "Laporan sudah dikirim" } });
  });
  await page.goto(url);
  await page.getByRole("tabpanel").getByText("Januari 2027").click();
  await page.getByRole("button", { name: "Catat pengiriman" }).click();
  const form = page.getByRole("dialog");
  await form.getByRole("combobox", { name: "Cara pengiriman" }).click();
  await page.getByRole("option", { name: "Email", exact: true }).click();
  const submit = form.getByRole("button", { name: "Catat pengiriman" });
  await submit.click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Catat pengiriman" }).click();
  await expect(submit).toBeDisabled();
  release();
  await expect(form.getByText("Laporan sudah dikirim")).toBeVisible();
  await expect(form.getByRole("combobox", { name: "Cara pengiriman" })).toContainText("Email");
});
