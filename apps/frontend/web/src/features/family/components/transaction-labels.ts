import { m } from "@cendekia/i18n/messages";

const categories: Record<string, () => string> = {
  Kantin: m.portal_canteen,
  Setoran: m.portal_deposits,
  "Tarik tunai": m.portal_withdrawal,
  "Seragam & buku": m.portal_uniform,
  "Kegiatan sekolah": m.portal_activity,
  "Iuran bulanan": m.portal_dues,
};

export function categoryLabel(category: string) {
  return categories[category]?.() ?? category;
}

export function transactionStatus(status: string) {
  if (status === "Sedang dihitung bendahara") return m.portal_counting();
  if (status === "Menunggu PIN wali") return m.portal_guardian_pin();
  if (status === "Disetujui ibu") return m.portal_mother_approved();
  return status;
}
