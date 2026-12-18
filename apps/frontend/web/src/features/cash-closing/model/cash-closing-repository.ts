type DenominationForm = "note" | "coin";

export interface DenominationSpec {
  readonly value: number;
  readonly form: DenominationForm;
  readonly initialCount: number;
}

export interface DeskHandover {
  readonly id: string;
  readonly staffName: string;
  readonly place: string;
  readonly recordedAmount: number;
  readonly handedAmount: number;
}

export interface ClassEnvelope {
  readonly id: string;
  readonly className: string;
  readonly homeroomTeacher: string;
  readonly totalAmount: number;
  readonly status: "posted" | "returned";
}

export interface CashMovementLine {
  readonly key: string;
  readonly label: string;
  /** Signed integer rupiah: positive for inflows into safe, negative for outflows. */
  readonly amount: number;
}

export interface CashClosingSnapshot {
  readonly businessDateLabel: string;
  readonly nextPostingDateLabel: string;
  readonly deadlineTime: string;
  readonly locked: boolean;
  readonly openingBalance: number;
  readonly movements: readonly CashMovementLine[];
  readonly desks: readonly DeskHandover[];
  readonly envelopes: readonly ClassEnvelope[];
  readonly denominations: readonly DenominationSpec[];
}

export interface CashClosingRepository {
  read(unitId: string): Promise<CashClosingSnapshot | null>;
}
