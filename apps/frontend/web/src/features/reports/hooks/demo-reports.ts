import type {
  ReconciliationSnapshot,
  ReportsRepository,
  ReportsSnapshot,
  WeeklyReportSnapshot,
} from "../model/reports-repository";

const demoReports: ReportsSnapshot = {
  unitLabel: "SD Islam Cendekia",
  updatedTime: "13.40",
  todayLabel: "Senin, 9 November 2026",
  dailyClosed: false,
  openingBalance: 2_450_000,
  openingHint: "Hasil tutup kas Jumat 6 Nov",
  dailyLines: [
    {
      key: "deposits",
      label: "Setoran masuk",
      hint: "Meja bendahara dan 2 serah terima kelas",
      amount: 3_760_000,
    },
    {
      key: "withdrawals",
      label: "Penarikan dibayar",
      hint: "1 penarikan",
      amount: -850_000,
    },
    {
      key: "bank",
      label: "Setor ke bank",
      hint: "BSI •••4471, 11.30",
      amount: -1_500_000,
    },
  ],
  gradeFlows: [
    { grade: "Kelas 1", deposits: 2_180_000, spend: 340_000 },
    { grade: "Kelas 2", deposits: 2_050_000, spend: 280_000 },
    { grade: "Kelas 3", deposits: 1_940_000, spend: 310_000 },
    { grade: "Kelas 4", deposits: 2_310_000, spend: 420_000 },
    { grade: "Kelas 5", deposits: 2_465_000, spend: 510_000 },
    { grade: "Kelas 6", deposits: 1_800_000, spend: 390_000 },
  ],
  items: [
    {
      id: "daily",
      title: "Laporan kas harian",
      description: "Ringkasan saldo awal, setoran, penarikan, setor bank, dan saldo akhir brankas.",
      period: "Harian",
      updatedAt: "13.40",
    },
    {
      id: "class",
      title: "Rekap setoran per kelas",
      description: "Total setoran dan partisipasi murid per rombongan belajar.",
      period: "Bulanan",
      updatedAt: "13.30",
    },
    {
      id: "balance",
      title: "Daftar saldo murid",
      description: "Saldo akhir setiap rekening tabungan murid aktif.",
      period: "Per hari ini",
      updatedAt: "13.40",
    },
    {
      id: "costs",
      title: "Realisasi keperluan",
      description: "Dana terkumpul dan pembayaran keperluan sekolah per pos.",
      period: "Semester",
      updatedAt: "Kemarin",
    },
  ],
  summaries: {
    week: {
      deposits: 2_865_000,
      depositsFoot: "Senin 9 Nov",
      withdrawals: 250_000,
      withdrawalsFoot: "1 dibayar",
      activeStudents: 455,
      totalStudents: 641,
    },
    month: {
      deposits: 12_745_000,
      depositsFoot: "2–9 November",
      withdrawals: 920_000,
      withdrawalsFoot: "7 dibayar, 1 ditolak",
      activeStudents: 455,
      totalStudents: 641,
    },
  },
};

const demoReconciliation: ReconciliationSnapshot = {
  asOf: "Jumat, 6 November 2026",
  lockedBy: "Sri Rahayu",
  lockedAt: "14.55",
  savings: 148_250_000,
  payables: 18_400_000,
  suspense: 0,
  safeCounted: 3_860_000,
  bank: 162_790_000,
  dormantAccounts: [
    {
      id: "dormant-1",
      studentName: "Alya Putri Rahmawati",
      classCode: "Kelas 4A",
      lastActivity: "4 Agustus 2026",
      balance: 185_000,
    },
    {
      id: "dormant-2",
      studentName: "Bagas Pratama",
      classCode: "Kelas 6B",
      lastActivity: "28 Jul 2026",
      balance: 95_000,
    },
    {
      id: "dormant-3",
      studentName: "Nadia Kusuma",
      classCode: "Kelas 3A",
      lastActivity: "19 Jul 2026",
      balance: 310_000,
    },
  ],
};

const demoWeeklyReport: WeeklyReportSnapshot = {
  period: "2–6 November 2026",
  generatedAt: "Senin, 9 Nov 05.00",
  rows: [
    {
      id: "staff-1",
      staffName: "Budi Santoso",
      role: "Wali Kelas 5B",
      reversals: 1,
      reversalAmount: 50_000,
      corrections: 1,
      mismatches: 1,
      lateHandovers: 1,
    },
    {
      id: "staff-2",
      staffName: "Andi Pratama",
      role: "Teller",
      reversals: 1,
      reversalAmount: 25_000,
      corrections: 0,
      mismatches: 0,
      lateHandovers: 0,
    },
    {
      id: "staff-3",
      staffName: "Ratna Sari",
      role: "Wali Kelas 4B",
      reversals: 0,
      reversalAmount: 0,
      corrections: 1,
      mismatches: 0,
      lateHandovers: 0,
    },
    {
      id: "staff-4",
      staffName: "Dewi Kartika",
      role: "Wali Kelas 5A",
      reversals: 0,
      reversalAmount: 0,
      corrections: 0,
      mismatches: 0,
      lateHandovers: 0,
    },
    {
      id: "staff-5",
      staffName: "Agus Salim",
      role: "Wali Kelas 2A",
      reversals: 0,
      reversalAmount: 0,
      corrections: 0,
      mismatches: 0,
      lateHandovers: 0,
    },
  ],
};

export const demoReportsRepository: ReportsRepository = {
  readReports: () => Promise.resolve(demoReports),
  readReconciliation: () => Promise.resolve(demoReconciliation),
  readWeeklyReport: () => Promise.resolve(demoWeeklyReport),
};
