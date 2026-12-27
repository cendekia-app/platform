import { expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

const pasted = (group: string) => `1. Pecahan yang senilai dengan 1/2 di ${group} adalah ....
A. 2/4
B. 2/3
C. 3/4
D. 1/4
Kunci: A
Indikator: Murid menentukan pecahan senilai
2. Manakah yang lebih besar dari 1/2?
A. 3/4    B. 1/3    C. 2/3    D. 1/4
Kunci: A, C
3. Jelaskan cara membandingkan 2/3 dan 3/4.
Pembahasan: Samakan penyebutnya menjadi 12.`;

/** One request as the person whose origin the page is on. */
async function call<T>(page: Page, method: string, path: string, data?: unknown, version?: number) {
  const response = await page.request.fetch(`/api/v1${path}`, {
    method,
    data,
    headers: {
      "X-Unit-ID": school().units[0],
      "Idempotency-Key": crypto.randomUUID(),
      ...(version === undefined ? {} : { "If-Match": `"${version}"` }),
    },
  });
  expect(response.ok(), `${method} ${path}: ${response.status()}`).toBe(true);
  return (await response.json()) as T;
}

type List<T> = { items: T[] };
type Year = { id: string; semesters: { id: string; startsOn: string; endsOn: string }[] };
type Teaching = {
  classGroupId: string;
  classGroupName: string;
  version: number;
  items: { id: string; staffId: string; subjectId: string; subjectName: string }[];
};

/** Tari teaches mathematics in the class, and its grade book is open: the report card journey may have closed it. */
async function prepare(pages: Record<"operator" | "principal" | "homeroom", Page>, group: string) {
  const { operator, principal, homeroom } = pages;
  await call(operator, "POST", "/academic/subjects/preset");
  const subjects = await call<List<{ id: string; name: string }>>(
    operator,
    "GET",
    "/academic/subjects",
  );
  const [year] = (await call<List<Year>>(operator, "GET", "/roster/school-years?limit=10")).items;
  if (!year) throw new Error("The stack has a school year");
  const maths = subjects.items.find(({ name }) => name === "Matematika")?.id;
  const read = async () => {
    const all = await call<List<Teaching>>(
      operator,
      "GET",
      `/academic/teaching?schoolYearId=${year.id}`,
    );
    const row = all.items.find(({ classGroupName }) => classGroupName === group);
    if (!row) throw new Error(`The stack has class ${group}`);
    return row;
  };
  let row = await read();
  if (!row.items.some(({ subjectId }) => subjectId === maths)) {
    const staff = await call<List<{ id: string; fullName: string }>>(
      operator,
      "GET",
      "/people/staff?limit=100",
    );
    const staffId = staff.items.find(({ fullName }) => fullName === "Tari Guru Mapel")?.id;
    await call(
      operator,
      "PUT",
      `/academic/classes/${row.classGroupId}/teaching`,
      { schoolYearId: year.id, items: [{ subjectId: maths, staffId }] },
      row.version,
    );
    row = await read();
  }
  const today = new Date(Date.now() + 7 * 3_600_000).toISOString().slice(0, 10);
  const semester = year.semesters.find((s) => s.startsOn <= today && today <= s.endsOn)?.id;
  type State = { status: string; version: number };
  const report = `/grading/class-reports/${row.classGroupId}/${semester}`;
  const { status, version } = await call<State>(principal, "GET", report);
  if (status !== "draft")
    await call(principal, "POST", `${report}/return`, { reason: "Ujian susulan" }, version);
  const teaching = row.items.find(({ subjectId }) => subjectId === maths)?.id;
  const path = `/grading/gradebooks/${teaching}/${semester}`;
  const book = await call<State>(homeroom, "GET", path);
  if (book.status === "submitted")
    await call(homeroom, "POST", `${path}/return`, { reason: "Ujian susulan" }, book.version);
}

/** The answers of the pupil at this place in the class; the first one is absent. */
const given = (i: number) => [i % 3 ? "A" : "B", i % 2 ? "AC" : "A", String(2 + (i % 4)), "BSB"];

/** On a phone: one pupil per sheet, each answer tapped. */
async function tapAnswers(page: Page, pupils: number, look: () => Promise<void>) {
  const main = page.getByRole("main");
  const sheet = page.getByRole("dialog");
  await main
    .getByRole("button", { name: /kosong/ })
    .first()
    .click();
  for (let i = 0; i < pupils; i++) {
    if (i === 0) await sheet.getByRole("checkbox", { name: "Tidak hadir" }).click();
    else {
      const [one = "", two = "", points = "", lines = ""] = given(i);
      const tap = (question: string, letter: string) =>
        sheet.getByRole("group", { name: question }).getByRole("button", { name: letter }).click();
      await tap("Jawaban nomor 1", one);
      for (const letter of two) await tap("Jawaban nomor 2", letter);
      await sheet.getByRole("textbox", { name: "Skor nomor 3" }).fill(points);
      for (const [line, letter] of Array.from(lines).entries())
        await tap(`Jawaban nomor 4 baris ${line + 1}`, letter);
      if (i === 1) await look();
    }
    const next = sheet.getByRole("button", { name: "Murid berikutnya" });
    if (await next.count()) await next.click();
    else await sheet.getByRole("button", { name: "Selesai" }).click();
  }
}

/** On a desk: the whole class typed into the table. */
async function typeAnswers(page: Page, pupils: number) {
  const main = page.getByRole("main");
  await main
    .getByRole("checkbox", { name: /hadir$/ })
    .first()
    .click();
  const cells = main.getByRole("textbox", { name: /^Jawaban nomor 1,/ });
  for (let i = 1; i < pupils; i++) {
    const [one = "", two = "", points = "", lines = ""] = given(i);
    await cells.nth(i - 1).click();
    await page.keyboard.type(one);
    await page.keyboard.type(two);
    await page.keyboard.press("ArrowRight");
    await page.keyboard.type(points);
    await page.keyboard.press("ArrowRight");
    await page.keyboard.type(lines);
  }
}

for (const { width, group, homeroom } of [
  { width: 360, group: "4A", homeroom: "homeroom_teacher" },
  { width: 1280, group: "4B", homeroom: "homeroom_4b" },
] as const) {
  test(`an exam on paper for ${group} reaches the grade book at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(240_000);
    const unit = school().units[0];
    const as = (role: Role) => asRole(browser, role, { width });
    const [operator, principal, own] = await Promise.all([
      as("operator"),
      as("principal"),
      as(homeroom),
    ]);
    await prepare({ operator, principal, homeroom: own }, group);

    const page = await as("teacher");
    const main = page.getByRole("main");
    const sheet = page.getByRole("dialog");
    const button = (name: string | RegExp) =>
      main.getByRole("button", { name }).filter({ visible: true });
    const shot = async (name: string, of = page) => {
      if (process.env.CDK_LIVE_SHOTS) {
        await of.waitForTimeout(350);
        await of.screenshot({
          path: `${process.env.CDK_LIVE_SHOTS}/${width}-ujian-${name}.png`,
          animations: "disabled",
        });
      }
      expect(await of.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    };
    const title = `Ulangan Pecahan ${group}`;

    // Questions come in from a document; what is missing is named before saving.
    await page.goto(`/cbt/bank?unit=${unit}`);
    await expect(button("Tulis soal").first()).toBeVisible();
    if (group === "4A") await shot("01-bank-kosong");
    await button("Tempel soal").first().click();
    await sheet.getByRole("textbox", { name: "Materi" }).fill("pecahan senilai");
    const text = sheet.getByRole("textbox", { name: "Teks soal" });
    await text.fill(pasted(group).replace("Kunci: A\n", ""));
    await expect(sheet.getByText("Tandai jawaban yang benar")).toBeVisible();
    await text.fill(pasted(group));
    await expect(sheet.getByText("3 soal terbaca")).toBeVisible();
    await shot("02-tempel");
    await sheet.getByRole("button", { name: "Simpan 3 soal" }).click();
    await expect(sheet).toHaveCount(0);
    await expect(button(new RegExp(`di ${group} adalah`))).toBeVisible();
    await shot("03-bank");

    // The exam takes them from the bank and one more that is written on the spot.
    await page.goto(`/cbt/packages?unit=${unit}`);
    await button("Buat ujian").first().click();
    await sheet.getByRole("textbox", { name: "Nama ujian" }).fill(title);
    await shot("04-buat");
    await sheet.getByRole("button", { name: "Buat ujian" }).click();
    await expect(main.getByRole("heading", { name: title })).toBeVisible();
    await shot("05-ujian-kosong");
    await button("Pilih dari bank soal").click();
    for (const words of [`di ${group} adalah`, "lebih besar dari 1/2", "membandingkan 2/3"])
      await sheet
        .getByRole("checkbox", { name: new RegExp(words) })
        .first()
        .click();
    await shot("06-pilih");
    await sheet.getByRole("button", { name: "Tambahkan 3 soal" }).click();
    await expect(main.getByText("3 soal, skor maksimum 3")).toBeVisible();
    await main.getByRole("textbox", { name: "Skor nomor 3" }).fill("5");
    await main.getByRole("textbox", { name: "Skor nomor 3" }).press("Enter");
    await expect(main.getByText("3 soal, skor maksimum 7")).toBeVisible();
    await button("Tulis soal baru").click();
    await sheet.getByRole("textbox", { name: "Materi" }).fill("membandingkan pecahan");
    await sheet.getByRole("combobox", { name: "Bentuk soal" }).press("Enter");
    await page.getByRole("option", { name: "Benar atau salah" }).press("Enter");
    await sheet.getByRole("textbox", { name: "Pertanyaan" }).fill("Tentukan benar atau salah.");
    for (const [i, line] of ["1/2 = 2/4", "1/3 > 1/2", "3/4 > 2/3"].entries())
      await sheet.getByRole("textbox", { name: `Baris ${i + 1}`, exact: true }).fill(line);
    for (const line of [1, 3])
      await sheet
        .getByRole("tablist", { name: `Benar atau salah baris ${line}` })
        .getByRole("tab", { name: "Benar" })
        .click();
    await shot("07-tulis");
    await sheet.getByRole("button", { name: "Simpan soal" }).click();
    await expect(main.getByText("4 soal, skor maksimum 10")).toBeVisible();
    await shot("08-naskah");

    // A draft says so on paper; the final paper prints with its answer sheet, key and blueprint.
    await button("Cetak").click();
    await expect(main.getByText("DRAF")).toBeVisible();
    await button("Kembali ke ujian").click();
    await button("Tetapkan naskah").click();
    await page.getByRole("alertdialog").getByRole("button", { name: "Tetapkan naskah" }).click();
    await expect(main.getByText("Siap cetak")).toBeVisible();
    await button("Cetak").click();
    await expect(main.getByText("DRAF")).toHaveCount(0);
    for (const [n, name] of ["Naskah soal", "Lembar jawaban", "Kunci", "Kisi-kisi"].entries()) {
      await main.getByRole("tab", { name, exact: true }).click();
      await expect(main.getByRole("article")).toContainText(title);
      await shot(`09-cetak-${n + 1}`);
    }
    await button("Kembali ke ujian").click();

    // The class: one pupil is absent, the others have their answers typed on a desk or tapped on a phone.
    await button("Berikan ke rombel").first().click();
    await sheet.getByRole("radio", { name: group }).click();
    await shot("10-rombel");
    await sheet.getByRole("button", { name: "Berikan ke rombel" }).click();
    await expect(main.getByRole("heading", { name: `${title}, ${group}` })).toBeVisible();
    await button("Kirim ke buku nilai").click();
    await expect(page.getByRole("alertdialog")).toContainText("murid belum lengkap");
    await page.getByRole("alertdialog").getByRole("button").click();
    const names = school().students[group]?.map(({ name }) => name) ?? [];
    if (width < 768) await tapAnswers(page, names.length, () => shot("11-jawaban-murid"));
    else await typeAnswers(page, names.length);
    await shot("12-jawaban");
    await button("Simpan jawaban").click();
    await expect(main.getByText(/perubahan belum disimpan/)).toHaveCount(0);
    await shot("13-jawaban-tersimpan");

    // The marks become one assessment in the grade book.
    await button("Kirim ke buku nilai").click();
    await shot("14-kirim");
    await sheet.getByRole("button", { name: "Kirim ke buku nilai" }).click();
    await expect(main.getByText("Di buku nilai")).toBeVisible();
    await button("Kembali ke ujian").click();
    await shot("15-rombel-terkirim");
    await main.getByRole("tab", { name: "Analisis" }).click();
    await expect(main.getByText("Rata-rata")).toBeVisible();
    await shot("16-analisis");
    await main.getByRole("button", { name: /lebih besar dari 1\/2/ }).click();
    await expect(sheet.getByText("A (kunci)")).toBeVisible();
    await shot("17-analisis-soal");
    await page.keyboard.press("Escape");
    await button("Kembali ke daftar ujian").click();
    await expect(button(new RegExp(title))).toBeVisible();
    await shot("18-daftar");

    // The principal reads the exam; the office has no way in.
    await principal.goto(`/cbt/packages?unit=${unit}`);
    await principal
      .getByRole("main")
      .getByRole("button", { name: new RegExp(title) })
      .click();
    await expect(principal.getByRole("main").getByText("Di buku nilai")).toBeVisible();
    await expect(
      principal.getByRole("main").getByRole("button", { name: /Buka lagi|Tambah rombel/ }),
    ).toHaveCount(0);
    await shot("19-kepala", principal);
    await operator.goto(`/cbt/bank?unit=${unit}`);
    await expect(operator.getByText(`di ${group} adalah`)).toHaveCount(0);
    await shot("20-operator", operator);
    await page.goto(`/assessment/gradebook?unit=${unit}`);
    await main
      .getByRole("button", { name: new RegExp(group) })
      .first()
      .click();
    await expect(main.getByText(title).first()).toBeVisible();
    await shot("21-buku-nilai");
    for (const one of [operator, principal, own, page]) await one.context().close();
  });
}
