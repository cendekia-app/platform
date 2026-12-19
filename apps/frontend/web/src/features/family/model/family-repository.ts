export type CardStatus = "Aktif" | "Dibekukan" | "Diblokir";

export type StudentCard = {
  id: string;
  number: string;
  holder: string;
  classCode: string;
  nis: string;
  school: string;
  issued: string;
  validUntil: string;
  status: CardStatus;
  canteenAllowed: boolean;
  /** Daily canteen limit set by the guardian, in whole rupiah. */
  limit: number;
  /** Where the card is accepted. */
  places: string[];
};

export type CardLogEntry = {
  id: number;
  who: string;
  what: string;
  at: string;
};

export type ChildChargeState = "approve" | "auto" | "done" | "declined";

export type ChildCharge = {
  id: string;
  title: string;
  category: string;
  amount: number;
  date: string;
  state: ChildChargeState;
  note: string;
};

export type ChildTx = {
  day: string;
  at: string;
  title: string;
  category: string;
  amount: number;
  balance: number | null;
  status: string;
};

export type ChildProfile = {
  name: string;
  classCode: string;
  school: string;
  homeroom: string;
  nis: string;
  balance: number;
  canteen: { today: number; limit: number; schoolLimit: number };
  month: { deposits: number; count: number; spent: number };
  spending: { id: string; name: string; amount: number; count: number; note: string }[];
  streak: number;
};

export type PassbookMonth = "nov" | "okt";
export type PassbookKind = "all" | "in" | "out";

export type FamilyPortalData = {
  child: ChildProfile;
  charges: readonly ChildCharge[];
  ledger: readonly ChildTx[];
  monthly: readonly { label: string; value: number }[];
};

/** A card can be paid with only when it is active and the canteen allowance is not used up. */
export function canPay(
  card: Pick<StudentCard, "status" | "limit"> & { canteenAllowed?: boolean },
  spentToday: number,
): boolean {
  return card.status === "Aktif" && card.canteenAllowed !== false && spentToday < card.limit;
}

/** Filters passbook rows by month and movement direction. */
export function filterPassbook(
  ledger: readonly ChildTx[],
  month: PassbookMonth,
  kind: PassbookKind,
): ChildTx[] {
  const token = month === "nov" ? "Nov" : "Okt";
  return ledger.filter((tx) => {
    if (!tx.day.includes(token)) return false;
    if (kind === "in") return tx.amount > 0;
    if (kind === "out") return tx.amount < 0;
    return true;
  });
}

/** Sums open deduction charges (awaiting PIN or approved pending execution) in whole rupiah. */
export function openChargesTotal(charges: readonly ChildCharge[]): number {
  return charges
    .filter((charge) => charge.state === "approve" || charge.state === "auto")
    .reduce((sum, charge) => sum + charge.amount, 0);
}

/** Deterministic 21x21 QR matrix for the payment code preview; a new seed draws a new code. */
export function qrCells(seed: number, size = 21): boolean[] {
  return Array.from({ length: size * size }, (_, index) => {
    const x = index % size;
    const y = Math.floor(index / size);
    const finder = (a: number, b: number) =>
      x >= a &&
      x < a + 7 &&
      y >= b &&
      y < b + 7 &&
      (x === a ||
        x === a + 6 ||
        y === b ||
        y === b + 6 ||
        (x >= a + 2 && x <= a + 4 && y >= b + 2 && y <= b + 4));
    if (finder(0, 0) || finder(14, 0) || finder(0, 14)) return true;
    if ((x < 8 && y < 8) || (x > 12 && y < 8) || (x < 8 && y > 12)) return false;
    if (x === 6 || y === 6) return (x + y) % 2 === 0;
    const hash = Math.sin(x * 12.9898 + y * 78.233 + seed * 3.1) * 43758.5453;
    return hash - Math.floor(hash) < 0.48;
  });
}

type FamilyProgress = {
  paid: boolean;
  leave: string | null;
  rsvp: string | null;
  practiced: boolean;
};

export type FamilySnapshot = FamilyProgress & {
  card: StudentCard;
  log: CardLogEntry[];
  tasks: { title: string; subject: string; due: string; status: string; score: string }[];
};

export interface FamilyRepository {
  read(this: void): FamilySnapshot;
  subscribe(this: void, listener: () => void): () => void;
  save(progress: Partial<FamilyProgress>): void;
  submit(title: string): void;
  update(patch: Partial<StudentCard>, what: string): number;
  undoFreeze(id: number): void;
}

export function monthlyChange(series: FamilyPortalData["monthly"]) {
  const current = series.at(-1)?.value;
  const previous = series.at(-2)?.value;
  if (current === undefined || !previous) return undefined;
  return Math.round(((current - previous) / previous) * 1000) / 10;
}
