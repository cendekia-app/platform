import {
  isValidDecision,
  type ApprovalDecision,
  type ApprovalItem,
  type ApprovalRepository,
  type DecisionRecord,
} from "../model/approval-repository";

const initialApprovals = (): ApprovalItem[] => [
  {
    id: "BK-0044",
    tab: "payments",
    purpose: "Seragam olahraga",
    amount: 2_750_000,
    payable: 3_250_000,
    from: "Rekening bank",
    recipient: "Koperasi Sekolah",
    reference: "Faktur KOP/11/0192",
    proposer: "Sri Rahayu",
    at: "10.15",
  },
  {
    id: "kp-04",
    tab: "purposes",
    actionLabel: "Usul nonaktifkan",
    name: "Iuran kegiatan Pramuka",
    max: 50_000,
    uses: 61,
    proposer: "Nur Fadilah",
    reason: "Kegiatan dipindah ke iuran komite mulai Januari.",
  },
  {
    id: "kp-05",
    tab: "purposes",
    actionLabel: "Usul aktifkan",
    name: "Sampul rapor",
    max: 35_000,
    uses: 0,
    proposer: "Nur Fadilah",
    reason: "Sampul rapor baru untuk kelas 1 sampai 6.",
  },
  {
    id: "AT-018",
    tab: "policies",
    module: "Tabungan",
    label: "Batas penarikan per transaksi",
    from: "Rp 500.000",
    to: "Rp 750.000",
    effective: "1 Des 2026",
    proposer: "Nur Fadilah",
    reason: "Banyak wali menarik untuk biaya pindah sekolah di akhir semester.",
  },
  {
    id: "doc-invite-komite",
    tab: "documents",
    title: "Undangan rapat komite semester genap",
    templateName: "Surat undangan",
    scope: "Satu dokumen",
    proposer: "Tata usaha",
    updated: "9 Nov 08.12",
  },
];

export function demoApprovals(): ApprovalRepository {
  const items = initialApprovals();
  let decided: Record<string, DecisionRecord> = {};

  return {
    list: () => [...items],
    decisions: () => ({ ...decided }),
    decide(
      id: string,
      decision: ApprovalDecision,
      reason?: string,
    ): Record<string, DecisionRecord> {
      if (!isValidDecision(decision, reason)) return { ...decided };
      decided = {
        ...decided,
        [id]: { decision, reason: reason?.trim() || undefined },
      };
      return { ...decided };
    },
  };
}
