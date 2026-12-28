import { type Browser, expect, type Page, test } from "@playwright/test";

import { pickDate } from "../pick-date";
import { gallery, shot as shoot } from "./family";
import { asRole, type Role, school } from "./stack";

const today = new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Jakarta" }).format(new Date());
const main = (page: Page) => page.getByRole("main");
/** The open window, not the calendar that may still be closing beside it. */
const dialog = (page: Page) =>
  page.getByRole("dialog").filter({ has: page.getByRole("heading", { level: 2 }) });
const fits = async (page: Page) =>
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
  ).toBeLessThanOrEqual(0);

type Kind = {
  key: string;
  unit: () => string;
  operator: Role;
  principal: Role;
  grade: string;
  /** The form the wizard proposes, or the one the office picks instead of it. */
  preset: string;
  picks?: boolean;
  /** What the printed form must ask. */
  asks: string;
  born: string;
};

const kinds: Kind[] = [
  {
    key: "tk",
    unit: () => school().preschool,
    operator: "tk_operator",
    principal: "next_principal",
    grade: "TK A",
    preset: "TK atau RA",
    asks: "Nama panggilan",
    born: "04052021",
  },
  {
    key: "sd",
    unit: () => school().nextSchool,
    operator: "tk_operator",
    principal: "next_principal",
    grade: "Kelas 1",
    preset: "SD atau MI",
    asks: "Nama panggilan",
    born: "04052020",
  },
  {
    key: "smp",
    unit: () => school().units[1],
    operator: "operator",
    principal: "smp_principal",
    grade: "Kelas 7",
    preset: "SMP atau MTs",
    asks: "Prestasi",
    born: "04052014",
  },
  {
    key: "smk",
    unit: () => school().vocational,
    operator: "smk_operator",
    principal: "smk_principal",
    grade: "XI Otomotif",
    preset: "SMK",
    asks: "Pilihan jurusan pertama",
    born: "04052010",
  },
  {
    key: "pesantren",
    unit: () => school().pesantren,
    operator: "psn_operator",
    principal: "psn_principal",
    grade: "Wustha 1",
    preset: "Pesantren",
    asks: "Bersedia tinggal di asrama",
    born: "04052014",
  },
  {
    key: "pkbm",
    unit: () => school().course,
    operator: "lkp_operator",
    principal: "lkp_principal",
    grade: "Kelas 7",
    preset: "PKBM atau kursus",
    asks: "Ijazah terakhir",
    born: "04052009",
  },
  {
    key: "internasional",
    unit: () => school().international,
    operator: "spk_operator",
    principal: "spk_principal",
    grade: "Year 8 Maple",
    preset: "Sekolah internasional",
    picks: true,
    asks: "Level of English",
    born: "04052013",
  },
];

/** The words of the family's pages, which follow the language of the wave. */
const words = {
  id: {
    name: "Nama lengkap",
    girl: "Perempuan",
    born: "Tanggal lahir",
    relation: "Hubungan dengan anak",
    mother: "Ibu",
    phone: "Nomor HP",
    consent: /^Saya wali anak ini/,
    next: "Simpan dan lanjut",
    go: "Lanjutkan pendaftaran",
    there: "Sudah ada",
    photos: "Semua foto sudah diterima sekolah.",
    send: "Kirim pendaftaran",
    waiting: "Menunggu diperiksa sekolah",
    take: "Ambil kursi",
    taken: "Kursi sudah diambil",
    read: /^Baca /,
    agree: "Saya setuju",
    pupil: "Sudah menjadi murid",
  },
  en: {
    name: "Full name",
    girl: "Female",
    born: "Date of birth",
    relation: "Relationship to the child",
    mother: "Mother",
    phone: "Mobile phone",
    consent: /^I am the parent or guardian/,
    next: "Save and continue",
    go: "Continue the application",
    there: "Added",
    photos: "The school has every photo.",
    send: "Send the application",
    waiting: "Waiting for the school to check",
    take: "Take the place",
    taken: "The place is yours",
    read: /^Read /,
    agree: "I agree",
    pupil: "Now a pupil",
  },
};
type Words = (typeof words)["id" | "en"];

/** Everyday Indonesian words that have no place on a page a school set to English. */
const indonesian =
  /\b(dan|yang|atau|sekolah|dengan|untuk|foto|anak|wali|nama|belum|sudah|kirim|simpan|tanggal|langkah|kelas|dokumen|pendaftaran)\b/i;

