import {
  AcademicCapIcon,
  AdjustmentsHorizontalIcon,
  ArrowPathIcon,
  BanknotesIcon,
  BookOpenIcon,
  BuildingLibraryIcon,
  CalendarDaysIcon,
  ChartBarIcon,
  ChatBubbleLeftRightIcon,
  ClipboardDocumentCheckIcon,
  ClipboardDocumentListIcon,
  ClockIcon,
  CubeIcon,
  DocumentTextIcon,
  FingerPrintIcon,
  HashtagIcon,
  HeartIcon,
  IdentificationIcon,
  KeyIcon,
  LinkIcon,
  PencilSquareIcon,
  QueueListIcon,
  RectangleStackIcon,
  ShieldCheckIcon,
  TrophyIcon,
  TruckIcon,
  UserCircleIcon,
  UserGroupIcon,
  UserMinusIcon,
} from "@heroicons/react/24/outline";
import type { ComponentType, SVGProps } from "react";

type Glyph = ComponentType<SVGProps<SVGSVGElement>>;

/** First match wins, so the more specific subjects sit above the general ones. */
const RULES: [RegExp, Glyph][] = [
  [/privasi|persetujuan|insiden/, ShieldCheckIcon],
  [/riwayat|mutasi|log\b|aktivitas|jejak|terakhir/, ClockIcon],
  [/alur|langkah|tahap|proses|sinkron/, ArrowPathIcon],
  [/pengaturan|atur|aturan|batas|izin akses|peran/, AdjustmentsHorizontalIcon],
  [/catatan|keterangan|deskripsi|ringkasan/, PencilSquareIcon],
  [/integrasi|koneksi|tautan|terhubung/, LinkIcon],
  [/prestasi|juara|lomba/, TrophyIcon],
  [/alpa/, UserMinusIcon],
  [/sakit/, HeartIcon],
  [/hadir|izin|terlambat|presensi|absen/, FingerPrintIcon],
  [/soal|ujian|token|tka|cbt|kuis/, ClipboardDocumentListIcon],
  [/nilai|rapor|tuntas|kktp|skor|remedial|capaian|sumatif/, AcademicCapIcon],
  [
    /rp\b|masuk|keluar|pemakaian|tarik|belanja|saldo|dana|biaya|tagih|piutang|bayar|gaji|honor|kas\b|anggaran|pagu|realisasi|serap|surplus|nominal|setor|termin|harga|tunai|potongan|bos\b|keringanan/,
    BanknotesIcon,
  ],
  [
    /pesan|diskusi|balas|dijawab|percakapan|whatsapp|pengumuman|terkirim|notifikasi|wa\b|tersambung|aplikasi/,
    ChatBubbleLeftRightIcon,
  ],
  [/surat|dokumen|berkas|arsip|ijazah|skl|templat|kebijakan|laporan/, DocumentTextIcon],
  [/buku|pinjam|koleksi|baca|pustaka/, BookOpenIcon],
  [/barang|aset|inventaris|ruang|stok|tanah|bangunan|porsi|menu\b|produk/, CubeIcon],
  [
    /kasus|konsel|bk\b|aman|rundung|pembinaan|poin|tppk|pelanggaran|sra|spab|evakuasi/,
    ShieldCheckIcon,
  ],
  [/guru|pegawai|staf|gtk|pengawas|wakasek|asesor|cuti|sertifika/, IdentificationIcon],
  [/murid|siswa|daftar|lulus|alumni|peserta|anggota|wali|tamu|pengguna|pendaftar/, UserGroupIcon],
  [/tugas|tindak|temuan|usulan|menunggu|perlu|selesai|verval|telaah/, ClipboardDocumentCheckIcon],
  [
    /jadwal|tanggal|hari|bulan|minggu|tenggat|tempo|kalender|waktu|jam|semester|tahun/,
    CalendarDaysIcon,
  ],
  [/kelas|rombel|mapel|materi|modul|tp\b|kurikulum|fase/, RectangleStackIcon],
  [/akses/, KeyIcon],
  [/audit/, ShieldCheckIcon],
  [/akun|profil/, UserCircleIcon],
  [/uang|rekening|iuran|isi ulang/, BanknotesIcon],
  [/kendaraan|jemput/, TruckIcon],
  [/libur|berlaku/, CalendarDaysIcon],
  [/nomor/, HashtagIcon],
  [/paket|layanan/, CubeIcon],
  [/sekolah|lembaga|yayasan/, BuildingLibraryIcon],
];

/** Glyph for a KPI card that names no icon of its own, read from its label, so every card opens with a tile. */
export function figureGlyph(label: string): Glyph {
  const l = label.toLowerCase();
  return (
    RULES.find(([re]) => re.test(l))?.[1] ??
    (/daftar|antrean|semua/.test(l) ? QueueListIcon : ChartBarIcon)
  );
}
