import { expect, type Page, test } from "@playwright/test";

import { gallery, letStudentIn, nobodyElse, shot as shoot } from "./family";
import { call, openMaths } from "./lessons";
import { asRole, type Role, school } from "./stack";

const option = (text: string, correct = false, match?: string) => ({ text, correct, match });
const reading = [
  "Ibu memotong satu loyang bolu menjadi empat bagian yang sama besar. Ani memakan dua potong. Budi memakan satu potong, lalu menyimpan sisanya untuk Ayah.",
  "Di sekolah, Bu Guru menggambar lingkaran yang dibagi dua. Satu bagiannya diarsir. Murid diminta mencari gambar lain yang bagian terarsirnya sama besar.",
].join("\n\n");
const questions = [
  {
    kind: "choice",
    text: "Pecahan yang senilai dengan 1/2 adalah ....",
    passage: reading,
    options: [option("2/4", true), option("2/3"), option("3/4"), option("1/4")],
  },
  {
    kind: "multiple",
    text: "Manakah yang lebih besar dari 1/2?",
    options: [option("3/4", true), option("1/3"), option("2/3", true), option("1/4")],
  },
  {
    kind: "statement",
    text: "Tentukan benar atau salah.",
    options: [
      option(String.raw`\(\frac{1}{2} = \frac{2}{4}\)`, true),
      option(String.raw`\(\frac{1}{3} > \frac{1}{2}\)`),
    ],
  },
  {
    kind: "match",
    text: "Pasangkan pecahan yang senilai.",
    options: [option("1/2", false, "3/6"), option("1/3", false, "2/6")],
  },
  { kind: "short", text: "Berapa bagian lingkaran yang diarsir?", options: [] },
  {
    kind: "essay",
    text: "**اقرأ الجملة** ثم اكتب معناها بالإندونيسية.\nأَيْنَ الْكِتَابُ؟ الْكِتَابُ عَلَى الْمَكْتَبِ.",
    options: [],
  },
];

/** Where a text has marks of its own, a part of it as a student reads it. */
const shown = [undefined, undefined, undefined, undefined, undefined, "ثم اكتب معناها"];

/** A circle in four parts, two of them shaded, drawn here so that no file has to be kept. */
const drawing = (page: Page) =>
  page.evaluate(() => {
    const canvas = document.createElement("canvas");
    canvas.width = canvas.height = 480;
    const pen = canvas.getContext("2d")!;
    pen.lineWidth = 6;
    for (let part = 0; part < 4; part++) {
      pen.beginPath();
      pen.moveTo(240, 240);
      pen.arc(240, 240, 220, (part * Math.PI) / 2, ((part + 1) * Math.PI) / 2);
      pen.closePath();
      pen.fillStyle = part < 2 ? "silver" : "white";
      pen.fill();
      pen.stroke();
    }
    return canvas.toDataURL("image/png").split(",")[1]!;
  });

/** The browser of a test never loses the screen by itself, so the page is told that it did. */
const see = (page: Page, state: "hidden" | "visible") =>
  page.evaluate((now) => {
    Object.defineProperty(document, "visibilityState", { value: now, configurable: true });
    document.dispatchEvent(new Event("visibilitychange"));
  }, state);

/** A window that fills the screen cannot take another size, so only the page still believes that it does. */
const windowed = (page: Page) =>
  page.evaluate(async () => {
    const root = document.documentElement;
    // The second time the stand-in from the first is already there.
    if (!document.fullscreenElement || Object.hasOwn(document, "fullscreenElement")) return;
    Object.defineProperty(document, "fullscreenElement", { value: root, configurable: true });
    await document.exitFullscreen().catch(() => {});
  });