type Own = {
  missing: string[];
  sections: {
    key: string;
    label: string;
    labelEn: string;
    needsAgreement?: boolean;
    fields: {
      key: string;
      kind: string;
      label: string;
      labelEn: string;
      choices: { key: string; label: string; labelEn: string }[];
    }[];
  }[];
  wave: { documents: string[]; laterDocuments: string[]; language?: "id" | "en" };
};

// AC-012 of spec 0059: seven kinds of schools, each from the wave its own usual form makes to a pupil in the master data.
for (const width of [360, 1280])
  for (const kind of kinds)
    test(`${kind.key}: a child goes from a wave to a pupil at ${width} px`, async ({ browser }) => {
      test.setTimeout(240_000);
      const { operator, principal, family, shot, close } = await people(browser, kind, width);
      const unit = kind.unit();
      const headers = { "X-Unit-ID": unit };
      const english = kind.picks;
      const say = words[english ? "en" : "id"];
      const wave = english ? `Intake ${width}` : `Penerimaan ${width}`;
      const child = `Kinan ${kind.key} ${width}`;

      // The office takes the usual form of its kind of school.
      await operator.goto(`/admissions/waves?unit=${unit}`);
      const id = await makeWave(operator, kind, wave, (name) => shot(operator, name));
      await shot(operator, "04-gelombang", true);
      await fits(operator);
      await paper(operator, `${kind.key}-${width}-kosong`, async (sheet) => {
        await expect(sheet).toContainText(kind.asks);
        if (english) expect(await wordsOf(sheet)).not.toMatch(indonesian);
      });

      // The principal opens it, and the school has a page for families.
      await principal.goto(new URL(operator.url()).pathname + new URL(operator.url()).search);
      await main(principal).getByRole("button", { name: "Buka pendaftaran" }).click();
      const sure = principal.getByRole("alertdialog");
      await sure.getByRole("button", { name: "Buka pendaftaran" }).click();
      await expect(main(principal).getByText("Dibuka", { exact: true }).first()).toBeVisible();
      const address = `${kind.key}-contoh-${width}`;
      const page = await operator.request.put("/api/v1/admission/portal", {
        headers,
        data: { address, published: true },
      });
      expect(page.status(), await page.text()).toBe(200);

      // A family fills the form in on a phone, one part at a time.
      await family.goto(`/daftar/${address}`);
      await expect(family.getByRole("textbox", { name: say.phone })).toBeVisible();
      const choice = family.getByRole("radio", { name: new RegExp(wave) });
      if (await choice.count()) await choice.click(); // a single wave needs no choice
      await firstStep(family, say, child, kind.born);
      await shot(family, "05-daftar", true);
      await fits(family);
      await family.getByRole("button", { name: say.next }).click();
      const code = (await family.getByText(/^[0-9A-Z]{4}(-[0-9A-Z]{4}){3}$/).textContent())!;
      await family.getByRole("link", { name: say.go }).click();
      const own = await answers(family, say, code, !!english, (name) => shot(family, name, true));
      await photos(family, say, own.wave.documents.length);
      await shot(family, "07-kirim", true);
      await family.getByRole("button", { name: say.send }).click();
      await expect(family.getByText(say.waiting)).toBeVisible();
      if (english) {
        expect(await wordsOf(main(family))).not.toMatch(indonesian);
        await expect(family.locator("html")).toHaveAttribute("lang", "en");
      }

      // The office saw the papers. Its steps and results have a journey of their own.
      await takeIn(operator, headers, id, own.wave.documents);
      await operator.reload();
      await main(operator)
        .getByRole("button", { name: new RegExp(child) })
        .first()
        .click();
      await expect(dialog(operator).getByText("Siap diputuskan")).toBeVisible();
      await paper(operator, `${kind.key}-${width}-terisi`, async (sheet) => {
        await expect(sheet).toContainText(child);
      });
      await shot(operator, "08-pendaftar");
      await operator.keyboard.press("Escape");
      await main(operator).getByRole("button", { name: "Ajukan keputusan" }).click();
      await dialog(operator).getByRole("button", { name: "Ajukan ke kepala sekolah" }).click();
      await expect(dialog(operator)).toHaveCount(0);
      await principal.reload();
      await main(principal).getByRole("button", { name: "Tinjau usulan" }).click();
      await principal.getByRole("button", { name: "Setujui" }).click();
      await expect(principal.getByRole("dialog")).toHaveCount(0);

      // The family takes the seat, agrees to what the school wrote and adds the later papers.
      await family.reload();
      await family.getByRole("button", { name: say.take }).click();
      await expect(family.getByText(say.taken)).toBeVisible();
      await shot(family, "09-daftar-ulang", true);
      const statements = family.getByRole("button", { name: say.read });
      for (let at = 0; at < (await statements.count()); at++) {
        await statements.nth(at).click();
        await family.getByRole("dialog").getByRole("button", { name: say.agree }).click();
        await expect(family.getByRole("dialog")).toHaveCount(0);
      }
      await photos(family, say, own.wave.laterDocuments.length);
      if (english) expect(await wordsOf(main(family))).not.toMatch(indonesian);
      await shot(family, "10-lengkap", true);
      await fits(family);
      if (kind.key === "tk" || english) await gallery(family, width, `${kind.key}-keluarga`, true);

      // The office makes the child a pupil, and the family reads so.
      await operator.reload();
      await main(operator).getByRole("button", { name: "Jadikan murid" }).click();
      await dialog(operator).getByRole("button", { name: "Jadikan 1 murid" }).click();
      await expect(dialog(operator)).toHaveCount(0);
      await family.reload();
      await expect(family.getByText(say.pupil)).toBeVisible();
      await operator.goto(`/people-data/students?unit=${unit}`);
      await main(operator).getByRole("textbox").first().fill(child);
      await expect(
        main(operator).getByText(child, { exact: true }).filter({ visible: true }).first(),
      ).toBeVisible();
      await shot(operator, "11-murid");
      await fits(operator);
      await close();
    });

