import { execFileSync } from "node:child_process";
import { existsSync, mkdtempSync, readFileSync } from "node:fs";
import { createServer, type Server } from "node:http";
import type { AddressInfo } from "node:net";
import { tmpdir } from "node:os";
import { join } from "node:path";

import { type Browser, expect, type Page, test } from "@playwright/test";
import axe from "axe-core";

import { recordConsent, shot as shoot } from "./family";
import { asRole, type Role, school } from "./stack";

// AC-006 and AC-007 of spec 0072: the operator prepares, the principal publishes and a visitor reads the built site. A
// child's name and face go out only with the consent of the guardian, and leave when it ends.
const journeys = [
  {
    width: 360,
    office: "ktn_operator",
    head: "ktn_principal",
    unit: "canteen",
    group: "VII Khadijah",
    address: "mts-contoh-amanah",
    name: "MTs Contoh Amanah",
  },
  {
    width: 1280,
    office: "kop_operator",
    head: "kop_principal",
    unit: "coop",
    group: "VII Ibnu Sina",
    address: "smp-contoh-bersama",
    name: "SMP Contoh Bersama",
  },
] as const;

const site = join(import.meta.dirname, "../../../site");
const purpose = "Nama dan foto di situs sekolah";
const main = (page: Page) => page.getByRole("main");
const button = (page: Page, name: string | RegExp) => main(page).getByRole("button", { name });
const tab = (page: Page, name: string) => main(page).getByRole("tab", { name, exact: true });
const sheet = (page: Page) => page.getByRole("dialog").last();
const agree = (page: Page, name: string) =>
  page.getByRole("alertdialog").getByRole("button", { name, exact: true }).click();
const done = (page: Page, text: string | RegExp) =>
  expect(page.getByText(text).first()).toBeVisible();

/** What the office would bring from its old brochure. */
const pages = (child: string) => ({
  "visi-misi": [
    "Visi dan misi",
    "## Visi\nMurid yang jujur, mandiri, dan senang belajar.\n\n## Misi\n- Membaca setiap pagi\n- Belajar lewat proyek\n- Merawat lingkungan sekolah",
  ],
  pendaftaran: [
    "Pendaftaran",
    "Pendaftaran murid baru dibuka 5 Januari sampai 28 Februari.\n\n## Syarat\n- Akta kelahiran\n- Kartu keluarga\n- Rapor terakhir\n\nFormulir ada di https://contoh.example/daftar. Tulisan seperti <script>alert(1)</script> tetap tulisan.",
  ],
  "jam-sekolah": [
    "Jam sekolah",
    "Senin sampai Kamis 07.00 sampai 14.30.\nJumat 07.00 sampai 11.00.",
  ],
  ekstrakurikuler: [
    "Ekstrakurikuler",
    "Semua kegiatan berlangsung di sekolah.\n\n- Pramuka, Jumat sore\n- Tahsin, Selasa\n- Panahan, Sabtu pagi\n- Robotika, Rabu",
  ],
  prestasi: ["Prestasi", `${child} meraih juara pertama lomba pidato tingkat kota.`],
});

/** Drawn, so that no real child or school is on it. */
async function picture(browser: Browser, sky: string, wall: string) {
  const page = await browser.newPage({ viewport: { width: 1600, height: 1000 } });
  const windows = Array.from(
    { length: 14 },
    (_, n) =>
      `<rect x="${230 + (n % 7) * 170}" y="${430 + Math.floor(n / 7) * 170}" width="95" height="100" fill="#dfeaf2" stroke="#5b4a3c" stroke-width="8"/>`,
  ).join("");
  await page.setContent(
    `<body style="margin:0"><svg width="1600" height="1000"><rect width="1600" height="1000" fill="${sky}"/><circle cx="1350" cy="150" r="60" fill="#fff6d8"/><path d="M0 700 Q400 520 900 690 T1600 640 V1000 H0Z" fill="#7c9a6d"/><path d="M130 400 L800 220 L1470 400Z" fill="#8c4a34"/><rect x="180" y="395" width="1240" height="380" fill="${wall}"/>${windows}<rect x="0" y="775" width="1600" height="225" fill="#c9b79c"/><rect x="1500" y="250" width="8" height="530" fill="#777"/><rect x="1508" y="255" width="80" height="26" fill="#c8202b"/><rect x="1508" y="281" width="80" height="26" fill="#fff"/></svg>`,
  );
  const buffer = await page.screenshot({ type: "jpeg", quality: 85 });
  await page.close();
  return { name: "foto.jpg", mimeType: "image/jpeg", buffer };
}

