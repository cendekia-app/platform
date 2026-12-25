import { expect, type Page, test } from "@playwright/test";

import { pickDate } from "../pick-date";
import { gallery, shot as shoot } from "./family";
import { asRole, school } from "./stack";

const iso = (days: number) =>
  new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Jakarta" }).format(
    new Date(Date.now() + days * 86_400_000),
  );
const main = (page: Page) => page.getByRole("main");
/** The open window, not the calendar that may still be closing beside it. */
const dialog = (page: Page) =>
  page.getByRole("dialog").filter({ has: page.getByRole("heading", { level: 2 }) });
const shot = (page: Page, width: number, name: string, fullPage = false) =>
  shoot(page, "seleksi", width, name, fullPage);

// AC-007 and AC-008 of spec 0059: steps with weights, a session a family chooses, results of an examiner and the score.
for (const width of [360, 1280]) {
  test(`a child goes through the selection at ${width} px`, async ({ browser }) => {
    test.setTimeout(240_000);
    const unit = school().units[0];
    const [operator, principal, teacher, family] = await Promise.all([
      asRole(browser, "operator", { width }),
      asRole(browser, "principal", { width }),
      asRole(browser, "teacher", { width }),
      asRole(browser, "visitor", { width }),
    ]);
    for (const page of [operator, principal, teacher, family]) page.setDefaultTimeout(15_000);
    const wave = `Pindahan ${width}`;
    const [one, two] = [`Gilang Contoh ${width}`, `Hana Contoh ${width}`];
    const form = dialog(operator);
    const next = form.getByRole("button", { name: "Lanjut" });

    // A wave for a higher grade may test and rank by score.
    await operator.goto(`/admissions/waves?unit=${unit}`);
    await main(operator)
      .getByRole("button", { name: "Buat gelombang" })
      .filter({ visible: true })
      .click();
    await form.getByRole("textbox", { name: "Nama gelombang" }).fill(wave);
    await form.getByRole("combobox", { name: "Masuk ke kelas" }).press("Enter");
    await operator.getByRole("option", { name: "Kelas 5", exact: true }).press("Enter");
    await next.click();
    await next.click();
    await pickDate(form, "Hari pertama", iso(0));
    await pickDate(form, "Hari terakhir", iso(0));
    await form.getByRole("textbox", { name: "Jumlah kursi" }).fill("1");
    await form.getByRole("radio", { name: /^Nilai seleksi/ }).click();
    await form.getByRole("checkbox", { name: "Observasi" }).click();
    for (const [step, weight] of [
      ["Tes tertulis", "60"],
      ["Baca Al-Qur'an", "40"],
    ] as const) {
      await form.getByRole("checkbox", { name: step }).click();
      await form.getByRole("textbox", { name: `Bobot ${step}` }).fill(weight);
    }
    await shot(operator, width, "01-tahap");
    await next.click();
    await expect(form).toContainText("Tes tertulis (bobot 60)");
    await shot(operator, width, "02-periksa");
    await form.getByRole("button", { name: "Simpan gelombang" }).click();
    await expect(dialog(operator)).toHaveCount(0);
    await operator.waitForURL(/gelombang=/);
    const { pathname, search } = new URL(operator.url());
    const id = new URLSearchParams(search).get("gelombang")!;
    await principal.goto(pathname + search);
    await expect(main(principal).getByText(/Tes tertulis \(bobot 60\)/)).toBeVisible();
    await main(principal).getByRole("button", { name: "Buka pendaftaran" }).click();
    await principal
      .getByRole("alertdialog")
      .getByRole("button", { name: "Buka pendaftaran" })
      .click();
    await expect(main(principal).getByText("Belum ada pendaftar")).toBeVisible();

    // Two families applied online and brought their papers. That journey has a test of its own.
    const headers = { "X-Unit-ID": unit };
    const address = `sd-seleksi-${width}`;
    const page = await operator.request.put("/api/v1/admission/portal", {
      headers,
      data: { address, published: true },
    });
    expect(page.status(), await page.text()).toBe(200);
    const codes = [
      await applied(family, address, id, one),
      await applied(family, address, id, two),
    ];
    const sent = (await (
      await operator.request.get(`/api/v1/admission/intakes/${id}/submissions`, { headers })
    ).json()) as { items: { id: string; version: number }[] };
    for (const row of sent.items) {
      const taken = await operator.request.post(`/api/v1/admission/submissions/${row.id}/take`, {
        headers: { ...headers, "If-Match": `"${row.version}"` },
        data: { documentsSeen: ["birth_certificate", "family_card"] },
      });
      expect(taken.status(), await taken.text()).toBe(200);
    }
    await family.goto(`/daftar/${address}`);
    await expect(family.getByLabel("Tempat lahir")).toBeVisible();
    const choice = family.getByRole("radio", { name: new RegExp(wave) });
    if (await choice.count()) await choice.click(); // a single wave needs no choice
    await expect(family.getByText(/anak Anda mengikuti: .*Tes tertulis/)).toBeVisible();

    // The office plans one session that a single family may choose, and one it fills itself.
    await operator.reload();
    await expect(main(operator).getByText("Belum ada jadwal", { exact: true })).toBeVisible();
    await shot(operator, width, "03-belum-ada-jadwal");
    const plan = async (step: string, day: number, room: string, familyPicks: boolean) => {
      await main(operator).getByRole("button", { name: "Buat jadwal" }).click();
      await form.getByRole("combobox", { name: "Tahap" }).press("Enter");
      await operator.getByRole("option", { name: step, exact: true }).press("Enter");
      await pickDate(form, "Tanggal", iso(day));
      await form.getByLabel("Jam mulai").fill("08:00");
      await form.getByLabel("Jam selesai").fill("09:30");
      await form.getByRole("textbox", { name: "Tempat" }).fill("Ruang 1");
      await form.getByRole("textbox", { name: "Muat berapa anak" }).fill(room);
      await form.getByRole("combobox", { name: "Penguji" }).press("Enter");
      await operator.getByRole("option", { name: "Tari Guru Mapel" }).press("Enter");
      if (familyPicks) await form.getByRole("checkbox", { name: /Keluarga boleh memilih/ }).click();
      await shot(operator, width, `04-jadwal-${step.slice(0, 3)}`);
      await form.getByRole("button", { name: "Simpan jadwal" }).click();
      await expect(form.getByRole("heading", { name: step })).toBeVisible();
      await expect(form.getByText("Belum ada anak di jadwal ini.")).toBeVisible();
    };
    await plan("Tes tertulis", 1, "1", true);
    await shot(operator, width, "05-jadwal-kosong");
    await form.getByRole("button", { name: "Tutup" }).click();
    await plan("Baca Al-Qur'an", 0, "5", false);
    await form.getByRole("button", { name: "Atur anak" }).click();
    await form.getByRole("button", { name: "Isi sampai penuh" }).click();
    await expect(form.getByText("2 dari 5 anak dipilih")).toBeVisible();
    await shot(operator, width, "06-atur-anak");
    await form.getByRole("button", { name: "Simpan" }).click();
    await expect(form.getByText("0 dari 2 sudah diisi")).toBeVisible();
    await form.getByRole("button", { name: "Tutup" }).click();
    await expect(main(operator).getByText("Tes tertulis: 2 anak belum punya jadwal")).toBeVisible();
    await shot(operator, width, "07-jadwal");
    await gallery(operator, width, "jadwal");

    // The first family takes the last place, so the second has nothing to choose.
    await follow(family, codes[0]!);
    await expect(family.getByText("Nomor pendaftaran")).toBeVisible();
    await shot(family, width, "08-keluarga", true);
    await family.getByRole("button", { name: "Pilih jadwal: Tes tertulis" }).click();
    await family.getByRole("radio", { name: /08\.00–09\.30/ }).click();
    await shot(family, width, "09-pilih-jadwal");
    await family.getByRole("dialog").getByRole("button", { name: "Pilih jadwal" }).click();
    await expect(family.getByRole("dialog")).toHaveCount(0);
    await expect(family.getByText(/08\.00–09\.30, Ruang 1/)).toHaveCount(2);
    await gallery(family, width, "keluarga", true);
    await family.evaluate(() => {
      window.print = () => undefined;
    });
    await family.getByRole("button", { name: "Cetak kartu" }).click();
    await expect(family.locator(".doc-print")).toContainText(one);
    await expect(family.locator(".doc-print")).toContainText("Tes tertulis");
    await family.emulateMedia({ media: "print" });
    await shot(family, width, "10-kartu", true);
    await family.emulateMedia({ media: "screen" });
    await follow(family, codes[1]!);
    await expect(
      family.getByText("Sekolah menentukan jadwalnya. Cek halaman ini lagi.").first(),
    ).toBeVisible();
    await expect(family.getByRole("button", { name: /^Pilih jadwal/ })).toHaveCount(0);

    // The teacher sees two sessions and nothing else of the intake, and goes from one child to the next.
    await teacher.goto(`/admissions/my-sessions?unit=${unit}`);
    await expect(main(teacher).getByRole("button", { name: /Baca Al-Qur'an/ })).toBeVisible();
    await shot(teacher, width, "11-jadwal-guru");
    await gallery(teacher, width, "jadwal-guru");
    const hidden = await teacher.request.get(`/api/v1/admission/intakes/${id}/applications`, {
      headers,
    });
    expect(hidden.status()).toBe(403);
    await main(teacher)
      .getByRole("button", { name: /Baca Al-Qur'an/ })
      .click();
    const exam = dialog(teacher);
    await shot(teacher, width, "12-daftar-anak");
    await exam.getByRole("button", { name: new RegExp(one) }).click();
    await exam.getByRole("textbox", { name: "Nilai" }).fill("90");
    await exam.getByRole("textbox", { name: "Catatan" }).fill("Lancar");
    await shot(teacher, width, "13-isi-hasil");
    await exam.getByRole("button", { name: "Simpan dan lanjut" }).click();
    await expect(exam.getByRole("heading", { name: `Baca Al-Qur'an: ${two}` })).toBeVisible();
    await exam.getByRole("radio", { name: "Tidak datang" }).click();
    await exam.getByRole("button", { name: "Simpan" }).click();
    await expect(exam.getByText("2 dari 2 sudah diisi")).toBeVisible();
    await expect(exam.getByText("Nilai 90")).toBeVisible();
    await shot(teacher, width, "14-hasil");
    await exam.getByRole("button", { name: "Tutup" }).click();
    await main(teacher)
      .getByRole("button", { name: /Tes tertulis/ })
      .click();
    await exam.getByRole("button", { name: new RegExp(one) }).click();
    await exam.getByRole("textbox", { name: "Nilai" }).fill("80");
    await exam.getByRole("button", { name: "Simpan" }).click();
    await expect(exam.getByText("Nilai 80")).toBeVisible();

    // The office writes the talk with the parents down, lets one child skip a step and reads the weighted score.
    await operator.reload();
    await expect(
      main(operator).getByText("Baca Al-Qur'an: 1 anak belum punya jadwal"),
    ).toBeVisible();
    await main(operator)
      .getByRole("button", { name: new RegExp(one) })
      .click();
    await form.getByRole("button", { name: "Isi hasil: Wawancara orang tua" }).click();
    await form.getByRole("radio", { name: "Cocok", exact: true }).click();
    await form.getByRole("button", { name: "Simpan" }).click();
    await expect(form.getByText("Siap diputuskan")).toBeVisible();
    await expect(form.getByText("84", { exact: true })).toBeVisible();
    await shot(operator, width, "15-siap");
    await gallery(operator, width, "pendaftar");
    await form.getByRole("button", { name: "Batalkan hasil: Wawancara orang tua" }).click();
    await operator.getByRole("alertdialog").getByRole("button", { name: "Batalkan hasil" }).click();
    await expect(form.getByText("Belum lengkap")).toBeVisible();
    await form.getByRole("button", { name: "Bebaskan: Wawancara orang tua" }).click();
    await form.getByRole("textbox", { name: "Alasan" }).fill("Sudah bertemu kepala sekolah");
    await shot(operator, width, "16-bebaskan");
    await form.getByRole("button", { name: "Bebaskan" }).click();
    await expect(form.getByText("Dibebaskan")).toBeVisible();
    await expect(form.getByText("Siap diputuskan")).toBeVisible();

    // The family learns that the steps are over, never what came of them.
    await follow(family, codes[0]!);
    await expect(family.getByText("Selesai", { exact: true })).toHaveCount(3);
    const own = await family.request.get("/api/v1/admission/own-application", {
      headers: { "X-Application-Code": codes[0]! },
    });
    expect(await own.text()).not.toMatch(/Lancar|"mark"|"verdict"|"outcome"/);
    await shot(family, width, "17-selesai", true);
    expect(
      await operator.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
    ).toBeLessThanOrEqual(0);
    for (const open of [operator, principal, teacher, family]) await open.context().close();
  });
}

async function follow(page: Page, code: string) {
  await page.goto("/pendaftaran");
  await page.getByLabel("Kode pendaftaran").fill(code);
  await page.getByRole("button", { name: "Buka pendaftaran" }).click();
}

type Own = {
  missing: string[];
  sections: {
    key: string;
    fields: { key: string; kind: string; choices: { key: string }[] }[];
  }[];
};

/** Applies online and answers what the wave requires. */
async function applied(page: Page, address: string, intakeId: string, name: string) {
  const path = "/api/v1/admission";
  const made = await page.request.post(`${path}/pages/${address}/submissions`, {
    headers: { "Idempotency-Key": crypto.randomUUID() },
    data: {
      intakeId,
      child: { name, gender: "female", birthDate: "2016-05-06" },
      guardian: { name: `Wali ${name}`, relationship: "mother", phone: "+6281200005678" },
      consent: true,
    },
  });
  expect(made.status(), await made.text()).toBe(201);
  const { code } = (await made.json()) as { code: string };
  const headers = { "X-Application-Code": code };
  const own = (await (
    await page.request.get(`${path}/own-application`, { headers })
  ).json()) as Own;
  for (const { key, fields } of own.sections) {
    const answers = fields
      .filter((field) => own.missing.includes(`${key}.${field.key}`))
      .map((field) => ({ key: field.key, value: field.choices[0]?.key ?? "Contoh" }));
    if (!answers.length) continue;
    const saved = await page.request.put(`${path}/own-application/answers/${key}`, {
      headers,
      data: { answers },
    });
    expect(saved.status(), await saved.text()).toBe(200);
  }
  const sent = await page.request.post(`${path}/own-application/send`, { headers });
  expect(sent.status(), await sent.text()).toBe(200);
  return code;
}
