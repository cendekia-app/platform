import { type Browser, expect, type Page, test } from "@playwright/test";

import { pickDate } from "../pick-date";
import { confirmCalendar } from "./attendance-calendar";
import { call } from "./lessons";
import { asRole, type Role, school } from "./stack";

async function as(browser: Browser, role: Role, width: number) {
  const page: Page = await asRole(browser, role, { width });
  page.setDefaultTimeout(15_000);
  const main = page.getByRole("main");
  const dialog = page.getByRole("dialog").last();
  return {
    page,
    main,
    dialog,
    open: (to: string) =>
      page.goto(`${to}${to.includes("?") ? "&" : "?"}unit=${school().units[0]}`),
    press: (name: string | RegExp) =>
      main.getByRole("button", { name, exact: true }).first().click(),
    pick: async (label: string, option: string) => {
      await dialog.getByRole("combobox", { name: label, exact: true }).click();
      await page.getByRole("option", { name: option, exact: true }).click();
    },
    /** Sends the open window and waits until the page took the answer. */
    send: async (name: string) => {
      const windows = page.getByRole("dialog").or(page.getByRole("alertdialog"));
      await windows.getByRole("button", { name, exact: true }).click();
      await expect(windows).toHaveCount(0);
    },
    shot: async (name: string) => {
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
      const dir = process.env.CDK_LIVE_SHOTS;
      if (!dir) return;
      await page.waitForTimeout(400);
      await page.screenshot({
        path: `${dir}/mutu-${name}-${width}.png`,
        fullPage: true,
        animations: "disabled",
      });
    },
  };
}

