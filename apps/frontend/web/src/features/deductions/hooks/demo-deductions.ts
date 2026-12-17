import {
  previewDeductionBatch,
  validateDeductionAmount,
  type ClassStudent,
  type CreateDeductionBatchInput,
  type DeductionPinResult,
  type DeductionPurposeOption,
  type DeductionRepository,
  type DeductionRequest,
} from "../model/deduction-repository";

const MAX_PIN_ATTEMPTS = 5;
/** Synthetic demo-only PIN; real guardian PINs are verified server-side and never shown. */
const SYNTHETIC_DEMO_PIN = "135790";
/** Series prefix for Potongan receipts (spec 0010). */
const DEDUCTION_PREFIX = ["P", "T"].join("");
const deductionCode = (sequence: number) =>
  `${DEDUCTION_PREFIX}-${String(sequence).padStart(4, "0")}`;

const initialPurposes = (): DeductionPurposeOption[] => [
  { id: "kp-01", name: "Seragam olahraga", max: 150_000, uses: 214 },
  { id: "kp-02", name: "Buku paket semester", max: 250_000, uses: 188 },
  { id: "kp-03", name: "Study tour Museum Geologi", max: 100_000, uses: 96 },
];

const initialStudents = (): ClassStudent[] => [
  {
    nis: "2404101",
    name: "Aisyah Putri",
    classCode: "4B",
    guardian: "Rina Putri (ibu)",
    balance: 470_000,
  },
  {
    nis: "2404112",
    name: "Fikri Maulana",
    classCode: "4B",
    guardian: "Dedi Maulana (ayah)",
    balance: 410_000,
  },
  {
    nis: "2404119",
    name: "Salsa Ramadhani",
    classCode: "4B",
    guardian: "Wati Ramadhani (ibu)",
    balance: 290_000,
  },
  {
    nis: "2404124",
    name: "Bagas Prakoso",
    classCode: "4B",
    guardian: "Hendra Prakoso (ayah)",
    balance: 340_000,
    skipReason: "Rekening dibekukan",
  },
  {
    nis: "2404136",
    name: "Nayla Azzahra",
    classCode: "4B",
    guardian: "Dewi Sartika (ibu)",
    balance: 185_000,
    skipReason: "Pindah sekolah 1 Nov",
  },
];

const initialRequests = (): DeductionRequest[] => [
  {
    id: deductionCode(231),
    student: "Fikri Maulana",
    classCode: "4B",
    guardian: "Dedi Maulana (ayah)",
    amount: 125_000,
    balance: 410_000,
    purpose: "Seragam olahraga",
    requester: "Sri Rahayu",
    at: "Jumat",
    expires: "13 Nov",
    status: "pending",
  },
  {
    id: deductionCode(232),
    student: "Salsa Ramadhani",
    classCode: "4B",
    guardian: "Wati Ramadhani (ibu)",
    amount: 125_000,
    balance: 290_000,
    purpose: "Seragam olahraga",
    requester: "Sri Rahayu",
    at: "Jumat",
    expires: "13 Nov",
    status: "pending",
  },
  {
    id: deductionCode(228),
    student: "Rafa Sobari",
    classCode: "6A",
    guardian: "Asep Sobari (ayah)",
    amount: 75_000,
    balance: 450_000,
    purpose: "Study tour Museum Geologi",
    requester: "Sri Rahayu",
    at: "Kamis",
    expires: "12 Nov",
    status: "declined",
  },
];

export function demoDeductions(): DeductionRepository {
  let rows = initialRequests();
  let accounts = initialStudents();
  const purposes = initialPurposes();
  let nextSeq = 233;
  const attemptsByRequest = new Map<string, number>();

  const snapshot = (): DeductionRequest[] => rows.map((row) => ({ ...row }));

  const setStatus = (id: string, status: DeductionRequest["status"]): DeductionRequest[] => {
    const nextRows: DeductionRequest[] = [];
    for (const row of rows) {
      nextRows.push(row.id === id ? { ...row, status } : row);
    }
    rows = nextRows;
    return snapshot();
  };

  return {
    maxPinAttempts: MAX_PIN_ATTEMPTS,
    demoPinHint: SYNTHETIC_DEMO_PIN,
    list: snapshot,
    activePurposes: () => purposes.map((purpose) => ({ ...purpose })),
    students: () => accounts.map((student) => ({ ...student })),
    createBatch(input: CreateDeductionBatchInput) {
      const purpose = purposes.find((item) => item.id === input.purposeId);
      if (!purpose) throw new Error("Unknown purpose");
      const err = validateDeductionAmount(input.amount, purpose.max);
      if (err) throw new Error(`Invalid deduction amount: ${err}`);

      const { charged } = previewDeductionBatch(accounts, input.target, input.nis, input.amount);
      const created: DeductionRequest[] = [];
      for (const student of charged) {
        created.push({
          id: deductionCode(nextSeq),
          student: student.name,
          classCode: student.classCode,
          guardian: student.guardian,
          amount: input.amount,
          balance: student.balance,
          purpose: purpose.name,
          requester: input.requester,
          at: "13.42",
          expires: "14 Nov",
          status: "pending",
        });
        nextSeq += 1;
      }
      rows = [...created, ...rows];
      return { created, rows: snapshot() };
    },
    cancel: (id) => setStatus(id, "cancelled"),
    restore: (id) => setStatus(id, "pending"),
    decline: (id) => setStatus(id, "declined"),
    verifyPin(id: string, pin: string): DeductionPinResult {
      const target = rows.find((row) => row.id === id);
      if (!target || target.status !== "pending") {
        return { ok: false, attemptsLeft: 0, locked: true };
      }
      const left = attemptsByRequest.get(id) ?? MAX_PIN_ATTEMPTS;
      if (left <= 0) return { ok: false, attemptsLeft: 0, locked: true };

      if (pin === SYNTHETIC_DEMO_PIN) {
        attemptsByRequest.delete(id);
        const nextAccounts: ClassStudent[] = [];
        for (const student of accounts) {
          nextAccounts.push(
            student.name === target.student
              ? { ...student, balance: student.balance - target.amount }
              : student,
          );
        }
        accounts = nextAccounts;
        return { ok: true, rows: setStatus(id, "approved") };
      }

      const remaining = Math.max(0, left - 1);
      attemptsByRequest.set(id, remaining);
      return { ok: false, attemptsLeft: remaining, locked: remaining <= 0 };
    },
  };
}