/** Serves a folder the way a static host does. */
async function host(folder: string) {
  const types: Record<string, string> = {
    html: "text/html; charset=utf-8",
    css: "text/css",
    svg: "image/svg+xml",
    jpg: "image/jpeg",
    woff2: "font/woff2",
  };
  const server = createServer((request, response) => {
    const { pathname } = new URL(request.url ?? "/", "http://x");
    const file = join(folder, pathname.endsWith("/") ? `${pathname}index.html` : pathname);
    if (!existsSync(file)) return response.writeHead(404).end();
    return response
      .writeHead(200, { "Content-Type": types[file.split(".").pop() ?? ""] ?? "text/plain" })
      .end(readFileSync(file));
  });
  await new Promise<void>((resolve) => server.listen(0, "127.0.0.1", resolve));
  return { server, origin: `http://127.0.0.1:${(server.address() as AddressInfo).port}` };
}

/** Finds what WCAG 2.2 AA forbids and a machine can see. */
async function accessible(page: Page) {
  await page.addScriptTag({ content: axe.source });
  const problems = await page.evaluate(async () => {
    const { violations } = await (window as unknown as { axe: typeof axe }).axe.run({
      runOnly: ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa", "best-practice"],
    });
    return violations.map(({ id, nodes }) => `${id}: ${JSON.stringify(nodes).slice(0, 400)}`);
  });
  expect(problems, page.url()).toEqual([]);
}

test.beforeAll(() => {
  execFileSync("pnpm", ["exec", "vite", "build"], { cwd: site, stdio: "ignore" });
});

