import { CreateCollectiveDepositBody } from "@cendekia/contracts/finance";
import type { z } from "zod";

/**
 * The deposit form uses the schema generated from the backend's openapi.yaml,
 * so on-screen validation always matches the API contract.
 */
export const depositFormSchema = CreateCollectiveDepositBody;
export type DepositForm = z.infer<typeof depositFormSchema>;

export const emptyLine = { accountId: "", amount: 0 } satisfies DepositForm["lines"][number];
