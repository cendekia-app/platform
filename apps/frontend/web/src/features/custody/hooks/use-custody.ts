import {
  createBankAccount,
  createCashTransfer,
  createHandover,
  createShortageSettlement,
  listCustodyAccounts,
  listCashDifferences,
  listCashTransfers,
  listSavingsTasks,
  type CreateBankAccountRequest,
  type CreateCashTransferRequest,
  type CashDifference,
  type CashTransfer,
  type CustodyAccount,
  type SavingsTask,
} from "@cendekia/api-client/finance";
import { useQuery } from "@tanstack/react-query";

import { useCashWrite } from "~/hooks/use-cash-write";

type Page<T> = { items: T[]; nextCursor?: string };
function usePages<T>(
  unit: string,
  key: string,
  read: (
    cursor: string | undefined,
    options: { headers: Record<string, string> },
  ) => Promise<{ status: number; data: unknown }>,
) {
  return useQuery({
    queryKey: ["cash", unit, key],
    refetchInterval: key === "tasks" || key === "accounts" ? 30000 : false,
    retry: false,
    queryFn: async () => {
      const items: T[] = [];
      const seen = new Set<string>();
      async function load(cursor?: string): Promise<void> {
        const result = await read(cursor, { headers: { "X-Unit-ID": unit } });
        if (result.status !== 200) throw new Error(`Unexpected status: ${result.status}`);
        const page = result.data as Page<T>;
        items.push(...page.items);
        const next = page.nextCursor;
        if (!next) return;
        if (seen.has(next)) throw new Error("Repeated cash page cursor");
        seen.add(next);
        await load(next);
      }
      await load();
      return items;
    },
  });
}

const params = (cursor: string | undefined) => (cursor ? { cursor } : {});
export const useTasks = (unit: string) =>
  usePages<SavingsTask>(unit, "tasks", (cursor, options) =>
    listSavingsTasks(params(cursor), options),
  );
export const useAccounts = (unit: string) =>
  usePages<CustodyAccount>(unit, "accounts", (cursor, options) =>
    listCustodyAccounts(params(cursor), options),
  );
export const useShortages = (unit: string) =>
  usePages<CashDifference>(unit, "shortages", (cursor, options) =>
    listCashDifferences({ ...params(cursor), status: "open", kind: "shortage" }, options),
  );
export const useTransfers = (unit: string) =>
  usePages<CashTransfer>(unit, "transfers", (cursor, options) =>
    listCashTransfers(params(cursor), options),
  );

type Command =
  | { bank: CreateBankAccountRequest }
  | { transfer: CreateCashTransferRequest }
  | { custodyAccountId: string }
  | { shortage: CashDifference; amount: number };

export function useCustodyChange(
  unit: string,
  onSuccess?: () => void,
  onHold?: (busy: boolean) => void,
) {
  const write = useCashWrite<string>(unit, onSuccess, onHold);
  return {
    ...write,
    submit: (action: Command) =>
      write.send(
        async (headers) => {
          const options = { headers };
          const response =
            "bank" in action
              ? await createBankAccount(action.bank, options)
              : "transfer" in action
                ? await createCashTransfer(action.transfer, options)
                : "shortage" in action
                  ? await createShortageSettlement(
                      action.shortage.id,
                      { amount: action.amount },
                      options,
                    )
                  : await createHandover(action, options);
          if (response.status !== 201) throw new Error(`Unexpected status: ${response.status}`);
          return response.data.id;
        },
        "shortage" in action ? action.shortage.version : undefined,
      ),
  };
}
