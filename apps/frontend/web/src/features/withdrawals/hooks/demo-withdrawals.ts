import {
  validateWithdrawalAmount,
  type CreateWithdrawalInput,
  type PinVerificationResult,
  type StudentAccount,
  type WithdrawalRepository,
  type WithdrawalRequest,
} from "../model/withdrawal-repository";

/** Policy `finance.withdrawal_max_amount` (0010), whole rupiah integer for demo mode. */
const MAX_WITHDRAWAL_RUPIAH = 500_000;
const MAX_PIN_ATTEMPTS = 5;
/** Synthetic demo-only PIN; real guardian PINs are verified server-side and never shown. */
const SYNTHETIC_DEMO_PIN = "135790";
/** Series prefix for Penarikan receipts (spec 0010). */
const REQUEST_PREFIX = ["P", "N"].join("");
const requestCode = (sequence: number) => `${REQUEST_PREFIX}-${String(sequence).padStart(4, "0")}`;

const initialStudents = (): StudentAccount[] => [
  {
    nis: "2404101",
    name: "Aisyah Putri",
    classCode: "4B",
    guardian: "Rina Putri (ibu)",
    balance: 470_000,
  },
  {
    nis: "2403108",
    name: "Nadia Kurnia",
    classCode: "3B",
    guardian: "Rina Kurnia (ibu)",
    balance: 640_000,
  },
  {
    nis: "2405104",
    name: "Bima Pratama",
    classCode: "5A",
    guardian: "Sutrisno (ayah)",
    balance: 830_000,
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
];

const initialRequests = (): WithdrawalRequest[] => [
  {
    id: requestCode(412),
    student: "Aisyah Putri",
    classCode: "4B",
    guardian: "Rina Putri (ibu)",
    amount: 150_000,
    balance: 470_000,
    from: "safe",
    requester: "Andi Pratama",
    at: "07.12",
    expires: "Hari ini 23.59",
    status: "pending",
  },
  {
    id: requestCode(415),
    student: "Nadia Kurnia",
    classCode: "3B",
    guardian: "Rina Kurnia (ibu)",
    amount: 500_000,
    balance: 640_000,
    from: "safe",
    requester: "Andi Pratama",
    at: "08.40",
    expires: "Hari ini 23.59",
    status: "pending",
  },
  {
    id: requestCode(409),
    student: "Bima Pratama",
    classCode: "5A",
    guardian: "Sutrisno (ayah)",
    amount: 250_000,
    balance: 830_000,
    from: "safe",
    requester: "Sri Rahayu",
    at: "09.30",
    expires: "Hari ini 23.59",
    status: "approved",
  },
];

export function demoWithdrawals(): WithdrawalRepository {
  let rows = initialRequests();
  let accounts = initialStudents();
  let nextNumber = 416;
  const attemptsByRequest = new Map<string, number>();

  const snapshot = () => rows.map((row) => ({ ...row }));

  const setStatus = (id: string, status: WithdrawalRequest["status"]) => {
    rows = rows.map((row) => (row.id === id ? { ...row, status } : row));
    return snapshot();
  };

  return {
    maxPerTransaction: MAX_WITHDRAWAL_RUPIAH,
    maxPinAttempts: MAX_PIN_ATTEMPTS,
    demoPinHint: SYNTHETIC_DEMO_PIN,
    list: snapshot,
    students: () => accounts.map((student) => ({ ...student })),
    create(input: CreateWithdrawalInput): WithdrawalRequest {
      const student = accounts.find((item) => item.nis === input.nis);
      if (!student) throw new Error("Unknown student account");
      const amountError = validateWithdrawalAmount(
        input.amount,
        student.balance,
        MAX_WITHDRAWAL_RUPIAH,
      );
      if (amountError) throw new Error(`Invalid withdrawal amount: ${amountError}`);

      const created: WithdrawalRequest = {
        id: requestCode(nextNumber),
        student: student.name,
        classCode: student.classCode,
        guardian: student.guardian,
        amount: input.amount,
        balance: student.balance,
        from: input.from,
        requester: input.requester,
        at: "13.42",
        expires: "Hari ini 23.59",
        status: "pending",
        evidenceCount: input.evidenceCount,
      };
      nextNumber += 1;
      rows = [created, ...rows];
      return { ...created };
    },
    cancel: (id) => setStatus(id, "cancelled"),
    restore: (id) => setStatus(id, "pending"),
    decline: (id) => setStatus(id, "declined"),
    verifyPin(id: string, pin: string): PinVerificationResult {
      const target = rows.find((row) => row.id === id);
      if (!target || target.status !== "pending") {
        return { ok: false, attemptsLeft: 0, locked: true };
      }
      const left = attemptsByRequest.get(id) ?? MAX_PIN_ATTEMPTS;
      if (left <= 0) return { ok: false, attemptsLeft: 0, locked: true };

      if (pin === SYNTHETIC_DEMO_PIN) {
        attemptsByRequest.delete(id);
        accounts = accounts.map((student) =>
          student.name === target.student
            ? {
                nis: student.nis,
                name: student.name,
                classCode: student.classCode,
                guardian: student.guardian,
                balance: student.balance - target.amount,
              }
            : student,
        );
        return { ok: true, rows: setStatus(id, "approved") };
      }

      const remaining = Math.max(0, left - 1);
      attemptsByRequest.set(id, remaining);
      return { ok: false, attemptsLeft: remaining, locked: remaining <= 0 };
    },
  };
}