for (const { width, office, head, unit: key, group, address, name } of journeys) {
  const shot = (page: Page, title: string, fullPage = false) =>
    shoot(page, "situs", width, title, fullPage);
  test(`a family reads the site of ${address} at ${width} px`, async ({ browser }) => {
    test.setTimeout(300_000);
    const { [key]: unit, students } = school();
    const child = students[group]![0]!.name;
    const headers = { "X-Unit-ID": unit };
    const api = "/api/v1/communication";
    const as = async (role: Role) => {
      const page = await asRole(browser, role, { width });
      page.setDefaultTimeout(15_000);
      return page;
    };
    const path = `/publishing/website?unit=${unit}`;

    // The office picks an address and writes the first page.
    const operator = await as(office);
    await operator.goto(path);
    await shot(operator, "01-belum-ada");
    await button(operator, "Buat situs").click();
    await sheet(operator).getByLabel("Alamat").fill(address);
    await sheet(operator)
      .getByLabel("Kalimat di bawah nama sekolah")
      .fill("Belajar, beradab, berprestasi");
    await shot(operator, "02-alamat");
    await sheet(operator).getByRole("button", { name: "Buat situs" }).click();
    await done(operator, "Alamat situs tersimpan");
    await button(operator, /^Profil/).click();
    await sheet(operator)
      .getByLabel("Isi", { exact: true })
      .fill(
        "Sekolah ini berdiri tahun 1998 dan punya 12 kelas.\n\n## Akreditasi\nAkreditasi A sejak 2019.",
      );
    await shot(operator, "03-tulis");
    await sheet(operator).getByRole("button", { name: "Simpan draf" }).click();
    await done(operator, "Draf tersimpan");
    await expect(sheet(operator).getByRole("button", { name: "Tampilkan" })).toHaveCount(0);
    await shot(operator, "04-draf");
    await operator.keyboard.press("Escape");
    let place = 2;
    for (const [slug, [title, body]] of Object.entries(pages(child))) {
      const saved = await operator.request.put(`${api}/site/pages/${slug}`, {
        headers,
        data: { title, body, place: place++ },
      });
      expect(saved.ok(), await saved.text()).toBe(true);
    }

    // One photo shows a child, one shows nobody.
    await operator.reload();
    await tab(operator, "Foto").click();
    await button(operator, "Tambah foto").click();
    const form = sheet(operator);
    await form
      .locator("input[type=file]")
      .setInputFiles(await picture(browser, "#cfe3ee", "#f4ead6"));
    await form.getByLabel("Keterangan").fill("Lomba pidato di aula");
    await form.getByRole("searchbox", { name: "Murid yang bisa dikenali" }).fill(child);
    await form.getByRole("button", { name: new RegExp(`^${child}`) }).click();
    await shot(operator, "05-foto");
    await form.getByRole("button", { name: "Simpan foto" }).click();
    await done(operator, /Foto tersimpan/);
    for (const [caption, sky, wall] of [
      ["Gedung sekolah pagi hari", "#bfd9ea", "#f1e4cc"],
      ["Halaman depan setelah upacara", "#e8dcc5", "#e9efe2"],
      ["Ruang kelas baru", "#d5e6dd", "#f3ddd0"],
    ] as const) {
      const { buffer } = await picture(browser, sky, wall);
      const added = await operator.request.post(`${api}/site/photos`, {
        headers,
        data: { data: buffer.toString("base64"), caption, children: [], nobody: true },
      });
      expect(added.ok(), await added.text()).toBe(true);
    }

    // The principal shows the pages. The name of the child stops one until the guardian agrees.
    const principal = await as(head);
    await principal.goto(path);
    await button(principal, /^Profil/).click();
    await sheet(principal).getByRole("button", { name: "Tampilkan" }).click();
    await shot(principal, "06-tampilkan");
    await agree(principal, "Tampilkan");
    await done(principal, "Profil tampil di situs");
    await principal.keyboard.press("Escape");
    await button(principal, /^Prestasi/).click();
    await sheet(principal).getByRole("button", { name: "Tampilkan" }).click();
    await agree(principal, "Tampilkan");
    await done(principal, new RegExp(`Wali ${child} belum menyetujui`));
    await shot(principal, "07-belum-setuju");
    await operator.goto(`/integration/privacy?unit=${unit}`);
    await recordConsent(operator, child, purpose);
    await agree(principal, "Tampilkan");
    await done(principal, "Prestasi tampil di situs");
    await principal.keyboard.press("Escape");
    const drafts = (await (await principal.request.get(`${api}/site`, { headers })).json()) as {
      pages: { slug: string; pageId: string; version: number }[];
    };
    for (const slug of ["visi-misi", "pendaftaran", "jam-sekolah", "ekstrakurikuler"]) {
      const draft = drafts.pages.find((page) => page.slug === slug);
      const shown = await principal.request.post(`${api}/site/pages/${slug}/state`, {
        headers,
        data: { state: "live", pageId: draft?.pageId, version: draft?.version },
      });
      expect(shown.ok(), await shown.text()).toBe(true);
    }

    // News is an announcement for the whole school that the principal picks.
    for (const [title, body] of [
      [
        "Pembagian rapor semester satu",
        "Rapor dibagikan hari Sabtu mulai pukul 08.00 di kelas masing-masing.",
      ],
      ["Pentas seni akhir tahun", "Semua keluarga diundang ke pentas seni di halaman sekolah."],
      [
        "Pendaftaran murid baru dibuka",
        "Keluarga bisa mendaftar lewat situs atau datang ke kantor tata usaha.",
      ],
      ["Kerja bakti bersama warga", "Murid dan warga membersihkan saluran air di depan sekolah."],
    ]) {
      const made = await principal.request.post(`${api}/announcements`, {
        headers: { ...headers, "Idempotency-Key": crypto.randomUUID() },
        data: { title, body, audience: "school" },
      });
      const { id, version } = (await made.json()) as { id: string; version: number };
      const out = await principal.request.post(`${api}/announcements/${id}/publish`, {
        headers: { ...headers, "If-Match": `"${version}"` },
      });
      expect(out.ok(), await out.text()).toBe(true);
      if (title === "Pentas seni akhir tahun") continue;
      const put = await principal.request.put(`${api}/site/news/${id}`, {
        headers,
        data: { on: true },
      });
      expect(put.ok(), await put.text()).toBe(true);
    }
    await principal.reload();
    await tab(principal, "Berita").click();
    await button(principal, "Tampilkan Pentas seni akhir tahun").click();
    await agree(principal, "Tampilkan");
    await done(principal, "Pentas seni akhir tahun tampil di situs");
    await shot(principal, "08-berita");
    await tab(principal, "Foto").click();
    for (const caption of [
      "Gedung sekolah pagi hari",
      "Lomba pidato di aula",
      "Halaman depan setelah upacara",
      "Ruang kelas baru",
    ]) {
      await button(principal, `Tampilkan ${caption}`).click();
      await agree(principal, "Tampilkan");
      await done(principal, `${caption} tampil di situs`);
    }
    await shot(principal, "09-foto", true);

    // Until the principal opens it, the site is not there.
    const out = mkdtempSync(join(tmpdir(), "situs-"));
    const visitor = await as("visitor");
    await visitor.goto("/", { waitUntil: "commit" });
    const origin = new URL(visitor.url()).origin;
    const build = () =>
      execFileSync("node", ["dist/build.js", origin, out, address], {
        cwd: site,
        encoding: "utf8",
      });
    expect(build()).toContain("removed");
    await button(principal, "Buka situs").click();
    await shot(principal, "10-buka");
    await agree(principal, "Buka situs");
    await done(principal, "Situs dibuka untuk umum");
    expect(build()).toContain("written");

    // The visitor needs no script.
    const { server, origin: home } = await host(out);
    try {
      await visit(browser, home, address, width, name, child, shot);

      // The guardian takes the consent back: the page and the photo are gone from the next build.
      const row = main(operator).getByRole("listitem").filter({ hasText: purpose }).first();
      await row.getByRole("button").click();
      await sheet(operator).getByRole("radio", { name: "Disaksikan langsung" }).click();
      await sheet(operator).getByRole("button", { name: "Cabut persetujuan" }).click();
      await expect(row).toContainText("Dicabut");
      expect(build()).toContain("written");
      const reader = await browser.newPage();
      await reader.goto(`${home}/${address}/`);
      await expect(reader.getByText("Lomba pidato di aula")).toHaveCount(0);
      expect((await reader.request.get(`${home}/${address}/prestasi/`)).status()).toBe(404);
      await reader.close();

      // Closed, nothing is left of it.
      await button(principal, "Tutup situs").click();
      await agree(principal, "Tutup situs");
      await done(principal, "Situs ditutup");
      expect(build()).toContain("removed");
      expect(existsSync(join(out, address))).toBe(false);
    } finally {
      await close(server);
    }
    for (const page of [operator, principal]) {
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
      await page.context().close();
    }
    await visitor.context().close();
  });
}