for (const width of [360, 1280]) {
  // Everybody reads the school today, each from the modules they may read (spec 0056, AC-001).
  test(`the home follows what a person may read at ${width} px`, async ({ browser }) => {
    test.setTimeout(120_000);
    const pages: Page[] = [];
    const open = async (role: Role) => {
      const view = await as(browser, role, width);
      pages.push(view.page);
      return view;
    };
    let failure;
    try {
      const principal = await open("principal");
      const office = await asRole(browser, "operator", { width });
      pages.push(office);
      await confirmCalendar(office, principal.page);
      await office.context().close();
      pages.pop();
      await principal.open("/");
      await expect(principal.main.getByText("Hadir hari ini")).toBeVisible();
      await expect(principal.main.getByText("Biaya diterima")).toBeVisible();
      await principal.shot("01-beranda-kepala");
      const treasurer = await open("treasurer");
      await treasurer.open("/");
      await expect(treasurer.main.getByText("Biaya diterima")).toBeVisible();
      await treasurer.shot("02-beranda-bendahara");
      const teacher = await open("teacher");
      await teacher.open("/");
      await expect(teacher.main.getByRole("heading", { level: 1 })).toBeVisible();
      await expect(teacher.main.getByText("Biaya diterima")).toHaveCount(0);
      await expect(teacher.main).not.toContainText("Rp");
      await teacher.shot("03-beranda-guru");
    } finally {
      const closed = await Promise.allSettled(pages.map(async (page) => page.context().close()));
      failure = closed.find((result) => result.status === "rejected");
    }
    if (failure) throw failure.reason;
  });

  // The school judges itself, plans the grant for what it found and keeps the cash book (AC-008).
  test(`the school goes from its evaluation to spending the grant at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(240_000);
    const head = await as(browser, "principal", width);
    const money = await as(browser, "treasurer", width);
    // Each width has its own year, because a school has one evaluation and one regular grant a year.
    const { today } = await call<{ today: string }>(head.page, "GET", "/quality/grants");
    const year = Number(today.slice(0, 4)) - (width === 360 ? 0 : 1);
    const evaluation = `/quality/self-eval?tahun=${year}`;
    const improve = `Guru saling mengamati kelas ${width}`;
    const grant = `BOS Reguler ${year}`;

    await head.open(evaluation);
    await head.press("Mulai menilai");
    await expect(head.main.getByRole("heading", { level: 1 })).toContainText("Butir 1 dari 14");
    await head.main.getByRole("radio", { name: "Cukup baik" }).click();
    await head.main.getByLabel("Apa buktinya?").fill("Catatan supervisi kelas semester 1");
    await head.shot("04-butir");
    await head.press("Simpan dan lanjut");
    await expect(head.main.getByRole("heading", { level: 1 })).toContainText("Butir 2 dari 14");
    await head.press("Sebelumnya");
    await expect(head.main.getByLabel("Apa buktinya?")).toHaveValue(/supervisi/);
    await head.press("Tambah perbaikan");
    await head.dialog.getByLabel("Apa yang akan dilakukan?").fill(improve);
    await head.dialog.getByLabel("Penanggung jawab").fill("Wakil kepala bidang kurikulum");
    await pickDate(head.dialog, "Selesai paling lambat", `${year}-12-31`);
    await head.shot("05-perbaikan");
    await head.send("Simpan");
    await expect(head.main).toContainText(improve);
    // The other items by the API: the screen does the same for each.
    for (let number = 2; number <= 14; number++) {
      const saved = await head.page.request.put(
        `/api/v1/quality/evaluations/${year}/items/${number}`,
        {
          headers: { "X-Unit-ID": school().units[0], "If-Match": '"1"' },
          data: { level: 3, evidence: "Hasil rapat guru" },
        },
      );
      expect(saved.status(), await saved.text()).toBe(200);
    }
    await head.open(evaluation);
    await expect(head.main).toContainText("Semua butir sudah dinilai");
    await head.shot("06-evaluasi");
    await head.press("Selesaikan");
    await head.send("Selesaikan");
    await expect(head.main).toContainText("Selesai");
    await expect(head.main.getByRole("button", { name: "Buka lagi" })).toBeVisible();
    // The treasurer reads the evaluation and writes nothing in it.
    await money.open(evaluation);
    await expect(money.main).toContainText(improve);
    await expect(money.main.getByRole("button", { name: "Buka lagi" })).toHaveCount(0);

    await money.open("/quality/rkas");
    await money.press("Tambah bantuan");
    await money.pick("Tahun anggaran", String(year));
    await money.dialog.getByLabel("Dana untuk setahun").fill("100000000");
    await money.shot("07-tambah-bantuan");
    await money.send("Simpan");
    await expect(money.main).toContainText("Rencana masih kosong");
    const need = async (
      use: string,
      name: string,
      [quantity, unit, price]: [string, string, string],
      serves?: string,
    ) => {
      await money.press("Tambah kebutuhan");
      await money.pick("Untuk apa?", use);
      await money.dialog.getByLabel("Kebutuhan", { exact: true }).fill(name);
      await money.dialog.getByLabel("Jumlah per bulan").fill(quantity);
      await money.dialog.getByLabel("Satuan", { exact: true }).fill(unit);
      await money.dialog.getByLabel("Harga satuan").fill(price);
      if (serves) await money.pick("Dari rencana perbaikan", serves);
      await money.shot(`08-kebutuhan-${unit}`);
      await money.send("Simpan");
      await expect(money.main.getByText(name, { exact: true })).toBeVisible();
    };
    await need("Perpustakaan dan buku", "Buku teks utama", ["100", "buku", "60000"]);
    await need(
      "Pengembangan guru dan tendik",
      "Pelatihan mengamati kelas",
      ["1", "kegiatan", "5000000"],
      improve,
    );
    await expect(money.main).toContainText("Kurang Rp 4.000.000 dari paling sedikit");
    await money.shot("09-rkas-draf");
    // The treasurer cannot approve their own plan.
    await expect(money.main.getByRole("button", { name: "Setujui rencana" })).toHaveCount(0);

    await head.open("/quality/rkas");
    const choose = head.main.getByRole("combobox", { name: "Bantuan", exact: true });
    await choose.waitFor();
    if (!(await head.main.getByText(grant).first().isVisible())) {
      await choose.click();
      await head.page.getByRole("option", { name: grant }).click();
    }
    await head.press("Setujui rencana");
    await expect(head.dialog).toContainText("Rencana ini di luar batas aturan");
    const metOn = `${today.slice(0, 8)}01`;
    await head.dialog
      .getByRole("button", { name: "Tanggal rapat dengan komite sekolah", exact: true })
      .press("Enter");
    const meetingDay = head.page.locator(`button[data-date="${metOn}"]`);
    await expect(meetingDay).toBeEnabled();
    await meetingDay.press("Enter");
    await expect(head.dialog.locator('input[name="metOn"]')).toHaveValue(metOn);
    await head.dialog.getByLabel("Alasannya").fill("Buku sudah dibantu dinas");
    await head.shot("10-setujui");
    await head.send("Setujui rencana");
    const meetingDate = new Intl.DateTimeFormat("id-ID", {
      timeZone: "Asia/Jakarta",
      day: "numeric",
      month: "short",
      year: "numeric",
    }).format(new Date(metOn));
    await expect(
      head.main.getByText(`Disepakati rapat ${meetingDate}`, { exact: true }),
    ).toBeVisible();

    const id = new URL(money.page.url()).searchParams.get("dana") ?? "";
    await money.open(`/quality/bku?dana=${id}`);
    await money.press("Catat dana masuk");
    await money.dialog.getByLabel("Nominal").fill("5500000");
    await money.shot("11-dana-masuk");
    await money.send("Simpan");
    await money.press("Catat belanja Buku teks utama");
    // The room is what came in, although the plan has more.
    await money.dialog.getByLabel("Nominal").fill("5600000");
    await expect(money.dialog).toContainText("Melebihi saldo Rp 5.500.000");
    await money.dialog.getByLabel("Nominal").fill("1500000");
    await expect(money.dialog).toContainText("Sisa rencana setelah ini Rp 4.500.000");
    await money.dialog.getByLabel("Toko atau penerima").fill("Toko Buku Contoh");
    await money.dialog.getByLabel("Nomor bukti").fill(`001/BOS/${year}`);
    await money.shot("12-belanja");
    await money.send("Simpan");
    await expect(money.main).toContainText("Sisa Rp 4.500.000 dari Rp 6.000.000");
    await money.shot("13-buku-kas");
    await money.main.getByRole("tab", { name: "Buku kas" }).click();
    await money.main.getByRole("button", { name: /Buku teks utama/ }).click();
    await money.dialog.getByRole("button", { name: "Batalkan catatan" }).click();
    await money.dialog.getByLabel("Alasan").fill("Nominal salah ketik");
    await money.send("Batalkan catatan");
    await expect(money.main.getByText("Pembatalan", { exact: true })).toBeVisible();
    await money.shot("14-catatan");
    // The money is back in the plan and in the balance.
    await money.main.getByRole("tab", { name: "Per kebutuhan" }).click();
    await expect(money.main).toContainText("Sisa Rp 6.000.000 dari Rp 6.000.000");

    // The principal reads the cash book and records nothing.
    await head.open(`/quality/bku?dana=${id}`);
    await expect(head.main).toContainText("Buku teks utama");
    await expect(head.main.getByRole("button", { name: /^Catat/ })).toHaveCount(0);
    await Promise.all([head, money].map(({ page }) => page.context().close()));
  });
}
