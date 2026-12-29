import { type Browser, expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

// AC-009 (spec 0030). The guide link is read and never followed, so this needs no network.
const journeys: {
  width: number;
  role: Role;
  path: string;
  page: string;
  guide: string;
}[] = [
  {
    width: 360,
    role: "homeroom_teacher",
    path: "/finance/savings",
    page: "Setoran Kelas",
    guide: "https://docs.cendekia.app/tabungan/setoran/kelas",
  },
  {
    width: 1280,
    role: "treasurer",
    path: "/savings/closing",
    page: "Tutup Buku",
    guide: "https://docs.cendekia.app/tabungan/kas/tutup-kas",
  },
];

for (const { width, role, path, page: name, guide } of journeys) {
  test(`${role} reaches a guide, asks and reads the answer at ${width} px`, async ({ browser }) => {
    test.setTimeout(120_000);
    const subject = `Struk tidak keluar ${width}`;
    const person = await asRole(browser, role, { width });
    await person.goto(`${path}?unit=${school().units[0]}`);
    await openHelp(person, width);

    const link = main(person).getByRole("link", { name: `Panduan ${name}` });
    await expect(link).toHaveAttribute("href", guide);
    await expect(link).toHaveAttribute("rel", "noopener noreferrer");
    await shot(person, width, "bantuan");

    // One refusal: a phone number. The text stays, and the corrected one goes out.
    await button(person, "Tulis pertanyaan").click();
    const form = person.getByRole("dialog");
    await form.getByLabel("Judul").fill(subject);
    const text = form.getByLabel("Pertanyaan", { exact: true });
    await text.fill("Struk tidak keluar. Hubungi saya di 0812 0000 0000.");
    await form.getByRole("button", { name: "Kirim pertanyaan" }).click();
    await expect(form.getByRole("alert")).toContainText("Hapus dulu nomor HP");
    await shot(person, width, "ditolak");
    await text.fill("Struk tidak keluar setelah setoran disimpan.");
    await form.getByRole("button", { name: "Kirim pertanyaan" }).click();
    await expect(person).toHaveURL(/\/help\/questions\//);
    await expect(main(person).getByText("Pesan Anda sudah diterima")).toBeVisible();

    // The console reads it with its page and answers in the conversation.
    const office = await asRole(browser, "console", { width: 1280 });
    await office.goto("/support");
    await office.getByRole("button", { name: new RegExp(subject) }).click();
    const ticket = office.getByRole("dialog");
    await expect(ticket.getByText(path)).toBeVisible();
    await expect(ticket.getByRole("button", { name: "Catat balasan" })).toHaveCount(0);
    await ticket.getByLabel("Balasan").fill("Muat ulang halaman, lalu cetak dari rincian setoran.");
    await ticket.getByRole("button", { name: "Kirim balasan" }).click();
    await expect(ticket.getByRole("listitem")).toHaveCount(2);

    await person.reload();
    await expect(main(person).getByText("cetak dari rincian setoran")).toBeVisible();
    await expect(main(person).getByText("Cendekia sudah menjawab")).toBeVisible();
    await shot(person, width, "dijawab");

    // The person writes while the console is solving it: refused, and the new message shows.
    await ticket.getByRole("button", { name: "Selesaikan" }).click();
    const solve = office.getByRole("dialog").last();
    await solve.getByLabel("Pesan terakhir", { exact: true }).fill("Senang bisa membantu.");
    await main(person).getByLabel("Pesan berikutnya").fill("Sudah dicoba, masih kosong.");
    await main(person).getByRole("button", { name: "Kirim pesan" }).click();
    await expect(main(person).getByText("Pesan Anda sudah diterima")).toBeVisible();
    await solve.getByRole("button", { name: "Selesaikan" }).click();
    await expect(solve.getByRole("alert")).toContainText("Penanya baru saja menulis");
    await expect(solve.getByText("Sudah dicoba, masih kosong.")).toBeVisible();
    await solve.getByRole("button", { name: "Selesaikan" }).click();
    await expect(solve.getByLabel("Pesan terakhir", { exact: true })).toHaveCount(0);

    await person.reload();
    await expect(main(person).getByText("Senang bisa membantu.")).toBeVisible();
    await expect(main(person).getByText("Pertanyaan ini sudah selesai")).toBeVisible();
    expect(await person.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    await main(person)
      .getByRole("button", { name: `Kembali ke ${name}` })
      .click();
    await expect(person).toHaveURL(new RegExp(path));
    await colleagueSeesNothing(browser, width, subject);
    await Promise.all([person, office].map((page) => page.context().close()));
  });
}

const main = (page: Page) => page.getByRole("main");
const button = (page: Page, name: string) =>
  page.getByRole("button", { name }).filter({ visible: true });

/** Pusat Bantuan sits in the menu of the signed-in person, which a phone keeps in the drawer. */
async function openHelp(page: Page, width: number) {
  if (width < 1024) await page.getByRole("button", { name: "Buka menu" }).click();
  const frame = width < 1024 ? page.getByRole("dialog") : page.getByRole("complementary");
  await frame.locator('button[aria-haspopup="menu"]').last().click();
  await page.getByRole("menuitem", { name: "Pusat Bantuan" }).click();
}

async function colleagueSeesNothing(browser: Browser, width: number, subject: string) {
  const principal = await asRole(browser, "principal", { width });
  await principal.goto(`/help?unit=${school().units[0]}`);
  await expect(main(principal).getByText("Belum ada pertanyaan")).toBeVisible();
  await expect(main(principal).getByText(subject)).toHaveCount(0);
  await principal.context().close();
}

async function shot(page: Page, width: number, name: string) {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({ path: `${dir}/${width}-bantuan-${name}.png`, animations: "disabled" });
}
