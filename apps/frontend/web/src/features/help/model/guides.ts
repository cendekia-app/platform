import type { FileRoutesByTo } from "~/app/route-tree.gen";
import { docsSite } from "~/lib/docs-site";

/** The pages of the docs site the app links to, as its sitemap spells them (read 2026-12-29). */
export const docsPaths = [
  "/",
  "/administrasi/akses-dukungan",
  "/administrasi/aturan-sekolah",
  "/administrasi/log-aktivitas",
  "/administrasi/pengguna",
  "/administrasi/penomoran",
  "/data-induk/impor",
  "/data-induk/kelengkapan",
  "/data-induk/murid-dan-wali",
  "/data-induk/rombel",
  "/mulai/kotak-tugas",
  "/peran/bendahara",
  "/peran/kepala-sekolah",
  "/peran/operator",
  "/peran/teller",
  "/peran/wali-kelas",
  "/peran/yayasan",
  "/tabungan/kas/serah-terima",
  "/tabungan/kas/tutup-kas",
  "/tabungan/pengawasan/laporan",
  "/tabungan/pengawasan/rekonsiliasi",
  "/tabungan/rekening-kartu/kartu",
  "/tabungan/rekening-kartu/rekening",
  "/tabungan/setoran/kelas",
  "/tabungan/setoran/meja",
  "/tabungan/uang-keluar/keperluan",
  "/tabungan/uang-keluar/penarikan",
  "/tabungan/uang-keluar/pencairan",
  "/tabungan/uang-keluar/potongan",
] as const;
type DocsPath = (typeof docsPaths)[number];

/** The guide of a page of the app. A page without one is left out, so no link promises a guide that is not there. */
export const pageGuides: Partial<Record<keyof FileRoutesByTo, DocsPath>> = {
  "/tasks": "/mulai/kotak-tugas",
  "/finance/savings": "/tabungan/setoran/kelas",
  "/teller-desk/deposit": "/tabungan/setoran/meja",
  "/teller-desk/handover": "/tabungan/kas/serah-terima",
  "/class-savings/recap": "/tabungan/pengawasan/laporan",
  "/savings/accounts": "/tabungan/rekening-kartu/rekening",
  "/savings/handovers": "/tabungan/kas/serah-terima",
  "/savings/closing": "/tabungan/kas/tutup-kas",
  "/savings/withdrawals": "/tabungan/uang-keluar/penarikan",
  "/savings/deductions": "/tabungan/uang-keluar/potongan",
  "/savings/purposes": "/tabungan/uang-keluar/keperluan",
  "/savings/purpose-payments": "/tabungan/uang-keluar/keperluan",
  "/savings/payouts": "/tabungan/uang-keluar/pencairan",
  "/bookkeeping/reports": "/tabungan/pengawasan/laporan",
  "/bookkeeping/weekly": "/tabungan/pengawasan/laporan",
  "/bookkeeping/reconciliation": "/tabungan/pengawasan/rekonsiliasi",
  "/people-data/students": "/data-induk/murid-dan-wali",
  "/people-data/guardians": "/data-induk/murid-dan-wali",
  "/people-data/staff": "/data-induk/murid-dan-wali",
  "/people-data/cards": "/tabungan/rekening-kartu/kartu",
  "/data-quality/transfers": "/data-induk/murid-dan-wali",
  "/data-quality/import": "/data-induk/impor",
  "/data-quality/readiness": "/data-induk/kelengkapan",
  "/institution/periods": "/data-induk/rombel",
  "/institution/structure": "/data-induk/rombel",
  "/access/users": "/administrasi/pengguna",
  "/access/support": "/administrasi/akses-dukungan",
  "/access/audit": "/administrasi/log-aktivitas",
  "/configuration/policies": "/administrasi/aturan-sekolah",
  "/configuration/numbering": "/administrasi/penomoran",
};

/** The guide to the work of a role. The docs site has none for a subject teacher. */
const roleGuides: Record<string, DocsPath> = {
  homeroom_teacher: "/peran/wali-kelas",
  treasurer: "/peran/bendahara",
  teller: "/peran/teller",
  operator: "/peran/operator",
  principal: "/peran/kepala-sekolah",
  foundation_board: "/peran/yayasan",
};

export type Guide = { url: string } & (
  | { about: "page" }
  | { about: "role"; role: string }
  | { about: "all" }
);

/** The guide of the page, else of the person's role, else the start of the docs site. The address says nothing else. */
export function guideFor(route: string | undefined, roles: readonly string[]): Guide {
  const page = Object.entries(pageGuides).find(([known]) => known === route)?.[1];
  if (page) return { about: "page", url: docsSite + page };
  const role = roles.find((key) => Object.hasOwn(roleGuides, key));
  if (role) return { about: "role", role, url: docsSite + roleGuides[role] };
  return { about: "all", url: docsSite + "/" };
}
