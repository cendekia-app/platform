import { expect, type Page } from "@playwright/test";

export async function capture(page: Page, width: number, state: string) {
  const dir = process.env.CDK_LIVE_SHOTS;
  const before = page.viewportSize();
  if (!dir || !before) return;
  const steps = [false, true].flatMap((dark) =>
    (width === 360 ? [360] : [1440, 1280, 1024, 768, 390, 320]).map((size) => ({ size, dark })),
  );
  await steps.reduce(async (prior, { size, dark }) => {
    await prior;
    await page.evaluate((on) => document.documentElement.classList.toggle("dark", on), dark);
    await page.setViewportSize({ width: size, height: 800 });
    await page.waitForTimeout(240);
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
    ).toBeLessThanOrEqual(0);
    await page.screenshot({
      path: `${dir}/${state}-${size}-${dark ? "dark" : "light"}.png`,
      animations: "disabled",
    });
  }, Promise.resolve());
  await page.evaluate(() => document.documentElement.classList.remove("dark"));
  await page.setViewportSize(before);
}

export const headers = (unit: string) => ({
  "X-Unit-ID": unit,
  "Idempotency-Key": crypto.randomUUID(),
});
export const day = () =>
  new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Jakarta" }).format(new Date());

export async function bill(
  treasurer: Page,
  principal: Page,
  width: number,
  unit: string,
  student: string,
  amount: number,
  purpose = "visit",
) {
  const year = await treasurer.request.get("/api/v1/roster/school-years?limit=5", {
    headers: headers(unit),
  });
  expect(year.status()).toBe(200);
  const {
    items: [{ id, startsOn, endsOn }],
  } = await year.json();
  const plan = await treasurer.request.post("/api/v1/finance/fee-plans", {
    headers: headers(unit),
    data: {
      schoolYearId: id,
      feeCode: `activity_${purpose}_${width}`,
      kind: "activity",
      title: width === 360 ? "Kunjungan museum" : "Kunjungan perpustakaan",
      amount,
      schedule: { opensOn: startsOn, closesOn: endsOn, eligibilityOn: day(), dueOn: day() },
    },
  });
  expect(plan.status()).toBe(201);
  const { id: feePlanId, version } = await plan.json();
  const approved = await principal.request.post(`/api/v1/finance/fee-plans/${feePlanId}/publish`, {
    headers: { ...headers(unit), "If-Match": `"${version}"` },
  });
  expect(approved.ok()).toBeTruthy();
  const preview = await treasurer.request.post("/api/v1/finance/fee-bill-runs/preview", {
    headers: headers(unit),
    data: { feePlanId, occurrence: "once", scopeMode: "students", studentIds: [student] },
  });
  expect(preview.ok()).toBeTruthy();
  const { previewId, previewDigest } = await preview.json();
  const run = await treasurer.request.post("/api/v1/finance/fee-bill-runs", {
    headers: headers(unit),
    data: { feePlanId, occurrence: "once", previewId, previewDigest },
  });
  expect(run.ok()).toBeTruthy();
  const { invoiceIds } = await run.json();
  expect(invoiceIds).toHaveLength(1);
  return invoiceIds[0] as string;
}