/** A final paper with every kind of question, as the paper journey leaves one behind. */
async function writePaper(teacher: Page, subjectId: string, title: string) {
  const rest = { subjectId, grade: "4", shared: false };
  const file = await call<{ id: string }>(teacher, "POST", "/exam/files", {
    data: await drawing(teacher),
  });
  const picture = { fileId: file.id, alt: "Lingkaran yang dibagi menjadi empat bagian" };
  const saved = await call<{ items: { id: string; text: string }[] }>(
    teacher,
    "POST",
    "/exam/questions",
    {
      items: questions.map((one) => ({
        ...rest,
        topic: "pecahan",
        passage: "",
        guide: "Samakan penyebutnya.",
        indicator: "Murid membandingkan pecahan",
        ...(one.kind === "short" ? { picture } : {}),
        ...one,
      })),
    },
  );
  const head = { ...rest, title, minutes: 60, instructions: "Kerjakan sendiri dengan jujur." };
  type Paper = { id: string; version: number };
  const paper = await call<Paper>(teacher, "POST", "/exam/papers", head);
  const items = questions.map(({ text }, i) => ({
    questionId: saved.items.find((one) => one.text === text)?.id,
    points: i === 5 ? 5 : 1,
  }));
  const path = `/exam/papers/${paper.id}`;
  const filled = await call<Paper>(teacher, "PUT", path, { ...head, items }, paper.version);
  await call(teacher, "POST", `${path}/finalize`, undefined, filled.version);
}

