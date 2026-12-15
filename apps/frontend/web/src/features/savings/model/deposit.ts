import { CreateCollectiveDepositBody } from "@cendekia/contracts/finance";
import type { z } from "zod";

/**
 * The deposit form uses the schema generated from the backend's openapi.yaml,
 * so on-screen validation always matches the API contract.
 */
export const depositFormSchema = CreateCollectiveDepositBody;
export type DepositForm = z.infer<typeof depositFormSchema>;

export const emptyLine = { accountId: "", amount: 0 } satisfies DepositForm["lines"][number];

/**
 * Whether two sets of deposit lines are the same deposit: the same accounts with the same amounts, in the same order.
 * A form still holding the lines the server just confirmed must not send them again.
 */
export function sameLines(
  a: readonly DepositForm["lines"][number][],
  b: readonly DepositForm["lines"][number][],
) {
  return (
    a.length === b.length &&
    a.every((line, i) => line.accountId === b[i]?.accountId && line.amount === b[i]?.amount)
  );
}
