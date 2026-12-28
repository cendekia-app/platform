import type { SitePage } from "@cendekia/api-client/communication";
import { m } from "@cendekia/i18n/messages";

/** What sites of schools usually tell (spec 0072 UX-001), in the order a visitor reads them. */
const usual: { slug: string; title: () => string; hint: () => string }[] = [
  { slug: "profil", title: m.web_profil, hint: m.web_profil_hint },
  { slug: "visi-misi", title: m.web_visi_misi, hint: m.web_visi_misi_hint },
  { slug: "sambutan", title: m.web_sambutan, hint: m.web_sambutan_hint },
  { slug: "kurikulum", title: m.web_kurikulum, hint: m.web_kurikulum_hint },
  { slug: "fasilitas", title: m.web_fasilitas, hint: m.web_fasilitas_hint },
  { slug: "ekstrakurikuler", title: m.web_ekstrakurikuler, hint: m.web_ekstrakurikuler_hint },
  { slug: "prestasi", title: m.web_prestasi, hint: m.web_prestasi_hint },
  { slug: "jam-sekolah", title: m.web_jam_sekolah, hint: m.web_jam_sekolah_hint },
  { slug: "biaya", title: m.web_biaya, hint: m.web_biaya_hint },
  { slug: "pendaftaran", title: m.web_pendaftaran, hint: m.web_pendaftaran_hint },
  { slug: "pengaduan", title: m.web_pengaduan, hint: m.web_pengaduan_hint },
];

/** A page the school wrote, or one that it could write. */
export type PageLine = {
  slug: string;
  title: string;
  place: number;
  hint?: string;
  page?: SitePage;
};

/** The written pages in their order, then the usual ones nobody has written yet. */
export function pageLines(pages: readonly SitePage[]): PageLine[] {
  const blanks = usual.map(({ slug, title, hint }, index) => ({
    slug,
    title: title(),
    hint: hint(),
    place: (index + 1) * 10,
  }));
  return [
    ...pages.map((page) => ({ slug: page.slug, title: page.title, place: page.place, page })),
    ...blanks.filter(({ slug }) => !pages.some((page) => page.slug === slug)),
  ];
}

/** A page of the school's own, after every other one. */
export const ownPage = (pages: readonly SitePage[]): PageLine => ({
  slug: "",
  title: "",
  place: Math.min(1000, Math.max(usual.length * 10, ...pages.map(({ place }) => place)) + 10),
});

/** The last part of a page's address, made from its title: "Jam Sekolah" becomes "jam-sekolah". */
export const slugOf = (title: string) =>
  title
    .normalize("NFD")
    .toLowerCase()
    .replace(/[\u0300-\u036f'’]/g, "")
    .replace(/[^a-z0-9]+/g, "-")
    .slice(0, 40)
    .replace(/^-+|-+$/g, "");

/** Addresses the site itself uses. */
const reserved = new Set(["berita", "galeri"]);

/** Why a new page cannot have this title, in words the person can act on. */
export function titleProblem(slug: string, pages: readonly SitePage[]) {
  if (!slug) return m.web_page_name_plain();
  if (reserved.has(slug) || pages.some((page) => page.slug === slug))
    return m.web_page_name_taken();
  return undefined;
}
