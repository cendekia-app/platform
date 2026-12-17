import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";

/** Status words in the demo data and the tone each carries (the semantic rule lives in the Badge). */
const STATUS_TONE: Record<string, BadgeTone> = {
  ...tone("success", [
    "lunas",
    "selesai",
    "aktif",
    "hadir",
    "terbit",
    "disetujui",
    "lulus",
    "tersedia",
    "valid",
    "terkirim",
    "diterima",
    "terjawab",
    "normal",
    "sehat",
    "siap",
    "tuntas",
    "sah",
    "baik",
    "tersambung",
    "dibayar",
    "sesuai",
  ]),
  ...tone("info", [
    "berjalan",
    "proses",
    "diproses",
    "baru",
    "dijadwalkan",
    "dipinjam",
    "dibuka",
    "terjadwal",
  ]),
  ...tone("neutral", ["draf", "nonaktif", "arsip", "ditutup", "cadangan", "libur", "belum"]),
  ...tone("warning", [
    "menunggu",
    "perlu cek",
    "jatuh tempo",
    "izin",
    "sakit",
    "revisi",
    "segera habis",
    "remedial",
    "belum tuntas",
    "pantau",
    "perlu masuk ulang",
    "sedang",
  ]),
  ...tone("danger", [
    "terlambat",
    "alpa",
    "ditolak",
    "gagal",
    "duplikat",
    "tunggakan",
    "mendesak",
    "hilang",
    "rusak",
    "selisih",
    "kurang",
  ]),
};

function tone(t: BadgeTone, words: string[]) {
  return Object.fromEntries(words.map((w) => [w, t]));
}

/** The tone a status word carries; an unknown word stays neutral. */
export const toneOf = (status: string): BadgeTone => STATUS_TONE[status.toLowerCase()] ?? "neutral";

/** A status word as a badge whose tone comes from the word, so every page says "Menunggu" the same way. */
export function StatusWord({ children }: { children: string }) {
  return <Badge tone={toneOf(children)}>{children}</Badge>;
}
