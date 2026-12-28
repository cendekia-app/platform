import type { VisitedSite } from "@cendekia/api-client/communication";
import { describe, expect, it } from "vitest";

import { filesOf } from "./pages";

const school: VisitedSite = {
  address: "mts-contoh",
  name: "MTs Contoh",
  tagline: "",
  foundationName: "Yayasan Contoh",
  level: "mts",
  schoolNumber: "10000001",
  location: ["Jl. Contoh 1", "Kota Contoh"],
  phone: "(021) 000-0001",
  email: "tu@contoh.example",
  pages: [
    {
      slug: "pendaftaran",
      title: "Pendaftaran",
      body: "## Syarat\n- Akta <b>kelahiran</b>\n- Rapor\n\nBuka https://contoh.example/daftar. Bukan javascript:alert(1) atau http://contoh.example",
      publishedAt: "2026-12-20T02:00:00Z",
    },
  ],
  news: Array.from({ length: 40 }, (_, n) => ({
    id: `berita-${n}`,
    title: `Kegiatan ke-${n}`,
    body: "<script>alert(1)</script> ".repeat(40),
    publishedAt: "2026-12-20T18:00:00Z",
  })),
  photos: [{ id: "foto-1", caption: '" onerror="x', width: 1600, height: 1200 }],
  schools: [{ address: "ra-contoh", name: "RA Contoh" }],
};
const bare: VisitedSite = {
  ...school,
  foundationName: "",
  schoolNumber: "",
  location: [],
  phone: "",
  email: "",
  pages: [],
  news: [],
  photos: [],
  schools: [],
};

describe("filesOf", () => {
  const files = filesOf(school);
  const html = [...files].filter(([name]) => name.endsWith(".html"));

  it("writes one page for each page and news item, and one for the list of each kind", () => {
    expect(files.has("index.html")).toBe(true);
    expect(files.has("pendaftaran/index.html")).toBe(true);
    expect(files.has("berita/index.html")).toBe(true);
    expect(files.has("berita/berita-39/index.html")).toBe(true);
    expect(files.has("galeri/index.html")).toBe(true);
    expect(html).toHaveLength(44);
  });

  it("holds no script, and shows markup from the school as text", () => {
    for (const [, text] of html) expect(text).not.toMatch(/<script|<b>|\son\w+="/i);
    expect(files.get("berita/berita-0/index.html")).toContain("&lt;script&gt;");
  });

  it("links only to https addresses, and leaves the full stop out", () => {
    const page = files.get("pendaftaran/index.html") ?? "";
    expect(page).toContain('href="https://contoh.example/daftar"');
    expect(page).not.toMatch(/href="(javascript|http):/);
  });

  it("stays under 100 KB for every page", () => {
    for (const [, text] of html) expect(Buffer.byteLength(text)).toBeLessThan(100_000);
  });

  it("says the day as it was in Indonesia", () => {
    expect(files.get("berita/berita-0/index.html")).toContain("21 Desember 2026");
  });

  it("finds every page it links to", () => {
    for (const [name, text] of html)
      for (const [, href = ""] of text.matchAll(/href="([^"#][^":]*)"/g)) {
        const path = new URL(href, `https://x.example/${school.address}/${name}`).pathname;
        // The other school has a site of its own; the build adds the font and the photos.
        if (path === "/ra-contoh/" || /\.(woff2|jpg)$/.test(path)) continue;
        const inside = path.replace(`/${school.address}/`, "");
        expect(files.has(inside.replace(/(^|\/)$/, "$1index.html")), `${name}: ${href}`).toBe(true);
      }
  });

  it("leaves out what a school has not filled in", () => {
    const home = filesOf(bare).get("index.html") ?? "";
    expect(home).toContain("MTs Contoh");
    expect(home).not.toMatch(/<nav|<section|<img|#kontak|board-owner|board-facts/);
  });
});
