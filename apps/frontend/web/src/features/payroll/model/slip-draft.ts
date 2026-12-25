import type { PayComponent, PaySlip, PaySlipForm } from "@cendekia/api-client/payroll";

/** One line somebody edits on a slip. An earning that changes can also be taken back. */
export type LineDraft = {
  componentId: string;
  name: string;
  kind: PayComponent["kind"];
  lessons: number;
  amount: number;
  less: boolean;
};

export const linesOf = (slip: Pick<PaySlip, "lines">): LineDraft[] =>
  slip.lines.map(({ componentId, name, kind, lessons, rate, amount }) => ({
    componentId,
    name,
    kind,
    lessons,
    amount: kind === "lesson" ? rate : Math.abs(amount),
    less: amount < 0,
  }));

export const newLine = ({ id, name, kind }: PayComponent): LineDraft => ({
  componentId: id,
  name,
  kind,
  lessons: 0,
  amount: 0,
  less: false,
});

export const slipForm = (final: boolean, lines: readonly LineDraft[]): PaySlipForm => ({
  final,
  lines: lines.map(({ componentId, lessons, amount, less }) => ({
    componentId,
    lessons,
    amount: less ? -amount : amount,
  })),
});
