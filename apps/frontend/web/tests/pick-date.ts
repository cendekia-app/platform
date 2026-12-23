import type { Locator, Page } from "@playwright/test";

const MONTHS =
  "Januari Februari Maret April Mei Juni Juli Agustus September Oktober November Desember".split(
    " ",
  );

/** Chooses a day in one of our date fields by going through the years and months, as a person does. */
export async function pickDate(scope: Page | Locator, label: string | Locator, iso: string) {
  const page = "page" in scope ? scope.page() : scope;
  const [year = 0, month = 1, day = 1] = iso.split("-").map(Number);
  const name = `${MONTHS[month - 1]} ${year}`;
  const field =
    typeof label === "string" ? scope.getByRole("button", { name: label, exact: true }) : label;
  await field.press("Enter");
  const calendar = page.getByRole("dialog").filter({
    has: page.getByRole("button", { name: /Pilih (bulan|tahun)|12 tahun berikutnya/ }),
    hasNot: page.getByRole("dialog"),
  });
  const button = (text: string | RegExp) =>
    calendar.getByRole("button", { name: text, exact: true }).last();
  await button(/Pilih bulan$/).press("Enter");
  await button(/Pilih tahun$/).press("Enter");
  const shown = await calendar.getByText(/^\d{4}–\d{4}$/).textContent();
  const first = Number(shown?.slice(0, 4));
  const pages = Math.floor(year / 12) - Math.floor(first / 12);
  for (let i = 0; i < Math.abs(pages); i++)
    await button(pages > 0 ? "12 tahun berikutnya" : "12 tahun sebelumnya").press("Enter");
  await button(String(year)).press("Enter");
  await button(name).press("Enter");
  await button(`${day} ${name}`).press("Enter");
}
