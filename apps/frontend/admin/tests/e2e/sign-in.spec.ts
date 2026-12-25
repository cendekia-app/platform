import { expect, type Page, test } from "@playwright/test";

import { id, serveConsole } from "./console-api";

test.use({ baseURL: "http://localhost:4175" });

interface Standing {
  kind?: "staff" | "console";
  verified?: boolean;
  /** Whether the API counts the account as console staff. */
  member?: boolean;
  account?: number;
}

/** The API as it answers this account; returns every console path the page asked for. */
async function answer(page: Page, standing: Standing) {
  const { kind = "console", verified = true, member = true, account = 200 } = standing;
  const asked: string[] = [];
  await serveConsole(page);
  await page.route("**/api/v1/**", async (route) => {
    const { pathname } = new URL(route.request().url());
    if (pathname.endsWith("/auth/me")) {
      expect(route.request().headers().authorization).toMatch(/^Bearer session-\d+$/);
      if (account !== 200) return route.fulfill({ status: account, json: { title: "Ditolak" } });
      return route.fulfill({
        json: {
          linked: true,
          account: { id: id(9, 1), kind, status: "active", version: 1, createdAt: "2026-01-01" },
          mfa: { required: true, verified },
        },
      });
    }
    asked.push(pathname);
    if (!member) return route.fulfill({ status: 403, json: { title: "Ditolak" } });
    return route.fallback();
  });
  return asked;
}

const enter = async (page: Page) => {
  await page.goto("/foundations");
  await expect(page.getByRole("heading", { name: "Masuk ke konsol" })).toBeVisible();
  await expect(page.getByRole("navigation")).toHaveCount(0);
  await page.getByRole("button", { name: "Masuk dengan akun uji" }).click();
};
const shot = async (page: Page, name: string, info: { project: { name: string } }) => {
  if (!process.env.SHOTS) return;
  await page.waitForTimeout(400);
  await page.screenshot({ path: `${process.env.SHOTS}/masuk-${name}-${info.project.name}.png` });
};

test("console staff sign in, land on the page they asked for and leave", async ({ page }, info) => {
  const asked = await answer(page, {});
  await page.goto("/foundations");
  await expect(page.getByRole("heading", { name: "Masuk ke konsol" })).toBeVisible();
  await shot(page, "awal", info);
  // Nothing is asked of the API before someone is in.
  expect(asked).toEqual([]);
  await enter(page);
  await expect(page.getByRole("heading", { level: 1, name: "Yayasan" })).toBeVisible();
  if (info.project.name === "mobile") await page.getByRole("button", { name: "Buka menu" }).click();
  await page.getByRole("button", { name: /Nadia Contoh/ }).click();
  await shot(page, "menu", info);
  await page.getByRole("menuitem", { name: "Keluar" }).click();
  await expect(page.getByRole("heading", { name: "Masuk ke konsol" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Yayasan" })).toHaveCount(0);
});

const refused: [string, Standing, string][] = [
  ["a school account", { kind: "staff" }, "Akun ini bukan akun staf"],
  ["staff without the console role", { member: false }, "Akses konsol belum aktif"],
  ["a deactivated account", { account: 403 }, "Akun tidak aktif"],
];
for (const [who, standing, title] of refused)
  test(`${who} sees the entry card and nothing else`, async ({ page }, info) => {
    const asked = await answer(page, standing);
    await enter(page);
    await expect(page.getByRole("heading", { name: title })).toBeVisible();
    await expect(page.getByRole("navigation")).toHaveCount(0);
    // At most the one question that tells whether the account is a member.
    expect(asked.length).toBeLessThanOrEqual(standing.member === false ? 1 : 0);
    await shot(page, who.split(" ").at(-1)!, info);
    await page.getByRole("button", { name: "Keluar" }).click();
    await expect(page.getByRole("heading", { name: "Masuk ke konsol" })).toBeVisible();
  });

test("the console waits for a second step, set up or not", async ({ page }, info) => {
  const asked = await answer(page, { verified: false });
  await page.addInitScript(() => {
    sessionStorage.setItem("fake-clerk", '{"session":null,"twoFactorEnabled":false}');
  });
  await enter(page);
  await expect(page.getByRole("heading", { name: "Pasang verifikasi dua langkah" })).toBeVisible();
  await shot(page, "pasang", info);
  await page.getByRole("button", { name: "Pasang sekarang" }).click();
  // Set up, yet this session never used it.
  await expect(
    page.getByRole("heading", { name: "Verifikasi dua langkah belum selesai" }),
  ).toBeVisible();
  expect(asked).toEqual([]);
  await page.getByRole("button", { name: "Masuk lagi" }).click();
  await expect(page.getByRole("heading", { name: "Masuk ke konsol" })).toBeVisible();
});

test("an API that does not answer keeps the console closed and offers a retry", async ({
  page,
}) => {
  await answer(page, { account: 503 });
  await enter(page);
  await expect(page.getByRole("heading", { name: "Akses belum dapat dimuat" })).toBeVisible({
    timeout: 15_000,
  });
  await expect(page.getByRole("button", { name: "Coba lagi" })).toBeVisible();
});
