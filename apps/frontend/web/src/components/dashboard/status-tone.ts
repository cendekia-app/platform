import type { BadgeTone } from "@cendekia/ui/components/badge";

/** Status words and the tone each one carries (the rule in badge.tsx), so every page says "Menunggu" the same way. */
const STATUS_TONE: Record<string, BadgeTone> = {
  lunas: "success",
  selesai: "success",
  aktif: "success",
  hadir: "success",
  terbit: "success",
  disetujui: "success",
  siap: "success",
  berjalan: "info",
  proses: "info",
  baru: "info",
  terjadwal: "info",
  draf: "neutral",
  ditutup: "neutral",
  belum: "neutral",
  menunggu: "warning",
  "jatuh tempo": "warning",
  terlambat: "danger",
  ditolak: "danger",
  selisih: "danger",
};

export const toneOf = (status: string): BadgeTone => STATUS_TONE[status.toLowerCase()] ?? "neutral";
