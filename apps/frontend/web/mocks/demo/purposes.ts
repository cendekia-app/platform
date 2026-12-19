import {
  isDuplicatePurposeName,
  isValidPurposeLimit,
  type ProposePurposeInput,
  type PurposeAction,
  type PurposeRepository,
  type SavingsPurpose,
} from "~/features/purposes/model/purpose-repository";

const initialPurposes = (): SavingsPurpose[] => [
  {
    id: "kp-01",
    name: "Seragam olahraga",
    max: 150_000,
    status: "active",
    proposer: "Nur Fadilah",
    uses: 214,
    payable: 3_250_000,
  },
  {
    id: "kp-02",
    name: "Buku paket semester",
    max: 250_000,
    status: "active",
    proposer: "Nur Fadilah",
    uses: 188,
    payable: 1_820_000,
  },
  {
    id: "kp-03",
    name: "Study tour Museum Geologi",
    max: 100_000,
    status: "active",
    proposer: "Nur Fadilah",
    uses: 96,
    payable: 1_200_000,
  },
  {
    id: "kp-04",
    name: "Iuran kegiatan Pramuka",
    max: 50_000,
    status: "active",
    pending: "deactivate",
    proposer: "Nur Fadilah",
    uses: 61,
    payable: 0,
    reason: "Kegiatan dipindah ke iuran komite mulai Januari.",
  },
  {
    id: "kp-05",
    name: "Sampul rapor",
    max: 35_000,
    status: "proposed",
    pending: "activate",
    proposer: "Nur Fadilah",
    uses: 0,
    payable: 0,
    reason: "Sampul rapor baru untuk kelas 1 sampai 6.",
  },
  {
    id: "kp-06",
    name: "Les tambahan",
    status: "deactivated",
    proposer: "Nur Fadilah",
    uses: 12,
    payable: 0,
  },
];

export function demoPurposes(): PurposeRepository {
  let rows = initialPurposes();
  let nextSeq = 7;

  const snapshot = (): SavingsPurpose[] =>
    rows
      .map((row) => ({ ...row }))
      .toSorted((a, b) => a.name.localeCompare(b.name, "id") || a.id.localeCompare(b.id));

  return {
    list: snapshot,
    propose(input: ProposePurposeInput): SavingsPurpose[] {
      const trimmed = input.name.trim();
      if (
        !trimmed ||
        isDuplicatePurposeName(
          trimmed,
          rows.map((row) => row.name),
        ) ||
        !isValidPurposeLimit(input.max)
      ) {
        return snapshot();
      }
      const created: SavingsPurpose = {
        id: `kp-${String(nextSeq).padStart(2, "0")}`,
        name: trimmed,
        max: input.max && input.max > 0 ? input.max : undefined,
        status: "proposed",
        pending: "activate",
        proposer: input.proposer,
        uses: 0,
        payable: 0,
        reason: input.reason?.trim() || undefined,
      };
      nextSeq += 1;
      rows = [...rows, created];
      return snapshot();
    },
    proposeStatusChange(id: string): { action: PurposeAction; rows: SavingsPurpose[] } | null {
      const target = rows.find((row) => row.id === id);
      if (
        !target ||
        target.pending ||
        (target.status !== "active" && target.status !== "deactivated")
      ) {
        return null;
      }
      const action: PurposeAction = target.status === "active" ? "deactivate" : "reactivate";
      const updated: SavingsPurpose[] = [];
      for (const row of rows) {
        updated.push(row.id === id ? { ...row, pending: action } : row);
      }
      rows = updated;
      return { action, rows: snapshot() };
    },
  };
}
