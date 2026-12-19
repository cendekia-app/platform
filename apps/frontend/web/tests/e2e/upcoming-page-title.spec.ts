import { expect, test, type Locator } from "@playwright/test";

const pages = [
  {
    path: "/tasks",
    title: "Tugas",
    content: (main: Locator) => main.getByRole("textbox", { name: "Cari tugas" }),
  },
  {
    path: "/my-account/notifications",
    title: "Notifikasi Saya",
    content: (main: Locator) => main.getByRole("switch", { name: "Tugas untuk saya" }),
  },
  {
    path: "/foundation-org/institutions",
    title: "Lembaga",
    content: (main: Locator) => main.getByText("Halaman ini sedang kami siapkan.", { exact: true }),
  },
];

for (const { path, title, content } of pages) {
  test(`${title} has a single page title at ${path}`, async ({ page }) => {
    await page.goto(path);
    const main = page.getByRole("main");
    await expect(main.getByRole("heading", { level: 1, name: title, exact: true })).toBeVisible();
    await expect(content(main)).toBeVisible();
    await expect(main.getByText(title, { exact: true })).toHaveCount(1);
    expect(new URL(page.url()).pathname).toBe(path);
  });
}