const close = (server: Server) => new Promise((resolve) => server.close(resolve));

async function visit(
  browser: Browser,
  home: string,
  address: string,
  width: number,
  name: string,
  child: string,
  shot: (page: Page, title: string, fullPage?: boolean) => Promise<void>,
) {
  const start = `${home}/${address}/`;
  const plain = await browser.newContext({
    viewport: { width, height: 780 },
    javaScriptEnabled: false,
  });
  const page = await plain.newPage();
  await page.goto(start);
  await expect(page.getByRole("heading", { level: 1 })).toContainText(name);
  expect(await page.locator("script").count()).toBe(0);
  await shot(page, "11-situs");
  await shot(page, "12-situs-penuh", true);
  const menu = page.getByRole("navigation");
  if (width < 960) await menu.getByText("Menu").click();
  await shot(page, "13-menu");
  await menu.getByRole("link", { name: "Pendaftaran" }).filter({ visible: true }).click();
  await expect(page.getByRole("heading", { name: "Pendaftaran", level: 1 })).toBeVisible();
  await expect(page.getByText("<script>alert(1)</script>")).toBeVisible();
  await expect(page.getByRole("link", { name: "contoh.example/daftar" })).toBeVisible();
  await shot(page, "14-pendaftaran", true);
  await page.goto(`${start}prestasi/`);
  await expect(main(page)).toContainText(child);
  await page.goto(`${start}berita/`);
  await main(page).getByRole("link", { name: "Pentas seni akhir tahun" }).first().click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Pentas seni akhir tahun");
  await page.goto(`${start}galeri/`);
  await shot(page, "15-galeri", true);
  await plain.close();

  // Every kind of page at every width, checked by axe. The site allows no script, so axe needs a way around that.
  const checked = await browser.newContext({ bypassCSP: true });
  const wide = await checked.newPage();
  for (const [at, where] of ["", "pendaftaran/", "berita/", "galeri/"].entries())
    for (const size of [320, 390, 768, 1024, 1440]) {
      await wide.setViewportSize({ width: size, height: 800 });
      await wide.goto(start + where);
      expect(await wide.evaluate(() => document.documentElement.scrollWidth)).toBe(size);
      if (size === 320 || size === 1440) await accessible(wide);
      const dir = process.env.CDK_LIVE_SHOTS;
      if (dir && width === 1280)
        await wide.screenshot({ path: `${dir}/situs-${at}-${size}.png`, fullPage: true });
    }
  await checked.close();
}
