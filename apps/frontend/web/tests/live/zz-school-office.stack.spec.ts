import { type Browser, expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

const unit = () => school().units[0];
const today = () => new Date().toLocaleDateString("sv-SE", { timeZone: "Asia/Jakarta" });

/** What the journeys do on a page of one person. */
const at = (page: Page, width: number) => {
  const main = page.getByRole("main");
  const sheet = page.getByRole("dialog").last();
  const ask = page.getByRole("alertdialog");
  return {
    page,
    main,
    sheet,
    ask,
    open: (path: string) => page.goto(`${path}${path.includes("?") ? "&" : "?"}unit=${unit()}`),
    field: (name: string | RegExp) => sheet.getByRole("textbox", { name, exact: true }),
    button: (name: string | RegExp) =>
      main.getByRole("button", { name }).filter({ visible: true }).first(),
    more: async (item: string) => {
      await main.getByRole("button", { name: "Pilihan lain" }).click();
      await page.getByRole("menuitem", { name: item }).click();
    },
    choose: async (scope: "main" | "sheet", label: string, option: string | RegExp) => {
      await (scope === "main" ? main : sheet).getByRole("combobox", { name: label }).press("Enter");
      await page.getByRole("option", { name: option }).first().press("Enter");
    },
    send: async (name: string) => {
      await sheet.getByRole("button", { name, exact: true }).click();
      await expect(page.getByRole("dialog")).toHaveCount(0);
    },
    agree: async (name: string) => {
      await ask.getByRole("button", { name, exact: true }).click();
      await expect(ask).toHaveCount(0);
    },
    shot: async (name: string, fullPage = false) => {
      if (process.env.CDK_LIVE_SHOTS) {
        await page.waitForTimeout(350);
        await page.screenshot({
          path: `${process.env.CDK_LIVE_SHOTS}/${width}-${name}.png`,
          animations: "disabled",
          fullPage,
        });
      }
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    },
    /** What comes out of the printer, as text and as a PDF beside the pictures. */
    printed: async (press: () => Promise<void>, name: string) => {
      await page.evaluate(() => {
        window.print = () => undefined;
      });
      await press();
      const sheets = page.locator(".doc-print");
      await expect(sheets).toBeAttached();
      const text = (await sheets.textContent()) ?? "";
      // Making the PDF ends the print job as a printer does.
      if (process.env.CDK_LIVE_SHOTS)
        await page.pdf({
          path: `${process.env.CDK_LIVE_SHOTS}/${width}-${name}.pdf`,
          preferCSSPageSize: true,
        });
      else await page.evaluate(() => window.dispatchEvent(new Event("afterprint")));
      await expect(sheets).toHaveCount(0);
      return text;
    },
  };
};
type Desk = ReturnType<typeof at>;
const as = async (browser: Browser, role: Role, width: number) =>
  at(await asRole(browser, role, { width }), width);

/** The school names its principal once, on the page of the school profile. */
async function appointPrincipal({ page }: Desk) {
  const headers = { "X-Unit-ID": unit() };
  const known = await page.request.get(`/api/v1/org/officials?position=principal&on=${today()}`, {
    headers,
  });
  expect(known.status(), await known.text()).toBe(200);
  if (((await known.json()) as { items: unknown[] }).items.length) return;
  const added = await page.request.post("/api/v1/org/officials", {
    headers: { ...headers, "Idempotency-Key": crypto.randomUUID() },
    data: { position: "principal", name: "Sri Kepala Sekolah, S.Pd.", effectiveFrom: "2026-07-13" },
  });
  expect(added.status(), await added.text()).toBe(201);
}

/** Records what a pupil's documents need, as the office does on the pupil's own page. */
async function completeRecord({ page }: Desk, studentId: string, nisn: string) {
  const path = `/api/v1/people/students/${studentId}`;
  const headers = { "X-Unit-ID": unit() };
  const { version } = (await (await page.request.get(path, { headers })).json()) as {
    version: number;
  };
  const saved = await page.request.patch(path, {
    headers: { ...headers, "If-Match": `"${version}"` },
    data: {
      birthPlace: "Bandung",
      nisn,
      identityChecks: [
        { kind: "nisn", source: "nisn_reference", checkedOn: today(), result: "confirmed" },
      ],
    },
  });
  expect(saved.status(), await saved.text()).toBe(200);
}

for (const { width, group } of [
  { width: 360, group: "4A" },
  { width: 1280, group: "4B" },
] as const) {
  test(`letters are written, signed and registered at ${width} px`, async ({ browser }) => {
    test.setTimeout(150_000);
    const pupil = school().students[group]?.[0]?.name ?? "";
    const subject = `Undangan rapat orang tua ${group}`;
    const office = await as(browser, "operator", width);
    const principal = await as(browser, "principal", width);
    await appointPrincipal(office);

    // The office writes a letter; it has no number and prints as a draft.
    await office.open("/administration/letters");
    await office.shot("01-surat-keluar");
    await office.button("Buat surat").click();
    await office.sheet.getByRole("button", { name: "Simpan draf" }).click();
    await expect(office.sheet.getByText("Wajib diisi").first()).toBeVisible();
    await office.field("Tujuan").fill(`Orang tua atau wali murid kelas ${group}\ndi tempat`);
    await office.field("Perihal").fill(subject);
    await office
      .field("Isi surat")
      .fill(
        "Dengan hormat,\n\nKami mengundang Bapak/Ibu pada Sabtu, 9 Januari 2027 pukul 08.00.\n\nAtas perhatian Bapak/Ibu, kami ucapkan terima kasih.",
      );
    await office.shot("02-tulis-surat");
    await office.send("Simpan draf");
    await expect(office.main.getByRole("heading", { name: subject })).toBeVisible();
    await expect(office.main.getByRole("button", { name: "Terbitkan" })).toHaveCount(0);
    await office.shot("03-draf");
    await office.button("Minta tanda tangan").click();
    await office.agree("Minta tanda tangan");
    await expect(office.main.getByText("Menunggu tanda tangan")).toBeVisible();

    // The principal finds it among their tasks and sends it back once.
    await principal.open("/tasks");
    await expect(principal.main.getByText(/surat menunggu tanda tangan/)).toBeVisible();
    await principal.shot("04-tugas");
    await principal.main.getByRole("link", { name: "Buka Surat" }).click();
    await principal.button(new RegExp(subject)).click();
    await principal.button("Kembalikan").click();
    await principal.field("Alasan").fill("Tempat rapat belum ditulis");
    await principal.shot("05-kembalikan");
    await principal.send("Kembalikan");

    await office.page.reload();
    await expect(office.main.getByText("Dikembalikan: Tempat rapat belum ditulis")).toBeVisible();
    await office.shot("06-dikembalikan");
    await office.button("Ubah").click();
    const body = office.field("Isi surat");
    await body.fill((await body.inputValue()).replace("08.00.", "08.00 di aula sekolah."));
    await office.send("Simpan draf");
    await expect(office.main.getByText("di aula sekolah")).toBeVisible();
    await office.button("Minta tanda tangan").click();
    await office.agree("Minta tanda tangan");

    // Signing gives it a number of the school's series and closes it.
    await principal.page.reload();
    await principal.button("Terbitkan").click();
    await principal.shot("07-tanya-terbit");
    await principal.agree("Terbitkan");
    await expect(principal.main.getByText(/^: \d{3}\/[IVX]+\/\d{4}$/)).toBeVisible();
    await principal.shot("08-terbit");
    await office.page.reload();
    await expect(office.main.getByRole("button", { name: "Ubah" })).toHaveCount(0);
    const letter = await office.printed(() => office.button("Cetak").click(), "surat");
    expect(letter).toContain("Sri Kepala Sekolah, S.Pd.");
    expect(letter).not.toContain("DRAF");

    // A certificate starts from the pupil's record. The principal issues it at once and voids it later.
    await principal.open("/administration/letters");
    await principal.button("Buat surat").click();
    await principal.sheet.getByRole("tab", { name: "Surat keterangan" }).click();
    await principal.sheet.getByRole("searchbox", { name: "Murid" }).fill(pupil);
    await principal.sheet.getByRole("button", { name: new RegExp(pupil) }).click();
    await principal.shot("09-surat-keterangan");
    await principal.send("Simpan draf");
    await expect(principal.main.getByText(pupil)).toBeVisible();
    await principal.button("Terbitkan").click();
    await principal.agree("Terbitkan");
    await principal.shot("10-keterangan-terbit");
    await principal.button("Batalkan").click();
    await principal.field("Alasan").fill("Murid batal memerlukan surat ini");
    await principal.send("Batalkan");
    await expect(
      principal.main.getByText("Dibatalkan: Murid batal memerlukan surat ini"),
    ).toBeVisible();
    await principal.shot("11-dibatalkan");
    await principal.button("Kembali ke daftar surat").click();
    await principal.choose("main", "Status", "Semua status");
    await expect(principal.button(new RegExp(subject))).toBeVisible();
    await principal.shot("12-semua-surat");

    // The incoming register counts for itself.
    await office.button("Kembali ke daftar surat").click();
    await office.main.getByRole("tab", { name: "Surat masuk" }).click();
    await office.button("Catat surat masuk").click();
    await office.field("Pengirim").fill("Dinas Pendidikan Kota Contoh");
    await office.field("Isi ringkas").fill(`Undangan sosialisasi asesmen untuk kelas ${group}`);
    await office.field("Nomor surat pengirim").fill("421/118-Disdik");
    await office.shot("13-catat-masuk");
    await office.send("Simpan");
    await office.button(new RegExp(`asesmen untuk kelas ${group}`)).click();
    await expect(
      office.sheet.getByRole("heading", { name: /^Surat masuk \d{4}\/\d{4}$/ }),
    ).toBeVisible();
    await office.shot("14-rincian-masuk");
    await office.sheet.getByRole("button", { name: "Ubah" }).click();
    await office.field("Diteruskan ke").fill("Wakil kepala kurikulum");
    await office.send("Simpan");
    await office.shot("15-surat-masuk");
    await Promise.all([office, principal].map(({ page }) => page.context().close()));
  });
}

/** Fills the marks: averages of report cards where the school issued them, else subjects and marks by hand. */
async function fillMarks(office: Desk, names: string[]) {
  await office.button("Isi dari rapor").click();
  const cards = office.sheet.getByRole("group", { name: "Mata pelajaran" });
  const none = office.sheet.getByText("Belum ada rapor yang terbit");
  await expect(cards.or(none)).toBeVisible();
  await office.shot("23-isi-dari-rapor");
  if (await cards.isVisible()) await office.send("Isi nilai");
  else {
    await office.sheet.getByRole("button", { name: "Batal" }).click();
    await office.more("Atur mata pelajaran");
    await office.field("Mata pelajaran 1").fill("Matematika");
    await office.send("Simpan");
  }
  await office.more("Atur mata pelajaran");
  await office.sheet.getByRole("button", { name: "Tambah mata pelajaran" }).click();
  await office.sheet.getByRole("textbox").last().fill("IPAS");
  await office.shot("24-mata-pelajaran");
  await office.send("Simpan");
  // Typed with the keyboard, down one column.
  await office.main.getByRole("textbox", { name: `IPAS, ${names[0]}` }).click();
  for (const mark of ["80,5", "77", "abc", "91.25", "88"]) {
    await office.page.keyboard.type(mark);
    await office.page.keyboard.press("Enter");
  }
  await expect(office.main.getByText(/^1 nilai belum benar/)).toBeVisible();
  await office.shot("25-nilai-salah");
  await office.main.getByRole("textbox", { name: `IPAS, ${names[2]}` }).fill("100");
  await office.button("Simpan").click();
  await expect(office.main.getByText("belum disimpan")).toHaveCount(0);
}

test("a class graduates with its documents at 1280 and 360 px", async ({ browser }) => {
  test.setTimeout(240_000);
  const pupils = school().students["4A"] ?? [];
  const names = pupils.map(({ name }) => name);
  const [first = "", second = ""] = names;
  const office = await as(browser, "operator", 1280);
  const principal = await as(browser, "principal", 1280);
  await appointPrincipal(office);

  await office.open("/administration/graduation");
  await office.shot("20-kelulusan-kosong");
  await office.button("Buat kelulusan").click();
  await expect(office.sheet.getByRole("group", { name: /^Rombel tahun ajaran/ })).toBeVisible();
  await office.sheet.locator('input[name="decidedOn"]').fill(today(), { force: true });
  const classes = office.sheet.getByRole("group", { name: /^Rombel tahun ajaran/ });
  // Earlier journeys may have added classes of their own.
  await expect(classes.getByRole("checkbox", { name: "4B" })).toBeVisible();
  for (const each of await classes.getByRole("checkbox").all()) await each.uncheck();
  await classes.getByRole("checkbox", { name: "4A" }).check();
  await office.shot("21-buat");
  await office.send("Buat");
  await expect(office.main.getByText(first)).toBeVisible();
  await office.shot("22-murid");
  await fillMarks(office, names);

  // Everything typed and every record must be complete before it goes to the principal.
  await office.button(/^Tandai \d+ murid lulus/).click();
  await office.main.getByRole("combobox", { name: `Keputusan untuk ${second}` }).press("Enter");
  await office.page.getByRole("option", { name: "Tidak lulus" }).press("Enter");
  await office.button("Simpan").click();
  await office.button("Minta tanda tangan").click();
  await expect(office.ask.getByText(new RegExp(`${first}:.*NISN belum ada`))).toBeVisible();
  await office.shot("26-belum-lengkap");
  await office.ask.getByRole("button").click();
  // The office completes a record from here, on a desk and on a phone.
  const complete = async (desk: Desk, nisn: string) => {
    await desk.field("Tempat lahir").fill("Bandung");
    await desk.field("NISN").fill(nisn);
    await desk.choose("sheet", "NISN dicocokkan di", "Laman NISN Kemendikdasmen");
  };
  await office.main
    .getByRole("row", { name: new RegExp(first) })
    .getByRole("button", { name: /NISN belum ada/ })
    .click();
  await complete(office, "0012345600");
  await office.shot("26b-lengkapi-data");
  await office.send("Simpan");
  await expect(
    office.main.getByRole("row", { name: new RegExp(first) }).getByText(/belum ada/),
  ).toHaveCount(0);
  const early = await as(browser, "operator", 360);
  await early.open("/administration/graduation");
  await early.button(/^\d{4}\/\d{4}/).click();
  await early.shot("18-murid");
  await early.button(new RegExp(names[2] ?? "")).click();
  await early.shot("19-data-kurang");
  await early.sheet.getByRole("button", { name: "Lengkapi" }).click();
  await complete(early, "0012345602");
  await early.shot("19b-lengkapi-data");
  await early.sheet.getByRole("button", { name: "Simpan", exact: true }).click();
  await expect(early.sheet.getByRole("button", { name: "Lengkapi" })).toHaveCount(0);
  await early.sheet.getByRole("button", { name: "Selesai" }).click();
  await early.page.context().close();
  for (const [index, { studentId }] of pupils.entries())
    if (index % 2) await completeRecord(office, studentId, `001234560${index}`);
  await completeRecord(office, pupils[4]?.studentId ?? "", "0012345604");
  await office.page.reload();
  // Marks that are still missing come from a spreadsheet.
  await expect(office.main.getByRole("columnheader", { name: "IPAS" })).toBeVisible();
  const header = await office.main.getByRole("columnheader").allTextContents();
  const subjects = header.slice(2, -1);
  await office.more("Impor nilai");
  await office.sheet
    .getByRole("textbox")
    .last()
    .fill(
      [
        ["NIS", ...subjects],
        ...names.map((_, i) => [`26000${i + 1}`, ...subjects.map(() => "84,75")]),
      ]
        .map((cells) => cells.join("\t"))
        .join("\n"),
    );
  await expect(office.sheet.getByText(/^5 murid dan/)).toBeVisible();
  await office.shot("27-impor");
  await office.sheet.getByRole("button", { name: /^Masukkan ke/ }).click();
  await office.button("Simpan").click();
  await office.button("Minta tanda tangan").click();
  await office.agree("Minta tanda tangan");
  await office.shot("28-menunggu");

  await principal.open("/tasks");
  await expect(principal.main.getByText("1 kelulusan menunggu tanda tangan")).toBeVisible();
  await principal.main.getByRole("link", { name: "Buka Kelulusan" }).click();
  await principal.shot("29-daftar");
  await principal.button(/^\d{4}\/\d{4}/).click();
  await principal.main.getByRole("tab", { name: "Dokumen" }).click();
  await principal.shot("30-pratinjau-sk", true);
  await principal.button("Terbitkan").click();
  await principal.agree("Terbitkan");
  await principal.shot("31-sk-terbit", true);
  const decision = await principal.printed(() => principal.button("Cetak").click(), "sk");
  expect(decision).toContain(first);
  expect(decision).not.toContain(second);
  expect(decision).not.toContain("DRAF");

  await office.page.reload();
  await office.main.getByRole("tab", { name: "Dokumen" }).click();
  await office.choose("main", "Jenis dokumen", "Surat keterangan lulus");
  await office.shot("32-skl", true);
  const letters = await office.printed(() => office.button(/^Cetak semua/).click(), "skl");
  expect(letters).toContain("84,75");
  await office.choose("main", "Jenis dokumen", "Transkrip nilai");
  await expect(office.main.getByText("DRAF", { exact: true })).toBeVisible();
  await office.shot("33-transkrip-draf", true);
  await office.main.getByRole("tab", { name: "Nomor ijazah" }).click();
  await office.main.getByRole("textbox", { name: `Nomor ijazah ${first}` }).fill("DN-02/D-SD/0001");
  await office.shot("34-nomor-ijazah");
  await office.button("Simpan").click();
  await office.main.getByRole("tab", { name: "Dokumen" }).click();
  await office.choose("main", "Jenis dokumen", "Transkrip nilai");
  await expect(office.main.getByText("3 transkrip lain masih draf")).toBeVisible();
  await office.shot("35-transkrip", true);
  const transcript = await office.printed(() => office.button(/^Cetak semua/).click(), "transkrip");
  expect(transcript).toContain("DN-02/D-SD/0001");
  expect(transcript).not.toContain("DRAF");

  // On a phone the principal reopens it, the office corrects a mark, and it is issued again.
  const phone = await as(browser, "principal", 360);
  const desk = await as(browser, "operator", 360);
  await phone.open("/administration/graduation");
  await phone.shot("20-daftar");
  await phone.button(/^\d{4}\/\d{4}/).click();
  await phone.shot("21-terbit");
  await phone.more("Buka kembali");
  await phone.field("Alasan").fill("Nilai satu murid salah ketik");
  await phone.send("Buka kembali");
  await desk.open("/administration/graduation");
  await desk.button(/^\d{4}\/\d{4}/).click();
  await expect(desk.main.getByText("Dikembalikan: Nilai satu murid salah ketik")).toBeVisible();
  await desk.shot("22-dibuka-kembali");
  await desk.button(new RegExp(first)).click();
  await desk.sheet.getByRole("textbox", { name: `IPAS, ${first}` }).fill("90");
  await desk.shot("23-nilai-murid");
  await desk.sheet.getByRole("button", { name: "Selesai" }).click();
  await desk.shot("24-belum-disimpan");
  await desk.button("Simpan").click();
  await desk.button("Minta tanda tangan").click();
  await desk.agree("Minta tanda tangan");
  await phone.page.reload();
  await phone.button("Terbitkan").click();
  await phone.agree("Terbitkan");
  await phone.choose("main", "Jenis dokumen", "Transkrip nilai");
  await expect(phone.main.getByText("Perbaikan", { exact: true })).toBeVisible();
  await expect(phone.main.getByText("90,00")).toBeVisible();
  await phone.shot("25-transkrip", true);
  await phone.main.getByRole("tab", { name: "Nomor ijazah" }).click();
  await expect(phone.main.getByRole("textbox", { name: `Nomor ijazah ${first}` })).toHaveValue(
    "DN-02/D-SD/0001",
  );
  await phone.shot("26-nomor-ijazah");

  // The register page of a graduate carries the same numbers.
  for (const [reader, name] of [
    [office, "40"],
    [phone, "40"],
  ] as const) {
    await reader.open("/administration/books");
    await reader.shot(`${name}-buku-induk`);
    await reader.main.getByRole("textbox", { name: "Nama, NIS, atau NISN" }).fill(first);
    await reader.button(new RegExp(first)).click();
    await expect(reader.main.getByText("DN-02/D-SD/0001")).toBeVisible();
    await reader.shot(`${name}-halaman`, true);
  }
  const register = await office.printed(() => office.button("Cetak").click(), "buku-induk");
  expect(register).toContain("Dewi Rahmawati");
  await Promise.all([office, principal, phone, desk].map(({ page }) => page.context().close()));
});