for (const { width, role, index } of [
  { width: 360, role: "student", index: 0 },
  { width: 1280, role: "second_student", index: 1 },
] as const) {
  const open = (browser: Parameters<typeof asRole>[0], who: Role) =>
    asRole(browser, who, { width });

  test(`a student takes an exam on screen through a lost connection at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(300_000);
    const unit = school().units[0];
    const child = school().students["4B"]![index]!;
    const [operator, principal, homeroom, page] = await Promise.all([
      open(browser, "operator"),
      open(browser, "principal"),
      open(browser, "homeroom_4b"),
      open(browser, "teacher"),
    ]);
    const { subjectId } = await openMaths({ operator, principal, homeroom }, "4B");
    const title = `Ujian layar ${width}`;
    await writePaper(page, subjectId, title);
    page.setDefaultTimeout(15_000);
    const main = page.getByRole("main");
    const sheet = page.getByRole("dialog");
    const button = (name: string | RegExp) =>
      main.getByRole("button", { name }).filter({ visible: true });
    const shot = async (name: string, of: Page = page, full = false) => {
      await shoot(of, "ujian-layar", width, name, full);
      expect(await of.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    };

    // The teacher gives the exam to the class on screen, open all day.
    await page.goto(`/cbt/packages?unit=${unit}`);
    await button(new RegExp(title)).click();
    await button("Berikan ke rombel").first().click();
    const onward = sheet.getByRole("button", { name: "Lanjut" });
    await sheet.getByRole("radio", { name: "4B" }).click();
    await onward.click();
    await sheet.getByRole("checkbox", { name: "Dikerjakan di layar" }).click();
    await sheet.getByLabel("Jam buka").fill("00:00");
    await sheet.getByLabel("Jam tutup").fill("00:30");
    await onward.click();
    await expect(sheet.getByRole("alert")).toContainText("paling singkat 60 menit");
    await sheet.getByLabel("Jam tutup").fill("23:59");
    await shot("01-waktu");
    await onward.click();
    await expect(sheet.getByRole("radio", { name: /Mode fokus Layar penuh/ })).toBeChecked();
    await sheet.getByRole("radio", { name: /Safe Exam Browser/ }).click();
    const download = page.waitForEvent("download");
    await sheet.getByRole("button", { name: "Unduh berkas pengaturan" }).click();
    expect((await download).suggestedFilename()).toBe("ujian-cendekia.seb");
    await shot("01-pengamanan");
    if (width === 1280) await gallery(page, width, "pengamanan");
    await sheet.getByRole("radio", { name: /Mode fokus Layar penuh/ }).click();
    await onward.click();
    await shot("01-periksa");
    await sheet.getByRole("button", { name: "Berikan ke rombel" }).click();
    await expect(main.getByRole("heading", { name: `${title}, 4B` })).toBeVisible();
    const code = (await main.getByText(/^[A-Z0-9]{3} [A-Z0-9]{3}$/).innerText()).trim();
    await shot("02-kode");
    if (width === 1280) await gallery(page, width, "pengerjaan");

    // The student sees the exam, and nothing starts without the right code.
    const student = await letStudentIn(browser, role, child.name, width);
    const exams = student.getByRole("region", { name: "Ujian" });
    await expect(exams.getByRole("link", { name: new RegExp(title) })).toContainText(
      "Bisa dimulai",
    );
    await nobodyElse(student, child.name);
    await shot("03-portal", student, true);
    const listed = await student.request.get("/api/v1/exam/family/exams", {
      headers: { "X-Child-ID": child.studentId },
    });
    expect(await listed.text()).not.toMatch(/2\/4|"code"/);
    await exams.getByRole("link", { name: new RegExp(title) }).click();
    const field = student.getByLabel("Kode ujian");
    await field.fill("ZZZZZZ");
    await student.getByRole("button", { name: "Mulai ujian" }).click();
    await expect(student.getByRole("alert")).toBeVisible();
    await shot("04-kode-salah", student);
    if (width === 1280) await gallery(student, width, "pintu-ujian");
    await field.fill(code.toLowerCase());
    const started = student.waitForResponse((one) => one.url().endsWith("/start"));
    await student.getByRole("button", { name: "Mulai ujian" }).click();
    const room = await (await started).text();
    // On the way the questions are sealed for this page alone.
    expect(room).toContain('"sealed"');
    expect(room).not.toMatch(/Pecahan|loyang|diarsir|اقرأ|"guide"|"indicator"|"correct"/);
    await expect(student.getByText("Soal 1 dari 6")).toBeVisible();
    // The mark against leaks is not to be seen, so no name lies over the questions.
    await expect(student.getByText(child.name)).toHaveCount(0);
    await expect(student.getByRole("timer")).toHaveText(/^(59|1:00):/);

    // Every question is answered by what it says: the order is this student's own.
    const saved = student.getByText("Semua jawaban tersimpan");
    const next = student.getByRole("button", { name: "Berikutnya" });
    /** On a phone the numbers open from the bar at the bottom; a wide screen always shows them. */
    const numbers = async () => {
      if (width < 1024) await student.getByRole("button", { name: "Daftar soal" }).click();
    };
    const answer = async () => {
      const text = await student.getByRole("main").innerText();
      const at = questions.findIndex((one, i) => text.includes(shown[i] ?? one.text));
      if (at === 0) {
        await student.getByRole("button", { name: "Tandai" }).click();
        await student.getByRole("button", { name: /Ani memakan dua potong/ }).click();
        await student.getByRole("button", { name: "Coret pilihan", exact: true }).click();
        await student.getByRole("button", { name: "Coret pilihan A" }).click();
        await student.getByRole("radio", { name: "2/4" }).click();
        await shot("05-bacaan", student);
        if (width === 1280) {
          await windowed(student);
          await gallery(student, width, "ruang-bacaan");
        }
      }
      if (at === 1)
        for (const right of ["3/4", "2/3"])
          await student.getByRole("checkbox", { name: right }).click();
      if (at === 2) {
        await student.getByRole("radio", { name: "Benar" }).first().click();
        await student.getByRole("radio", { name: "Salah" }).last().click();
      }
      if (at === 3)
        for (const [line, match] of ["3/6", "2/6"].entries()) {
          await student.getByRole("combobox").nth(line).press("Enter");
          await student.getByRole("option", { name: new RegExp(match) }).press("Enter");
        }
      if (at > 3)
        await student
          .getByRole("textbox", { name: "Jawaban" })
          .fill(at === 4 ? "2/4" : "Di mana buku itu? Buku itu di atas meja.");
      if (at === 4)
        await expect(student.getByRole("button", { name: /^Perbesar gambar/ })).toBeVisible();
      if (at === 5)
        await expect(student.locator('[lang="ar"]').first()).toHaveCSS("direction", "rtl");
      if (at > 3 && width === 1280) {
        await windowed(student);
        await gallery(student, width, at === 4 ? "soal-gambar" : "soal-arab");
      }
      return at;
    };
    for (let i = 0; i < 3; i++) {
      const at = await answer();
      await expect(saved).toBeVisible();
      await shot(`05-soal-${questions[at]?.kind}`, student);
      await next.click();
    }

    // Without a connection the exam goes on, and the answer stays on the device.
    await student.context().setOffline(true);
    const lost = await answer();
    await expect(student.getByText(/Koneksi terputus/)).toBeVisible();
    await shot(`06-terputus-${questions[lost]?.kind}`, student);
    if (width === 1280) {
      await windowed(student);
      await gallery(student, width, "ruang-ujian");
    }
    await student.context().setOffline(false);
    await expect(saved).toBeVisible({ timeout: 15_000 });
    await student.getByRole("button", { name: "Ragu-ragu", exact: true }).click();
    await next.click();

    // The teacher sees them work; the page of the student is opened again and goes on.
    await expect(button(new RegExp(child.name))).toContainText("Mengerjakan", { timeout: 15_000 });
    await shot("07-mengerjakan");

    // Leaving the exam covers it, and the third time locks it until the teacher opens it again.
    for (let times = 1; times <= 3; times++) {
      await see(student, "hidden");
      await expect(student.getByText(/Soal ditutup sementara|Ujian terkunci/)).toBeVisible();
      if (times === 2) {
        await shot("07-ditutup", student);
        if (width === 1280) {
          await windowed(student);
          await gallery(student, width, "soal-ditutup");
        }
      }
      // The same event within three seconds counts once.
      await student.waitForTimeout(3100);
      await see(student, "visible");
    }
    await expect(student.getByText("Ujian terkunci.")).toBeVisible();
    await expect(student.getByText(/Soal \d dari 6/)).toHaveCount(0);
    await shot("07-terkunci", student);
    const row = button(new RegExp(child.name));
    await expect(row).toContainText("Terkunci", { timeout: 15_000 });
    await shot("07-guru-terkunci");
    await row.click();
    await expect(sheet.getByText(/Pindah dari halaman ujian, \d+ detik/).first()).toBeVisible();
    await shot("07-kejadian");
    if (width === 1280) await gallery(page, width, "kejadian");
    await sheet.getByRole("button", { name: "Buka kunci" }).click();
    await expect(sheet).toHaveCount(0);
    await expect(student.getByText(/Soal \d dari 6/)).toBeVisible({ timeout: 15_000 });

    await student.reload();
    await student.getByRole("button", { name: "Lanjutkan ujian" }).click();
    await expect(student.getByText("Soal 1 dari 6")).toBeVisible();
    await numbers();
    await expect(student.getByRole("button", { name: /sudah dijawab/ })).toHaveCount(4);
    await expect(
      student.getByRole("button", { name: "Nomor 4, sudah dijawab, Ragu-ragu" }),
    ).toBeVisible();
    await shot("08-daftar-soal", student);
    if (width < 1024) await student.keyboard.press("Escape");
    for (let i = 0; i < 5; i++) await next.click();
    const review = student.getByRole("button", { name: "Periksa jawaban" });
    await review.click();
    await expect(student.getByText(/2 soal belum lengkap/)).toBeVisible();
    await shot("08-periksa", student);
    if (width === 1280) {
      await windowed(student);
      await gallery(student, width, "periksa-jawaban");
    }
    await student.getByRole("button", { name: "Kumpulkan" }).click();
    const ask = student.getByRole("alertdialog");
    await expect(ask).toContainText("2 soal belum lengkap, yaitu nomor 5, 6");
    await shot("09-belum-lengkap", student);
    await ask.getByRole("button", { name: "Batal" }).click();
    await student.getByRole("button", { name: /^Nomor 5/ }).click();
    const fifth = await answer();
    await shot(`05-soal-${questions[fifth]?.kind}`, student);
    await student.getByRole("button", { name: "Berikutnya" }).click();
    const sixth = await answer();
    await shot(`05-soal-${questions[sixth]?.kind}`, student);
    await review.click();
    await student.getByRole("button", { name: "Kumpulkan" }).click();
    await expect(ask).toContainText("Semua soal sudah dijawab");
    await ask.getByRole("button", { name: "Kumpulkan" }).click();
    await expect(student.getByText("Ujian selesai.")).toBeVisible();
    await expect(student.getByText("Nilai muncul di sini")).toBeVisible();
    await shot("10-selesai", student);

    // More time opens it again for this student alone, with the answers.
    await expect(button(new RegExp(child.name))).toContainText("Selesai", { timeout: 15_000 });
    await button(new RegExp(child.name)).click();
    await shot("11-tambah-waktu");
    await sheet.getByRole("button", { name: "Tambah waktu" }).click();
    await expect(button(new RegExp(child.name))).toContainText("Mengerjakan");
    await student.reload();
    await student.getByRole("button", { name: "Lanjutkan ujian" }).click();
    await expect(student.getByText("Soal 1 dari 6")).toBeVisible();
    for (let i = 0; i < 5; i++) await next.click();
    await review.click();
    await expect(student.getByRole("button", { name: /sudah dijawab/ })).toHaveCount(6);
    await student.getByRole("button", { name: "Kumpulkan" }).click();
    await ask.getByRole("button", { name: "Kumpulkan" }).click();
    await expect(student.getByText("Ujian selesai.")).toBeVisible();

    // Only the texts need the teacher; what has a key is marked, and the others were not there.
    await expect(button(new RegExp(child.name))).toContainText("Selesai", { timeout: 15_000 });
    await main.getByRole("tab", { name: "Kemiripan" }).click();
    await expect(main.getByText("Belum bisa dibandingkan")).toBeVisible();
    await shot("11-kemiripan");
    await main.getByRole("tab", { name: "Nilai uraian" }).click();
    const points = main.getByRole("textbox", { name: new RegExp(child.name) });
    await expect(main.getByText("2/4", { exact: true })).toBeVisible();
    await points.fill("1");
    await main.getByRole("tab", { name: /Nomor 6/ }).click();
    await expect(main.getByText("Di mana buku itu? Buku itu di atas meja.")).toBeVisible();
    await points.fill("4");
    await shot("12-nilai-uraian");
    await button("Simpan jawaban").click();
    await expect(main.getByText(/perubahan belum disimpan/)).toHaveCount(0);
    await main.getByRole("tab", { name: "Jawaban" }).click();
    const others = school().students["4B"]!.filter(({ name }) => name !== child.name);
    if (width < 768) {
      for (const { name } of others) {
        await button(new RegExp(name)).click();
        await sheet.getByRole("checkbox", { name: "Tidak hadir" }).click();
        await sheet
          .getByRole("button", { name: "Selesai" })
          .or(sheet.getByRole("button", { name: "Tutup" }))
          .first()
          .click();
      }
    } else
      for (const { name } of others)
        await main.getByRole("checkbox", { name: `${name} hadir` }).click();
    await shot("13-jawaban");
    await button("Simpan jawaban").click();
    await expect(main.getByText(/perubahan belum disimpan/)).toHaveCount(0);
    await button("Kirim ke buku nilai").click();
    await sheet.getByRole("button", { name: "Kirim ke buku nilai" }).click();
    await expect(main.getByText("Di buku nilai")).toBeVisible();
    await shot("14-terkirim");

    // Statements and pairs count per line, so this is 11 of 12 points. The student reads their own mark, and nobody else's.
    await student.goto("/my-children");
    await expect(exams.getByRole("link", { name: new RegExp(title) })).toContainText("92");
    await exams.getByRole("link", { name: new RegExp(title) }).click();
    await expect(student.getByText("92", { exact: true })).toBeVisible();
    await shot("15-nilai", student);

    await handsIn(page, student, child.name, width);
    await leave(browser, child.name);
    for (const one of [operator, principal, homeroom, page, student]) await one.context().close();
  });
}

/** Work at home: handed in, changed, read with a note, and closed for the student from then on. */
async function handsIn(page: Page, student: Page, child: string, width: number) {
  const main = page.getByRole("main");
  const sheet = page.getByRole("dialog");
  const shot = async (name: string, of: Page = page) => {
    await shoot(of, "tugas-layar", width, name);
    expect(await of.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
  };
  const button = (name: string | RegExp) =>
    main.getByRole("button", { name }).filter({ visible: true });
  const title = `Tugas layar ${width}`;
  await page.goto(`/lms/assignments?unit=${school().units[0]}`);
  await button("Beri tugas").first().click();
  const box = sheet.getByRole("checkbox", { name: "4B" });
  if (!(await box.isChecked())) await box.click();
  await sheet.getByRole("textbox", { name: "Nama tugas" }).fill(title);
  await sheet.getByRole("textbox", { name: "Materi yang dinilai" }).fill("pecahan senilai");
  await sheet.getByRole("textbox", { name: "Petunjuk" }).fill("Tulis dua pecahan senilai.");
  await sheet.getByRole("checkbox", { name: "Murid mengumpulkan di layar" }).click();
  await shot("01-beri");
  await sheet.getByRole("button", { name: "Beri tugas" }).click();
  await expect(sheet).toHaveCount(0);

  await student.goto("/my-children");
  const row = student.getByRole("region", { name: "Tugas" }).getByRole("button", {
    name: new RegExp(title),
  });
  const dialog = student.getByRole("dialog");
  for (const [text, action] of [
    ["1/2 dan 2/4", "Kumpulkan"],
    ["1/2 dan 2/4, juga 3/6", "Kumpulkan lagi"],
  ] as const) {
    await row.click();
    await dialog.getByRole("textbox", { name: "Jawaban" }).fill(text);
    await shot(action === "Kumpulkan" ? "02-tulis" : "03-ubah", student);
    await dialog.getByRole("button", { name: action, exact: true }).click();
    await expect(dialog).toHaveCount(0);
    await expect(row).toContainText("Dikumpulkan");
  }

  await button(new RegExp(title)).click();
  await shot("04-masuk");
  await button(`Baca jawaban ${child}`).click();
  await expect(sheet.getByText("juga 3/6")).toBeVisible();
  await sheet.getByRole("textbox", { name: /^Nilai / }).fill("95");
  await sheet.getByRole("textbox", { name: "Catatan guru" }).fill("Rapi dan lengkap.");
  await shot("05-baca");
  await sheet.getByRole("button", { name: "Selesai" }).click();
  await button("Simpan catatan").click();
  await expect(main.getByText(/perubahan belum disimpan/)).toHaveCount(0);

  await student.reload();
  await expect(row).toContainText("95");
  await row.click();
  await expect(dialog.getByText("Rapi dan lengkap.")).toBeVisible();
  await expect(dialog.getByRole("textbox")).toHaveCount(0);
  await shot("06-catatan", student);
}

/** The school ends the access, as the next journey may give it again. */
async function leave(browser: Parameters<typeof asRole>[0], child: string) {
  const office = await asRole(browser, "operator", { width: 1280 });
  await office.goto(`/people-data/students?unit=${school().units[0]}`);
  await office.getByRole("main").getByRole("textbox").first().fill(child);
  await office
    .getByRole("main")
    .getByRole("button", { name: new RegExp(child) })
    .click();
  await office.getByRole("button", { name: "Akhiri akses" }).click();
  await office.getByRole("dialog").getByRole("button", { name: "Akhiri akses" }).click();
  await expect(
    office.locator('[data-slot="card"]').filter({ hasText: "Akun siswa" }),
  ).toContainText("Belum punya akses");
  await office.context().close();
}