// AC-002: the principal gives free seats of one track to another, and the wave tells who did it and why.
for (const width of [360, 1280])
  test(`seats move from one track to another at ${width} px`, async ({ browser }) => {
    const kind = kinds.find(({ key }) => key === "smp")!;
    const { operator, principal, shot, close } = await people(browser, kind, width);
    const headers = { "X-Unit-ID": kind.unit() };
    const name = `Jalur kursi ${width}`;
    const wave = async (track: string) => {
      const items = async (path: string) =>
        (
          (await (await operator.request.get(`/api/v1${path}?limit=20`, { headers })).json()) as {
            items: { id: string; status?: string }[];
          }
        ).items;
      const [years, grades] = [
        await items("/roster/school-years"),
        await items("/roster/grade-levels"),
      ];
      const made = await operator.request.post("/api/v1/admission/intakes", {
        headers: { ...headers, "Idempotency-Key": crypto.randomUUID() },
        data: {
          name,
          track,
          schoolYearId: years.find(({ status }) => status !== "closed")!.id,
          gradeLevelId: grades[0]!.id,
          opensOn: today,
          endsOn: today,
          seats: 10,
          order: "registered",
          documents: ["family_card"],
        },
      });
      expect(made.status(), await made.text()).toBe(201);
      const { id, version } = (await made.json()) as { id: string; version: number };
      const opened = await principal.request.post(`/api/v1/admission/intakes/${id}/open`, {
        headers: { ...headers, "If-Match": `"${version}"` },
      });
      expect(opened.status(), await opened.text()).toBe(200);
      return id;
    };
    const [zone, merit] = [await wave("Zonasi"), await wave("Prestasi")];
    await principal.goto(`/admissions/waves?unit=${kind.unit()}&gelombang=${zone}`);
    await main(principal).getByRole("button", { name: "Pindahkan kursi" }).click();
    const form = dialog(principal);
    await form.getByRole("textbox", { name: "Jumlah kursi yang dipindahkan" }).fill("10");
    await form.getByRole("textbox", { name: "Alasan" }).fill("Peminat zonasi sedikit");
    await form.getByRole("button", { name: "Pindahkan kursi" }).click();
    await expect(form).toContainText("Paling banyak 9 kursi.");
    await form.getByRole("textbox", { name: "Jumlah kursi yang dipindahkan" }).fill("4");
    await shot(principal, "kursi-1-pindah");
    await form.getByRole("button", { name: "Pindahkan kursi" }).click();
    await expect(form).toHaveCount(0);
    await expect(main(principal).getByText("dari 6", { exact: true })).toBeVisible();
    await expect(main(principal).getByText("Peminat zonasi sedikit")).toBeVisible();
    await shot(principal, "kursi-2-jalur-asal", true);
    await gallery(principal, width, "kursi");
    await principal.goto(`/admissions/waves?unit=${kind.unit()}&gelombang=${merit}`);
    await expect(main(principal).getByText("dari 14", { exact: true })).toBeVisible();
    await expect(main(principal).getByText(/Hadi Kepala SMP/)).toBeVisible();
    await shot(principal, "kursi-3-jalur-tujuan", true);
    await fits(principal);

    // The office reads the history, and only the principal moves seats.
    await operator.goto(`/admissions/waves?unit=${kind.unit()}&gelombang=${merit}`);
    await expect(main(operator).getByText("Peminat zonasi sedikit")).toBeVisible();
    await expect(main(operator).getByRole("button", { name: "Pindahkan kursi" })).toHaveCount(0);
    await close();
  });

