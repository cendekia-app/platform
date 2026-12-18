import { expect, test } from "@playwright/test";

const pages = [
  { path: "/tasks", title: "Tugas" },
  { path: "/my-account/notifications", title: "Notifikasi Saya" },
  { path: "/foundation-org/institutions", title: "Lembaga" },
];

for (const { path, title } of pages) {
  test(`${title} has a single page title at ${path}`, async ({ page }) => {
    await page.goto(path);
    const main = page.getByRole("main");
    await expect(main.getByRole("heading", { level: 1, name: title, exact: true })).toBeVisible();
    await expect(main.getByText("Halaman ini sedang kami siapkan.", { exact: true })).toBeVisible();
    await expect(main.getByText(title, { exact: true })).toHaveCount(1);
    expect(new URL(page.url()).pathname).toBe(path);
  });
}
