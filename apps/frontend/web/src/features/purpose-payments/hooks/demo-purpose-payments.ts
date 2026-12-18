import {
  nextPaymentCode,
  shortUnitName,
  validatePaymentAmount,
  type NewPurposePayment,
  type PayablePurpose,
  type PurposePayment,
  type PurposePaymentRepository,
} from "../model/purpose-payment-repository";

const initialPurposes = (): PayablePurpose[] => [
  { id: "kp-01", name: "Seragam olahraga", payable: 3_250_000 },
  { id: "kp-02", name: "Buku paket semester", payable: 1_820_000 },
  { id: "kp-03", name: "Study tour Museum Geologi", payable: 1_200_000 },
];

const initialPayments = (unitShort: string): PurposePayment[] => [
  {
    id: "BK-0044",
    purpose: "Seragam olahraga",
    amount: 2_750_000,
    payable: 3_250_000,
    from: "bank",
    recipient: `Koperasi ${unitShort}`,
    reference: "Faktur KOP/11/0192",
    recorder: "Sri Rahayu",
    at: "10.15",
    status: "pending",
  },
  {
    id: "BK-0043",
    purpose: "Study tour Museum Geologi",
    amount: 1_200_000,
    payable: 1_200_000,
    from: "safe",
    recipient: "CV Wisata Edukasi Bandung",
    reference: "Invoice WE-2611-07",
    recorder: "Sri Rahayu",
    at: "Kamis",
    status: "paid",
  },
  {
    id: "BK-0041",
    purpose: "Buku paket semester",
    amount: 1_950_000,
    payable: 1_820_000,
    from: "bank",
    recipient: "Toko Buku Pelajar",
    reference: "Nota 4471",
    recorder: "Sri Rahayu",
    at: "2 Nov",
    status: "rejected",
    reason: "Melebihi saldo keperluan Rp 1.820.000. Catat ulang sesuai saldo.",
  },
];

export function demoPurposePayments(unitName?: string | null): PurposePaymentRepository {
  const unitShort = shortUnitName(unitName);
  const purposes = initialPurposes();
  let payments = initialPayments(unitShort);

  return {
    listPayments: () => [...payments],
    listPayablePurposes: () => [...purposes],
    recordPayment(input: NewPurposePayment): PurposePayment {
      const purpose = purposes.find((item) => item.id === input.purposeId);
      if (!purpose) {
        throw new Error(`Unknown purpose: ${input.purposeId}`);
      }
      const amountError = validatePaymentAmount(input.amount, purpose.payable);
      if (amountError) {
        throw new Error(`Invalid payment amount: ${amountError}`);
      }
      const created: PurposePayment = {
        id: nextPaymentCode(payments),
        purpose: purpose.name,
        amount: input.amount,
        payable: purpose.payable,
        from: input.from,
        recipient: input.recipient.trim(),
        reference: input.reference.trim(),
        recorder: input.recorder.trim() || "Sri Rahayu",
        at: "13.42",
        status: "pending",
      };
      payments = [created, ...payments];
      return created;
    },
  };
}