async function people(browser: Browser, kind: Kind, width: number) {
  const [operator, principal, family] = await Promise.all([
    asRole(browser, kind.operator, { width }),
    asRole(browser, kind.principal, { width }),
    asRole(browser, "visitor", { width }),
  ]);
  const all = [operator, principal, family];
  for (const page of all) page.setDefaultTimeout(15_000);
  return {
    operator,
    principal,
    family,
    shot: (page: Page, name: string, fullPage = false) =>
      shoot(page, kind.key, width, name, fullPage),
    close: async () => {
      for (const page of all) await page.context().close();
    },
  };
}

/** Leads the wizard from the grade to the wave and returns its ID. */
async function makeWave(
  page: Page,
  kind: Kind,
  name: string,
  shot: (name: string) => Promise<void>,
) {
  const form = dialog(page);
  const next = form.getByRole("button", { name: "Lanjut" });
  await main(page)
    .getByRole("button", { name: "Buat gelombang" })
    .filter({ visible: true })
    .first()
    .click();
  await form.getByRole("textbox", { name: "Nama gelombang" }).fill(name);
  await form.getByRole("combobox", { name: "Masuk ke kelas" }).press("Enter");
  await page.getByRole("option", { name: kind.grade, exact: true }).press("Enter");
  await shot("01-kelas");
  await next.click();
  const start = form.getByRole("combobox", { name: "Mulai dari" });
  if (kind.picks) {
    await start.press("Enter");
    await page.getByRole("option", { name: kind.preset, exact: true }).press("Enter");
    await expect(form.getByRole("combobox", { name: /^Bahasa halaman/ })).toContainText("Inggris");
  }
  await expect(start).toContainText(kind.preset);
  if (kind.key === "smk") {
    // Only the school knows its own programmes.
    await next.click();
    await expect(form.getByRole("alert")).toContainText("Tulis minimal 2 pilihan");
    await form.getByRole("button", { name: /^Pertanyaan buatan sekolah/ }).click();
    for (const at of [0, 1])
      await form
        .getByRole("textbox", { name: "Pilihan jawaban" })
        .nth(at)
        .fill("Otomotif\nTata Boga");
  }
  await shot("02-formulir");
  await next.click();
  await pickDate(form, "Hari pertama", today);
  await pickDate(form, "Hari terakhir", today);
  await form.getByRole("textbox", { name: "Jumlah kursi" }).fill("3");
  await shot("03-kursi");
  await next.click();
  await form.getByRole("button", { name: "Simpan gelombang" }).click();
  await expect(form).toHaveCount(0);
  await page.waitForURL(/gelombang=/);
  return new URL(page.url()).searchParams.get("gelombang")!;
}

async function firstStep(page: Page, say: Words, child: string, born: string) {
  await page.getByRole("textbox", { name: say.name }).first().fill(child);
  await page.getByRole("radio", { name: say.girl }).click();
  await page.getByRole("textbox", { name: say.born }).pressSequentially(born);
  await page.getByRole("textbox", { name: say.name }).last().fill("Sari Contoh");
  await page.getByRole("combobox", { name: say.relation }).press("Enter");
  await page.getByRole("option", { name: say.mother, exact: true }).press("Enter");
  await page.getByRole("textbox", { name: say.phone }).fill("0812 0000 5678");
  await page.getByRole("checkbox", { name: say.consent }).click();
}

