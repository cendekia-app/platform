import { readFileSync } from "node:fs";

import { expect, type Page, test } from "@playwright/test";
import encodeQR from "qr";

import { asRole, school } from "./stack";

const messages = JSON.parse(
  readFileSync(
    new URL("../../../../../packages/i18n/src/locales/id/finance.json", import.meta.url),
    "utf8",
  ),
) as Record<string, string>;

function msg(key: string): string {
  const value = messages[key];
  if (!value) throw new Error(`Missing message key: ${key}`);
  return value;
}

/** Points the page's camera at a printed code. The browser under test has no BarcodeDetector, as in Safari. */
async function showCard(page: Page, code: string) {
  await page.addInitScript(
    (rows: boolean[][]) => {
      const canvas = document.createElement("canvas");
      const scale = 8;
      canvas.width = canvas.height = rows.length * scale;
      const draw = () => {
        const pen = canvas.getContext("2d")!;
        pen.fillStyle = "white";
        pen.fillRect(0, 0, canvas.width, canvas.height);
        pen.fillStyle = "black";
        rows.forEach((row, y) =>
          row.forEach((dark, x) => dark && pen.fillRect(x * scale, y * scale, scale, scale)),
        );
      };
      navigator.mediaDevices.getUserMedia = () => {
        draw();
        setInterval(draw, 100);
        return Promise.resolve(canvas.captureStream(10));
      };
    },
    encodeQR(code, "raw", { border: 4 }),
  );
}

for (const [index, width] of [360, 1280].entries()) {
  test(`a teller records, prints and finds a deposit at ${width} px`, async ({ browser }) => {
    test.setTimeout(90_000);
    const { units, students } = school();
    const student = students["4B"]?.[index];
    if (!student) throw new Error("4B has no student at index " + String(index));
    const shotsDir = process.env.CDK_LIVE_SHOTS;
    const page = await asRole(browser, "teller", { width });
    page.setDefaultTimeout(15_000);
    const shot = async (name: string) => {
      if (shotsDir)
        await page.screenshot({
          path: `${shotsDir}/${width}-teller-${name}.png`,
          animations: "disabled",
        });
    };
    const fits = async () =>
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
        width,
      );

    const path = "/savings/deposits/teller";
    let submissions = 0;
    page.on("request", (request) => {
      if (request.method() === "POST" && request.url().endsWith(path)) submissions++;
    });
    await showCard(page, `CDK1:${"A".repeat(26)}`);
    await page.goto(`/teller-desk/deposit?unit=${units[0]}`);
    const find = page.getByLabel(msg("teller_find"));
    await expect(find).toBeFocused();
    await fits();
    await shot("01-find");

    // An unknown card says so and leaves the desk ready for a name.
    await page.getByRole("button", { name: msg("teller_scan_card") }).click();
    await expect(page.getByRole("alert")).toContainText(msg("teller_card_unknown"));
    await expect(find).toBeFocused();
    await shot("02-unknown-card");

    // Keyboard only: type the name, open the only match, type the amount, record.
    await find.fill(student.name);
    await expect(page.locator("form").getByRole("button", { name: student.name })).toBeVisible();
    await find.press("ArrowDown");
    await expect(page.locator("form").getByRole("button", { name: student.name })).toBeFocused();
    await page.keyboard.press("ArrowUp");
    await expect(find).toBeFocused();
    await shot("03-match");
    await find.press("Enter");
    const amount = page.getByLabel(msg("teller_amount"));
    await expect(amount).toBeFocused();
    await amount.fill("12000");
    await fits();
    await shot("04-amount");
    await page.getByRole("button", { name: msg("teller_record") }).press("Enter");
    expect(submissions).toBe(0);
    await amount.focus();
    const saved = page.waitForResponse(
      (response) => response.request().method() === "POST" && response.url().endsWith(path),
    );
    await page.keyboard.down("Enter");
    await page.keyboard.down("Enter");
    await page.keyboard.up("Enter");
    const reply = await saved;
    expect(reply.ok()).toBe(true);
    expect(reply.request().headers()["idempotency-key"]).toBeTruthy();
    const { lines } = (await reply.json()) as { lines: { receiptNumber: string }[] };
    const number = lines[0]!.receiptNumber;
    expect(number).toBeTruthy();
    const result = page.locator("output").filter({ hasText: msg("teller_recorded") });
    await expect(result).toContainText(number);
    await expect(result).toContainText(student.name);
    await expect(result).toContainText(msg("teller_status_waiting"));
    expect(submissions).toBe(1);

    await expect(page.getByText(msg("teller_recorded"))).toBeVisible();
    const print = page.getByRole("button", { name: msg("teller_print") });
    const next = page.getByRole("button", { name: msg("teller_next") });
    await expect(next).toBeFocused();
    await fits();
    await shot("05-recorded");
    const [slip] = await Promise.all([page.waitForEvent("download"), print.press("Enter")]);
    expect(slip.suggestedFilename()).toBe("struk.pdf");

    // The next student starts at the search field, and the waiting cash is remembered.
    await next.press("Enter");
    await expect(find).toBeFocused();
    await find.fill(student.name);
    await find.press("Enter");
    await expect(page.getByText(msg("teller_deposited_today_label"))).toBeVisible();
    await shot("06-again");

    await page.goto(`/teller-desk/mine?unit=${units[0]}`);
    const entry = page.getByRole("button", { name: student.name }).filter({ hasText: number });
    await expect(entry.getByText(number, { exact: true })).toBeVisible();
    await shot("07-history");
    await entry.click();
    const sheet = page.getByRole("dialog");
    await expect(sheet).toContainText(number);
    expect(submissions).toBe(1);
    await expect(sheet).toContainText(/Rp\s*12\.000/);
    await expect(sheet.getByRole("button", { name: msg("teller_print") })).toBeVisible();
    await fits();
    await shot("08-receipt");
    await page.context().close();
  });
}
