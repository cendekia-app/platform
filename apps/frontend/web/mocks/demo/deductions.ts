import {
  previewDeductionBatch,
  validateDeductionAmount,
  type ClassStudent,
  type CreateDeductionBatchInput,
  type DeductionPinResult,
  type DeductionRepository,
  type DeductionRequest,
} from "~/features/deductions/model/deduction-repository";
import {
  activePurposesByUsage,
  type PurposeRepository,
} from "~/features/purposes/model/purpose-repository";

import { demoPurposes } from "./purposes";

const MAX_PIN_ATTEMPTS = 5;
/** Synthetic demo-only PIN; real guardian PINs are verified server-side and never shown. */
const SYNTHETIC_DEMO_PIN = "135790";
/** Series prefix for Potongan receipts (spec 0010). */
const DEDUCTION_PREFIX = ["P", "T"].join("");
const deductionCode = (sequence: number) =>
  `${DEDUCTION_PREFIX}-${String(sequence).padStart(4, "0")}`;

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
    skipReason: "frozen",
  },
  {
    nis: "2404136",
    name: "Nayla Azzahra",
    classCode: "4B",
    guardian: "Dewi Sartika (ibu)",
    balance: 185_000,
    skipReason: "transferred",
  },
];

const initialRequests = (): DeductionRequest[] => [
  {
    id: deductionCode(231),
    nis: "2404112",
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
    nis: "2404119",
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
    nis: "2406100",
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

export function demoDeductions(catalog: PurposeRepository = demoPurposes()): DeductionRepository {
  let rows = initialRequests();
  const accounts = initialStudents();
  const activePurposes = () => activePurposesByUsage(catalog.list());
  let nextSeq = 233;
  const attemptsByRequest = new Map<string, number>();

  const attemptsLeft = (id: string) => attemptsByRequest.get(id) ?? MAX_PIN_ATTEMPTS;
  const snapshot = (): DeductionRequest[] =>
    rows.map((row) => ({
      ...row,
      balance:
        row.status === "pending"
          ? (accounts.find((student) => student.nis === row.nis)?.balance ?? row.balance)
          : row.balance,
    }));

  const setStatus = (
    id: string,
    status: DeductionRequest["status"],
    cancelReason?: string,
  ): DeductionRequest[] => {
    const nextRows: DeductionRequest[] = [];
    for (const row of snapshot()) {
      nextRows.push(
        row.id === id && row.status === (status === "pending" ? "cancelled" : "pending")
          ? { ...row, status, cancelReason }
          : row,
      );
    }
    rows = nextRows;
    return snapshot();
  };

  return {
    maxPinAttempts: MAX_PIN_ATTEMPTS,
    demoPinHint: SYNTHETIC_DEMO_PIN,
    list: snapshot,
    activePurposes,
    attemptsLeft,
    students: () => accounts.map((student) => ({ ...student })),
    createBatch(input: CreateDeductionBatchInput) {
      const purpose = activePurposes().find((item) => item.id === input.purposeId);
      if (!purpose) throw new Error("Unknown purpose");
      const err = validateDeductionAmount(input.amount, purpose.max);
      if (err) throw new Error(`Invalid deduction amount: ${err}`);

      const { charged, total } = previewDeductionBatch(
        accounts,
        input.target,
        input.nis,
        input.amount,
      );
      if (total === null) throw new Error("Unsafe deduction total");
      const created: DeductionRequest[] = [];
      for (const student of charged) {
        created.push({
          id: deductionCode(nextSeq),
          nis: student.nis,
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
    cancel: (id, reason) =>
      reason.trim() ? setStatus(id, "cancelled", reason.trim()) : snapshot(),
    restore: (id) => setStatus(id, "pending"),

    verifyPin(id, pin, decision): DeductionPinResult {
      const target = rows.find((row) => row.id === id);
      if (!target || target.status !== "pending") {
        return { ok: false, reason: "pin", attemptsLeft: 0, locked: true };
      }
      const left = attemptsLeft(id);
      if (left <= 0) return { ok: false, reason: "pin", attemptsLeft: 0, locked: true };

      if (pin === SYNTHETIC_DEMO_PIN) {
        if (decision === "decline") {
          attemptsByRequest.delete(id);
          return { ok: true, rows: setStatus(id, "declined") };
        }
        const account = accounts.find((student) => student.nis === target.nis);
        if (!account || account.balance < target.amount)
          return { ok: false, reason: "insufficient", locked: false, attemptsLeft: left };
        attemptsByRequest.delete(id);
        setStatus(id, "approved");
        account.balance -= target.amount;
        return { ok: true, rows: snapshot() };
      }

      const remaining = Math.max(0, left - 1);
      attemptsByRequest.set(id, remaining);
      return { ok: false, reason: "pin", attemptsLeft: remaining, locked: remaining <= 0 };
    },
  };
}