/** Fills in what the school requires, part by part, and returns the application as the family reads it. */
async function answers(
  page: Page,
  say: Words,
  code: string,
  english: boolean,
  shot: (name: string) => Promise<void>,
) {
  const answer = await page.request.get("/api/v1/admission/own-application", {
    headers: { "X-Application-Code": code },
  });
  expect(answer.status(), await answer.text()).toBe(200);
  const own = (await answer.json()) as Own;
  const label = (of: { label: string; labelEn: string }) => (english ? of.labelEn : of.label);
  for (const part of own.sections) {
    const step = page.getByRole("region", { name: label(part), exact: true });
    await expect(step).toBeVisible();
    for (const field of part.fields) {
      if (!own.missing.includes(`${part.key}.${field.key}`)) continue;
      if (field.kind === "choice") {
        await step.getByRole("combobox", { name: label(field), exact: true }).press("Enter");
        await page
          .getByRole("option", { name: label(field.choices[0]!), exact: true })
          .press("Enter");
      } else await step.getByRole("textbox", { name: label(field), exact: true }).fill("Contoh");
    }
    if (part.needsAgreement) await step.getByRole("checkbox").click();
    await shot(`06-${part.key}`);
    await fits(page);
    if (english) expect(await wordsOf(main(page))).not.toMatch(indonesian);
    await step.getByRole("button", { name: say.next }).click();
  }
  return own;
}

/** One photo for each paper on the page. */
async function photos(page: Page, say: Words, count: number) {
  const papers = page.locator('input[type="file"]');
  await expect(papers).toHaveCount(count);
  if (!count) return;
  for (let at = 0; at < count; at++) {
    await papers.nth(at).setInputFiles({
      name: "berkas.png",
      mimeType: "image/png",
      buffer: await page.screenshot(),
    });
    await expect(page.getByText(say.there, { exact: true })).toHaveCount(at + 1);
  }
  await expect(page.getByText(say.photos)).toBeVisible();
}

/** The office takes the form in with the originals in hand and lets the child skip each step. */
async function takeIn(
  page: Page,
  headers: Record<string, string>,
  wave: string,
  documentsSeen: string[],
) {
  type Row = { id: string; version: number; steps: { kind: string }[] };
  const path = "/api/v1/admission";
  const list = async (kind: string) =>
    (
      (await (await page.request.get(`${path}/intakes/${wave}/${kind}`, { headers })).json()) as {
        items: Row[];
      }
    ).items;
  const [sent] = await list("submissions");
  const taken = await page.request.post(`${path}/submissions/${sent!.id}/take`, {
    headers: { ...headers, "If-Match": `"${sent!.version}"` },
    data: { documentsSeen },
  });
  expect(taken.status(), await taken.text()).toBe(200);
  const [{ id } = { id: "" }] = await list("applications");
  const read = await page.request.get(`${path}/applications/${id}`, { headers });
  let row = (await read.json()) as Row;
  for (const { kind } of row.steps) {
    const waived = await page.request.post(`${path}/applications/${id}/results/${kind}/waive`, {
      headers: { ...headers, "If-Match": `"${row.version}"` },
      data: { reason: "Sudah bertemu kepala sekolah" },
    });
    expect(waived.status(), await waived.text()).toBe(200);
    row = (await waived.json()) as Row;
  }
}

/** Prints the sheet the page offers, empty or filled in, and keeps the PDF of it. */
async function paper(
  page: Page,
  name: string,
  check: (sheet: ReturnType<Page["locator"]>) => Promise<void>,
) {
  await page.evaluate(() => {
    window.print = () => undefined;
  });
  await page
    .getByRole("button", { name: /^Cetak formulir/ })
    .last()
    .click();
  const sheet = page.locator(".doc-print .doc-sheet");
  await expect(sheet).toBeAttached();
  await check(sheet);
  if (process.env.CDK_LIVE_SHOTS && name.includes("1280"))
    await page.pdf({
      path: `${process.env.CDK_LIVE_SHOTS}/formulir-${name}.pdf`,
      preferCSSPageSize: true,
    });
  await page.evaluate(() => window.dispatchEvent(new Event("afterprint")));
  await expect(page.locator(".doc-print")).toHaveCount(0);
}

const wordsOf = (part: ReturnType<Page["locator"]>) =>
  part.evaluate((node) => node.textContent ?? "");
