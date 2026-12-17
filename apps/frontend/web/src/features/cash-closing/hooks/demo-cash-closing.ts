import type { CashClosingRepository, CashClosingSnapshot } from "../model/cash-closing-repository";

/**
 * Synthetic demo snapshot for preview/mock mode (`VITE_API_MOCK=true`).
 * Denominations follow Bank Indonesia legal tender (notes then coins, largest first; spec 0012).
 */
const demoCashClosingSnapshot: CashClosingSnapshot = {
  businessDateLabel: "Senin, 9 November 2026",
  nextPostingDateLabel: "Selasa, 10 November 2026",
  deadlineTime: "15.00",
  locked: false,
  openingBalance: 2_450_000,
  movements: [
    { key: "deposits", label: "Masuk hari ini", amount: 3_760_000 },
    { key: "withdrawals", label: "Keluar (penarikan)", amount: -850_000 },
    { key: "bank", label: "Setor ke bank", amount: -1_500_000 },
  ],
  desks: [
    {
      id: "desk-1",
      staffName: "Andi Pratama",
      place: "Meja 1",
      recordedAmount: 1_245_000,
      handedAmount: 1_245_000,
    },
    {
      id: "desk-2",
      staffName: "Sri Rahayu",
      place: "Brankas",
      recordedAmount: 250_000,
      handedAmount: 250_000,
    },
  ],
  envelopes: [
    {
      id: "env-5a",
      className: "Kelas 5A",
      homeroomTeacher: "Dewi Kartika",
      totalAmount: 1_110_000,
      status: "posted",
    },
    {
      id: "env-2a",
      className: "Kelas 2A",
      homeroomTeacher: "Agus Salim",
      totalAmount: 980_000,
      status: "posted",
    },
    {
      id: "env-4b",
      className: "Kelas 4B",
      homeroomTeacher: "Ratna Sari",
      totalAmount: 915_000,
      status: "posted",
    },
    {
      id: "env-5b",
      className: "Kelas 5B",
      homeroomTeacher: "Budi Santoso",
      totalAmount: 755_000,
      status: "returned",
    },
  ],
  denominations: [
    { value: 100_000, form: "note", initialCount: 20 },
    { value: 50_000, form: "note", initialCount: 24 },
    { value: 20_000, form: "note", initialCount: 20 },
    { value: 10_000, form: "note", initialCount: 15 },
    { value: 5_000, form: "note", initialCount: 8 },
    { value: 2_000, form: "note", initialCount: 8 },
    { value: 1_000, form: "note", initialCount: 4 },
    { value: 500, form: "coin", initialCount: 0 },
    { value: 200, form: "coin", initialCount: 0 },
    { value: 100, form: "coin", initialCount: 0 },
  ],
};

export const demoCashClosingRepository: CashClosingRepository = {
  read: () => Promise.resolve(demoCashClosingSnapshot),
};
